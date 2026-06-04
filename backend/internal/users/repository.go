package users

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/nicofx/e-procurement/backend/pkg/redis"
	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Repository defines the data access interface for the users service.
type Repository interface {
	// User CRUD
	CreateUser(ctx context.Context, arg db.CreateUserParams) (db.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (db.User, error)
	GetUserByEmail(ctx context.Context, email string) (db.User, error)
	UpdateUser(ctx context.Context, arg db.UpdateUserParams) (db.User, error)
	UpdateUserStatus(ctx context.Context, arg db.UpdateUserStatusParams) error
	ListUsers(ctx context.Context, arg db.ListUsersParams) ([]db.User, error)
	ListUsersByStatus(ctx context.Context, arg db.ListUsersByStatusParams) ([]db.User, error)
	ListUsersByType(ctx context.Context, arg db.ListUsersByTypeParams) ([]db.User, error)
	CountUsers(ctx context.Context) (int64, error)
	CountUsersByType(ctx context.Context, userType string) (int64, error)
	GetUserVendorID(ctx context.Context, userID uuid.UUID) (uuid.UUID, error)

	// Role CRUD
	CreateRole(ctx context.Context, arg db.CreateRoleParams) (db.Role, error)
	GetRoleByID(ctx context.Context, id uuid.UUID) (db.Role, error)
	GetRoleByName(ctx context.Context, name string) (db.Role, error)
	ListRoles(ctx context.Context) ([]db.Role, error)
	ListRolesByType(ctx context.Context, roleType string) ([]db.Role, error)

	// Role-Permission management
	AssignPermissionToRole(ctx context.Context, arg db.AssignPermissionToRoleParams) error
	RemovePermissionFromRole(ctx context.Context, arg db.RemovePermissionFromRoleParams) error
	ListRolePermissions(ctx context.Context, roleID uuid.UUID) ([]db.Permission, error)
	ListPermissions(ctx context.Context) ([]db.Permission, error)

	// User-Role management
	AssignRoleToUser(ctx context.Context, arg db.AssignRoleToUserParams) error
	RemoveRoleFromUser(ctx context.Context, arg db.RemoveRoleFromUserParams) error
	ListUserRoles(ctx context.Context, userID uuid.UUID) ([]db.Role, error)
	ListUserPermissions(ctx context.Context, userID uuid.UUID) ([]db.Permission, error)

	// Session management (for status change revocation)
	DeleteAllUserSessions(ctx context.Context, userID uuid.UUID) error
}

// repository implements Repository using sqlc queries and Redis.
type repository struct {
	queries *db.Queries
	redis   *redis.Client
}

// NewRepository creates a new users repository.
func NewRepository(queries *db.Queries, redisClient *redis.Client) Repository {
	return &repository{
		queries: queries,
		redis:   redisClient,
	}
}

func (r *repository) CreateUser(ctx context.Context, arg db.CreateUserParams) (db.User, error) {
	return r.queries.CreateUser(ctx, arg)
}

func (r *repository) GetUserByID(ctx context.Context, id uuid.UUID) (db.User, error) {
	return r.queries.GetUserByID(ctx, id)
}

func (r *repository) GetUserByEmail(ctx context.Context, email string) (db.User, error) {
	return r.queries.GetUserByEmail(ctx, email)
}

func (r *repository) UpdateUser(ctx context.Context, arg db.UpdateUserParams) (db.User, error) {
	return r.queries.UpdateUser(ctx, arg)
}

func (r *repository) UpdateUserStatus(ctx context.Context, arg db.UpdateUserStatusParams) error {
	return r.queries.UpdateUserStatus(ctx, arg)
}

func (r *repository) ListUsers(ctx context.Context, arg db.ListUsersParams) ([]db.User, error) {
	return r.queries.ListUsers(ctx, arg)
}

func (r *repository) ListUsersByStatus(ctx context.Context, arg db.ListUsersByStatusParams) ([]db.User, error) {
	return r.queries.ListUsersByStatus(ctx, arg)
}

func (r *repository) ListUsersByType(ctx context.Context, arg db.ListUsersByTypeParams) ([]db.User, error) {
	return r.queries.ListUsersByType(ctx, arg)
}

func (r *repository) CountUsers(ctx context.Context) (int64, error) {
	return r.queries.CountUsers(ctx)
}

func (r *repository) CountUsersByType(ctx context.Context, userType string) (int64, error) {
	return r.queries.CountUsersByType(ctx, userType)
}

func (r *repository) GetUserVendorID(ctx context.Context, userID uuid.UUID) (uuid.UUID, error) {
	user, err := r.queries.GetUserByID(ctx, userID)
	if err != nil {
		return uuid.Nil, err
	}
	if !user.VendorID.Valid {
		return uuid.Nil, ErrVendorIDRequired
	}
	return uuid.UUID(user.VendorID.Bytes), nil
}

func (r *repository) CreateRole(ctx context.Context, arg db.CreateRoleParams) (db.Role, error) {
	return r.queries.CreateRole(ctx, arg)
}

func (r *repository) GetRoleByID(ctx context.Context, id uuid.UUID) (db.Role, error) {
	return r.queries.GetRoleByID(ctx, id)
}

func (r *repository) GetRoleByName(ctx context.Context, name string) (db.Role, error) {
	return r.queries.GetRoleByName(ctx, name)
}

func (r *repository) ListRoles(ctx context.Context) ([]db.Role, error) {
	return r.queries.ListRoles(ctx)
}

func (r *repository) ListRolesByType(ctx context.Context, roleType string) ([]db.Role, error) {
	return r.queries.ListRolesByType(ctx, roleType)
}

func (r *repository) AssignPermissionToRole(ctx context.Context, arg db.AssignPermissionToRoleParams) error {
	return r.queries.AssignPermissionToRole(ctx, arg)
}

func (r *repository) RemovePermissionFromRole(ctx context.Context, arg db.RemovePermissionFromRoleParams) error {
	return r.queries.RemovePermissionFromRole(ctx, arg)
}

func (r *repository) ListRolePermissions(ctx context.Context, roleID uuid.UUID) ([]db.Permission, error) {
	return r.queries.ListRolePermissions(ctx, roleID)
}

func (r *repository) ListPermissions(ctx context.Context) ([]db.Permission, error) {
	return r.queries.ListPermissions(ctx)
}

func (r *repository) AssignRoleToUser(ctx context.Context, arg db.AssignRoleToUserParams) error {
	return r.queries.AssignRoleToUser(ctx, arg)
}

func (r *repository) RemoveRoleFromUser(ctx context.Context, arg db.RemoveRoleFromUserParams) error {
	return r.queries.RemoveRoleFromUser(ctx, arg)
}

func (r *repository) ListUserRoles(ctx context.Context, userID uuid.UUID) ([]db.Role, error) {
	return r.queries.ListUserRoles(ctx, userID)
}

func (r *repository) ListUserPermissions(ctx context.Context, userID uuid.UUID) ([]db.Permission, error) {
	return r.queries.ListUserPermissions(ctx, userID)
}

func (r *repository) DeleteAllUserSessions(ctx context.Context, userID uuid.UUID) error {
	rdb := r.redis.GetClient()
	key := fmt.Sprintf("user_sessions:%s", userID.String())

	// Get all session IDs for this user
	sessionIDs, err := rdb.SMembers(ctx, key).Result()
	if err != nil {
		return err
	}

	// Delete each session
	for _, sid := range sessionIDs {
		_ = r.redis.Del(ctx, fmt.Sprintf("session:%s", sid))
	}

	// Delete the user sessions set
	return r.redis.Del(ctx, key)
}

// Helper to convert time.Time to pgtype.Timestamptz
func TimeToPgTimestamptz(t time.Time) interface{} {
	return t
}
