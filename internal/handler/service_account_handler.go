package handler

import (
	"encoding/json"
	"net/http"

	"telemed.com/huduma/internal/middleware"
	"telemed.com/huduma/internal/service"
	"telemed.com/huduma/internal/util"
)

type ServiceAccountHandler struct {
	serviceAccountService service.ServiceAccountService
	roleService           service.RoleService
}

func NewServiceAccountHandler(
	serviceAccountService service.ServiceAccountService,
	roleService service.RoleService,
) *ServiceAccountHandler {
	return &ServiceAccountHandler{
		serviceAccountService: serviceAccountService,
		roleService:           roleService,
	}
}

// Request structures

type CreateServiceAccountRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type UpdateServiceAccountRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreateServiceAccountAPIKeyRequest struct {
	Name          string `json:"name"`
	Description   string `json:"description"`
	ExpiresInDays *int   `json:"expires_in_days,omitempty"`
}

type AssignRoleToServiceAccountRequest struct {
	RoleID string `json:"role_id"`
}

// CreateServiceAccount creates a new service account
func (h *ServiceAccountHandler) CreateServiceAccount(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := middleware.GetTenantIDFromContext(r.Context())
	if !ok {
		util.UnauthorizedError(w, "Tenant ID not found")
		return
	}

	createdBy, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		util.UnauthorizedError(w, "User not authenticated")
		return
	}

	var req CreateServiceAccountRequest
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

	serviceAccount, err := h.serviceAccountService.CreateServiceAccount(r.Context(), req.Name, req.Description, tenantID, &createdBy)
	if err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.CreatedResponse(w, serviceAccount)
}

// GetServiceAccount retrieves a service account by ID
func (h *ServiceAccountHandler) GetServiceAccount(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Service account ID is required",
		})
		return
	}

	serviceAccount, err := h.serviceAccountService.GetServiceAccount(r.Context(), id)
	if err != nil {
		util.NotFoundError(w, "Service account")
		return
	}

	util.OKResponse(w, serviceAccount)
}

// ListServiceAccounts retrieves all service accounts for a tenant
func (h *ServiceAccountHandler) ListServiceAccounts(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := middleware.GetTenantIDFromContext(r.Context())
	if !ok {
		util.UnauthorizedError(w, "Tenant ID not found")
		return
	}

	// Check for active_only query param
	activeOnly := r.URL.Query().Get("active") == "true"

	var serviceAccounts interface{}
	var err error

	if activeOnly {
		serviceAccounts, err = h.serviceAccountService.ListActiveServiceAccounts(r.Context(), tenantID)
	} else {
		serviceAccounts, err = h.serviceAccountService.ListServiceAccounts(r.Context(), tenantID)
	}

	if err != nil {
		util.InternalServerError(w, "Failed to list service accounts")
		return
	}

	util.OKResponse(w, serviceAccounts)
}

// UpdateServiceAccount updates a service account
func (h *ServiceAccountHandler) UpdateServiceAccount(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Service account ID is required",
		})
		return
	}

	var req UpdateServiceAccountRequest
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

	serviceAccount, err := h.serviceAccountService.UpdateServiceAccount(r.Context(), id, req.Name, req.Description)
	if err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.OKResponse(w, serviceAccount)
}

// ActivateServiceAccount activates a service account
func (h *ServiceAccountHandler) ActivateServiceAccount(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Service account ID is required",
		})
		return
	}

	if err := h.serviceAccountService.ActivateServiceAccount(r.Context(), id); err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.OKResponse(w, map[string]string{"message": "Service account activated"})
}

// DeactivateServiceAccount deactivates a service account
func (h *ServiceAccountHandler) DeactivateServiceAccount(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Service account ID is required",
		})
		return
	}

	if err := h.serviceAccountService.DeactivateServiceAccount(r.Context(), id); err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.OKResponse(w, map[string]string{"message": "Service account deactivated"})
}

// DeleteServiceAccount deletes a service account
func (h *ServiceAccountHandler) DeleteServiceAccount(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Service account ID is required",
		})
		return
	}

	if err := h.serviceAccountService.DeleteServiceAccount(r.Context(), id); err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.OKResponse(w, map[string]string{"message": "Service account deleted"})
}

// CreateAPIKey creates an API key for a service account
func (h *ServiceAccountHandler) CreateAPIKey(w http.ResponseWriter, r *http.Request) {
	serviceAccountID := r.URL.Query().Get("id")
	if serviceAccountID == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Service account ID is required",
		})
		return
	}

	var req CreateServiceAccountAPIKeyRequest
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

	apiKeyResponse, err := h.serviceAccountService.CreateAPIKeyForServiceAccount(r.Context(), serviceAccountID, req.Name, req.Description, req.ExpiresInDays)
	if err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.CreatedResponse(w, apiKeyResponse)
}

// ListAPIKeys lists all API keys for a service account
func (h *ServiceAccountHandler) ListAPIKeys(w http.ResponseWriter, r *http.Request) {
	serviceAccountID := r.URL.Query().Get("id")
	if serviceAccountID == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Service account ID is required",
		})
		return
	}

	apiKeys, err := h.serviceAccountService.ListAPIKeys(r.Context(), serviceAccountID)
	if err != nil {
		util.InternalServerError(w, "Failed to list API keys")
		return
	}

	util.OKResponse(w, apiKeys)
}

// RevokeAPIKey revokes an API key
func (h *ServiceAccountHandler) RevokeAPIKey(w http.ResponseWriter, r *http.Request) {
	serviceAccountID := r.URL.Query().Get("service_account_id")
	keyID := r.URL.Query().Get("key_id")

	if serviceAccountID == "" || keyID == "" {
		util.ValidationError(w, "Missing required parameters", map[string]string{
			"service_account_id": "Service account ID is required",
			"key_id":             "API key ID is required",
		})
		return
	}

	if err := h.serviceAccountService.RevokeAPIKey(r.Context(), serviceAccountID, keyID); err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.OKResponse(w, map[string]string{"message": "API key revoked"})
}

// AssignRoleToServiceAccount assigns a role to a service account
func (h *ServiceAccountHandler) AssignRoleToServiceAccount(w http.ResponseWriter, r *http.Request) {
	serviceAccountID := r.URL.Query().Get("id")
	if serviceAccountID == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Service account ID is required",
		})
		return
	}

	assignedBy, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		util.UnauthorizedError(w, "User not authenticated")
		return
	}

	var req AssignRoleToServiceAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.BadRequestError(w, "Invalid request body", nil)
		return
	}

	// Validate required fields
	missingFields := make(map[string]string)
	if req.RoleID == "" {
		missingFields["role_id"] = "Role ID is required"
	}

	if len(missingFields) > 0 {
		util.ValidationError(w, "Missing required fields", missingFields)
		return
	}

	if err := h.roleService.AssignRoleToServiceAccount(r.Context(), serviceAccountID, req.RoleID, assignedBy); err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.OKResponse(w, map[string]string{"message": "Role assigned to service account"})
}

// RemoveRoleFromServiceAccount removes a role from a service account
func (h *ServiceAccountHandler) RemoveRoleFromServiceAccount(w http.ResponseWriter, r *http.Request) {
	serviceAccountID := r.URL.Query().Get("service_account_id")
	roleID := r.URL.Query().Get("role_id")

	if serviceAccountID == "" || roleID == "" {
		util.ValidationError(w, "Missing required parameters", map[string]string{
			"service_account_id": "Service account ID is required",
			"role_id":            "Role ID is required",
		})
		return
	}

	if err := h.roleService.RemoveRoleFromServiceAccount(r.Context(), serviceAccountID, roleID); err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.OKResponse(w, map[string]string{"message": "Role removed from service account"})
}

// GetServiceAccountRoles retrieves all roles for a service account
func (h *ServiceAccountHandler) GetServiceAccountRoles(w http.ResponseWriter, r *http.Request) {
	serviceAccountID := r.URL.Query().Get("id")
	if serviceAccountID == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Service account ID is required",
		})
		return
	}

	roles, err := h.roleService.GetServiceAccountRoles(r.Context(), serviceAccountID)
	if err != nil {
		util.InternalServerError(w, "Failed to get service account roles")
		return
	}

	util.OKResponse(w, roles)
}

// GetServiceAccountPermissions retrieves all permissions for a service account (through their roles)
func (h *ServiceAccountHandler) GetServiceAccountPermissions(w http.ResponseWriter, r *http.Request) {
	serviceAccountID := r.URL.Query().Get("id")
	if serviceAccountID == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Service account ID is required",
		})
		return
	}

	permissions, err := h.roleService.GetServiceAccountPermissions(r.Context(), serviceAccountID)
	if err != nil {
		util.InternalServerError(w, "Failed to get service account permissions")
		return
	}

	util.OKResponse(w, permissions)
}
