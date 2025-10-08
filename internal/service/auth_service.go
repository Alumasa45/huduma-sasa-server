package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"telemed.com/huduma/internal/domain"
	"telemed.com/huduma/internal/repository"
)

// Helper function for string pointers
func stringPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

type AuthService interface {
	// User authentication
	Login(ctx context.Context, email, password, tenantID string, clientInfo *domain.ClientInfo) (*domain.AuthResponse, error)
	Logout(ctx context.Context, userID, tokenHash string) error
	RefreshToken(ctx context.Context, refreshToken string, clientInfo *domain.ClientInfo) (*domain.AuthResponse, error)
	ValidateToken(ctx context.Context, token string) (*domain.TokenClaims, error)

	// Session management
	CreateSession(ctx context.Context, userID string, clientInfo *domain.ClientInfo) (*domain.UserSession, error)
	ValidateSession(ctx context.Context, sessionToken string) (*domain.UserSession, error)
	RevokeSession(ctx context.Context, sessionToken string) error
	ListActiveSessions(ctx context.Context, userID string) ([]*domain.UserSession, error)

	// Token management
	RevokeAllUserTokens(ctx context.Context, userID string) error
	CleanupExpiredTokens(ctx context.Context) error
}

type authService struct {
	userRepo    repository.UserRepository
	authRepo    repository.AuthRepository
	sessionRepo repository.SessionRepository
	auditRepo   repository.AuditRepository
	jwtSecret   string
	jwtIssuer   string
	jwtAudience string
}

func NewAuthService(
	userRepo repository.UserRepository,
	authRepo repository.AuthRepository,
	sessionRepo repository.SessionRepository,
	auditRepo repository.AuditRepository,
	jwtSecret, jwtIssuer, jwtAudience string,
) AuthService {
	return &authService{
		userRepo:    userRepo,
		authRepo:    authRepo,
		sessionRepo: sessionRepo,
		auditRepo:   auditRepo,
		jwtSecret:   jwtSecret,
		jwtIssuer:   jwtIssuer,
		jwtAudience: jwtAudience,
	}
}

// Login authenticates a user and returns access/refresh tokens
func (s *authService) Login(ctx context.Context, email, password, tenantID string, clientInfo *domain.ClientInfo) (*domain.AuthResponse, error) {
	// Get user with tenant info
	userWithTenant, err := s.userRepo.GetUserByEmailAndTenantWithTenant(ctx, email, tenantID)
	if err != nil {
		s.logAuditEvent(ctx, nil, domain.EventTypeLogin, clientInfo, false, stringPtr("User not found"))
		return nil, fmt.Errorf("invalid credentials")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(userWithTenant.User.Password), []byte(password)); err != nil {
		s.logAuditEvent(ctx, &userWithTenant.User.ID, domain.EventTypeLogin, clientInfo, false, stringPtr("Invalid password"))
		return nil, fmt.Errorf("invalid credentials")
	}

	// Check if tenant is active
	if userWithTenant.TenantStatus != domain.TenantStatusActive {
		s.logAuditEvent(ctx, &userWithTenant.User.ID, domain.EventTypeLogin, clientInfo, false, stringPtr("Tenant not active"))
		return nil, fmt.Errorf("tenant not active")
	}

	// Create session
	session, err := s.CreateSession(ctx, userWithTenant.User.ID, clientInfo)
	if err != nil {
		s.logAuditEvent(ctx, &userWithTenant.User.ID, domain.EventTypeLogin, clientInfo, false, stringPtr("Failed to create session"))
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	// Generate tokens
	accessTokenString, accessToken, err := s.generateAccessToken(userWithTenant.User.ID, tenantID, userWithTenant.User.Email, session.ID)
	if err != nil {
		s.logAuditEvent(ctx, &userWithTenant.User.ID, domain.EventTypeLogin, clientInfo, false, stringPtr("Failed to generate access token"))
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshTokenString, refreshToken, err := s.generateRefreshToken(userWithTenant.User.ID, tenantID, userWithTenant.User.Email, session.ID)
	if err != nil {
		s.logAuditEvent(ctx, &userWithTenant.User.ID, domain.EventTypeLogin, clientInfo, false, stringPtr("Failed to generate refresh token"))
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store tokens
	if err := s.storeTokens(ctx, userWithTenant.User.ID, accessToken, refreshToken, clientInfo); err != nil {
		s.logAuditEvent(ctx, &userWithTenant.User.ID, domain.EventTypeLogin, clientInfo, false, stringPtr("Failed to store tokens"))
		return nil, fmt.Errorf("failed to store tokens: %w", err)
	}

	// Update last login
	s.userRepo.UpdateUserLastLogin(ctx, userWithTenant.User.ID)

	// Log successful login
	s.logAuditEvent(ctx, &userWithTenant.User.ID, domain.EventTypeLogin, clientInfo, true, nil)

	return &domain.AuthResponse{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
		ExpiresIn:    int(domain.AccessTokenExpiry.Seconds()),
		TokenType:    "Bearer",
		User:         userWithTenant.User,
	}, nil
}

// Logout revokes all tokens for a user
func (s *authService) Logout(ctx context.Context, userID, tokenHash string) error {
	// Revoke the specific token
	if err := s.authRepo.RevokeToken(ctx, tokenHash); err != nil {
		return fmt.Errorf("failed to revoke token: %w", err)
	}

	// Revoke all user sessions
	if err := s.sessionRepo.DeactivateAllUserSessions(ctx, userID); err != nil {
		return fmt.Errorf("failed to deactivate sessions: %w", err)
	}

	// Log logout event
	s.logAuditEvent(ctx, &userID, domain.EventTypeLogout, nil, true, nil)

	return nil
}

// RefreshToken generates new access/refresh token pair
func (s *authService) RefreshToken(ctx context.Context, refreshToken string, clientInfo *domain.ClientInfo) (*domain.AuthResponse, error) {
	// Validate refresh token (hash it first since we store hashes)
	refreshTokenHash := s.hashToken(refreshToken)
	token, err := s.authRepo.GetTokenByHash(ctx, refreshTokenHash)
	if err != nil {
		s.logAuditEvent(ctx, nil, domain.EventTypeTokenRefresh, clientInfo, false, stringPtr("Invalid refresh token"))
		return nil, fmt.Errorf("invalid refresh token")
	}

	if !token.IsValid() {
		s.logAuditEvent(ctx, &token.UserID, domain.EventTypeTokenRefresh, clientInfo, false, stringPtr("Expired or revoked refresh token"))
		return nil, fmt.Errorf("invalid refresh token")
	}

	if token.TokenType != domain.TokenTypeRefresh {
		s.logAuditEvent(ctx, &token.UserID, domain.EventTypeTokenRefresh, clientInfo, false, stringPtr("Not a refresh token"))
		return nil, fmt.Errorf("invalid token type")
	}

	// Get user info
	userWithTenant, err := s.userRepo.GetUserWithTenant(ctx, token.UserID)
	if err != nil {
		s.logAuditEvent(ctx, &token.UserID, domain.EventTypeTokenRefresh, clientInfo, false, stringPtr("User not found"))
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Check if tenant is still active
	if userWithTenant.TenantStatus != domain.TenantStatusActive {
		s.logAuditEvent(ctx, &token.UserID, domain.EventTypeTokenRefresh, clientInfo, false, stringPtr("Tenant not active"))
		return nil, fmt.Errorf("tenant not active")
	}

	// Revoke old refresh token
	s.authRepo.RevokeToken(ctx, refreshTokenHash)

	// Generate new token pair
	accessTokenString, accessToken, err := s.generateAccessToken(userWithTenant.User.ID, userWithTenant.User.TenantID, userWithTenant.User.Email, token.ClientInfo.SessionID)
	if err != nil {
		s.logAuditEvent(ctx, &token.UserID, domain.EventTypeTokenRefresh, clientInfo, false, stringPtr("Failed to generate access token"))
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshTokenString, newRefreshToken, err := s.generateRefreshToken(userWithTenant.User.ID, userWithTenant.User.TenantID, userWithTenant.User.Email, token.ClientInfo.SessionID)
	if err != nil {
		s.logAuditEvent(ctx, &token.UserID, domain.EventTypeTokenRefresh, clientInfo, false, stringPtr("Failed to generate refresh token"))
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	// Store new tokens
	if err := s.storeTokens(ctx, userWithTenant.User.ID, accessToken, newRefreshToken, clientInfo); err != nil {
		s.logAuditEvent(ctx, &token.UserID, domain.EventTypeTokenRefresh, clientInfo, false, stringPtr("Failed to store tokens"))
		return nil, fmt.Errorf("failed to store tokens: %w", err)
	}

	// Log successful refresh
	s.logAuditEvent(ctx, &token.UserID, domain.EventTypeTokenRefresh, clientInfo, true, nil)

	return &domain.AuthResponse{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
		ExpiresIn:    int(domain.AccessTokenExpiry.Seconds()),
		TokenType:    "Bearer",
		User:         userWithTenant.User,
	}, nil
}

// ValidateToken validates a JWT token and returns claims
func (s *authService) ValidateToken(ctx context.Context, token string) (*domain.TokenClaims, error) {
	// Parse and validate JWT
	parsedToken, err := jwt.ParseWithClaims(token, &domain.TokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})

	if err != nil {
		return nil, fmt.Errorf("invalid token: %w", err)
	}

	if !parsedToken.Valid {
		return nil, fmt.Errorf("invalid token")
	}

	claims, ok := parsedToken.Claims.(*domain.TokenClaims)
	if !ok {
		return nil, fmt.Errorf("invalid token claims")
	}

	// Validate token in database (hash it first since we store hashes)
	tokenHash := s.hashToken(token)
	authToken, err := s.authRepo.GetTokenByHash(ctx, tokenHash)
	if err != nil {
		return nil, fmt.Errorf("token not found")
	}

	if !authToken.IsValid() {
		return nil, fmt.Errorf("token expired or revoked")
	}

	// Update session activity
	if claims.SessionID != "" {
		s.sessionRepo.UpdateSessionActivity(ctx, claims.SessionID)
	}

	return claims, nil
}

// CreateSession creates a new user session
func (s *authService) CreateSession(ctx context.Context, userID string, clientInfo *domain.ClientInfo) (*domain.UserSession, error) {
	// Generate session token
	sessionToken := s.generateSecureToken()

	session := domain.NewUserSession(
		userID,
		sessionToken,
		clientInfo.IPAddress,
		clientInfo.UserAgent,
		time.Now().Add(domain.SessionExpiry),
	)

	if err := s.sessionRepo.CreateSession(ctx, session); err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	s.logAuditEvent(ctx, &userID, domain.EventTypeSessionCreated, clientInfo, true, nil)

	return session, nil
}

// ValidateSession validates a session token
func (s *authService) ValidateSession(ctx context.Context, sessionToken string) (*domain.UserSession, error) {
	session, err := s.sessionRepo.GetSessionByToken(ctx, sessionToken)
	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}

	if !session.IsValid() {
		return nil, fmt.Errorf("session expired or inactive")
	}

	// Update session activity
	s.sessionRepo.UpdateSessionActivity(ctx, sessionToken)

	return session, nil
}

// RevokeSession deactivates a session
func (s *authService) RevokeSession(ctx context.Context, sessionToken string) error {
	session, err := s.sessionRepo.GetSessionByToken(ctx, sessionToken)
	if err != nil {
		return fmt.Errorf("session not found: %w", err)
	}

	if err := s.sessionRepo.DeactivateSession(ctx, sessionToken); err != nil {
		return fmt.Errorf("failed to deactivate session: %w", err)
	}

	s.logAuditEvent(ctx, &session.UserID, domain.EventTypeSessionEnded, nil, true, nil)

	return nil
}

// ListActiveSessions returns all active sessions for a user
func (s *authService) ListActiveSessions(ctx context.Context, userID string) ([]*domain.UserSession, error) {
	return s.sessionRepo.ListActiveSessionsByUserID(ctx, userID)
}

// RevokeAllUserTokens revokes all tokens for a user
func (s *authService) RevokeAllUserTokens(ctx context.Context, userID string) error {
	if err := s.authRepo.RevokeAllUserTokens(ctx, userID); err != nil {
		return fmt.Errorf("failed to revoke tokens: %w", err)
	}

	if err := s.sessionRepo.DeactivateAllUserSessions(ctx, userID); err != nil {
		return fmt.Errorf("failed to deactivate sessions: %w", err)
	}

	s.logAuditEvent(ctx, &userID, domain.EventTypeTokenRevocation, nil, true, nil)

	return nil
}

// CleanupExpiredTokens removes expired tokens from database
func (s *authService) CleanupExpiredTokens(ctx context.Context) error {
	if err := s.authRepo.DeleteExpiredTokens(ctx); err != nil {
		return fmt.Errorf("failed to delete expired tokens: %w", err)
	}

	if err := s.sessionRepo.DeleteExpiredSessions(ctx); err != nil {
		return fmt.Errorf("failed to delete expired sessions: %w", err)
	}

	return nil
}

// Helper methods

func (s *authService) generateAccessToken(userID, tenantID, email, sessionID string) (string, *domain.AuthToken, error) {
	claims := &domain.TokenClaims{
		UserID:    userID,
		TenantID:  tenantID,
		Email:     email,
		TokenType: string(domain.TokenTypeAccess),
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.jwtIssuer,
			Audience:  []string{s.jwtAudience},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(domain.AccessTokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", nil, err
	}

	tokenHash := s.hashToken(tokenString)

	return tokenString, domain.NewAuthToken(
		userID,
		domain.TokenTypeAccess,
		tokenHash,
		time.Now().Add(domain.AccessTokenExpiry),
		&domain.ClientInfo{
			IPAddress: "", // Will be set by caller
			UserAgent: "", // Will be set by caller
		},
	), nil
}

func (s *authService) generateRefreshToken(userID, tenantID, email, sessionID string) (string, *domain.AuthToken, error) {
	claims := &domain.TokenClaims{
		UserID:    userID,
		TenantID:  tenantID,
		Email:     email,
		TokenType: string(domain.TokenTypeRefresh),
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.jwtIssuer,
			Audience:  []string{s.jwtAudience},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(domain.RefreshTokenExpiry)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", nil, err
	}

	tokenHash := s.hashToken(tokenString)

	return tokenString, domain.NewAuthToken(
		userID,
		domain.TokenTypeRefresh,
		tokenHash,
		time.Now().Add(domain.RefreshTokenExpiry),
		&domain.ClientInfo{
			IPAddress: "", // Will be set by caller
			UserAgent: "", // Will be set by caller
		},
	), nil
}

func (s *authService) storeTokens(ctx context.Context, userID string, accessToken, refreshToken *domain.AuthToken, clientInfo *domain.ClientInfo) error {
	// Set client info
	accessToken.ClientInfo = clientInfo
	refreshToken.ClientInfo = clientInfo

	// Store access token
	if err := s.authRepo.CreateToken(ctx, accessToken); err != nil {
		return fmt.Errorf("failed to store access token: %w", err)
	}

	// Store refresh token
	if err := s.authRepo.CreateToken(ctx, refreshToken); err != nil {
		return fmt.Errorf("failed to store refresh token: %w", err)
	}

	return nil
}

func (s *authService) hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func (s *authService) generateSecureToken() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func (s *authService) logAuditEvent(ctx context.Context, userID *string, eventType string, clientInfo *domain.ClientInfo, success bool, errorMessage *string) {
	var ipAddress, userAgent string
	if clientInfo != nil {
		ipAddress = clientInfo.IPAddress
		userAgent = clientInfo.UserAgent
	}

	event := domain.NewAuthAuditEvent(eventType, userID, ipAddress, userAgent, success, errorMessage, nil)
	s.auditRepo.CreateAuditEvent(ctx, event)
}
