package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/argon2"

	"github.com/nicofx/e-procurement/backend/pkg/config"
	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

const (
	// Account lockout settings
	maxFailedAttempts = 5
	lockoutDuration   = 15 * time.Minute

	// Session defaults
	defaultSessionTTL = 2 * time.Hour

	// TOTP settings
	totpPeriod = 30
	totpDigits = 6
)

// Errors
var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAccountLocked      = errors.New("account is temporarily locked")
	ErrAccountInactive    = errors.New("account is not active")
	ErrMFARequired        = errors.New("MFA verification required")
	ErrInvalidMFACode     = errors.New("invalid MFA code")
	ErrInvalidToken       = errors.New("invalid or expired token")
	ErrSessionNotFound    = errors.New("session not found or expired")
)

// LoginRequest represents the login request payload.
type LoginRequest struct {
	Email    string `json:"email" validate:"required"`
	Password string `json:"password" validate:"required"`
}

// LoginResponse represents the login response payload.
type LoginResponse struct {
	AccessToken  string       `json:"access_token,omitempty"`
	RefreshToken string       `json:"refresh_token,omitempty"`
	ExpiresIn    int64        `json:"expires_in,omitempty"`
	TokenType    string       `json:"token_type,omitempty"`
	User         UserResponse `json:"user,omitempty"`
	MFARequired  bool         `json:"mfa_required,omitempty"`
	MFAToken     string       `json:"mfa_token,omitempty"`
}

// UserResponse represents the user data in auth responses.
type UserResponse struct {
	ID          uuid.UUID  `json:"id"`
	Email       string     `json:"email"`
	FirstName   string     `json:"first_name"`
	LastName    string     `json:"last_name"`
	UserType    string     `json:"user_type"`
	VendorID    *uuid.UUID `json:"vendor_id,omitempty"`
	Roles       []string   `json:"roles"`
	Permissions []string   `json:"permissions"`
}

// RefreshRequest represents the token refresh request.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

// RefreshResponse represents the token refresh response.
type RefreshResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

// MFAVerifyRequest represents the MFA verification request.
type MFAVerifyRequest struct {
	MFAToken string `json:"mfa_token" validate:"required"`
	Code     string `json:"code" validate:"required,len=6"`
}

// TokenClaims represents the JWT access token claims.
type TokenClaims struct {
	jwt.RegisteredClaims
	UserID    uuid.UUID `json:"user_id"`
	Email     string    `json:"email"`
	UserType  string    `json:"user_type"`
	SessionID string    `json:"session_id"`
}

// refreshClaims represents the JWT refresh token claims.
type refreshClaims struct {
	jwt.RegisteredClaims
	UserID uuid.UUID `json:"user_id"`
}

// Service defines the auth service interface.
type Service interface {
	Login(ctx context.Context, req LoginRequest, ipAddress, userAgent string) (*LoginResponse, error)
	VerifyMFA(ctx context.Context, req MFAVerifyRequest, ipAddress, userAgent string) (*LoginResponse, error)
	RefreshToken(ctx context.Context, req RefreshRequest) (*RefreshResponse, error)
	Logout(ctx context.Context, sessionID string) error
	ValidateToken(ctx context.Context, tokenString string) (*TokenClaims, error)
	ValidateAPIKey(ctx context.Context, apiKey string) (*TokenClaims, error)
	GetSession(ctx context.Context, sessionID string) (string, error)
	GetCurrentUser(ctx context.Context, userID uuid.UUID) (*UserResponse, error)
}

// service implements the Service interface.
type service struct {
	repo       Repository
	jwtConfig  config.JWTConfig
	sessionTTL time.Duration
}

// NewService creates a new auth service.
func NewService(repo Repository, jwtCfg config.JWTConfig) Service {
	return &service{
		repo:       repo,
		jwtConfig:  jwtCfg,
		sessionTTL: defaultSessionTTL,
	}
}

// Login authenticates a user and returns tokens.
func (s *service) Login(ctx context.Context, req LoginRequest, ipAddress, userAgent string) (*LoginResponse, error) {
	// Get user by email
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		log.Debug().Str("email", req.Email).Msg("login attempt for non-existent user")
		return nil, ErrInvalidCredentials
	}

	// Check if account is locked
	if user.LockedUntil.Valid && user.LockedUntil.Time.After(time.Now()) {
		remaining := time.Until(user.LockedUntil.Time)
		s.recordLoginHistory(ctx, user.ID, ipAddress, userAgent, "locked")
		return nil, fmt.Errorf("%w: account locked for %d more minutes", ErrAccountLocked, int(remaining.Minutes())+1)
	}

	// Check if account is active
	if user.Status != "active" {
		s.recordLoginHistory(ctx, user.ID, ipAddress, userAgent, "failed")
		return nil, ErrAccountInactive
	}

	// Verify password using Argon2id
	if !verifyPassword(req.Password, user.PasswordHash) {
		// Increment failed login attempts
		if err := s.repo.IncrementFailedLoginAttempts(ctx, user.ID); err != nil {
			log.Error().Err(err).Msg("failed to increment login attempts")
		}

		// Check if we need to lock the account (after increment, so +1)
		if user.FailedLoginAttempts+1 >= maxFailedAttempts {
			lockUntil := time.Now().Add(lockoutDuration)
			if err := s.repo.LockUserAccount(ctx, db.LockUserAccountParams{
				ID:          user.ID,
				LockedUntil: pgtype.Timestamptz{Time: lockUntil, Valid: true},
			}); err != nil {
				log.Error().Err(err).Msg("failed to lock user account")
			}
			s.recordLoginHistory(ctx, user.ID, ipAddress, userAgent, "locked")
			return nil, fmt.Errorf("%w: account locked for %d minutes", ErrAccountLocked, int(lockoutDuration.Minutes()))
		}

		s.recordLoginHistory(ctx, user.ID, ipAddress, userAgent, "failed")
		return nil, ErrInvalidCredentials
	}

	// Check if MFA is enabled
	if user.MfaEnabled {
		mfaToken, err := s.generateMFAToken(user.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to generate MFA token: %w", err)
		}

		return &LoginResponse{
			MFARequired: true,
			MFAToken:    mfaToken,
		}, nil
	}

	// Successful login - generate tokens and session
	return s.completeLogin(ctx, user, ipAddress, userAgent)
}

// VerifyMFA verifies the TOTP code and completes login.
func (s *service) VerifyMFA(ctx context.Context, req MFAVerifyRequest, ipAddress, userAgent string) (*LoginResponse, error) {
	// Parse the MFA token to get user ID
	claims, err := s.parseMFAToken(req.MFAToken)
	if err != nil {
		return nil, ErrInvalidToken
	}

	// Get user
	user, err := s.repo.GetUserByID(ctx, claims.UserID)
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	// Verify TOTP code
	if !user.MfaSecret.Valid {
		return nil, ErrInvalidMFACode
	}

	if !verifyTOTP(user.MfaSecret.String, req.Code) {
		s.recordLoginHistory(ctx, user.ID, ipAddress, userAgent, "failed")
		return nil, ErrInvalidMFACode
	}

	// Complete login
	return s.completeLogin(ctx, user, ipAddress, userAgent)
}

// RefreshToken refreshes the access token using a refresh token.
func (s *service) RefreshToken(ctx context.Context, req RefreshRequest) (*RefreshResponse, error) {
	// Parse the refresh token
	claims, err := s.parseRefreshToken(req.RefreshToken)
	if err != nil {
		return nil, ErrInvalidToken
	}

	// Check if refresh token exists in Redis
	storedUserID, err := s.repo.GetRefreshToken(ctx, claims.ID)
	if err != nil {
		return nil, ErrInvalidToken
	}

	if storedUserID != claims.UserID.String() {
		return nil, ErrInvalidToken
	}

	sessionID := claims.Subject // Reuse the session ID
	sessionUserID, err := s.repo.GetSession(ctx, sessionID)
	if err != nil {
		return nil, ErrSessionNotFound
	}
	if sessionUserID != claims.UserID.String() {
		return nil, ErrInvalidToken
	}

	// Get user to ensure they're still active
	user, err := s.repo.GetUserByID(ctx, claims.UserID)
	if err != nil || user.Status != "active" {
		return nil, ErrInvalidToken
	}

	if err := s.repo.RefreshSession(ctx, sessionID, s.sessionTTL); err != nil {
		return nil, ErrSessionNotFound
	}

	accessToken, err := s.generateAccessToken(user, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	newRefreshToken, err := s.generateRefreshToken(user.ID, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Delete old refresh token after the replacement has been created.
	_ = s.repo.DeleteRefreshToken(ctx, claims.ID)

	return &RefreshResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    int64(s.jwtConfig.AccessExpiration.Seconds()),
		TokenType:    "Bearer",
	}, nil
}

// Logout invalidates the session.
func (s *service) Logout(ctx context.Context, sessionID string) error {
	if err := s.repo.DeleteSession(ctx, sessionID); err != nil {
		log.Error().Err(err).Str("session_id", sessionID).Msg("failed to delete session")
		return err
	}
	return nil
}

// ValidateToken validates a JWT access token and returns claims.
func (s *service) ValidateToken(ctx context.Context, tokenString string) (*TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtConfig.AccessSecret), nil
	})
	if err != nil {
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// GetSession retrieves a session from Redis and refreshes its TTL.
func (s *service) GetSession(ctx context.Context, sessionID string) (string, error) {
	userID, err := s.repo.GetSession(ctx, sessionID)
	if err != nil {
		return "", ErrSessionNotFound
	}
	// Refresh session TTL on activity
	_ = s.repo.RefreshSession(ctx, sessionID, s.sessionTTL)
	return userID, nil
}

// ValidateAPIKey validates an API key and returns the associated user claims.
// Requirement 27.8: API key authentication for all REST API endpoints.
func (s *service) ValidateAPIKey(ctx context.Context, apiKey string) (*TokenClaims, error) {
	if apiKey == "" {
		return nil, ErrInvalidToken
	}

	// Look up the API key in the repository
	user, err := s.repo.GetUserByAPIKey(ctx, apiKey)
	if err != nil {
		return nil, ErrInvalidToken
	}

	// Ensure user is active
	if user.Status != "active" {
		return nil, ErrAccountInactive
	}

	return &TokenClaims{
		UserID:   user.ID,
		Email:    user.Email,
		UserType: user.UserType,
	}, nil
}

// completeLogin generates tokens, creates session, and records login history.
func (s *service) completeLogin(ctx context.Context, user db.User, ipAddress, userAgent string) (*LoginResponse, error) {
	// Reset failed login attempts
	if err := s.repo.ResetFailedLoginAttempts(ctx, user.ID); err != nil {
		log.Error().Err(err).Msg("failed to reset login attempts")
	}

	// Update last login
	if err := s.repo.UpdateLastLogin(ctx, user.ID); err != nil {
		log.Error().Err(err).Msg("failed to update last login")
	}

	// Create session
	sessionID := uuid.New().String()
	if err := s.repo.StoreSession(ctx, sessionID, user.ID, s.sessionTTL); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	// Generate access token
	accessToken, err := s.generateAccessToken(user, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	// Generate refresh token
	refreshToken, err := s.generateRefreshToken(user.ID, sessionID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	userResponse, err := s.buildUserResponse(ctx, user)
	if err != nil {
		log.Error().Err(err).Msg("failed to build auth user response")
		userResponse = &UserResponse{
			ID:          user.ID,
			Email:       user.Email,
			FirstName:   user.FirstName,
			LastName:    user.LastName,
			UserType:    user.UserType,
			Roles:       []string{},
			Permissions: []string{},
		}
	}

	// Record successful login
	s.recordLoginHistory(ctx, user.ID, ipAddress, userAgent, "success")

	return &LoginResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.jwtConfig.AccessExpiration.Seconds()),
		TokenType:    "Bearer",
		User:         *userResponse,
	}, nil
}

// GetCurrentUser returns the authenticated user's profile, roles, and permissions.
func (s *service) GetCurrentUser(ctx context.Context, userID uuid.UUID) (*UserResponse, error) {
	user, err := s.repo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, ErrInvalidToken
	}
	if user.Status != "active" {
		return nil, ErrAccountInactive
	}
	return s.buildUserResponse(ctx, user)
}

func (s *service) buildUserResponse(ctx context.Context, user db.User) (*UserResponse, error) {
	roles, err := s.repo.ListUserRoles(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("listing user roles: %w", err)
	}
	permissions, err := s.repo.ListUserPermissions(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("listing user permissions: %w", err)
	}

	roleNames := make([]string, 0, len(roles))
	for _, r := range roles {
		roleNames = append(roleNames, r.Name)
	}
	permissionNames := make([]string, 0, len(permissions))
	for _, p := range permissions {
		permissionNames = append(permissionNames, p.Resource+":"+p.Action)
	}

	resp := &UserResponse{
		ID:          user.ID,
		Email:       user.Email,
		FirstName:   user.FirstName,
		LastName:    user.LastName,
		UserType:    user.UserType,
		Roles:       roleNames,
		Permissions: permissionNames,
	}
	if user.VendorID.Valid {
		id := uuid.UUID(user.VendorID.Bytes)
		resp.VendorID = &id
	}
	return resp, nil
}

// generateAccessToken creates a JWT access token.
func (s *service) generateAccessToken(user db.User, sessionID string) (string, error) {
	now := time.Now()
	claims := TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.jwtConfig.Issuer,
			Subject:   user.ID.String(),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.jwtConfig.AccessExpiration)),
			ID:        uuid.New().String(),
		},
		UserID:    user.ID,
		Email:     user.Email,
		UserType:  user.UserType,
		SessionID: sessionID,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtConfig.AccessSecret))
}

// generateRefreshToken creates a JWT refresh token and stores it in Redis.
func (s *service) generateRefreshToken(userID uuid.UUID, sessionID string) (string, error) {
	tokenID := uuid.New().String()
	now := time.Now()

	rc := refreshClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.jwtConfig.Issuer,
			Subject:   sessionID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.jwtConfig.RefreshExpiration)),
			ID:        tokenID,
		},
		UserID: userID,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, rc)
	tokenString, err := token.SignedString([]byte(s.jwtConfig.RefreshSecret))
	if err != nil {
		return "", err
	}

	// Store refresh token in Redis
	if err := s.repo.StoreRefreshToken(context.Background(), tokenID, userID, s.jwtConfig.RefreshExpiration); err != nil {
		return "", err
	}

	return tokenString, nil
}

// parseRefreshToken parses and validates a refresh token.
func (s *service) parseRefreshToken(tokenString string) (*refreshClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &refreshClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtConfig.RefreshSecret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*refreshClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// generateMFAToken creates a short-lived token for MFA verification.
func (s *service) generateMFAToken(userID uuid.UUID) (string, error) {
	now := time.Now()
	claims := TokenClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.jwtConfig.Issuer,
			Subject:   "mfa",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(5 * time.Minute)),
			ID:        uuid.New().String(),
		},
		UserID: userID,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtConfig.AccessSecret))
}

// parseMFAToken parses and validates an MFA token.
func (s *service) parseMFAToken(tokenString string) (*TokenClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtConfig.AccessSecret), nil
	})
	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*TokenClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	if claims.Subject != "mfa" {
		return nil, ErrInvalidToken
	}

	return claims, nil
}

// verifyPassword verifies a password against an Argon2id hash.
// Hash format: $argon2id$v=19$m=65536,t=1,p=4$<base64-salt>$<base64-hash>
func verifyPassword(password, encodedHash string) bool {
	parts := parseArgon2Hash(encodedHash)
	if parts == nil {
		return false
	}

	// Compute hash with same parameters
	computedHash := argon2.IDKey([]byte(password), parts.salt, parts.time, parts.memory, parts.threads, uint32(len(parts.hash)))

	// Constant-time comparison
	return subtle.ConstantTimeCompare(parts.hash, computedHash) == 1
}

// argon2Params holds parsed Argon2id hash components.
type argon2Params struct {
	memory  uint32
	time    uint32
	threads uint8
	salt    []byte
	hash    []byte
}

// parseArgon2Hash parses an Argon2id encoded hash string.
// Format: $argon2id$v=19$m=65536,t=1,p=4$<base64-salt>$<base64-hash>
func parseArgon2Hash(encoded string) *argon2Params {
	if len(encoded) < 10 {
		return nil
	}

	// Remove leading $
	if encoded[0] == '$' {
		encoded = encoded[1:]
	}

	// Split by $
	parts := splitByDollar(encoded)
	if len(parts) != 5 {
		return nil
	}

	// parts[0] = "argon2id"
	// parts[1] = "v=19"
	// parts[2] = "m=65536,t=1,p=4"
	// parts[3] = base64 salt
	// parts[4] = base64 hash

	if parts[0] != "argon2id" {
		return nil
	}

	var memory uint32
	var t uint32
	var p uint8
	_, err := fmt.Sscanf(parts[2], "m=%d,t=%d,p=%d", &memory, &t, &p)
	if err != nil {
		return nil
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[3])
	if err != nil {
		return nil
	}

	hash, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return nil
	}

	return &argon2Params{
		memory:  memory,
		time:    t,
		threads: p,
		salt:    salt,
		hash:    hash,
	}
}

// splitByDollar splits a string by '$' character.
func splitByDollar(s string) []string {
	parts := make([]string, 0, 6)
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '$' {
			parts = append(parts, s[start:i])
			start = i + 1
		}
	}
	parts = append(parts, s[start:])
	return parts
}

// verifyTOTP verifies a TOTP code against the user's secret.
func verifyTOTP(secret, code string) bool {
	// Decode the base32 secret
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		return false
	}

	// Check current time window and adjacent windows (±1)
	now := time.Now().Unix()
	for i := int64(-1); i <= 1; i++ {
		counter := (now / int64(totpPeriod)) + i
		expectedCode := generateTOTPCode(key, counter)
		if subtle.ConstantTimeCompare([]byte(code), []byte(expectedCode)) == 1 {
			return true
		}
	}

	return false
}

// generateTOTPCode generates a TOTP code for the given key and counter.
func generateTOTPCode(key []byte, counter int64) string {
	// Convert counter to big-endian bytes
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, uint64(counter))

	// HMAC-SHA1
	mac := hmac.New(sha1.New, key)
	mac.Write(buf)
	sum := mac.Sum(nil)

	// Dynamic truncation
	offset := sum[len(sum)-1] & 0x0f
	code := int64(binary.BigEndian.Uint32(sum[offset:offset+4]) & 0x7fffffff)

	// Modulo to get desired digits
	code = code % int64(math.Pow10(totpDigits))

	return fmt.Sprintf("%0*d", totpDigits, code)
}

// recordLoginHistory records a login attempt in the database.
func (s *service) recordLoginHistory(ctx context.Context, userID uuid.UUID, ipAddress, userAgent, outcome string) {
	if err := s.repo.CreateLoginHistory(ctx, db.CreateLoginHistoryParams{
		UserID:    userID,
		IpAddress: ipAddress,
		UserAgent: pgtype.Text{String: userAgent, Valid: userAgent != ""},
		Outcome:   outcome,
	}); err != nil {
		log.Error().Err(err).Msg("failed to record login history")
	}
}
