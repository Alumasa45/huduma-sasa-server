package handler

import (
	"encoding/json"
	"net/http"

	"telemed.com/huduma/internal/service"
	"telemed.com/huduma/internal/util"
)

type TenantHandler struct {
	tenantService *service.TenantService
}

func NewTenantHandler(tenantService *service.TenantService) *TenantHandler {
	return &TenantHandler{
		tenantService: tenantService,
	}
}

// Request structures

type CreateTenantRequest struct {
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type UpdateTenantRequest struct {
	Name   string `json:"name"`
	Slug   string `json:"slug"`
	Status string `json:"status"`
}

// CreateTenant creates a new tenant
func (h *TenantHandler) CreateTenant(w http.ResponseWriter, r *http.Request) {
	var req CreateTenantRequest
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
	if req.Slug == "" {
		missingFields["slug"] = "Slug is required"
	}

	if len(missingFields) > 0 {
		util.ValidationError(w, "Missing required fields", missingFields)
		return
	}

	tenant, err := h.tenantService.CreateTenant(r.Context(), req.Name, req.Slug)
	if err != nil {
		if err == service.ErrTenantAlreadyExists {
			util.ConflictError(w, util.ErrCodeTenantAlreadyExists, "A tenant with this slug already exists")
			return
		}
		util.InternalServerError(w, "Failed to create tenant")
		return
	}

	util.CreatedResponse(w, tenant)
}

// GetTenant retrieves a tenant by ID
func (h *TenantHandler) GetTenant(w http.ResponseWriter, r *http.Request) {
	tenantID := r.URL.Query().Get("id")
	if tenantID == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Tenant ID is required",
		})
		return
	}

	tenant, err := h.tenantService.GetTenant(r.Context(), tenantID)
	if err != nil {
		if err == service.ErrTenantNotFound {
			util.NotFoundError(w, "Tenant")
			return
		}
		util.InternalServerError(w, "Failed to retrieve tenant")
		return
	}

	util.OKResponse(w, tenant)
}

// GetTenantByName retrieves a tenant by name
func (h *TenantHandler) GetTenantByName(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"name": "Tenant name is required",
		})
		return
	}

	tenant, err := h.tenantService.GetTenantByName(r.Context(), name)
	if err != nil {
		if err == service.ErrTenantNotFound {
			util.NotFoundError(w, "Tenant")
			return
		}
		util.InternalServerError(w, "Failed to retrieve tenant")
		return
	}

	util.OKResponse(w, tenant)
}

// UpdateTenant updates tenant information
func (h *TenantHandler) UpdateTenant(w http.ResponseWriter, r *http.Request) {
	tenantID := r.URL.Query().Get("id")
	if tenantID == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Tenant ID is required",
		})
		return
	}

	var req UpdateTenantRequest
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
	if req.Slug == "" {
		missingFields["slug"] = "Slug is required"
	}

	if len(missingFields) > 0 {
		util.ValidationError(w, "Missing required fields", missingFields)
		return
	}

	// Get existing tenant
	tenant, err := h.tenantService.GetTenant(r.Context(), tenantID)
	if err != nil {
		if err == service.ErrTenantNotFound {
			util.NotFoundError(w, "Tenant")
			return
		}
		util.InternalServerError(w, "Failed to retrieve tenant")
		return
	}

	// Update fields
	tenant.Name = req.Name
	tenant.Slug = req.Slug

	err = h.tenantService.UpdateTenant(r.Context(), tenant)
	if err != nil {
		util.InternalServerError(w, "Failed to update tenant")
		return
	}

	util.OKResponse(w, tenant)
}

// ActivateTenant activates a suspended tenant
func (h *TenantHandler) ActivateTenant(w http.ResponseWriter, r *http.Request) {
	tenantID := r.URL.Query().Get("id")
	if tenantID == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Tenant ID is required",
		})
		return
	}

	err := h.tenantService.ActivateTenant(r.Context(), tenantID)
	if err != nil {
		if err == service.ErrTenantNotFound {
			util.NotFoundError(w, "Tenant")
			return
		}
		util.InternalServerError(w, "Failed to activate tenant")
		return
	}

	util.OKResponse(w, map[string]string{
		"message": "Tenant activated successfully",
	})
}

// SuspendTenant suspends an active tenant
func (h *TenantHandler) SuspendTenant(w http.ResponseWriter, r *http.Request) {
	tenantID := r.URL.Query().Get("id")
	if tenantID == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Tenant ID is required",
		})
		return
	}

	err := h.tenantService.SuspendTenant(r.Context(), tenantID)
	if err != nil {
		if err == service.ErrTenantNotFound {
			util.NotFoundError(w, "Tenant")
			return
		}
		util.InternalServerError(w, "Failed to suspend tenant")
		return
	}

	util.OKResponse(w, map[string]string{
		"message": "Tenant suspended successfully",
	})
}

// DeleteTenant deletes a tenant
func (h *TenantHandler) DeleteTenant(w http.ResponseWriter, r *http.Request) {
	tenantID := r.URL.Query().Get("id")
	if tenantID == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Tenant ID is required",
		})
		return
	}

	err := h.tenantService.DeleteTenant(r.Context(), tenantID)
	if err != nil {
		if err == service.ErrTenantNotFound {
			util.NotFoundError(w, "Tenant")
			return
		}
		util.InternalServerError(w, "Failed to delete tenant")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
