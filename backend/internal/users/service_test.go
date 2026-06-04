package users

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// mockRepository implements Repository for testing.
type mockRepository struct {
	users           map[uuid.UUID]db.User
	usersByEmail    map[string]db.User
	roles           map[uuid.UUID]db.Role
	rolesByName     map[string]db.Role
	userRoles       map[uuid.UUID][]db.Role
	rolePerms       map[uuid.UUID][]db.Permission
	permissions     []db.Permission
	sessionsDeleted map[uuid.UUID]bool
}

func newMockRepository() *mockRepository {
	return &mockRepository{
		users:           make(map[uuid.UUID]db.User),
		usersByEmail:    make(map[string]db.User),
		roles:           make(map[uuid.UUID]db.Role),
		rolesByName:     make(map[string]db.Role),
		userRoles:       make(map[uuid.UUID][]db.Role),
		rolePerms:       make(map[uuid.UUID][]db.Permission),
		permissions:     []db.Permission{},
		sessionsDeleted: make(map[uuid.UUID]bool),
	}
}

func (m *mockRepository) CreateUser(_ context.Context, arg db.CreateUserParams) (db.User, error) {
	id := uuid.New()
	user := db.User{
		ID:           id,
		Email:        arg.Email,
		PasswordHash: arg.PasswordHash,
		FirstName:    arg.FirstName,
		LastName:     arg.LastName,
		UserType:     arg.UserType,
		VendorID:     arg.VendorID,
		Status:       arg.Status,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	m.users[id] = user
	m.usersByEmail[arg.Email] = user
	return user, nil
}

func (m *mockRepository) GetUserByID(_ context.Context, id uuid.UUID) (db.User, error) {
	user, ok := m.users[id]
	if !ok {
		return db.User{}, pgx.ErrNoRows
	}
	return user, nil
}

func (m *mockRepository) GetUserByEmail(_ context.Context, email string) (db.User, error) {
	user, ok := m.usersByEmail[email]
	if !ok {
		return db.User{}, pgx.ErrNoRows
	}
	return user, nil
}

func (m *mockRepository) UpdateUser(_ context.Context, arg db.UpdateUserParams) (db.User, error) {
	user, ok := m.users[arg.ID]
	if !ok {
		return db.User{}, pgx.ErrNoRows
	}
	user.Email = arg.Email
	user.FirstName = arg.FirstName
	user.LastName = arg.LastName
	user.Status = arg.Status
	user.UpdatedAt = time.Now()
	m.users[arg.ID] = user
	// Update email index
	for email, u := range m.usersByEmail {
		if u.ID == arg.ID {
			delete(m.usersByEmail, email)
			break
		}
	}
	m.usersByEmail[arg.Email] = user
	return user, nil
}

func (m *mockRepository) UpdateUserStatus(_ context.Context, arg db.UpdateUserStatusParams) error {
	user, ok := m.users[arg.ID]
	if !ok {
		return pgx.ErrNoRows
	}
	user.Status = arg.Status
	m.users[arg.ID] = user
	return nil
}

func (m *mockRepository) ListUsers(_ context.Context, arg db.ListUsersParams) ([]db.User, error) {
	var result []db.User
	for _, u := range m.users {
		result = append(result, u)
	}
	// Simple pagination
	start := int(arg.Offset)
	if start >= len(result) {
		return []db.User{}, nil
	}
	end := start + int(arg.Limit)
	if end > len(result) {
		end = len(result)
	}
	return result[start:end], nil
}

func (m *mockRepository) ListUsersByStatus(_ context.Context, arg db.ListUsersByStatusParams) ([]db.User, error) {
	var result []db.User
	for _, u := range m.users {
		if u.Status == arg.Status {
			result = append(result, u)
		}
	}
	return result, nil
}

func (m *mockRepository) ListUsersByType(_ context.Context, arg db.ListUsersByTypeParams) ([]db.User, error) {
	var result []db.User
	for _, u := range m.users {
		if u.UserType == arg.UserType {
			result = append(result, u)
		}
	}
	return result, nil
}

func (m *mockRepository) CountUsers(_ context.Context) (int64, error) {
	return int64(len(m.users)), nil
}

func (m *mockRepository) CountUsersByType(_ context.Context, userType string) (int64, error) {
	var count int64
	for _, u := range m.users {
		if u.UserType == userType {
			count++
		}
	}
	return count, nil
}

func (m *mockRepository) GetUserVendorID(_ context.Context, userID uuid.UUID) (uuid.UUID, error) {
	user, ok := m.users[userID]
	if !ok {
		return uuid.Nil, pgx.ErrNoRows
	}
	if !user.VendorID.Valid {
		return uuid.Nil, ErrVendorIDRequired
	}
	return uuid.UUID(user.VendorID.Bytes), nil
}

func (m *mockRepository) CreateRole(_ context.Context, arg db.CreateRoleParams) (db.Role, error) {
	id := uuid.New()
	role := db.Role{
		ID:          id,
		Name:        arg.Name,
		Description: arg.Description,
		RoleType:    arg.RoleType,
		CreatedAt:   time.Now(),
	}
	m.roles[id] = role
	m.rolesByName[arg.Name] = role
	return role, nil
}

func (m *mockRepository) GetRoleByID(_ context.Context, id uuid.UUID) (db.Role, error) {
	role, ok := m.roles[id]
	if !ok {
		return db.Role{}, pgx.ErrNoRows
	}
	return role, nil
}

func (m *mockRepository) GetRoleByName(_ context.Context, name string) (db.Role, error) {
	role, ok := m.rolesByName[name]
	if !ok {
		return db.Role{}, pgx.ErrNoRows
	}
	return role, nil
}

func (m *mockRepository) ListRoles(_ context.Context) ([]db.Role, error) {
	var result []db.Role
	for _, r := range m.roles {
		result = append(result, r)
	}
	return result, nil
}

func (m *mockRepository) ListRolesByType(_ context.Context, roleType string) ([]db.Role, error) {
	var result []db.Role
	for _, r := range m.roles {
		if r.RoleType == roleType {
			result = append(result, r)
		}
	}
	return result, nil
}

func (m *mockRepository) AssignPermissionToRole(_ context.Context, arg db.AssignPermissionToRoleParams) error {
	perm := db.Permission{ID: arg.PermissionID}
	m.rolePerms[arg.RoleID] = append(m.rolePerms[arg.RoleID], perm)
	return nil
}

func (m *mockRepository) RemovePermissionFromRole(_ context.Context, arg db.RemovePermissionFromRoleParams) error {
	perms := m.rolePerms[arg.RoleID]
	for i, p := range perms {
		if p.ID == arg.PermissionID {
			m.rolePerms[arg.RoleID] = append(perms[:i], perms[i+1:]...)
			break
		}
	}
	return nil
}

func (m *mockRepository) ListRolePermissions(_ context.Context, roleID uuid.UUID) ([]db.Permission, error) {
	return m.rolePerms[roleID], nil
}

func (m *mockRepository) ListPermissions(_ context.Context) ([]db.Permission, error) {
	return m.permissions, nil
}

func (m *mockRepository) AssignRoleToUser(_ context.Context, arg db.AssignRoleToUserParams) error {
	role, ok := m.roles[arg.RoleID]
	if ok {
		m.userRoles[arg.UserID] = append(m.userRoles[arg.UserID], role)
	}
	return nil
}

func (m *mockRepository) RemoveRoleFromUser(_ context.Context, arg db.RemoveRoleFromUserParams) error {
	roles := m.userRoles[arg.UserID]
	for i, r := range roles {
		if r.ID == arg.RoleID {
			m.userRoles[arg.UserID] = append(roles[:i], roles[i+1:]...)
			break
		}
	}
	return nil
}

func (m *mockRepository) ListUserRoles(_ context.Context, userID uuid.UUID) ([]db.Role, error) {
	return m.userRoles[userID], nil
}

func (m *mockRepository) ListUserPermissions(_ context.Context, userID uuid.UUID) ([]db.Permission, error) {
	var result []db.Permission
	roles := m.userRoles[userID]
	for _, role := range roles {
		perms := m.rolePerms[role.ID]
		result = append(result, perms...)
	}
	return result, nil
}

func (m *mockRepository) DeleteAllUserSessions(_ context.Context, userID uuid.UUID) error {
	m.sessionsDeleted[userID] = true
	return nil
}

// mockHashPassword is a simple hash function for testing.
func mockHashPassword(password string) (string, error) {
	return "hashed_" + password, nil
}

func TestCreateUser_Success(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo, mockHashPassword)

	input := CreateUserInput{
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "John",
		LastName:  "Doe",
		UserType:  "internal",
		Status:    "active",
	}

	user, err := svc.CreateUser(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if user.Email != input.Email {
		t.Errorf("expected email %s, got %s", input.Email, user.Email)
	}
	if user.FirstName != input.FirstName {
		t.Errorf("expected first_name %s, got %s", input.FirstName, user.FirstName)
	}
	if user.LastName != input.LastName {
		t.Errorf("expected last_name %s, got %s", input.LastName, user.LastName)
	}
	if user.UserType != input.UserType {
		t.Errorf("expected user_type %s, got %s", input.UserType, user.UserType)
	}
	if user.Status != input.Status {
		t.Errorf("expected status %s, got %s", input.Status, user.Status)
	}
}

func TestCreateUser_DuplicateEmail(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo, mockHashPassword)

	input := CreateUserInput{
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "John",
		LastName:  "Doe",
		UserType:  "internal",
		Status:    "active",
	}

	// Create first user
	_, err := svc.CreateUser(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error on first create, got %v", err)
	}

	// Try to create second user with same email
	input.FirstName = "Jane"
	_, err = svc.CreateUser(context.Background(), input)
	if !errors.Is(err, ErrEmailExists) {
		t.Errorf("expected ErrEmailExists, got %v", err)
	}
}

func TestCreateUser_VendorRequiresVendorID(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo, mockHashPassword)

	input := CreateUserInput{
		Email:     "vendor@example.com",
		Password:  "password123",
		FirstName: "Vendor",
		LastName:  "User",
		UserType:  "vendor",
		Status:    "active",
		// VendorID is empty
	}

	_, err := svc.CreateUser(context.Background(), input)
	if !errors.Is(err, ErrVendorIDRequired) {
		t.Errorf("expected ErrVendorIDRequired, got %v", err)
	}
}

func TestCreateUser_VendorWithVendorID(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo, mockHashPassword)

	vendorID := uuid.New()
	input := CreateUserInput{
		Email:     "vendor@example.com",
		Password:  "password123",
		FirstName: "Vendor",
		LastName:  "User",
		UserType:  "vendor",
		VendorID:  vendorID.String(),
		Status:    "active",
	}

	user, err := svc.CreateUser(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if user.VendorID == nil {
		t.Fatal("expected vendor_id to be set")
	}
	if *user.VendorID != vendorID {
		t.Errorf("expected vendor_id %s, got %s", vendorID, *user.VendorID)
	}
}

func TestUpdateUser_Success(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo, mockHashPassword)

	// Create a user first
	createInput := CreateUserInput{
		Email:     "test@example.com",
		Password:  "password123",
		FirstName: "John",
		LastName:  "Doe",
		UserType:  "internal",
		Status:    "active",
	}
	user, _ := svc.CreateUser(context.Background(), createInput)

	// Update the user
	updateInput := UpdateUserInput{
		Email:     "updated@example.com",
		FirstName: "Jane",
		LastName:  "Smith",
		Status:    "active",
	}

	updated, err := svc.UpdateUser(context.Background(), user.ID, updateInput)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if updated.Email != updateInput.Email {
		t.Errorf("expected email %s, got %s", updateInput.Email, updated.Email)
	}
	if updated.FirstName != updateInput.FirstName {
		t.Errorf("expected first_name %s, got %s", updateInput.FirstName, updated.FirstName)
	}
}

func TestUpdateUser_DuplicateEmail(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo, mockHashPassword)

	// Create two users
	_, _ = svc.CreateUser(context.Background(), CreateUserInput{
		Email: "user1@example.com", Password: "password123",
		FirstName: "User", LastName: "One", UserType: "internal", Status: "active",
	})
	user2, _ := svc.CreateUser(context.Background(), CreateUserInput{
		Email: "user2@example.com", Password: "password123",
		FirstName: "User", LastName: "Two", UserType: "internal", Status: "active",
	})

	// Try to update user2 with user1's email
	_, err := svc.UpdateUser(context.Background(), user2.ID, UpdateUserInput{
		Email: "user1@example.com", FirstName: "User", LastName: "Two", Status: "active",
	})
	if !errors.Is(err, ErrEmailExists) {
		t.Errorf("expected ErrEmailExists, got %v", err)
	}
}

func TestUpdateUser_SameEmailAllowed(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo, mockHashPassword)

	// Create a user
	user, _ := svc.CreateUser(context.Background(), CreateUserInput{
		Email: "test@example.com", Password: "password123",
		FirstName: "John", LastName: "Doe", UserType: "internal", Status: "active",
	})

	// Update with same email (should succeed)
	_, err := svc.UpdateUser(context.Background(), user.ID, UpdateUserInput{
		Email: "test@example.com", FirstName: "Jane", LastName: "Doe", Status: "active",
	})
	if err != nil {
		t.Fatalf("expected no error when keeping same email, got %v", err)
	}
}

func TestUpdateUserStatus_DeactivateRevokeSessions(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo, mockHashPassword)

	// Create a user
	user, _ := svc.CreateUser(context.Background(), CreateUserInput{
		Email: "test@example.com", Password: "password123",
		FirstName: "John", LastName: "Doe", UserType: "internal", Status: "active",
	})

	// Deactivate user
	err := svc.UpdateUserStatus(context.Background(), user.ID, UpdateStatusInput{Status: "inactive"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Verify sessions were deleted
	if !repo.sessionsDeleted[user.ID] {
		t.Error("expected sessions to be deleted on deactivation")
	}
}

func TestUpdateUserStatus_SuspendRevokeSessions(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo, mockHashPassword)

	// Create a user
	user, _ := svc.CreateUser(context.Background(), CreateUserInput{
		Email: "test@example.com", Password: "password123",
		FirstName: "John", LastName: "Doe", UserType: "internal", Status: "active",
	})

	// Suspend user
	err := svc.UpdateUserStatus(context.Background(), user.ID, UpdateStatusInput{Status: "suspended"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Verify sessions were deleted
	if !repo.sessionsDeleted[user.ID] {
		t.Error("expected sessions to be deleted on suspension")
	}
}

func TestUpdateUserStatus_ActivateNoSessionRevocation(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo, mockHashPassword)

	// Create a user (inactive)
	user, _ := svc.CreateUser(context.Background(), CreateUserInput{
		Email: "test@example.com", Password: "password123",
		FirstName: "John", LastName: "Doe", UserType: "internal", Status: "inactive",
	})

	// Activate user
	err := svc.UpdateUserStatus(context.Background(), user.ID, UpdateStatusInput{Status: "active"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Verify sessions were NOT deleted
	if repo.sessionsDeleted[user.ID] {
		t.Error("expected sessions NOT to be deleted on activation")
	}
}

func TestUpdateUserStatus_UserNotFound(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo, mockHashPassword)

	err := svc.UpdateUserStatus(context.Background(), uuid.New(), UpdateStatusInput{Status: "active"})
	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}

func TestCreateRole_Success(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo, mockHashPassword)

	input := CreateRoleInput{
		Name:        "Procurement Manager",
		Description: "Manages procurement activities",
		RoleType:    "internal",
	}

	role, err := svc.CreateRole(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if role.Name != input.Name {
		t.Errorf("expected name %s, got %s", input.Name, role.Name)
	}
	if role.RoleType != input.RoleType {
		t.Errorf("expected role_type %s, got %s", input.RoleType, role.RoleType)
	}
}

func TestCreateRole_DuplicateName(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo, mockHashPassword)

	input := CreateRoleInput{
		Name:     "Admin",
		RoleType: "internal",
	}

	_, err := svc.CreateRole(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error on first create, got %v", err)
	}

	_, err = svc.CreateRole(context.Background(), input)
	if !errors.Is(err, ErrRoleNameExists) {
		t.Errorf("expected ErrRoleNameExists, got %v", err)
	}
}

func TestCreateRole_WithPermissions(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo, mockHashPassword)

	permID := uuid.New()
	repo.permissions = append(repo.permissions, db.Permission{
		ID:       permID,
		Resource: "users",
		Action:   "create",
	})

	input := CreateRoleInput{
		Name:          "Admin",
		RoleType:      "internal",
		PermissionIDs: []string{permID.String()},
	}

	role, err := svc.CreateRole(context.Background(), input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(role.Permissions) != 1 {
		t.Errorf("expected 1 permission, got %d", len(role.Permissions))
	}
}

func TestUpdateRolePermissions_Success(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo, mockHashPassword)

	// Create a role
	role, _ := svc.CreateRole(context.Background(), CreateRoleInput{
		Name:     "Admin",
		RoleType: "internal",
	})

	// Add permissions
	permID1 := uuid.New()
	permID2 := uuid.New()

	input := UpdateRolePermissionsInput{
		PermissionIDs: []string{permID1.String(), permID2.String()},
	}

	updated, err := svc.UpdateRolePermissions(context.Background(), role.ID, input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(updated.Permissions) != 2 {
		t.Errorf("expected 2 permissions, got %d", len(updated.Permissions))
	}
}

func TestUpdateRolePermissions_RoleNotFound(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo, mockHashPassword)

	_, err := svc.UpdateRolePermissions(context.Background(), uuid.New(), UpdateRolePermissionsInput{
		PermissionIDs: []string{uuid.New().String()},
	})
	if !errors.Is(err, ErrRoleNotFound) {
		t.Errorf("expected ErrRoleNotFound, got %v", err)
	}
}

func TestListUsers_Pagination(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo, mockHashPassword)

	// Create 3 users
	for i := 0; i < 3; i++ {
		_, _ = svc.CreateUser(context.Background(), CreateUserInput{
			Email:     "user" + string(rune('0'+i)) + "@example.com",
			Password:  "password123",
			FirstName: "User",
			LastName:  "Test",
			UserType:  "internal",
			Status:    "active",
		})
	}

	users, total, err := svc.ListUsers(context.Background(), 1, 2, "", "")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if total != 3 {
		t.Errorf("expected total 3, got %d", total)
	}
	if len(users) != 2 {
		t.Errorf("expected 2 users on page 1, got %d", len(users))
	}
}

// Suppress unused import warning
var _ = pgtype.UUID{}
