# Authentication System Specification

## Overview

This document outlines the complete authentication system for the Huduma Sasa application, supporting both human users (username/password) and AI agents (API keys) with a dual-token architecture.

## Architecture

### Authentication Flow Types

1. **Human User Authentication**: Username/password with access/refresh token pairs
2. **AI Agent Authentication**: API key-based authentication with long-lived tokens
3. **Unified Authorization**: Single middleware handling both token types

## Database Schema

### New Tables Required

```sql
-- Authentication tokens for human users
CREATE TABLE auth_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_type VARCHAR(20) NOT NULL CHECK (token_type IN ('access', 'refresh')),
    token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    revoked_at TIMESTAMP WITH TIME ZONE,
    client_info JSONB, -- IP, user agent, etc.
    UNIQUE(user_id, token_type, token_hash)
);

-- API keys for AI agents
CREATE TABLE api_keys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    key_hash VARCHAR(255) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    expires_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    last_used_at TIMESTAMP WITH TIME ZONE,
    revoked_at TIMESTAMP WITH TIME ZONE,
    is_active BOOLEAN DEFAULT true
);

-- User sessions for tracking active sessions
CREATE TABLE user_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    session_token VARCHAR(255) NOT NULL UNIQUE,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    last_accessed_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    is_active BOOLEAN DEFAULT true
);

-- Password reset tokens
CREATE TABLE password_reset_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL UNIQUE,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    used_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Audit log for authentication events
CREATE TABLE auth_audit_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    event_type VARCHAR(50) NOT NULL, -- login, logout, token_refresh, key_created, etc.
    ip_address INET,
    user_agent TEXT,
    success BOOLEAN NOT NULL,
    error_message TEXT,
    metadata JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);
```

### Indexes

```sql
-- Performance indexes
CREATE INDEX idx_auth_tokens_user_id ON auth_tokens(user_id);
CREATE INDEX idx_auth_tokens_expires_at ON auth_tokens(expires_at);
CREATE INDEX idx_auth_tokens_revoked_at ON auth_tokens(revoked_at);
CREATE INDEX idx_api_keys_user_id ON api_keys(user_id);
CREATE INDEX idx_api_keys_key_hash ON api_keys(key_hash);
CREATE INDEX idx_api_keys_expires_at ON api_keys(expires_at);
CREATE INDEX idx_user_sessions_user_id ON user_sessions(user_id);
CREATE INDEX idx_user_sessions_session_token ON user_sessions(session_token);
CREATE INDEX idx_password_reset_tokens_token_hash ON password_reset_tokens(token_hash);
CREATE INDEX idx_password_reset_tokens_user_id ON password_reset_tokens(user_id);
CREATE INDEX idx_auth_audit_log_user_id ON auth_audit_log(user_id);
CREATE INDEX idx_auth_audit_log_created_at ON auth_audit_log(created_at);
```

## Domain Models

### Token Types

```go
// internal/domain/auth.go
package domain

import (
    "time"
    "github.com/google/uuid"
)

type TokenType string

const (
    TokenTypeAccess  TokenType = "access"
    TokenTypeRefresh TokenType = "refresh"
)

type AuthToken struct {
    ID         string     `json:"id"`
    UserID     string     `json:"user_id"`
    TokenType  TokenType  `json:"token_type"`
    TokenHash  string     `json:"-"`
    ExpiresAt  time.Time  `json:"expires_at"`
    CreatedAt  time.Time  `json:"created_at"`
    UpdatedAt  time.Time  `json:"updated_at"`
    RevokedAt  *time.Time `json:"revoked_at"`
    ClientInfo *ClientInfo `json:"client_info"`
}

type APIKey struct {
    ID          string     `json:"id"`
    UserID      string     `json:"user_id"`
    KeyHash     string     `json:"-"`
    Name        string     `json:"name"`
    Description string     `json:"description"`
    ExpiresAt   *time.Time `json:"expires_at"`
    CreatedAt   time.Time  `json:"created_at"`
    UpdatedAt   time.Time  `json:"updated_at"`
    LastUsedAt  *time.Time `json:"last_used_at"`
    RevokedAt   *time.Time `json:"revoked_at"`
    IsActive    bool       `json:"is_active"`
}

type UserSession struct {
    ID              string     `json:"id"`
    UserID          string     `json:"user_id"`
    SessionToken    string     `json:"-"`
    IPAddress       string     `json:"ip_address"`
    UserAgent       string     `json:"user_agent"`
    CreatedAt       time.Time  `json:"created_at"`
    LastAccessedAt  time.Time  `json:"last_accessed_at"`
    ExpiresAt       time.Time  `json:"expires_at"`
    IsActive        bool       `json:"is_active"`
}

type ClientInfo struct {
    IPAddress string `json:"ip_address"`
    UserAgent string `json:"user_agent"`
}

type AuthAuditEvent struct {
    ID          string                 `json:"id"`
    UserID      *string                `json:"user_id"`
    EventType   string                 `json:"event_type"`
    IPAddress   string                 `json:"ip_address"`
    UserAgent   string                 `json:"user_agent"`
    Success     bool                   `json:"success"`
    ErrorMessage *string               `json:"error_message"`
    Metadata    map[string]interface{} `json:"metadata"`
    CreatedAt   time.Time              `json:"created_at"`
}
```

## Service Layer

### Authentication Service

```go
// internal/service/auth_service.go
package service

import (
    "context"
    "errors"
    "time"

    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
)

type AuthService interface {
    // User authentication
    Login(ctx context.Context, email, password, tenantID string, clientInfo *ClientInfo) (*AuthResponse, error)
    Logout(ctx context.Context, userID, tokenHash string) error
    RefreshToken(ctx context.Context, refreshToken string, clientInfo *ClientInfo) (*AuthResponse, error)
    ValidateToken(ctx context.Context, token string) (*TokenClaims, error)

    // API Key management
    CreateAPIKey(ctx context.Context, userID, name, description string, expiresAt *time.Time) (*APIKeyResponse, error)
    ListAPIKeys(ctx context.Context, userID string) ([]*APIKey, error)
    RevokeAPIKey(ctx context.Context, userID, keyID string) error
    ValidateAPIKey(ctx context.Context, apiKey string) (*APIKey, error)

    // Password management
    RequestPasswordReset(ctx context.Context, email, tenantID string) error
    ResetPassword(ctx context.Context, token, newPassword string) error

    // Session management
    CreateSession(ctx context.Context, userID string, clientInfo *ClientInfo) (*UserSession, error)
    ValidateSession(ctx context.Context, sessionToken string) (*UserSession, error)
    RevokeSession(ctx context.Context, sessionToken string) error
    ListActiveSessions(ctx context.Context, userID string) ([]*UserSession, error)
}

type AuthResponse struct {
    AccessToken  string    `json:"access_token"`
    RefreshToken string    `json:"refresh_token"`
    ExpiresIn    int       `json:"expires_in"`
    TokenType    string    `json:"token_type"`
    User         *User     `json:"user"`
}

type APIKeyResponse struct {
    APIKey *APIKey `json:"api_key"`
    RawKey string  `json:"raw_key"` // Only returned once
}

type TokenClaims struct {
    UserID     string    `json:"user_id"`
    TenantID   string    `json:"tenant_id"`
    Email      string    `json:"email"`
    TokenType  TokenType `json:"token_type"`
    SessionID  string    `json:"session_id"`
    jwt.RegisteredClaims
}

// Token configuration
const (
    AccessTokenExpiry  = 15 * time.Minute
    RefreshTokenExpiry = 7 * 24 * time.Hour
    APIKeyExpiry       = 365 * 24 * time.Hour
    SessionExpiry      = 24 * time.Hour
)
```

## API Endpoints

### Authentication Endpoints

```
POST   /api/v1/auth/login
POST   /api/v1/auth/logout
POST   /api/v1/auth/refresh
POST   /api/v1/auth/forgot-password
POST   /api/v1/auth/reset-password
POST   /api/v1/auth/verify-email
```

### API Key Management Endpoints

```
GET    /api/v1/users/{user_id}/keys
POST   /api/v1/users/{user_id}/keys
PUT    /api/v1/users/{user_id}/keys/{key_id}
DELETE /api/v1/users/{user_id}/keys/{key_id}
```

### Session Management Endpoints

```
GET    /api/v1/users/{user_id}/sessions
DELETE /api/v1/users/{user_id}/sessions/{session_id}
DELETE /api/v1/users/{user_id}/sessions  # Revoke all sessions
```

## Request/Response Specifications

### Login Request/Response

```go
type LoginRequest struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,min=8"`
    TenantID string `json:"tenant_id" validate:"required,uuid"`
}

type LoginResponse struct {
    AccessToken  string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
    ExpiresIn    int    `json:"expires_in"`
    TokenType    string `json:"token_type"`
    User         *User  `json:"user"`
}
```

### API Key Creation Request/Response

```go
type CreateAPIKeyRequest struct {
    Name        string     `json:"name" validate:"required,max=100"`
    Description string     `json:"description" validate:"max=500"`
    ExpiresAt   *time.Time `json:"expires_at"`
}

type CreateAPIKeyResponse struct {
    APIKey *APIKey `json:"api_key"`
    RawKey string  `json:"raw_key"`
}
```

## Middleware Implementation

### Authentication Middleware

```go
// internal/middleware/auth_middleware.go
package middleware

import (
    "context"
    "net/http"
    "strings"
)

type AuthMiddleware struct {
    authService service.AuthService
}

func NewAuthMiddleware(authService service.AuthService) *AuthMiddleware {
    return &AuthMiddleware{
        authService: authService,
    }
}

func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        authHeader := r.Header.Get("Authorization")
        if authHeader == "" {
            http.Error(w, "Authorization header required", http.StatusUnauthorized)
            return
        }

        // Check for Bearer token (human users)
        if strings.HasPrefix(authHeader, "Bearer ") {
            token := strings.TrimPrefix(authHeader, "Bearer ")
            claims, err := m.authService.ValidateToken(r.Context(), token)
            if err != nil {
                http.Error(w, "Invalid token", http.StatusUnauthorized)
                return
            }

            ctx := context.WithValue(r.Context(), "user_id", claims.UserID)
            ctx = context.WithValue(ctx, "tenant_id", claims.TenantID)
            ctx = context.WithValue(ctx, "session_id", claims.SessionID)
            next.ServeHTTP(w, r.WithContext(ctx))
            return
        }

        // Check for API key (AI agents)
        if strings.HasPrefix(authHeader, "ApiKey ") {
            apiKey := strings.TrimPrefix(authHeader, "ApiKey ")
            key, err := m.authService.ValidateAPIKey(r.Context(), apiKey)
            if err != nil {
                http.Error(w, "Invalid API key", http.StatusUnauthorized)
                return
            }

            ctx := context.WithValue(r.Context(), "user_id", key.UserID)
            ctx = context.WithValue(ctx, "api_key_id", key.ID)
            next.ServeHTTP(w, r.WithContext(ctx))
            return
        }

        http.Error(w, "Invalid authorization format", http.StatusUnauthorized)
    })
}
```

## Security Considerations

### Token Security

1. **Access Tokens**: Short-lived (15 minutes), stateless JWT
2. **Refresh Tokens**: Long-lived (7 days), stored in database, revocable
3. **API Keys**: Long-lived (1 year), stored hashed in database
4. **Session Tokens**: Medium-lived (24 hours), tracked in database

### Password Security

1. **Hashing**: bcrypt with cost factor 12
2. **Minimum Requirements**: 8 characters, mixed case, numbers
3. **Reset Flow**: Secure token-based password reset
4. **Rate Limiting**: Max 5 failed attempts per 15 minutes

### API Security

1. **Rate Limiting**: 1000 requests/hour per API key
2. **CORS**: Configured for specific origins
3. **Headers**: Security headers (HSTS, CSP, etc.)
4. **Audit Logging**: All authentication events logged

### Key Rotation Strategy

1. **Access Tokens**: Auto-refresh via refresh token
2. **Refresh Tokens**: Rotate on each use
3. **API Keys**: Manual rotation with 30-day notice
4. **Sessions**: Auto-cleanup expired sessions

## Error Handling

### Standard Error Responses

```go
type ErrorResponse struct {
    Error   string `json:"error"`
    Code    string `json:"code"`
    Details string `json:"details,omitempty"`
}

// Error codes
const (
    ErrInvalidCredentials = "INVALID_CREDENTIALS"
    ErrTokenExpired       = "TOKEN_EXPIRED"
    ErrTokenInvalid       = "TOKEN_INVALID"
    ErrTokenRevoked       = "TOKEN_REVOKED"
    ErrAPIKeyInvalid      = "API_KEY_INVALID"
    ErrAPIKeyExpired      = "API_KEY_EXPIRED"
    ErrRateLimitExceeded  = "RATE_LIMIT_EXCEEDED"
    ErrAccountLocked      = "ACCOUNT_LOCKED"
)
```

## Configuration

### Environment Variables

```bash
# JWT Configuration
JWT_SECRET_KEY=your-super-secret-jwt-key
JWT_ISSUER=huduma-sasa
JWT_AUDIENCE=huduma-sasa-api

# Token Expiry (in seconds)
ACCESS_TOKEN_EXPIRY=900   # 15 minutes
REFRESH_TOKEN_EXPIRY=604800 # 7 days
API_KEY_EXPIRY=31536000   # 1 year

# Security
BCRYPT_COST=12
MAX_LOGIN_ATTEMPTS=5
LOCKOUT_DURATION=900      # 15 minutes

# Rate Limiting
RATE_LIMIT_REQUESTS=1000
RATE_LIMIT_WINDOW=3600    # 1 hour
```

## Implementation Phases

### Phase 1: Core Authentication (Week 1)

- [ ] Database migrations
- [ ] Domain models
- [ ] Auth service implementation
- [ ] JWT token generation/validation
- [ ] Login/logout endpoints

### Phase 2: Token Management (Week 2)

- [ ] Refresh token implementation
- [ ] Token revocation
- [ ] Session management
- [ ] Authentication middleware

### Phase 3: API Key System (Week 3)

- [ ] API key generation
- [ ] Key validation
- [ ] Key management endpoints
- [ ] API key middleware integration

### Phase 4: Security & Polish (Week 4)

- [ ] Rate limiting
- [ ] Audit logging
- [ ] Password reset flow
- [ ] Security headers
- [ ] Comprehensive testing

## Testing Strategy

### Unit Tests

- Auth service methods
- Token validation
- Password hashing/verification
- API key generation

### Integration Tests

- Login/logout flows
- Token refresh
- API key authentication
- Middleware functionality

### Security Tests

- Rate limiting
- Token tampering
- Brute force protection
- Session hijacking prevention

## Monitoring & Observability

### Metrics to Track

- Login success/failure rates
- Token refresh frequency
- API key usage patterns
- Session duration
- Failed authentication attempts

### Alerts

- High failed login rates
- Unusual API key usage
- Token validation failures
- Security violations

## Migration Strategy

### Existing Users

1. Generate refresh tokens for existing users on first login
2. Migrate existing sessions to new session table
3. Implement gradual rollout of new auth flow

### Backward Compatibility

1. Support legacy authentication during transition
2. Provide migration tools for existing tokens
3. Maintain audit trail during migration

## Conclusion

This specification provides a comprehensive, production-ready authentication system that supports both human users and AI agents while maintaining security best practices. The phased implementation approach allows for incremental deployment and testing.

The system is designed to be scalable, secure, and maintainable, with proper separation of concerns and clear interfaces between components.
