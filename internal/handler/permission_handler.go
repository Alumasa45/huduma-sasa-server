package handler

import (
	"encoding/json"
	"net/http"

	"telemed.com/huduma/internal/service"
	"telemed.com/huduma/internal/util"
)

type PermissionHandler struct {
	permissionService service.PermissionService
}

func NewPermissionHandler(permissionService service.PermissionService) *PermissionHandler {
	return &PermissionHandler{
		permissionService: permissionService,
	}
}

// Request structures

type CreatePermissionRequest struct {
	Resource    string `json:"resource"`
	Action      string `json:"action"`
	Description string `json:"description"`
}

type UpdatePermissionRequest struct {
	Description string `json:"description"`
}

// CreatePermission creates a new permission
func (h *PermissionHandler) CreatePermission(w http.ResponseWriter, r *http.Request) {
	var req CreatePermissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.BadRequestError(w, "Invalid request body", map[string]string{
			"error": "Request body must be valid JSON",
		})
		return
	}

	// Validate required fields
	missingFields := make(map[string]string)
	if req.Resource == "" {
		missingFields["resource"] = "Resource is required"
	}
	if req.Action == "" {
		missingFields["action"] = "Action is required"
	}

	if len(missingFields) > 0 {
		util.ValidationError(w, "Missing required fields", missingFields)
		return
	}

	permission, err := h.permissionService.CreatePermission(r.Context(), req.Resource, req.Action, req.Description)
	if err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.CreatedResponse(w, permission)
}

// GetPermission retrieves a permission by ID
func (h *PermissionHandler) GetPermission(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Permission ID is required",
		})
		return
	}

	permission, err := h.permissionService.GetPermission(r.Context(), id)
	if err != nil {
		util.NotFoundError(w, "Permission")
		return
	}

	util.OKResponse(w, permission)
}

// ListPermissions retrieves all permissions
func (h *PermissionHandler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	// Optional: filter by resource query param
	resource := r.URL.Query().Get("resource")

	var permissions interface{}
	var err error

	if resource != "" {
		permissions, err = h.permissionService.ListPermissionsByResource(r.Context(), resource)
	} else {
		permissions, err = h.permissionService.ListPermissions(r.Context())
	}

	if err != nil {
		util.InternalServerError(w, "Failed to list permissions")
		return
	}

	util.OKResponse(w, permissions)
}

// UpdatePermission updates a permission's description
func (h *PermissionHandler) UpdatePermission(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Permission ID is required",
		})
		return
	}

	var req UpdatePermissionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.BadRequestError(w, "Invalid request body", nil)
		return
	}

	// Validate required fields
	missingFields := make(map[string]string)
	if req.Description == "" {
		missingFields["description"] = "Description is required"
	}

	if len(missingFields) > 0 {
		util.ValidationError(w, "Missing required fields", missingFields)
		return
	}

	permission, err := h.permissionService.UpdatePermission(r.Context(), id, req.Description)
	if err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.OKResponse(w, permission)
}

// DeletePermission deletes a permission
func (h *PermissionHandler) DeletePermission(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Permission ID is required",
		})
		return
	}

	if err := h.permissionService.DeletePermission(r.Context(), id); err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.OKResponse(w, map[string]string{"message": "Permission deleted successfully"})
}
