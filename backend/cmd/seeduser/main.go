package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/argon2"
)

// Argon2id parameters (matching the auth service)
const (
	argonMemory  = 65536
	argonTime    = 1
	argonThreads = 4
	argonKeyLen  = 32
	saltLen      = 16
)

type permissionSeed struct {
	resource    string
	action      string
	description string
}

var fullAccessPermissions = []permissionSeed{
	{"projects", "read", "View projects"},
	{"projects", "create", "Create projects"},
	{"projects", "update", "Update projects"},
	{"projects", "delete", "Delete projects"},
	{"procurement_plans", "read", "View procurement plans"},
	{"procurement_plans", "create", "Create procurement plans"},
	{"procurement_plans", "update", "Update procurement plans"},
	{"procurement_plans", "delete", "Delete procurement plans"},
	{"purchase_requests", "read", "View purchase requests"},
	{"purchase_requests", "create", "Create purchase requests"},
	{"purchase_requests", "update", "Update purchase requests"},
	{"purchase_requests", "delete", "Delete purchase requests"},
	{"purchase_requests", "approve", "Approve purchase requests"},
	{"intake_requests", "read", "View guided intake requests"},
	{"intake_requests", "create", "Create guided intake requests"},
	{"intake_requests", "update", "Update guided intake requests"},
	{"rfqs", "read", "View RFQs"},
	{"rfqs", "create", "Create RFQs"},
	{"rfqs", "update", "Update RFQs"},
	{"rfqs", "delete", "Delete RFQs"},
	{"rfqs", "publish", "Publish RFQs"},
	{"evaluations", "read", "View evaluations"},
	{"evaluations", "create", "Create evaluations"},
	{"evaluations", "update", "Update evaluations"},
	{"approvals", "read", "View approvals"},
	{"approvals", "create", "Create approval requests"},
	{"approvals", "approve", "Approve requests"},
	{"approvals", "reject", "Reject requests"},
	{"purchase_orders", "read", "View purchase orders"},
	{"purchase_orders", "create", "Create purchase orders"},
	{"purchase_orders", "update", "Update purchase orders"},
	{"purchase_orders", "issue", "Issue purchase orders"},
	{"contracts", "read", "View contracts"},
	{"contracts", "create", "Create contracts"},
	{"contracts", "update", "Update contracts"},
	{"contracts", "approve", "Approve contracts"},
	{"delivery", "read", "View delivery and GRN"},
	{"delivery", "create", "Create delivery and GRN"},
	{"delivery", "update", "Update delivery and GRN"},
	{"invoices", "read", "View invoices"},
	{"invoices", "create", "Create invoices"},
	{"invoices", "update", "Update invoices"},
	{"invoices", "verify", "Verify invoices"},
	{"vendors", "read", "View vendors"},
	{"vendors", "create", "Create vendors"},
	{"vendors", "update", "Update vendors"},
	{"vendors", "approve", "Approve vendors"},
	{"catalog", "read", "View catalog"},
	{"catalog", "create", "Create catalog items"},
	{"catalog", "update", "Update catalog items"},
	{"catalog", "approve", "Approve catalog items"},
	{"performance", "read", "View vendor performance"},
	{"performance", "create", "Create performance reviews"},
	{"performance", "update", "Update performance reviews"},
	{"reports", "read", "View reports"},
	{"reports", "export", "Export reports"},
	{"audit", "read", "View audit logs"},
	{"users", "read", "View users"},
	{"users", "create", "Create users"},
	{"users", "update", "Update users"},
	{"users", "delete", "Delete users"},
	{"roles", "read", "View roles"},
	{"roles", "create", "Create roles"},
	{"roles", "update", "Update roles"},
	{"roles", "delete", "Delete roles"},
	{"notifications", "read", "View notifications"},
	{"notifications", "update", "Update notifications"},
	{"files", "read", "View files"},
	{"files", "upload", "Upload files"},
	{"files", "delete", "Delete files"},
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, saltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	hash := argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, argonKeyLen)

	encodedSalt := base64.RawStdEncoding.EncodeToString(salt)
	encodedHash := base64.RawStdEncoding.EncodeToString(hash)

	return fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		argonMemory, argonTime, argonThreads, encodedSalt, encodedHash), nil
}

func main() {
	ctx := context.Background()

	// Database connection string
	connStr := "postgresql://postgres:admin@127.0.0.1:5433/eprocurement?sslmode=disable"

	conn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close(ctx)

	// Local full-access admin credentials.
	email := "admin"
	password := "admin"
	firstName := "Admin"
	lastName := "User"
	userType := "internal"
	status := "active"

	// Hash the password
	passwordHash, err := hashPassword(password)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to hash password: %v\n", err)
		os.Exit(1)
	}

	// Start a transaction
	tx, err := conn.Begin(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to begin transaction: %v\n", err)
		os.Exit(1)
	}
	defer tx.Rollback(ctx)

	// 1. Create the user (skip if email already exists)
	var userID string
	err = tx.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, first_name, last_name, user_type, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (email) DO UPDATE SET
			password_hash = EXCLUDED.password_hash,
			first_name = EXCLUDED.first_name,
			last_name = EXCLUDED.last_name,
			updated_at = NOW()
		RETURNING id
	`, email, passwordHash, firstName, lastName, userType, status).Scan(&userID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create user: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("User created/updated: %s (ID: %s)\n", email, userID)

	// 2. Create the super_admin role if it doesn't exist
	var roleID string
	err = tx.QueryRow(ctx, `
		INSERT INTO roles (name, description, role_type)
		VALUES ('super_admin', 'Super Administrator with full system access', 'internal')
		ON CONFLICT (name) DO UPDATE SET description = EXCLUDED.description
		RETURNING id
	`).Scan(&roleID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create role: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Role created/updated: super_admin (ID: %s)\n", roleID)

	// 3. Ensure the baseline permission catalog exists.
	for _, permission := range fullAccessPermissions {
		_, err = tx.Exec(ctx, `
			INSERT INTO permissions (resource, action, description)
			VALUES ($1, $2, $3)
			ON CONFLICT (resource, action) DO UPDATE SET description = EXCLUDED.description
		`, permission.resource, permission.action, permission.description)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to seed permission %s:%s: %v\n", permission.resource, permission.action, err)
			os.Exit(1)
		}
	}
	fmt.Printf("Permissions ensured: %d\n", len(fullAccessPermissions))

	// 4. Assign the role to the user
	_, err = tx.Exec(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`, userID, roleID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to assign role: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Role 'super_admin' assigned to user.")

	// 5. Grant all permissions to super_admin role
	result, err := tx.Exec(ctx, `
		INSERT INTO role_permissions (role_id, permission_id)
		SELECT $1, id FROM permissions
		ON CONFLICT DO NOTHING
	`, roleID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to assign permissions: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Permissions assigned: %d\n", result.RowsAffected())

	// Commit the transaction
	if err := tx.Commit(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to commit transaction: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n========================================")
	fmt.Println("  SUPERADMIN USER CREATED SUCCESSFULLY")
	fmt.Println("========================================")
	fmt.Printf("  User:     %s\n", email)
	fmt.Printf("  Password: %s\n", password)
	fmt.Printf("  Role:     super_admin\n")
	fmt.Println("========================================")
	fmt.Println("\n⚠️  Please change the password after first login!")
}
