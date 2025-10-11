package handler

import (
	"encoding/json"
	"net/http"

	"telemed.com/huduma/internal/middleware"
	"telemed.com/huduma/internal/service"
	"telemed.com/huduma/internal/util"
)

type RoleHandler struct {
	roleService service.RoleService
}

func NewRoleHandler(roleService service.RoleService) *RoleHandler {
	return &RoleHandler{
		roleService: roleService,
	}
}

// Request structures

type CreateRoleRequest struct {
	Name         string `json:"name"`
	Description  string `json:"description"`
	IsSystemRole bool   `json:"is_system_role"`
}

type UpdateRoleRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type AddPermissionToRoleRequest struct {
	PermissionID string `json:"permission_id"`
}

type AssignRoleRequest struct {
	RoleID string `json:"role_id"`
}

// CreateRole creates a new role
func (h *RoleHandler) CreateRole(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := middleware.GetTenantIDFromContext(r.Context())
	if !ok {
		util.UnauthorizedError(w, "Tenant ID not found")
		return
	}

	var req CreateRoleRequest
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

	role, err := h.roleService.CreateRole(r.Context(), tenantID, req.Name, req.Description, req.IsSystemRole)
	if err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.CreatedResponse(w, role)
}

// GetRole retrieves a role by ID
func (h *RoleHandler) GetRole(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Role ID is required",
		})
		return
	}

	role, err := h.roleService.GetRole(r.Context(), id)
	if err != nil {
		util.NotFoundError(w, "Role")
		return
	}

	util.OKResponse(w, role)
}

// ListRoles retrieves all roles for a tenant
func (h *RoleHandler) ListRoles(w http.ResponseWriter, r *http.Request) {
	tenantID, ok := middleware.GetTenantIDFromContext(r.Context())
	if !ok {
		util.UnauthorizedError(w, "Tenant ID not found")
		return
	}

	roles, err := h.roleService.ListRoles(r.Context(), tenantID)
	if err != nil {
		util.InternalServerError(w, "Failed to list roles")
		return
	}

	util.OKResponse(w, roles)
}

// UpdateRole updates a role
func (h *RoleHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Role ID is required",
		})
		return
	}

	var req UpdateRoleRequest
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

	role, err := h.roleService.UpdateRole(r.Context(), id, req.Name, req.Description)
	if err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.OKResponse(w, role)
}

// DeleteRole deletes a role
func (h *RoleHandler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	if id == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Role ID is required",
		})
		return
	}

	if err := h.roleService.DeleteRole(r.Context(), id); err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.OKResponse(w, map[string]string{"message": "Role deleted successfully"})
}

// GetRolePermissions retrieves all permissions for a role
func (h *RoleHandler) GetRolePermissions(w http.ResponseWriter, r *http.Request) {
	roleID := r.URL.Query().Get("id")
	if roleID == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Role ID is required",
		})
		return
	}

	permissions, err := h.roleService.GetRolePermissions(r.Context(), roleID)
	if err != nil {
		util.InternalServerError(w, "Failed to get role permissions")
		return
	}

	util.OKResponse(w, permissions)
}

// AddPermissionToRole adds a permission to a role
func (h *RoleHandler) AddPermissionToRole(w http.ResponseWriter, r *http.Request) {
	roleID := r.URL.Query().Get("id")
	if roleID == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"id": "Role ID is required",
		})
		return
	}

	var req AddPermissionToRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.BadRequestError(w, "Invalid request body", nil)
		return
	}

	// Validate required fields
	missingFields := make(map[string]string)
	if req.PermissionID == "" {
		missingFields["permission_id"] = "Permission ID is required"
	}

	if len(missingFields) > 0 {
		util.ValidationError(w, "Missing required fields", missingFields)
		return
	}

	if err := h.roleService.AddPermissionToRole(r.Context(), roleID, req.PermissionID); err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.OKResponse(w, map[string]string{"message": "Permission added to role"})
}

// RemovePermissionFromRole removes a permission from a role
func (h *RoleHandler) RemovePermissionFromRole(w http.ResponseWriter, r *http.Request) {
	roleID := r.URL.Query().Get("role_id")
	permissionID := r.URL.Query().Get("permission_id")

	if roleID == "" || permissionID == "" {
		util.ValidationError(w, "Missing required parameters", map[string]string{
			"role_id":       "Role ID is required",
			"permission_id": "Permission ID is required",
		})
		return
	}

	if err := h.roleService.RemovePermissionFromRole(r.Context(), roleID, permissionID); err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.OKResponse(w, map[string]string{"message": "Permission removed from role"})
}

// AssignRoleToUser assigns a role to a user
func (h *RoleHandler) AssignRoleToUser(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"user_id": "User ID is required",
		})
		return
	}

	assignedBy, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		util.UnauthorizedError(w, "User not authenticated")
		return
	}

	var req AssignRoleRequest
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

	if err := h.roleService.AssignRoleToUser(r.Context(), userID, req.RoleID, assignedBy); err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.OKResponse(w, map[string]string{"message": "Role assigned to user"})
}

// RemoveRoleFromUser removes a role from a user
func (h *RoleHandler) RemoveRoleFromUser(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	roleID := r.URL.Query().Get("role_id")

	if userID == "" || roleID == "" {
		util.ValidationError(w, "Missing required parameters", map[string]string{
			"user_id": "User ID is required",
			"role_id": "Role ID is required",
		})
		return
	}

	if err := h.roleService.RemoveRoleFromUser(r.Context(), userID, roleID); err != nil {
		util.BadRequestError(w, err.Error(), nil)
		return
	}

	util.OKResponse(w, map[string]string{"message": "Role removed from user"})
}

// GetUserRoles retrieves all roles for a user
func (h *RoleHandler) GetUserRoles(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"user_id": "User ID is required",
		})
		return
	}

	roles, err := h.roleService.GetUserRoles(r.Context(), userID)
	if err != nil {
		util.InternalServerError(w, "Failed to get user roles")
		return
	}

	util.OKResponse(w, roles)
}

// GetUserPermissions retrieves all permissions for a user (through their roles)
func (h *RoleHandler) GetUserPermissions(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		util.ValidationError(w, "Missing required parameter", map[string]string{
			"user_id": "User ID is required",
		})
		return
	}

	permissions, err := h.roleService.GetUserPermissions(r.Context(), userID)
	if err != nil {
		util.InternalServerError(w, "Failed to get user permissions")
		return
	}

	util.OKResponse(w, permissions)
}
