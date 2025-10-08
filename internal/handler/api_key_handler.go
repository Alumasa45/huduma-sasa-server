package handler

import (
	"encoding/json"
	"net/http"

	"telemed.com/huduma/internal/middleware"
	"telemed.com/huduma/internal/service"
	"telemed.com/huduma/internal/util"
)

type APIKeyHandler struct {
	apiKeyService service.APIKeyService
}

func NewAPIKeyHandler(apiKeyService service.APIKeyService) *APIKeyHandler {
	return &APIKeyHandler{
		apiKeyService: apiKeyService,
	}
}

// Request/Response structures

type CreateAPIKeyRequest struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	ExpiresInDays *int   `json:"expires_in_days,omitempty"` // Optional, defaults to never expire
}

type UpdateAPIKeyRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// CreateAPIKey generates a new API key for the authenticated user
func (h *APIKeyHandler) CreateAPIKey(w http.ResponseWriter, r *http.Request) {
	// Get user ID from context (set by auth middleware)
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		util.UnauthorizedError(w, "User not authenticated")
		return
	}

	var req CreateAPIKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.BadRequestError(w, "Invalid request body", map[string]string{
			"error": "Request body must be valid JSON",
		})
		return
	}

	// Validate required fields
	missingFields := make(map[string]string)
	if req.Name == "" {
		missingFields["name"] = "Name is required"
	}

	if len(missingFields) > 0 {
		util.ValidationError(w, "Missing required fields", missingFields)
		return
	}

	// Create API key
	apiKeyResponse, err := h.apiKeyService.CreateAPIKey(r.Context(), userID, req.Name, req.Description, req.ExpiresInDays)
	if err != nil {
		util.InternalServerError(w, "Failed to create API key")
		return
	}

	util.CreatedResponse(w, apiKeyResponse)
}

// ListAPIKeys returns all API keys for the authenticated user
func (h *APIKeyHandler) ListAPIKeys(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		util.UnauthorizedError(w, "User not authenticated")
		return
	}

	// Check query parameter for active-only filter
	activeOnly := r.URL.Query().Get("active") == "true"

	var apiKeys interface{}
	var err error

	if activeOnly {
		apiKeys, err = h.apiKeyService.ListActiveAPIKeys(r.Context(), userID)
	} else {
		apiKeys, err = h.apiKeyService.ListAPIKeys(r.Context(), userID)
	}

	if err != nil {
		util.InternalServerError(w, "Failed to retrieve API keys")
		return
	}

	util.OKResponse(w, apiKeys)
}

// GetAPIKey retrieves a specific API key
func (h *APIKeyHandler) GetAPIKey(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		util.UnauthorizedError(w, "User not authenticated")
		return
	}

	keyID := r.URL.Query().Get("id")
	if keyID == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "API key ID is required",
		})
		return
	}

	apiKey, err := h.apiKeyService.GetAPIKey(r.Context(), userID, keyID)
	if err != nil {
		util.NotFoundError(w, "API key")
		return
	}

	util.OKResponse(w, apiKey)
}

// UpdateAPIKey updates an API key's name and description
func (h *APIKeyHandler) UpdateAPIKey(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		util.UnauthorizedError(w, "User not authenticated")
		return
	}

	keyID := r.URL.Query().Get("id")
	if keyID == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "API key ID is required",
		})
		return
	}

	var req UpdateAPIKeyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.BadRequestError(w, "Invalid request body", nil)
		return
	}

	// Validate required fields
	missingFields := make(map[string]string)
	if req.Name == "" {
		missingFields["name"] = "Name is required"
	}

	if len(missingFields) > 0 {
		util.ValidationError(w, "Missing required fields", missingFields)
		return
	}

	apiKey, err := h.apiKeyService.UpdateAPIKey(r.Context(), userID, keyID, req.Name, req.Description)
	if err != nil {
		util.InternalServerError(w, "Failed to update API key")
		return
	}

	util.OKResponse(w, apiKey)
}

// RevokeAPIKey revokes a specific API key
func (h *APIKeyHandler) RevokeAPIKey(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		util.UnauthorizedError(w, "User not authenticated")
		return
	}

	keyID := r.URL.Query().Get("id")
	if keyID == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "API key ID is required",
		})
		return
	}

	if err := h.apiKeyService.RevokeAPIKey(r.Context(), userID, keyID); err != nil {
		util.InternalServerError(w, "Failed to revoke API key")
		return
	}

	util.OKResponse(w, map[string]string{
		"message": "API key revoked successfully",
	})
}

// RevokeAllAPIKeys revokes all API keys for the authenticated user
func (h *APIKeyHandler) RevokeAllAPIKeys(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		util.UnauthorizedError(w, "User not authenticated")
		return
	}

	if err := h.apiKeyService.RevokeAllAPIKeys(r.Context(), userID); err != nil {
		util.InternalServerError(w, "Failed to revoke all API keys")
		return
	}

	util.OKResponse(w, map[string]string{
		"message": "All API keys revoked successfully",
	})
}

// GetUsageStats returns API key usage statistics
func (h *APIKeyHandler) GetUsageStats(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		util.UnauthorizedError(w, "User not authenticated")
		return
	}

	stats, err := h.apiKeyService.GetUsageStats(r.Context(), userID)
	if err != nil {
		util.InternalServerError(w, "Failed to retrieve usage stats")
		return
	}

	util.OKResponse(w, stats)
}
