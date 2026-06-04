package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/nicofx/e-procurement/backend/pkg/redis"
	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Repository defines the data access interface for the auth service.
type Repository interface {
	GetUserByEmail(ctx context.Context, email string) (db.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (db.User, error)
	GetUserByAPIKey(ctx context.Context, apiKey string) (db.User, error)
	IncrementFailedLoginAttempts(ctx context.Context, id uuid.UUID) error
	ResetFailedLoginAttempts(ctx context.Context, id uuid.UUID) error
	LockUserAccount(ctx context.Context, arg db.LockUserAccountParams) error
	UpdateLastLogin(ctx context.Context, id uuid.UUID) error
	CreateLoginHistory(ctx context.Context, arg db.CreateLoginHistoryParams) error
	ListUserRoles(ctx context.Context, userID uuid.UUID) ([]db.Role, error)
	ListUserPermissions(ctx context.Context, userID uuid.UUID) ([]db.Permission, error)

	// Session management via Redis
	StoreSession(ctx context.Context, sessionID string, userID uuid.UUID, ttl time.Duration) error
	GetSession(ctx context.Context, sessionID string) (string, error)
	DeleteSession(ctx context.Context, sessionID string) error
	RefreshSession(ctx context.Context, sessionID string, ttl time.Duration) error
	DeleteAllUserSessions(ctx context.Context, userID uuid.UUID) error
	StoreRefreshToken(ctx context.Context, tokenID string, userID uuid.UUID, ttl time.Duration) error
	GetRefreshToken(ctx context.Context, tokenID string) (string, error)
	DeleteRefreshToken(ctx context.Context, tokenID string) error
}

// repository implements Repository using sqlc queries and Redis.
type repository struct {
	queries *db.Queries
	redis   *redis.Client
}

// NewRepository creates a new auth repository.
func NewRepository(queries *db.Queries, redisClient *redis.Client) Repository {
	return &repository{
		queries: queries,
		redis:   redisClient,
	}
}

func (r *repository) GetUserByEmail(ctx context.Context, email string) (db.User, error) {
	return r.queries.GetUserByEmail(ctx, email)
}

func (r *repository) GetUserByID(ctx context.Context, id uuid.UUID) (db.User, error) {
	return r.queries.GetUserByID(ctx, id)
}

func (r *repository) IncrementFailedLoginAttempts(ctx context.Context, id uuid.UUID) error {
	return r.queries.IncrementFailedLoginAttempts(ctx, id)
}

func (r *repository) ResetFailedLoginAttempts(ctx context.Context, id uuid.UUID) error {
	return r.queries.ResetFailedLoginAttempts(ctx, id)
}

func (r *repository) LockUserAccount(ctx context.Context, arg db.LockUserAccountParams) error {
	return r.queries.LockUserAccount(ctx, arg)
}

func (r *repository) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	return r.queries.UpdateLastLogin(ctx, id)
}

func (r *repository) CreateLoginHistory(ctx context.Context, arg db.CreateLoginHistoryParams) error {
	return r.queries.CreateLoginHistory(ctx, arg)
}

func (r *repository) ListUserRoles(ctx context.Context, userID uuid.UUID) ([]db.Role, error) {
	return r.queries.ListUserRoles(ctx, userID)
}

func (r *repository) ListUserPermissions(ctx context.Context, userID uuid.UUID) ([]db.Permission, error) {
	return r.queries.ListUserPermissions(ctx, userID)
}

// GetUserByAPIKey looks up a user by their API key.
// Requirement 27.8: API key authentication for REST API endpoints.
func (r *repository) GetUserByAPIKey(ctx context.Context, apiKey string) (db.User, error) {
	return r.queries.GetUserByAPIKey(ctx, apiKey)
}

// Session management

func sessionKey(sessionID string) string {
	return fmt.Sprintf("session:%s", sessionID)
}

func userSessionsKey(userID uuid.UUID) string {
	return fmt.Sprintf("user_sessions:%s", userID.String())
}

func refreshTokenKey(tokenID string) string {
	return fmt.Sprintf("refresh_token:%s", tokenID)
}

func (r *repository) StoreSession(ctx context.Context, sessionID string, userID uuid.UUID, ttl time.Duration) error {
	// Store session data
	if err := r.redis.Set(ctx, sessionKey(sessionID), userID.String(), ttl); err != nil {
		return err
	}
	// Track session in user's session set
	rdb := r.redis.GetClient()
	rdb.SAdd(ctx, userSessionsKey(userID), sessionID)
	rdb.Expire(ctx, userSessionsKey(userID), 7*24*time.Hour)
	return nil
}

func (r *repository) GetSession(ctx context.Context, sessionID string) (string, error) {
	return r.redis.Get(ctx, sessionKey(sessionID))
}

func (r *repository) DeleteSession(ctx context.Context, sessionID string) error {
	return r.redis.Del(ctx, sessionKey(sessionID))
}

func (r *repository) RefreshSession(ctx context.Context, sessionID string, ttl time.Duration) error {
	rdb := r.redis.GetClient()
	return rdb.Expire(ctx, sessionKey(sessionID), ttl).Err()
}

func (r *repository) DeleteAllUserSessions(ctx context.Context, userID uuid.UUID) error {
	rdb := r.redis.GetClient()
	key := userSessionsKey(userID)

	// Get all session IDs for this user
	sessionIDs, err := rdb.SMembers(ctx, key).Result()
	if err != nil {
		return err
	}

	// Delete each session
	for _, sid := range sessionIDs {
		_ = r.redis.Del(ctx, sessionKey(sid))
	}

	// Delete the user sessions set
	return r.redis.Del(ctx, key)
}

func (r *repository) StoreRefreshToken(ctx context.Context, tokenID string, userID uuid.UUID, ttl time.Duration) error {
	return r.redis.Set(ctx, refreshTokenKey(tokenID), userID.String(), ttl)
}

func (r *repository) GetRefreshToken(ctx context.Context, tokenID string) (string, error) {
	return r.redis.Get(ctx, refreshTokenKey(tokenID))
}

func (r *repository) DeleteRefreshToken(ctx context.Context, tokenID string) error {
	return r.redis.Del(ctx, refreshTokenKey(tokenID))
}

// Helper to convert time.Time to pgtype.Timestamptz
func TimeToPgTimestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{
		Time:  t,
		Valid: true,
	}
}
