package middleware

import (
	"context"
	"net/http"
	"strings"

	"telemed.com/huduma/internal/domain"
	"telemed.com/huduma/internal/service"
	"telemed.com/huduma/internal/util"
)

// Context keys (contextKey type is defined in tenant_middleware.go)
const (
	contextKeyUserID      contextKey = "user_id"
	contextKeyTenantID    contextKey = "tenant_id"
	contextKeyEmail       contextKey = "email"
	contextKeySessionID   contextKey = "session_id"
	contextKeyTokenClaims contextKey = "token_claims"
)

// AuthMiddleware provides JWT token validation middleware
type AuthMiddleware struct {
	authService service.AuthService
}

// NewAuthMiddleware creates a new authentication middleware
func NewAuthMiddleware(authService service.AuthService) *AuthMiddleware {
	return &AuthMiddleware{
		authService: authService,
	}
}

// RequireAuth middleware validates JWT tokens and adds user context
func (m *AuthMiddleware) RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			util.UnauthorizedError(w, "Authorization header required")
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == authHeader {
			util.UnauthorizedError(w, "Invalid authorization header format. Use: Bearer <token>")
			return
		}

		claims, err := m.authService.ValidateToken(r.Context(), token)
		if err != nil {
			util.TokenInvalidError(w)
			return
		}

		// Add user context to request
		ctx := context.WithValue(r.Context(), contextKeyUserID, claims.UserID)
		ctx = context.WithValue(ctx, contextKeyTenantID, claims.TenantID)
		ctx = context.WithValue(ctx, contextKeyEmail, claims.Email)
		ctx = context.WithValue(ctx, contextKeySessionID, claims.SessionID)
		ctx = context.WithValue(ctx, contextKeyTokenClaims, claims)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireTenant middleware validates that the user belongs to the specified tenant
func (m *AuthMiddleware) RequireTenant(tenantID string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value(contextKeyTokenClaims).(*domain.TokenClaims)
			if !ok {
				util.UnauthorizedError(w, "Token claims not found")
				return
			}

			if claims.TenantID != tenantID {
				util.ForbiddenError(w, "Access denied: invalid tenant")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// OptionalAuth middleware validates JWT tokens if present but doesn't require them
func (m *AuthMiddleware) OptionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader != "" {
			token := strings.TrimPrefix(authHeader, "Bearer ")
			if token != authHeader {
				claims, err := m.authService.ValidateToken(r.Context(), token)
				if err == nil {
					// Add user context to request if token is valid
					ctx := context.WithValue(r.Context(), contextKeyUserID, claims.UserID)
					ctx = context.WithValue(ctx, contextKeyTenantID, claims.TenantID)
					ctx = context.WithValue(ctx, contextKeyEmail, claims.Email)
					ctx = context.WithValue(ctx, contextKeySessionID, claims.SessionID)
					ctx = context.WithValue(ctx, contextKeyTokenClaims, claims)
					r = r.WithContext(ctx)
				}
			}
		}

		next.ServeHTTP(w, r)
	})
}

// Helper functions to extract user context from request

func GetUserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(contextKeyUserID).(string)
	return userID, ok
}

func GetTenantIDFromContext(ctx context.Context) (string, bool) {
	tenantID, ok := ctx.Value(contextKeyTenantID).(string)
	return tenantID, ok
}

func GetEmailFromContext(ctx context.Context) (string, bool) {
	email, ok := ctx.Value(contextKeyEmail).(string)
	return email, ok
}

func GetSessionIDFromContext(ctx context.Context) (string, bool) {
	sessionID, ok := ctx.Value(contextKeySessionID).(string)
	return sessionID, ok
}

func GetTokenClaimsFromContext(ctx context.Context) (*domain.TokenClaims, bool) {
	claims, ok := ctx.Value(contextKeyTokenClaims).(*domain.TokenClaims)
	return claims, ok
}
