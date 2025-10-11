package domain

import (
	"encoding/json"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type TokenType string

const (
	TokenTypeAccess  TokenType = "access"
	TokenTypeRefresh TokenType = "refresh"
)

// ClientInfo represents client information for audit logging
type ClientInfo struct {
	IPAddress string `json:"ip_address"`
	UserAgent string `json:"user_agent"`
	SessionID string `json:"session_id,omitempty"`
}

type AuthToken struct {
	ID         string      `json:"id"`
	UserID     string      `json:"user_id"`
	TokenType  TokenType   `json:"token_type"`
	TokenHash  string      `json:"-"`
	ExpiresAt  time.Time   `json:"expires_at"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
	RevokedAt  *time.Time  `json:"revoked_at"`
	ClientInfo *ClientInfo `json:"client_info"`
}

func (t *AuthToken) IsExpired() bool {
	return time.Now().After(t.ExpiresAt)
}

func (t *AuthToken) IsRevoked() bool {
	return t.RevokedAt != nil
}

func (t *AuthToken) IsValid() bool {
	return !t.IsExpired() && !t.IsRevoked()
}

func (t *AuthToken) Revoke() {
	now := time.Now()
	t.RevokedAt = &now
	t.UpdatedAt = now
}

// APIKey represents an API key for service accounts (AI agents)
type APIKey struct {
	ID               string     `json:"id"`
	ServiceAccountID string     `json:"service_account_id"`
	KeyHash          string     `json:"-"`
	Name             string     `json:"name"`
	Description      string     `json:"description"`
	ExpiresAt        *time.Time `json:"expires_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	LastUsedAt       *time.Time `json:"last_used_at"`
	RevokedAt        *time.Time `json:"revoked_at"`
	IsActive         bool       `json:"is_active"`
}

func (k *APIKey) IsExpired() bool {
	if k.ExpiresAt == nil {
		return false // No expiration date means never expires
	}
	return time.Now().After(*k.ExpiresAt)
}

func (k *APIKey) IsRevoked() bool {
	return k.RevokedAt != nil || !k.IsActive
}

func (k *APIKey) IsValid() bool {
	return k.IsActive && !k.IsExpired() && !k.IsRevoked()
}

func (k *APIKey) Revoke() {
	now := time.Now()
	k.RevokedAt = &now
	k.IsActive = false
	k.UpdatedAt = now
}

func (k *APIKey) UpdateLastUsed() {
	now := time.Now()
	k.LastUsedAt = &now
	k.UpdatedAt = now
}

type UserSession struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	SessionToken   string    `json:"-"`
	IPAddress      string    `json:"ip_address"`
	UserAgent      string    `json:"user_agent"`
	CreatedAt      time.Time `json:"created_at"`
	LastAccessedAt time.Time `json:"last_accessed_at"`
	ExpiresAt      time.Time `json:"expires_at"`
	IsActive       bool      `json:"is_active"`
}

func (s *UserSession) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

func (s *UserSession) IsValid() bool {
	return s.IsActive && !s.IsExpired()
}

func (s *UserSession) Deactivate() {
	s.IsActive = false
}

func (s *UserSession) UpdateActivity() {
	s.LastAccessedAt = time.Now()
}

type PasswordResetToken struct {
	ID        string     `json:"id"`
	UserID    string     `json:"user_id"`
	TokenHash string     `json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at"`
	CreatedAt time.Time  `json:"created_at"`
}

func (t *PasswordResetToken) IsExpired() bool {
	return time.Now().After(t.ExpiresAt)
}

func (t *PasswordResetToken) IsUsed() bool {
	return t.UsedAt != nil
}

func (t *PasswordResetToken) IsValid() bool {
	return !t.IsExpired() && !t.IsUsed()
}

func (t *PasswordResetToken) MarkAsUsed() {
	now := time.Now()
	t.UsedAt = &now
}

type AuthAuditEvent struct {
	ID           string                 `json:"id"`
	UserID       *string                `json:"user_id"`
	EventType    string                 `json:"event_type"`
	IPAddress    string                 `json:"ip_address"`
	UserAgent    string                 `json:"user_agent"`
	Success      bool                   `json:"success"`
	ErrorMessage *string                `json:"error_message"`
	Metadata     map[string]interface{} `json:"metadata"`
	CreatedAt    time.Time              `json:"created_at"`
}

// Common event types for audit logging
const (
	EventTypeLogin           = "login"
	EventTypeLogout          = "logout"
	EventTypeTokenRefresh    = "token_refresh"
	EventTypeTokenRevocation = "token_revocation"
	EventTypeAPIKeyCreated   = "api_key_created"
	EventTypeAPIKeyRevoked   = "api_key_revoked"
	EventTypeAPIKeyUsed      = "api_key_used"
	EventTypePasswordReset   = "password_reset"
	EventTypeSessionCreated  = "session_created"
	EventTypeSessionEnded    = "session_ended"
)

func NewAuthAuditEvent(eventType string, userID *string, ipAddress, userAgent string, success bool, errorMessage *string, metadata map[string]interface{}) *AuthAuditEvent {
	return &AuthAuditEvent{
		ID:           uuid.New().String(),
		UserID:       userID,
		EventType:    eventType,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		Success:      success,
		ErrorMessage: errorMessage,
		Metadata:     metadata,
		CreatedAt:    time.Now(),
	}
}

// ToJSON converts the audit event to JSON
func (e *AuthAuditEvent) ToJSON() ([]byte, error) {
	return json.Marshal(e)
}

type AuthResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
	User         *User  `json:"user"`
}

type APIKeyResponse struct {
	APIKey *APIKey `json:"api_key"`
	RawKey string  `json:"raw_key"` // Only returned once during creation
}

// PrincipalType represents the type of authenticated principal
type PrincipalType string

const (
	PrincipalTypeUser           PrincipalType = "user"
	PrincipalTypeServiceAccount PrincipalType = "service_account"
)

// JWT token claims
type TokenClaims struct {
	UserID           string        `json:"user_id,omitempty"`            // For human users
	ServiceAccountID string        `json:"service_account_id,omitempty"` // For service accounts
	PrincipalType    PrincipalType `json:"principal_type"`               // Type of principal
	Email            string        `json:"email,omitempty"`
	TenantID         string        `json:"tenant_id"`
	TokenType        string        `json:"token_type"`
	SessionID        string        `json:"session_id,omitempty"`
	Roles            []string      `json:"roles,omitempty"`       // Role names
	Permissions      []string      `json:"permissions,omitempty"` // Permission strings (resource:action)
	jwt.RegisteredClaims
}

// IsUser returns true if the token represents a human user
func (tc *TokenClaims) IsUser() bool {
	return tc.PrincipalType == PrincipalTypeUser
}

// IsServiceAccount returns true if the token represents a service account
func (tc *TokenClaims) IsServiceAccount() bool {
	return tc.PrincipalType == PrincipalTypeServiceAccount
}

// GetPrincipalID returns the ID of the principal (user_id or service_account_id)
func (tc *TokenClaims) GetPrincipalID() string {
	if tc.IsUser() {
		return tc.UserID
	}
	return tc.ServiceAccountID
}

// HasRole checks if the token has a specific role
func (tc *TokenClaims) HasRole(roleName string) bool {
	for _, role := range tc.Roles {
		if role == roleName {
			return true
		}
	}
	return false
}

// HasPermission checks if the token has a specific permission
func (tc *TokenClaims) HasPermission(permission string) bool {
	for _, perm := range tc.Permissions {
		if perm == permission || perm == "*" {
			return true
		}
	}
	return false
}

// Token configuration constants
const (
	AccessTokenExpiry   = 15 * time.Minute
	RefreshTokenExpiry  = 7 * 24 * time.Hour
	APIKeyExpiry        = 365 * 24 * time.Hour
	SessionExpiry       = 24 * time.Hour
	PasswordResetExpiry = 1 * time.Hour
)

// NewAuthToken creates a new authentication token
func NewAuthToken(userID string, tokenType TokenType, tokenHash string, expiresAt time.Time, clientInfo *ClientInfo) *AuthToken {
	now := time.Now()
	return &AuthToken{
		ID:         uuid.New().String(),
		UserID:     userID,
		TokenType:  tokenType,
		TokenHash:  tokenHash,
		ExpiresAt:  expiresAt,
		CreatedAt:  now,
		UpdatedAt:  now,
		ClientInfo: clientInfo,
	}
}

func NewAPIKey(serviceAccountID, keyHash, name, description string, expiresAt *time.Time) *APIKey {
	now := time.Now()
	return &APIKey{
		ID:               uuid.New().String(),
		ServiceAccountID: serviceAccountID,
		KeyHash:          keyHash,
		Name:             name,
		Description:      description,
		ExpiresAt:        expiresAt,
		CreatedAt:        now,
		UpdatedAt:        now,
		IsActive:         true,
	}
}

func NewUserSession(userID, sessionToken, ipAddress, userAgent string, expiresAt time.Time) *UserSession {
	now := time.Now()
	return &UserSession{
		ID:             uuid.New().String(),
		UserID:         userID,
		SessionToken:   sessionToken,
		IPAddress:      ipAddress,
		UserAgent:      userAgent,
		CreatedAt:      now,
		LastAccessedAt: now,
		ExpiresAt:      expiresAt,
		IsActive:       true,
	}
}

func NewPasswordResetToken(userID, tokenHash string, expiresAt time.Time) *PasswordResetToken {
	return &PasswordResetToken{
		ID:        uuid.New().String(),
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
	}
}
