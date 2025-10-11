package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"telemed.com/huduma/internal/domain"
	"telemed.com/huduma/internal/repository/sqlc"
)

type roleRepository struct {
	queries *sqlc.Queries
	db      *pgxpool.Pool
}

func NewRoleRepository(db *pgxpool.Pool) RoleRepository {
	return &roleRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

// Role CRUD

func (r *roleRepository) Create(ctx context.Context, role *domain.Role) error {
	_, err := r.queries.CreateRole(ctx, sqlc.CreateRoleParams{
		TenantID:     stringToUUID(role.TenantID),
		Name:         role.Name,
		Description:  stringToText(role.Description),
		IsSystemRole: boolToPgBool(role.IsSystemRole),
	})
	return err
}

func (r *roleRepository) GetByID(ctx context.Context, id string) (*domain.Role, error) {
	result, err := r.queries.GetRole(ctx, stringToUUID(id))
	if err != nil {
		return nil, err
	}
	return r.mapRoleToDomain(result), nil
}

func (r *roleRepository) GetByName(ctx context.Context, tenantID, name string) (*domain.Role, error) {
	result, err := r.queries.GetRoleByName(ctx, sqlc.GetRoleByNameParams{
		TenantID: stringToUUID(tenantID),
		Name:     name,
	})
	if err != nil {
		return nil, err
	}
	return r.mapRoleToDomain(result), nil
}

func (r *roleRepository) List(ctx context.Context, tenantID string) ([]*domain.Role, error) {
	results, err := r.queries.ListRoles(ctx, stringToUUID(tenantID))
	if err != nil {
		return nil, err
	}
	return r.mapRoleList(results), nil
}

func (r *roleRepository) Update(ctx context.Context, role *domain.Role) error {
	_, err := r.queries.UpdateRole(ctx, sqlc.UpdateRoleParams{
		ID:          stringToUUID(role.ID),
		Name:        role.Name,
		Description: stringToText(role.Description),
	})
	return err
}

func (r *roleRepository) Delete(ctx context.Context, id string) error {
	return r.queries.DeleteRole(ctx, stringToUUID(id))
}

func (r *roleRepository) Count(ctx context.Context, tenantID string) (int64, error) {
	return r.queries.CountRolesByTenant(ctx, stringToUUID(tenantID))
}

// Role-Permission mapping

func (r *roleRepository) AddPermissionToRole(ctx context.Context, roleID, permissionID string) error {
	_, err := r.queries.AddPermissionToRole(ctx, sqlc.AddPermissionToRoleParams{
		RoleID:       stringToUUID(roleID),
		PermissionID: stringToUUID(permissionID),
	})
	return err
}

func (r *roleRepository) RemovePermissionFromRole(ctx context.Context, roleID, permissionID string) error {
	return r.queries.RemovePermissionFromRole(ctx, sqlc.RemovePermissionFromRoleParams{
		RoleID:       stringToUUID(roleID),
		PermissionID: stringToUUID(permissionID),
	})
}

func (r *roleRepository) RemoveAllPermissionsFromRole(ctx context.Context, roleID string) error {
	return r.queries.RemoveAllPermissionsFromRole(ctx, stringToUUID(roleID))
}

func (r *roleRepository) GetRolePermissions(ctx context.Context, roleID string) ([]*domain.Permission, error) {
	results, err := r.queries.ListPermissionsByRole(ctx, stringToUUID(roleID))
	if err != nil {
		return nil, err
	}
	return r.mapPermissionList(results), nil
}

func (r *roleRepository) RoleHasPermission(ctx context.Context, roleID, permissionID string) (bool, error) {
	return r.queries.RoleHasPermission(ctx, sqlc.RoleHasPermissionParams{
		RoleID:       stringToUUID(roleID),
		PermissionID: stringToUUID(permissionID),
	})
}

// User-Role mapping

func (r *roleRepository) AssignRoleToUser(ctx context.Context, userRole *domain.UserRole) error {
	_, err := r.queries.AssignRoleToUser(ctx, sqlc.AssignRoleToUserParams{
		UserID:     stringToUUID(userRole.UserID),
		RoleID:     stringToUUID(userRole.RoleID),
		AssignedBy: uuidPtrFromStringPtr(userRole.AssignedBy),
		ExpiresAt:  toTimestamptz(userRole.ExpiresAt),
	})
	return err
}

func (r *roleRepository) RemoveRoleFromUser(ctx context.Context, userID, roleID string) error {
	return r.queries.RemoveRoleFromUser(ctx, sqlc.RemoveRoleFromUserParams{
		UserID: stringToUUID(userID),
		RoleID: stringToUUID(roleID),
	})
}

func (r *roleRepository) RemoveAllRolesFromUser(ctx context.Context, userID string) error {
	return r.queries.RemoveAllRolesFromUser(ctx, stringToUUID(userID))
}

func (r *roleRepository) GetUserRoles(ctx context.Context, userID string) ([]*domain.Role, error) {
	results, err := r.queries.ListRolesByUser(ctx, stringToUUID(userID))
	if err != nil {
		return nil, err
	}
	return r.mapRoleList(results), nil
}

func (r *roleRepository) GetUserPermissions(ctx context.Context, userID string) ([]*domain.Permission, error) {
	results, err := r.queries.ListUserPermissions(ctx, stringToUUID(userID))
	if err != nil {
		return nil, err
	}
	return r.mapPermissionList(results), nil
}

func (r *roleRepository) UserHasRole(ctx context.Context, userID, roleID string) (bool, error) {
	return r.queries.UserHasRole(ctx, sqlc.UserHasRoleParams{
		UserID: stringToUUID(userID),
		RoleID: stringToUUID(roleID),
	})
}

func (r *roleRepository) UserHasPermission(ctx context.Context, userID, resource, action string) (bool, error) {
	return r.queries.UserHasPermission(ctx, sqlc.UserHasPermissionParams{
		UserID:   stringToUUID(userID),
		Resource: resource,
		Action:   action,
	})
}

func (r *roleRepository) CountUserRoles(ctx context.Context, userID string) (int64, error) {
	return r.queries.CountRolesByUser(ctx, stringToUUID(userID))
}

// ServiceAccount-Role mapping

func (r *roleRepository) AssignRoleToServiceAccount(ctx context.Context, serviceAccountRole *domain.ServiceAccountRole) error {
	_, err := r.queries.AssignRoleToServiceAccount(ctx, sqlc.AssignRoleToServiceAccountParams{
		ServiceAccountID: stringToUUID(serviceAccountRole.ServiceAccountID),
		RoleID:           stringToUUID(serviceAccountRole.RoleID),
		AssignedBy:       uuidPtrFromStringPtr(serviceAccountRole.AssignedBy),
		ExpiresAt:        toTimestamptz(serviceAccountRole.ExpiresAt),
	})
	return err
}

func (r *roleRepository) RemoveRoleFromServiceAccount(ctx context.Context, serviceAccountID, roleID string) error {
	return r.queries.RemoveRoleFromServiceAccount(ctx, sqlc.RemoveRoleFromServiceAccountParams{
		ServiceAccountID: stringToUUID(serviceAccountID),
		RoleID:           stringToUUID(roleID),
	})
}

func (r *roleRepository) RemoveAllRolesFromServiceAccount(ctx context.Context, serviceAccountID string) error {
	return r.queries.RemoveAllRolesFromServiceAccount(ctx, stringToUUID(serviceAccountID))
}

func (r *roleRepository) GetServiceAccountRoles(ctx context.Context, serviceAccountID string) ([]*domain.Role, error) {
	results, err := r.queries.ListRolesByServiceAccount(ctx, stringToUUID(serviceAccountID))
	if err != nil {
		return nil, err
	}
	return r.mapRoleList(results), nil
}

func (r *roleRepository) GetServiceAccountPermissions(ctx context.Context, serviceAccountID string) ([]*domain.Permission, error) {
	results, err := r.queries.ListServiceAccountPermissions(ctx, stringToUUID(serviceAccountID))
	if err != nil {
		return nil, err
	}
	return r.mapPermissionList(results), nil
}

func (r *roleRepository) ServiceAccountHasRole(ctx context.Context, serviceAccountID, roleID string) (bool, error) {
	return r.queries.ServiceAccountHasRole(ctx, sqlc.ServiceAccountHasRoleParams{
		ServiceAccountID: stringToUUID(serviceAccountID),
		RoleID:           stringToUUID(roleID),
	})
}

func (r *roleRepository) ServiceAccountHasPermission(ctx context.Context, serviceAccountID, resource, action string) (bool, error) {
	return r.queries.ServiceAccountHasPermission(ctx, sqlc.ServiceAccountHasPermissionParams{
		ServiceAccountID: stringToUUID(serviceAccountID),
		Resource:         resource,
		Action:           action,
	})
}

func (r *roleRepository) CountServiceAccountRoles(ctx context.Context, serviceAccountID string) (int64, error) {
	return r.queries.CountRolesByServiceAccount(ctx, stringToUUID(serviceAccountID))
}

// Mapping functions

func (r *roleRepository) mapRoleToDomain(role sqlc.Role) *domain.Role {
	return &domain.Role{
		ID:           uuidToString(role.ID),
		TenantID:     uuidToString(role.TenantID),
		Name:         role.Name,
		Description:  textToString(role.Description),
		IsSystemRole: boolToBool(role.IsSystemRole),
		CreatedAt:    role.CreatedAt.Time,
		UpdatedAt:    role.UpdatedAt.Time,
	}
}

func (r *roleRepository) mapRoleList(results []sqlc.Role) []*domain.Role {
	roles := make([]*domain.Role, len(results))
	for i, result := range results {
		roles[i] = r.mapRoleToDomain(result)
	}
	return roles
}

func (r *roleRepository) mapPermissionToDomain(p sqlc.Permission) *domain.Permission {
	return &domain.Permission{
		ID:          uuidToString(p.ID),
		Resource:    p.Resource,
		Action:      p.Action,
		Description: textToString(p.Description),
		CreatedAt:   p.CreatedAt.Time,
	}
}

func (r *roleRepository) mapPermissionList(results []sqlc.Permission) []*domain.Permission {
	permissions := make([]*domain.Permission, len(results))
	for i, result := range results {
		permissions[i] = r.mapPermissionToDomain(result)
	}
	return permissions
}
