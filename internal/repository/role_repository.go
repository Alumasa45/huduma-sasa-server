package repository

import (
	"context"

	"telemed.com/huduma/internal/domain"
)

// RoleRepository defines the interface for role data access
type RoleRepository interface {
	// Role CRUD
	Create(ctx context.Context, role *domain.Role) error
	GetByID(ctx context.Context, id string) (*domain.Role, error)
	GetByName(ctx context.Context, tenantID, name string) (*domain.Role, error)
	List(ctx context.Context, tenantID string) ([]*domain.Role, error)
	Update(ctx context.Context, role *domain.Role) error
	Delete(ctx context.Context, id string) error
	Count(ctx context.Context, tenantID string) (int64, error)

	// Role-Permission mapping
	AddPermissionToRole(ctx context.Context, roleID, permissionID string) error
	RemovePermissionFromRole(ctx context.Context, roleID, permissionID string) error
	RemoveAllPermissionsFromRole(ctx context.Context, roleID string) error
	GetRolePermissions(ctx context.Context, roleID string) ([]*domain.Permission, error)
	RoleHasPermission(ctx context.Context, roleID, permissionID string) (bool, error)

	// User-Role mapping
	AssignRoleToUser(ctx context.Context, userRole *domain.UserRole) error
	RemoveRoleFromUser(ctx context.Context, userID, roleID string) error
	RemoveAllRolesFromUser(ctx context.Context, userID string) error
	GetUserRoles(ctx context.Context, userID string) ([]*domain.Role, error)
	GetUserPermissions(ctx context.Context, userID string) ([]*domain.Permission, error)
	UserHasRole(ctx context.Context, userID, roleID string) (bool, error)
	UserHasPermission(ctx context.Context, userID, resource, action string) (bool, error)
	CountUserRoles(ctx context.Context, userID string) (int64, error)

	// ServiceAccount-Role mapping
	AssignRoleToServiceAccount(ctx context.Context, serviceAccountRole *domain.ServiceAccountRole) error
	RemoveRoleFromServiceAccount(ctx context.Context, serviceAccountID, roleID string) error
	RemoveAllRolesFromServiceAccount(ctx context.Context, serviceAccountID string) error
	GetServiceAccountRoles(ctx context.Context, serviceAccountID string) ([]*domain.Role, error)
	GetServiceAccountPermissions(ctx context.Context, serviceAccountID string) ([]*domain.Permission, error)
	ServiceAccountHasRole(ctx context.Context, serviceAccountID, roleID string) (bool, error)
	ServiceAccountHasPermission(ctx context.Context, serviceAccountID, resource, action string) (bool, error)
	CountServiceAccountRoles(ctx context.Context, serviceAccountID string) (int64, error)
}
