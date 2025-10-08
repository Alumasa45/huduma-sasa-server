package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"telemed.com/huduma/internal/domain"
	"telemed.com/huduma/internal/service"
	"telemed.com/huduma/internal/util"
)

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// Request/Response structures

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	TenantID string `json:"tenant_id"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type LogoutRequest struct {
	Token string `json:"token"`
}

type ValidateTokenRequest struct {
	Token string `json:"token"`
}

type ValidateTokenResponse struct {
	Valid   bool                `json:"valid"`
	Claims  *domain.TokenClaims `json:"claims,omitempty"`
	Message string              `json:"message,omitempty"`
}

type SessionListResponse struct {
	Sessions []*domain.UserSession `json:"sessions"`
}

type RevokeSessionRequest struct {
	SessionToken string `json:"session_token"`
}

// Helper function to extract client info from request
func extractClientInfo(r *http.Request) *domain.ClientInfo {
	ipAddress := r.RemoteAddr
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		ipAddress = strings.Split(forwarded, ",")[0]
	}
	if realIP := r.Header.Get("X-Real-IP"); realIP != "" {
		ipAddress = realIP
	}

	return &domain.ClientInfo{
		IPAddress: strings.TrimSpace(ipAddress),
		UserAgent: r.Header.Get("User-Agent"),
	}
}

// Login authenticates a user and returns access/refresh tokens
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.BadRequestError(w, "Invalid request body", map[string]string{
			"error": "Request body must be valid JSON",
		})
		return
	}

	// Validate required fields
	missingFields := make(map[string]string)
	if req.Email == "" {
		missingFields["email"] = "Email is required"
	}
	if req.Password == "" {
		missingFields["password"] = "Password is required"
	}
	if req.TenantID == "" {
		missingFields["tenant_id"] = "Tenant ID is required"
	}

	if len(missingFields) > 0 {
		util.ValidationError(w, "Missing required fields", missingFields)
		return
	}

	clientInfo := extractClientInfo(r)
	authResponse, err := h.authService.Login(r.Context(), req.Email, req.Password, req.TenantID, clientInfo)
	if err != nil {
		// Check for specific error types
		if strings.Contains(err.Error(), "tenant not active") {
			util.TenantNotActiveError(w)
			return
		}
		util.InvalidCredentialsError(w)
		return
	}

	util.OKResponse(w, authResponse)
}

// Logout revokes the user's tokens and sessions
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	var req LogoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.BadRequestError(w, "Invalid request body", nil)
		return
	}

	if req.Token == "" {
		util.ValidationError(w, "Missing required fields", map[string]string{
			"token": "Token is required",
		})
		return
	}

	// Extract user ID from token (we'll need to validate it first)
	claims, err := h.authService.ValidateToken(r.Context(), req.Token)
	if err != nil {
		util.TokenInvalidError(w)
		return
	}

	err = h.authService.Logout(r.Context(), claims.UserID, req.Token)
	if err != nil {
		util.InternalServerError(w, "Failed to logout")
		return
	}

	util.OKResponse(w, map[string]string{"message": "Logged out successfully"})
}

// RefreshToken generates new access/refresh token pair
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req RefreshTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.BadRequestError(w, "Invalid request body", map[string]string{
			"error": "Request body must be valid JSON",
		})
		return
	}

	if req.RefreshToken == "" {
		util.ValidationError(w, "Missing required fields", map[string]string{
			"refresh_token": "Refresh token is required",
		})
		return
	}

	clientInfo := extractClientInfo(r)
	authResponse, err := h.authService.RefreshToken(r.Context(), req.RefreshToken, clientInfo)
	if err != nil {
		util.UnauthorizedError(w, "Invalid refresh token")
		return
	}

	util.OKResponse(w, authResponse)
}

// ValidateToken validates a JWT token and returns claims
func (h *AuthHandler) ValidateToken(w http.ResponseWriter, r *http.Request) {
	var req ValidateTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.BadRequestError(w, "Invalid request body", map[string]string{
			"error": "Request body must be valid JSON",
		})
		return
	}

	if req.Token == "" {
		util.ValidationError(w, "Missing required fields", map[string]string{
			"token": "Token is required",
		})
		return
	}

	claims, err := h.authService.ValidateToken(r.Context(), req.Token)
	if err != nil {
		response := ValidateTokenResponse{
			Valid:   false,
			Message: "Invalid token",
		}
		util.OKResponse(w, response)
		return
	}

	response := ValidateTokenResponse{
		Valid:  true,
		Claims: claims,
	}

	util.OKResponse(w, response)
}

// ListActiveSessions returns all active sessions for the authenticated user
func (h *AuthHandler) ListActiveSessions(w http.ResponseWriter, r *http.Request) {
	// Extract user ID from Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		util.UnauthorizedError(w, "Authorization header required")
		return
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	if token == authHeader {
		util.UnauthorizedError(w, "Invalid authorization header format")
		return
	}

	claims, err := h.authService.ValidateToken(r.Context(), token)
	if err != nil {
		util.UnauthorizedError(w, "Invalid token")
		return
	}

	sessions, err := h.authService.ListActiveSessions(r.Context(), claims.UserID)
	if err != nil {
		util.InternalServerError(w, "Failed to retrieve sessions")
		return
	}

	response := SessionListResponse{
		Sessions: sessions,
	}

	util.OKResponse(w, response)
}

// RevokeSession deactivates a specific session
func (h *AuthHandler) RevokeSession(w http.ResponseWriter, r *http.Request) {
	var req RevokeSessionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.BadRequestError(w, "Invalid request body", map[string]string{
			"error": "Request body must be valid JSON",
		})
		return
	}

	if req.SessionToken == "" {
		util.ValidationError(w, "Missing required fields", map[string]string{
			"session_token": "Session token is required",
		})
		return
	}

	err := h.authService.RevokeSession(r.Context(), req.SessionToken)
	if err != nil {
		util.InternalServerError(w, "Failed to revoke session")
		return
	}

	util.OKResponse(w, map[string]string{
		"message": "Session revoked successfully",
	})
}

// RevokeAllSessions revokes all sessions for the authenticated user
func (h *AuthHandler) RevokeAllSessions(w http.ResponseWriter, r *http.Request) {
	// Extract user ID from Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		util.UnauthorizedError(w, "Authorization header required")
		return
	}

	token := strings.TrimPrefix(authHeader, "Bearer ")
	if token == authHeader {
		util.UnauthorizedError(w, "Invalid authorization header format")
		return
	}

	claims, err := h.authService.ValidateToken(r.Context(), token)
	if err != nil {
		util.UnauthorizedError(w, "Invalid token")
		return
	}

	err = h.authService.RevokeAllUserTokens(r.Context(), claims.UserID)
	if err != nil {
		util.InternalServerError(w, "Failed to revoke all sessions")
		return
	}

	util.OKResponse(w, map[string]string{
		"message": "All sessions revoked successfully",
	})
}
