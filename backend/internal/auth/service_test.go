package auth

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"golang.org/x/crypto/argon2"

	"github.com/nicofx/e-procurement/backend/pkg/config"
	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// mockRepository implements Repository for testing.
type mockRepository struct {
	users          map[string]db.User
	sessions       map[string]string
	refreshTokens  map[string]string
	loginHistory   []db.CreateLoginHistoryParams
	failedAttempts map[uuid.UUID]int32
	lockedUntil    map[uuid.UUID]time.Time
	roles          map[uuid.UUID][]db.Role
	lastSessionTTL time.Duration
}

func newMockRepo() *mockRepository {
	return &mockRepository{
		users:          make(map[string]db.User),
		sessions:       make(map[string]string),
		refreshTokens:  make(map[string]string),
		loginHistory:   []db.CreateLoginHistoryParams{},
		failedAttempts: make(map[uuid.UUID]int32),
		lockedUntil:    make(map[uuid.UUID]time.Time),
		roles:          make(map[uuid.UUID][]db.Role),
	}
}

func (m *mockRepository) GetUserByEmail(ctx context.Context, email string) (db.User, error) {
	user, ok := m.users[email]
	if !ok {
		return db.User{}, fmt.Errorf("user not found")
	}
	// Apply any lockout state
	if t, ok := m.lockedUntil[user.ID]; ok {
		user.LockedUntil = pgtype.Timestamptz{Time: t, Valid: true}
	}
	if attempts, ok := m.failedAttempts[user.ID]; ok {
		user.FailedLoginAttempts = attempts
	}
	return user, nil
}

func (m *mockRepository) GetUserByID(ctx context.Context, id uuid.UUID) (db.User, error) {
	for _, user := range m.users {
		if user.ID == id {
			return user, nil
		}
	}
	return db.User{}, fmt.Errorf("user not found")
}

func (m *mockRepository) IncrementFailedLoginAttempts(ctx context.Context, id uuid.UUID) error {
	m.failedAttempts[id]++
	return nil
}

func (m *mockRepository) ResetFailedLoginAttempts(ctx context.Context, id uuid.UUID) error {
	m.failedAttempts[id] = 0
	delete(m.lockedUntil, id)
	return nil
}

func (m *mockRepository) LockUserAccount(ctx context.Context, arg db.LockUserAccountParams) error {
	m.lockedUntil[arg.ID] = arg.LockedUntil.Time
	return nil
}

func (m *mockRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (m *mockRepository) CreateLoginHistory(ctx context.Context, arg db.CreateLoginHistoryParams) error {
	m.loginHistory = append(m.loginHistory, arg)
	return nil
}

func (m *mockRepository) ListUserRoles(ctx context.Context, userID uuid.UUID) ([]db.Role, error) {
	roles, ok := m.roles[userID]
	if !ok {
		return []db.Role{}, nil
	}
	return roles, nil
}

func (m *mockRepository) ListUserPermissions(ctx context.Context, userID uuid.UUID) ([]db.Permission, error) {
	return []db.Permission{}, nil
}

func (m *mockRepository) GetUserByAPIKey(ctx context.Context, apiKey string) (db.User, error) {
	return db.User{}, fmt.Errorf("not implemented")
}

func (m *mockRepository) StoreSession(ctx context.Context, sessionID string, userID uuid.UUID, ttl time.Duration) error {
	m.sessions[sessionID] = userID.String()
	m.lastSessionTTL = ttl
	return nil
}

func (m *mockRepository) GetSession(ctx context.Context, sessionID string) (string, error) {
	val, ok := m.sessions[sessionID]
	if !ok {
		return "", fmt.Errorf("session not found")
	}
	return val, nil
}

func (m *mockRepository) DeleteSession(ctx context.Context, sessionID string) error {
	delete(m.sessions, sessionID)
	return nil
}

func (m *mockRepository) RefreshSession(ctx context.Context, sessionID string, ttl time.Duration) error {
	if _, ok := m.sessions[sessionID]; !ok {
		return fmt.Errorf("session not found")
	}
	m.lastSessionTTL = ttl
	return nil
}

func (m *mockRepository) DeleteAllUserSessions(ctx context.Context, userID uuid.UUID) error {
	for k, v := range m.sessions {
		if v == userID.String() {
			delete(m.sessions, k)
		}
	}
	return nil
}

func (m *mockRepository) StoreRefreshToken(ctx context.Context, tokenID string, userID uuid.UUID, ttl time.Duration) error {
	m.refreshTokens[tokenID] = userID.String()
	return nil
}

func (m *mockRepository) GetRefreshToken(ctx context.Context, tokenID string) (string, error) {
	val, ok := m.refreshTokens[tokenID]
	if !ok {
		return "", fmt.Errorf("refresh token not found")
	}
	return val, nil
}

func (m *mockRepository) DeleteRefreshToken(ctx context.Context, tokenID string) error {
	delete(m.refreshTokens, tokenID)
	return nil
}

// Helper to create an Argon2id hash for testing.
func hashPassword(password string) string {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	hash := argon2.IDKey([]byte(password), salt, 1, 64*1024, 4, 32)
	saltB64 := base64.RawStdEncoding.EncodeToString(salt)
	hashB64 := base64.RawStdEncoding.EncodeToString(hash)
	return fmt.Sprintf("$argon2id$v=19$m=65536,t=1,p=4$%s$%s", saltB64, hashB64)
}

func testJWTConfig() config.JWTConfig {
	return config.JWTConfig{
		AccessSecret:      "test-access-secret-key-for-testing",
		RefreshSecret:     "test-refresh-secret-key-for-testing",
		AccessExpiration:  15 * time.Minute,
		RefreshExpiration: 7 * 24 * time.Hour,
		Issuer:            "test-eprocurement",
	}
}

func TestLogin_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, testJWTConfig())

	userID := uuid.New()
	password := "SecurePass123!"
	repo.users["test@example.com"] = db.User{
		ID:           userID,
		Email:        "test@example.com",
		PasswordHash: hashPassword(password),
		FirstName:    "Test",
		LastName:     "User",
		UserType:     "internal",
		Status:       "active",
		MfaEnabled:   false,
	}

	result, err := svc.Login(context.Background(), LoginRequest{
		Email:    "test@example.com",
		Password: password,
	}, "127.0.0.1", "TestAgent/1.0")

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if result.AccessToken == "" {
		t.Error("expected access token to be non-empty")
	}
	if result.RefreshToken == "" {
		t.Error("expected refresh token to be non-empty")
	}
	if result.TokenType != "Bearer" {
		t.Errorf("expected token type 'Bearer', got '%s'", result.TokenType)
	}
	if result.User.Email != "test@example.com" {
		t.Errorf("expected email 'test@example.com', got '%s'", result.User.Email)
	}
	if result.ExpiresIn != 900 {
		t.Errorf("expected expires_in 900, got %d", result.ExpiresIn)
	}
	if repo.lastSessionTTL != 2*time.Hour {
		t.Errorf("expected session TTL 2h, got %v", repo.lastSessionTTL)
	}

	// Verify login history was recorded
	if len(repo.loginHistory) != 1 {
		t.Fatalf("expected 1 login history entry, got %d", len(repo.loginHistory))
	}
	if repo.loginHistory[0].Outcome != "success" {
		t.Errorf("expected outcome 'success', got '%s'", repo.loginHistory[0].Outcome)
	}
}

func TestLogin_InvalidPassword(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, testJWTConfig())

	userID := uuid.New()
	repo.users["test@example.com"] = db.User{
		ID:           userID,
		Email:        "test@example.com",
		PasswordHash: hashPassword("CorrectPassword123!"),
		FirstName:    "Test",
		LastName:     "User",
		UserType:     "internal",
		Status:       "active",
		MfaEnabled:   false,
	}

	_, err := svc.Login(context.Background(), LoginRequest{
		Email:    "test@example.com",
		Password: "WrongPassword123!",
	}, "127.0.0.1", "TestAgent/1.0")

	if err == nil {
		t.Fatal("expected error for invalid password")
	}

	// Verify failed attempts incremented
	if repo.failedAttempts[userID] != 1 {
		t.Errorf("expected 1 failed attempt, got %d", repo.failedAttempts[userID])
	}
}

func TestLogin_AccountLockout(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, testJWTConfig())

	userID := uuid.New()
	repo.users["test@example.com"] = db.User{
		ID:                  userID,
		Email:               "test@example.com",
		PasswordHash:        hashPassword("CorrectPassword123!"),
		FirstName:           "Test",
		LastName:            "User",
		UserType:            "internal",
		Status:              "active",
		MfaEnabled:          false,
		FailedLoginAttempts: 4, // One more failure will trigger lockout
	}
	repo.failedAttempts[userID] = 4

	_, err := svc.Login(context.Background(), LoginRequest{
		Email:    "test@example.com",
		Password: "WrongPassword123!",
	}, "127.0.0.1", "TestAgent/1.0")

	if err == nil {
		t.Fatal("expected error for account lockout")
	}

	// Verify account was locked
	if _, locked := repo.lockedUntil[userID]; !locked {
		t.Error("expected account to be locked")
	}
}

func TestLogin_LockedAccount(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, testJWTConfig())

	userID := uuid.New()
	repo.users["test@example.com"] = db.User{
		ID:           userID,
		Email:        "test@example.com",
		PasswordHash: hashPassword("CorrectPassword123!"),
		FirstName:    "Test",
		LastName:     "User",
		UserType:     "internal",
		Status:       "active",
		MfaEnabled:   false,
		LockedUntil:  pgtype.Timestamptz{Time: time.Now().Add(10 * time.Minute), Valid: true},
	}
	repo.lockedUntil[userID] = time.Now().Add(10 * time.Minute)

	_, err := svc.Login(context.Background(), LoginRequest{
		Email:    "test@example.com",
		Password: "CorrectPassword123!",
	}, "127.0.0.1", "TestAgent/1.0")

	if err == nil {
		t.Fatal("expected error for locked account")
	}
}

func TestLogin_InactiveAccount(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, testJWTConfig())

	userID := uuid.New()
	repo.users["test@example.com"] = db.User{
		ID:           userID,
		Email:        "test@example.com",
		PasswordHash: hashPassword("CorrectPassword123!"),
		FirstName:    "Test",
		LastName:     "User",
		UserType:     "internal",
		Status:       "inactive",
		MfaEnabled:   false,
	}

	_, err := svc.Login(context.Background(), LoginRequest{
		Email:    "test@example.com",
		Password: "CorrectPassword123!",
	}, "127.0.0.1", "TestAgent/1.0")

	if err == nil {
		t.Fatal("expected error for inactive account")
	}
}

func TestLogin_NonExistentUser(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, testJWTConfig())

	_, err := svc.Login(context.Background(), LoginRequest{
		Email:    "nonexistent@example.com",
		Password: "SomePassword123!",
	}, "127.0.0.1", "TestAgent/1.0")

	if err == nil {
		t.Fatal("expected error for non-existent user")
	}
}

func TestLogin_MFARequired(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, testJWTConfig())

	userID := uuid.New()
	password := "SecurePass123!"
	repo.users["mfa@example.com"] = db.User{
		ID:           userID,
		Email:        "mfa@example.com",
		PasswordHash: hashPassword(password),
		FirstName:    "MFA",
		LastName:     "User",
		UserType:     "internal",
		Status:       "active",
		MfaEnabled:   true,
		MfaSecret:    pgtype.Text{String: "JBSWY3DPEHPK3PXP", Valid: true},
	}

	result, err := svc.Login(context.Background(), LoginRequest{
		Email:    "mfa@example.com",
		Password: password,
	}, "127.0.0.1", "TestAgent/1.0")

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if !result.MFARequired {
		t.Error("expected MFA to be required")
	}
	if result.MFAToken == "" {
		t.Error("expected MFA token to be non-empty")
	}
	if result.AccessToken != "" {
		t.Error("expected access token to be empty when MFA is required")
	}
}

func TestRefreshToken_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, testJWTConfig())

	userID := uuid.New()
	password := "SecurePass123!"
	repo.users["test@example.com"] = db.User{
		ID:           userID,
		Email:        "test@example.com",
		PasswordHash: hashPassword(password),
		FirstName:    "Test",
		LastName:     "User",
		UserType:     "internal",
		Status:       "active",
		MfaEnabled:   false,
	}

	// First login to get tokens
	loginResult, err := svc.Login(context.Background(), LoginRequest{
		Email:    "test@example.com",
		Password: password,
	}, "127.0.0.1", "TestAgent/1.0")
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}

	// Refresh the token
	refreshResult, err := svc.RefreshToken(context.Background(), RefreshRequest{
		RefreshToken: loginResult.RefreshToken,
	})
	if err != nil {
		t.Fatalf("refresh failed: %v", err)
	}

	if refreshResult.AccessToken == "" {
		t.Error("expected new access token")
	}
	if refreshResult.RefreshToken == "" {
		t.Error("expected new refresh token")
	}
	if refreshResult.TokenType != "Bearer" {
		t.Errorf("expected token type 'Bearer', got '%s'", refreshResult.TokenType)
	}
}

func TestRefreshToken_InvalidToken(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, testJWTConfig())

	_, err := svc.RefreshToken(context.Background(), RefreshRequest{
		RefreshToken: "invalid-token-string",
	})

	if err == nil {
		t.Fatal("expected error for invalid refresh token")
	}
}

func TestRefreshToken_ExpiredSession(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, testJWTConfig())

	userID := uuid.New()
	password := "SecurePass123!"
	repo.users["test@example.com"] = db.User{
		ID:           userID,
		Email:        "test@example.com",
		PasswordHash: hashPassword(password),
		FirstName:    "Test",
		LastName:     "User",
		UserType:     "internal",
		Status:       "active",
		MfaEnabled:   false,
	}

	loginResult, err := svc.Login(context.Background(), LoginRequest{
		Email:    "test@example.com",
		Password: password,
	}, "127.0.0.1", "TestAgent/1.0")
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}

	for sessionID := range repo.sessions {
		delete(repo.sessions, sessionID)
	}

	_, err = svc.RefreshToken(context.Background(), RefreshRequest{
		RefreshToken: loginResult.RefreshToken,
	})
	if err == nil {
		t.Fatal("expected error for expired session")
	}
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("expected ErrSessionNotFound, got %v", err)
	}
}

func TestLogout_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, testJWTConfig())

	// Store a session
	sessionID := "test-session-id"
	repo.sessions[sessionID] = uuid.New().String()

	err := svc.Logout(context.Background(), sessionID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// Verify session was deleted
	if _, ok := repo.sessions[sessionID]; ok {
		t.Error("expected session to be deleted")
	}
}

func TestValidateToken_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, testJWTConfig())

	userID := uuid.New()
	password := "SecurePass123!"
	repo.users["test@example.com"] = db.User{
		ID:           userID,
		Email:        "test@example.com",
		PasswordHash: hashPassword(password),
		FirstName:    "Test",
		LastName:     "User",
		UserType:     "internal",
		Status:       "active",
		MfaEnabled:   false,
	}

	// Login to get a token
	loginResult, err := svc.Login(context.Background(), LoginRequest{
		Email:    "test@example.com",
		Password: password,
	}, "127.0.0.1", "TestAgent/1.0")
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}

	// Validate the token
	claims, err := svc.ValidateToken(context.Background(), loginResult.AccessToken)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("expected user ID %s, got %s", userID, claims.UserID)
	}
	if claims.Email != "test@example.com" {
		t.Errorf("expected email 'test@example.com', got '%s'", claims.Email)
	}
}

func TestValidateToken_InvalidToken(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, testJWTConfig())

	_, err := svc.ValidateToken(context.Background(), "invalid-token")
	if err == nil {
		t.Fatal("expected error for invalid token")
	}
}

func TestVerifyPassword(t *testing.T) {
	password := "MySecurePassword123!"
	hash := hashPassword(password)

	if !verifyPassword(password, hash) {
		t.Error("expected password verification to succeed")
	}

	if verifyPassword("WrongPassword", hash) {
		t.Error("expected password verification to fail for wrong password")
	}
}

func TestLogin_SuccessResetsFailedAttempts(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, testJWTConfig())

	userID := uuid.New()
	password := "SecurePass123!"
	repo.users["test@example.com"] = db.User{
		ID:                  userID,
		Email:               "test@example.com",
		PasswordHash:        hashPassword(password),
		FirstName:           "Test",
		LastName:            "User",
		UserType:            "internal",
		Status:              "active",
		MfaEnabled:          false,
		FailedLoginAttempts: 3,
	}
	repo.failedAttempts[userID] = 3

	_, err := svc.Login(context.Background(), LoginRequest{
		Email:    "test@example.com",
		Password: password,
	}, "127.0.0.1", "TestAgent/1.0")

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// Verify failed attempts were reset
	if repo.failedAttempts[userID] != 0 {
		t.Errorf("expected failed attempts to be reset to 0, got %d", repo.failedAttempts[userID])
	}
}
