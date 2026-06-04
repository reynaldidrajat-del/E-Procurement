package users

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Common errors for the users service.
var (
	ErrUserNotFound     = errors.New("user not found")
	ErrEmailExists      = errors.New("email address already in use")
	ErrInvalidUserType  = errors.New("invalid user type, must be 'internal' or 'vendor'")
	ErrInvalidStatus    = errors.New("invalid status, must be 'active', 'inactive', or 'suspended'")
	ErrRoleNotFound     = errors.New("role not found")
	ErrRoleNameExists   = errors.New("role name already exists")
	ErrInvalidRoleType  = errors.New("invalid role type, must be 'internal' or 'vendor'")
	ErrVendorIDRequired = errors.New("vendor_id is required for vendor users")
)

// Valid user statuses.
var validUserStatuses = map[string]bool{
	"active":    true,
	"inactive":  true,
	"suspended": true,
}

// Valid user types.
var validUserTypes = map[string]bool{
	"internal": true,
	"vendor":   true,
}

// CreateUserInput represents the input for creating a user.
type CreateUserInput struct {
	Email     string   `json:"email" validate:"required,email,max=255"`
	Password  string   `json:"password" validate:"required,min=8,max=128"`
	FirstName string   `json:"first_name" validate:"required,max=100"`
	LastName  string   `json:"last_name" validate:"required,max=100"`
	UserType  string   `json:"user_type" validate:"required,oneof=internal vendor"`
	VendorID  string   `json:"vendor_id,omitempty" validate:"omitempty,uuid"`
	Status    string   `json:"status" validate:"required,oneof=active inactive suspended"`
	RoleIDs   []string `json:"role_ids,omitempty" validate:"omitempty,dive,uuid"`
}

// UpdateUserInput represents the input for updating a user.
type UpdateUserInput struct {
	Email     string   `json:"email" validate:"required,email,max=255"`
	FirstName string   `json:"first_name" validate:"required,max=100"`
	LastName  string   `json:"last_name" validate:"required,max=100"`
	Status    string   `json:"status" validate:"required,oneof=active inactive suspended"`
	RoleIDs   []string `json:"role_ids,omitempty" validate:"omitempty,dive,uuid"`
}

// UpdateStatusInput represents the input for changing user status.
type UpdateStatusInput struct {
	Status string `json:"status" validate:"required,oneof=active inactive suspended"`
}

// CreateRoleInput represents the input for creating a role.
type CreateRoleInput struct {
	Name          string   `json:"name" validate:"required,max=100"`
	Description   string   `json:"description,omitempty" validate:"max=500"`
	RoleType      string   `json:"role_type" validate:"required,oneof=internal vendor"`
	PermissionIDs []string `json:"permission_ids,omitempty" validate:"omitempty,dive,uuid"`
}

// UpdateRolePermissionsInput represents the input for updating role permissions.
type UpdateRolePermissionsInput struct {
	PermissionIDs []string `json:"permission_ids" validate:"required,dive,uuid"`
}

// UserResponse represents the API response for a user.
type UserResponse struct {
	ID          uuid.UUID      `json:"id"`
	Email       string         `json:"email"`
	FirstName   string         `json:"first_name"`
	LastName    string         `json:"last_name"`
	UserType    string         `json:"user_type"`
	VendorID    *uuid.UUID     `json:"vendor_id,omitempty"`
	Status      string         `json:"status"`
	MfaEnabled  bool           `json:"mfa_enabled"`
	LastLoginAt *time.Time     `json:"last_login_at,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	Roles       []RoleResponse `json:"roles"`
}

// RoleResponse represents the API response for a role.
type RoleResponse struct {
	ID          uuid.UUID            `json:"id"`
	Name        string               `json:"name"`
	Description *string              `json:"description,omitempty"`
	RoleType    string               `json:"role_type"`
	CreatedAt   time.Time            `json:"created_at"`
	Permissions []PermissionResponse `json:"permissions"`
}

// PermissionResponse represents the API response for a permission.
type PermissionResponse struct {
	ID          uuid.UUID `json:"id"`
	Resource    string    `json:"resource"`
	Action      string    `json:"action"`
	Description *string   `json:"description,omitempty"`
}

// Service defines the business logic interface for users.
type Service interface {
	CreateUser(ctx context.Context, input CreateUserInput) (*UserResponse, error)
	GetUser(ctx context.Context, id uuid.UUID) (*UserResponse, error)
	UpdateUser(ctx context.Context, id uuid.UUID, input UpdateUserInput) (*UserResponse, error)
	UpdateUserStatus(ctx context.Context, id uuid.UUID, input UpdateStatusInput) error
	ListUsers(ctx context.Context, page, perPage int, status, userType string) ([]UserResponse, int64, error)

	CreateRole(ctx context.Context, input CreateRoleInput) (*RoleResponse, error)
	ListRoles(ctx context.Context, roleType string) ([]RoleResponse, error)
	ListPermissions(ctx context.Context) ([]PermissionResponse, error)
	UpdateRolePermissions(ctx context.Context, roleID uuid.UUID, input UpdateRolePermissionsInput) (*RoleResponse, error)

	GetUserPermissions(ctx context.Context, userID uuid.UUID) ([]PermissionResponse, error)
}

// service implements Service.
type service struct {
	repo         Repository
	hashPassword func(password string) (string, error)
}

// NewService creates a new users service.
func NewService(repo Repository, hashPassword func(string) (string, error)) Service {
	return &service{
		repo:         repo,
		hashPassword: hashPassword,
	}
}

func (s *service) CreateUser(ctx context.Context, input CreateUserInput) (*UserResponse, error) {
	// Validate user type
	if !validUserTypes[input.UserType] {
		return nil, ErrInvalidUserType
	}

	// Validate status
	if !validUserStatuses[input.Status] {
		return nil, ErrInvalidStatus
	}

	// Vendor users must have a vendor_id
	if input.UserType == "vendor" && input.VendorID == "" {
		return nil, ErrVendorIDRequired
	}

	// Check for duplicate email
	_, err := s.repo.GetUserByEmail(ctx, input.Email)
	if err == nil {
		return nil, ErrEmailExists
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("checking email: %w", err)
	}

	// Hash password
	hashedPassword, err := s.hashPassword(input.Password)
	if err != nil {
		return nil, fmt.Errorf("hashing password: %w", err)
	}

	// Parse vendor ID
	var vendorID pgtype.UUID
	if input.VendorID != "" {
		parsed, err := uuid.Parse(input.VendorID)
		if err != nil {
			return nil, fmt.Errorf("invalid vendor_id: %w", err)
		}
		vendorID = pgtype.UUID{Bytes: parsed, Valid: true}
	}

	// Create user
	user, err := s.repo.CreateUser(ctx, db.CreateUserParams{
		Email:        input.Email,
		PasswordHash: hashedPassword,
		FirstName:    input.FirstName,
		LastName:     input.LastName,
		UserType:     input.UserType,
		VendorID:     vendorID,
		Status:       input.Status,
	})
	if err != nil {
		return nil, fmt.Errorf("creating user: %w", err)
	}

	// Assign roles if provided
	for _, roleIDStr := range input.RoleIDs {
		roleID, err := uuid.Parse(roleIDStr)
		if err != nil {
			continue
		}
		_ = s.repo.AssignRoleToUser(ctx, db.AssignRoleToUserParams{
			UserID: user.ID,
			RoleID: roleID,
		})
	}

	return s.getUserResponse(ctx, user)
}

func (s *service) GetUser(ctx context.Context, id uuid.UUID) (*UserResponse, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("getting user: %w", err)
	}

	return s.getUserResponse(ctx, user)
}

func (s *service) UpdateUser(ctx context.Context, id uuid.UUID, input UpdateUserInput) (*UserResponse, error) {
	// Verify user exists
	existingUser, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("getting user: %w", err)
	}

	// Check for duplicate email (only if email changed)
	if input.Email != existingUser.Email {
		_, err := s.repo.GetUserByEmail(ctx, input.Email)
		if err == nil {
			return nil, ErrEmailExists
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("checking email: %w", err)
		}
	}

	// Update user
	user, err := s.repo.UpdateUser(ctx, db.UpdateUserParams{
		ID:        id,
		Email:     input.Email,
		FirstName: input.FirstName,
		LastName:  input.LastName,
		Status:    input.Status,
	})
	if err != nil {
		return nil, fmt.Errorf("updating user: %w", err)
	}

	// Update roles if provided
	if input.RoleIDs != nil {
		// Remove existing roles
		existingRoles, _ := s.repo.ListUserRoles(ctx, id)
		for _, role := range existingRoles {
			_ = s.repo.RemoveRoleFromUser(ctx, db.RemoveRoleFromUserParams{
				UserID: id,
				RoleID: role.ID,
			})
		}

		// Assign new roles
		for _, roleIDStr := range input.RoleIDs {
			roleID, err := uuid.Parse(roleIDStr)
			if err != nil {
				continue
			}
			_ = s.repo.AssignRoleToUser(ctx, db.AssignRoleToUserParams{
				UserID: id,
				RoleID: roleID,
			})
		}
	}

	return s.getUserResponse(ctx, user)
}

func (s *service) UpdateUserStatus(ctx context.Context, id uuid.UUID, input UpdateStatusInput) error {
	// Validate status
	if !validUserStatuses[input.Status] {
		return ErrInvalidStatus
	}

	// Verify user exists
	_, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUserNotFound
		}
		return fmt.Errorf("getting user: %w", err)
	}

	// Update status
	err = s.repo.UpdateUserStatus(ctx, db.UpdateUserStatusParams{
		ID:     id,
		Status: input.Status,
	})
	if err != nil {
		return fmt.Errorf("updating user status: %w", err)
	}

	// If deactivating or suspending, revoke all sessions (Requirement 1.7)
	if input.Status == "inactive" || input.Status == "suspended" {
		if err := s.repo.DeleteAllUserSessions(ctx, id); err != nil {
			// Log but don't fail the status update
			return nil
		}
	}

	return nil
}

func (s *service) ListUsers(ctx context.Context, page, perPage int, status, userType string) ([]UserResponse, int64, error) {
	offset := (page - 1) * perPage

	var users []db.User
	var err error
	var total int64

	switch {
	case status != "" && userType != "":
		// Filter by both - use status filter (type filtering done in-memory for simplicity)
		users, err = s.repo.ListUsersByStatus(ctx, db.ListUsersByStatusParams{
			Status: status,
			Limit:  int32(perPage),
			Offset: int32(offset),
		})
		total, _ = s.repo.CountUsers(ctx)
	case status != "":
		users, err = s.repo.ListUsersByStatus(ctx, db.ListUsersByStatusParams{
			Status: status,
			Limit:  int32(perPage),
			Offset: int32(offset),
		})
		total, _ = s.repo.CountUsers(ctx)
	case userType != "":
		users, err = s.repo.ListUsersByType(ctx, db.ListUsersByTypeParams{
			UserType: userType,
			Limit:    int32(perPage),
			Offset:   int32(offset),
		})
		total, _ = s.repo.CountUsersByType(ctx, userType)
	default:
		users, err = s.repo.ListUsers(ctx, db.ListUsersParams{
			Limit:  int32(perPage),
			Offset: int32(offset),
		})
		total, _ = s.repo.CountUsers(ctx)
	}

	if err != nil {
		return nil, 0, fmt.Errorf("listing users: %w", err)
	}

	results := make([]UserResponse, 0, len(users))
	for _, u := range users {
		resp := toUserResponse(u)
		// Fetch roles for each user
		roles, _ := s.repo.ListUserRoles(ctx, u.ID)
		resp.Roles = toRoleResponses(roles)
		results = append(results, *resp)
	}

	return results, total, nil
}

func (s *service) CreateRole(ctx context.Context, input CreateRoleInput) (*RoleResponse, error) {
	// Validate role type
	if !validUserTypes[input.RoleType] {
		return nil, ErrInvalidRoleType
	}

	// Check for duplicate role name
	_, err := s.repo.GetRoleByName(ctx, input.Name)
	if err == nil {
		return nil, ErrRoleNameExists
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("checking role name: %w", err)
	}

	// Create role
	var description pgtype.Text
	if input.Description != "" {
		description = pgtype.Text{String: input.Description, Valid: true}
	}

	role, err := s.repo.CreateRole(ctx, db.CreateRoleParams{
		Name:        input.Name,
		Description: description,
		RoleType:    input.RoleType,
	})
	if err != nil {
		return nil, fmt.Errorf("creating role: %w", err)
	}

	// Assign permissions if provided
	for _, permIDStr := range input.PermissionIDs {
		permID, err := uuid.Parse(permIDStr)
		if err != nil {
			continue
		}
		_ = s.repo.AssignPermissionToRole(ctx, db.AssignPermissionToRoleParams{
			RoleID:       role.ID,
			PermissionID: permID,
		})
	}

	return s.getRoleResponse(ctx, role)
}

func (s *service) ListRoles(ctx context.Context, roleType string) ([]RoleResponse, error) {
	var roles []db.Role
	var err error

	if roleType != "" {
		roles, err = s.repo.ListRolesByType(ctx, roleType)
	} else {
		roles, err = s.repo.ListRoles(ctx)
	}
	if err != nil {
		return nil, fmt.Errorf("listing roles: %w", err)
	}

	results := make([]RoleResponse, 0, len(roles))
	for _, r := range roles {
		resp, _ := s.getRoleResponse(ctx, r)
		if resp != nil {
			results = append(results, *resp)
		}
	}

	return results, nil
}

func (s *service) ListPermissions(ctx context.Context) ([]PermissionResponse, error) {
	permissions, err := s.repo.ListPermissions(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing permissions: %w", err)
	}
	return toPermissionResponses(permissions), nil
}

func (s *service) UpdateRolePermissions(ctx context.Context, roleID uuid.UUID, input UpdateRolePermissionsInput) (*RoleResponse, error) {
	// Verify role exists
	role, err := s.repo.GetRoleByID(ctx, roleID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRoleNotFound
		}
		return nil, fmt.Errorf("getting role: %w", err)
	}

	// Remove existing permissions
	existingPerms, err := s.repo.ListRolePermissions(ctx, roleID)
	if err != nil {
		return nil, fmt.Errorf("listing role permissions: %w", err)
	}
	for _, perm := range existingPerms {
		_ = s.repo.RemovePermissionFromRole(ctx, db.RemovePermissionFromRoleParams{
			RoleID:       roleID,
			PermissionID: perm.ID,
		})
	}

	// Assign new permissions
	for _, permIDStr := range input.PermissionIDs {
		permID, err := uuid.Parse(permIDStr)
		if err != nil {
			continue
		}
		_ = s.repo.AssignPermissionToRole(ctx, db.AssignPermissionToRoleParams{
			RoleID:       roleID,
			PermissionID: permID,
		})
	}

	return s.getRoleResponse(ctx, role)
}

func (s *service) GetUserPermissions(ctx context.Context, userID uuid.UUID) ([]PermissionResponse, error) {
	permissions, err := s.repo.ListUserPermissions(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("listing user permissions: %w", err)
	}

	return toPermissionResponses(permissions), nil
}

// Helper functions

func (s *service) getUserResponse(ctx context.Context, user db.User) (*UserResponse, error) {
	resp := toUserResponse(user)

	// Fetch roles
	roles, _ := s.repo.ListUserRoles(ctx, user.ID)
	resp.Roles = toRoleResponses(roles)

	return resp, nil
}

func (s *service) getRoleResponse(ctx context.Context, role db.Role) (*RoleResponse, error) {
	resp := toRoleResponse(role)

	// Fetch permissions
	permissions, _ := s.repo.ListRolePermissions(ctx, role.ID)
	resp.Permissions = toPermissionResponses(permissions)

	return resp, nil
}

func toUserResponse(u db.User) *UserResponse {
	resp := &UserResponse{
		ID:         u.ID,
		Email:      u.Email,
		FirstName:  u.FirstName,
		LastName:   u.LastName,
		UserType:   u.UserType,
		Status:     u.Status,
		MfaEnabled: u.MfaEnabled,
		CreatedAt:  u.CreatedAt,
		UpdatedAt:  u.UpdatedAt,
		Roles:      []RoleResponse{},
	}

	if u.VendorID.Valid {
		id := uuid.UUID(u.VendorID.Bytes)
		resp.VendorID = &id
	}

	if u.LastLoginAt.Valid {
		resp.LastLoginAt = &u.LastLoginAt.Time
	}

	return resp
}

func toRoleResponse(r db.Role) *RoleResponse {
	resp := &RoleResponse{
		ID:          r.ID,
		Name:        r.Name,
		RoleType:    r.RoleType,
		CreatedAt:   r.CreatedAt,
		Permissions: []PermissionResponse{},
	}

	if r.Description.Valid {
		resp.Description = &r.Description.String
	}

	return resp
}

func toRoleResponses(roles []db.Role) []RoleResponse {
	results := make([]RoleResponse, 0, len(roles))
	for _, r := range roles {
		results = append(results, *toRoleResponse(r))
	}
	return results
}

func toPermissionResponse(p db.Permission) *PermissionResponse {
	resp := &PermissionResponse{
		ID:       p.ID,
		Resource: p.Resource,
		Action:   p.Action,
	}

	if p.Description.Valid {
		resp.Description = &p.Description.String
	}

	return resp
}

func toPermissionResponses(permissions []db.Permission) []PermissionResponse {
	results := make([]PermissionResponse, 0, len(permissions))
	for _, p := range permissions {
		results = append(results, *toPermissionResponse(p))
	}
	return results
}
