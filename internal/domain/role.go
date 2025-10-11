package domain

import (
	"time"

	"github.com/google/uuid"
)

// Role represents a tenant-scoped role
type Role struct {
	ID           string        `json:"id"`
	TenantID     string        `json:"tenant_id"`
	Name         string        `json:"name"`
	Description  string        `json:"description"`
	IsSystemRole bool          `json:"is_system_role"`
	Permissions  []*Permission `json:"permissions,omitempty"` // Loaded via joins
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

// NewRole creates a new role
func NewRole(tenantID, name, description string, isSystemRole bool) *Role {
	now := time.Now()
	return &Role{
		ID:           uuid.New().String(),
		TenantID:     tenantID,
		Name:         name,
		Description:  description,
		IsSystemRole: isSystemRole,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// CanModify returns true if the role can be modified
func (r *Role) CanModify() bool {
	return !r.IsSystemRole
}

// CanDelete returns true if the role can be deleted
func (r *Role) CanDelete() bool {
	return !r.IsSystemRole
}

// RolePermission represents the mapping between roles and permissions
type RolePermission struct {
	ID           string    `json:"id"`
	RoleID       string    `json:"role_id"`
	PermissionID string    `json:"permission_id"`
	CreatedAt    time.Time `json:"created_at"`
}

// NewRolePermission creates a new role-permission mapping
func NewRolePermission(roleID, permissionID string) *RolePermission {
	return &RolePermission{
		ID:           uuid.New().String(),
		RoleID:       roleID,
		PermissionID: permissionID,
		CreatedAt:    time.Now(),
	}
}

// UserRole represents the mapping between users and roles
type UserRole struct {
	ID         string     `json:"id"`
	UserID     string     `json:"user_id"`
	RoleID     string     `json:"role_id"`
	Role       *Role      `json:"role,omitempty"` // Loaded via joins
	AssignedBy *string    `json:"assigned_by"`
	AssignedAt time.Time  `json:"assigned_at"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
}

// NewUserRole creates a new user-role assignment
func NewUserRole(userID, roleID string, assignedBy *string, expiresAt *time.Time) *UserRole {
	return &UserRole{
		ID:         uuid.New().String(),
		UserID:     userID,
		RoleID:     roleID,
		AssignedBy: assignedBy,
		AssignedAt: time.Now(),
		ExpiresAt:  expiresAt,
	}
}

// IsExpired returns true if the role assignment has expired
func (ur *UserRole) IsExpired() bool {
	if ur.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*ur.ExpiresAt)
}

// IsActive returns true if the role assignment is active
func (ur *UserRole) IsActive() bool {
	return !ur.IsExpired()
}

// ServiceAccountRole represents the mapping between service accounts and roles
type ServiceAccountRole struct {
	ID               string     `json:"id"`
	ServiceAccountID string     `json:"service_account_id"`
	RoleID           string     `json:"role_id"`
	Role             *Role      `json:"role,omitempty"` // Loaded via joins
	AssignedBy       *string    `json:"assigned_by"`
	AssignedAt       time.Time  `json:"assigned_at"`
	ExpiresAt        *time.Time `json:"expires_at,omitempty"`
}

// NewServiceAccountRole creates a new service account-role assignment
func NewServiceAccountRole(serviceAccountID, roleID string, assignedBy *string, expiresAt *time.Time) *ServiceAccountRole {
	return &ServiceAccountRole{
		ID:               uuid.New().String(),
		ServiceAccountID: serviceAccountID,
		RoleID:           roleID,
		AssignedBy:       assignedBy,
		AssignedAt:       time.Now(),
		ExpiresAt:        expiresAt,
	}
}

// IsExpired returns true if the role assignment has expired
func (sar *ServiceAccountRole) IsExpired() bool {
	if sar.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*sar.ExpiresAt)
}

// IsActive returns true if the role assignment is active
func (sar *ServiceAccountRole) IsActive() bool {
	return !sar.IsExpired()
}
