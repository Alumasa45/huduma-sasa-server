package service

import (
	"context"
	"fmt"

	"telemed.com/huduma/internal/domain"
	"telemed.com/huduma/internal/repository"
)

type RoleService interface {
	// Role CRUD
	CreateRole(ctx context.Context, tenantID, name, description string, isSystemRole bool) (*domain.Role, error)
	GetRole(ctx context.Context, id string) (*domain.Role, error)
	GetRoleByName(ctx context.Context, tenantID, name string) (*domain.Role, error)
	ListRoles(ctx context.Context, tenantID string) ([]*domain.Role, error)
	UpdateRole(ctx context.Context, id, name, description string) (*domain.Role, error)
	DeleteRole(ctx context.Context, id string) error

	// Role-Permission management
	AddPermissionToRole(ctx context.Context, roleID, permissionID string) error
	RemovePermissionFromRole(ctx context.Context, roleID, permissionID string) error
	GetRolePermissions(ctx context.Context, roleID string) ([]*domain.Permission, error)

	// User-Role assignment
	AssignRoleToUser(ctx context.Context, userID, roleID, assignedBy string) error
	RemoveRoleFromUser(ctx context.Context, userID, roleID string) error
	GetUserRoles(ctx context.Context, userID string) ([]*domain.Role, error)
	GetUserPermissions(ctx context.Context, userID string) ([]*domain.Permission, error)
	UserHasPermission(ctx context.Context, userID, resource, action string) (bool, error)

	// ServiceAccount-Role assignment
	AssignRoleToServiceAccount(ctx context.Context, serviceAccountID, roleID, assignedBy string) error
	RemoveRoleFromServiceAccount(ctx context.Context, serviceAccountID, roleID string) error
	GetServiceAccountRoles(ctx context.Context, serviceAccountID string) ([]*domain.Role, error)
	GetServiceAccountPermissions(ctx context.Context, serviceAccountID string) ([]*domain.Permission, error)
	ServiceAccountHasPermission(ctx context.Context, serviceAccountID, resource, action string) (bool, error)
}

type roleService struct {
	roleRepo  repository.RoleRepository
	permRepo  repository.PermissionRepository
	auditRepo repository.AuditRepository
}

func NewRoleService(
	roleRepo repository.RoleRepository,
	permRepo repository.PermissionRepository,
	auditRepo repository.AuditRepository,
) RoleService {
	return &roleService{
		roleRepo:  roleRepo,
		permRepo:  permRepo,
		auditRepo: auditRepo,
	}
}

// Role CRUD

func (s *roleService) CreateRole(ctx context.Context, tenantID, name, description string, isSystemRole bool) (*domain.Role, error) {
	// Check if role with same name exists in tenant
	existing, err := s.roleRepo.GetByName(ctx, tenantID, name)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("role with name '%s' already exists in this tenant", name)
	}

	// Create role
	role := domain.NewRole(tenantID, name, description, isSystemRole)

	if err := s.roleRepo.Create(ctx, role); err != nil {
		return nil, fmt.Errorf("failed to create role: %w", err)
	}

	// Audit log
	s.logAudit(ctx, "role_created", role.ID)

	return role, nil
}

func (s *roleService) GetRole(ctx context.Context, id string) (*domain.Role, error) {
	role, err := s.roleRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("role not found")
	}
	return role, nil
}

func (s *roleService) GetRoleByName(ctx context.Context, tenantID, name string) (*domain.Role, error) {
	role, err := s.roleRepo.GetByName(ctx, tenantID, name)
	if err != nil {
		return nil, fmt.Errorf("role not found")
	}
	return role, nil
}

func (s *roleService) ListRoles(ctx context.Context, tenantID string) ([]*domain.Role, error) {
	return s.roleRepo.List(ctx, tenantID)
}

func (s *roleService) UpdateRole(ctx context.Context, id, name, description string) (*domain.Role, error) {
	// Get existing role
	role, err := s.roleRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("role not found")
	}

	// Check if it can be modified
	if !role.CanModify() {
		return nil, fmt.Errorf("cannot modify system role")
	}

	// Update fields
	role.Name = name
	role.Description = description

	if err := s.roleRepo.Update(ctx, role); err != nil {
		return nil, fmt.Errorf("failed to update role: %w", err)
	}

	// Audit log
	s.logAudit(ctx, "role_updated", role.ID)

	return role, nil
}

func (s *roleService) DeleteRole(ctx context.Context, id string) error {
	// Get role
	role, err := s.roleRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("role not found")
	}

	// Check if it can be deleted
	if !role.CanDelete() {
		return fmt.Errorf("cannot delete system role")
	}

	// Check if any users have this role
	userCount, err := s.roleRepo.CountUserRoles(ctx, id)
	if err == nil && userCount > 0 {
		return fmt.Errorf("cannot delete role: %d users currently assigned", userCount)
	}

	// Check if any service accounts have this role
	saCount, err := s.roleRepo.CountServiceAccountRoles(ctx, id)
	if err == nil && saCount > 0 {
		return fmt.Errorf("cannot delete role: %d service accounts currently assigned", saCount)
	}

	// Delete role (cascades to role_permissions)
	if err := s.roleRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete role: %w", err)
	}

	// Audit log
	s.logAudit(ctx, "role_deleted", id)

	return nil
}

// Role-Permission management

func (s *roleService) AddPermissionToRole(ctx context.Context, roleID, permissionID string) error {
	// Verify role exists
	_, err := s.roleRepo.GetByID(ctx, roleID)
	if err != nil {
		return fmt.Errorf("role not found")
	}

	// Verify permission exists
	_, err = s.permRepo.GetByID(ctx, permissionID)
	if err != nil {
		return fmt.Errorf("permission not found")
	}

	// Check if already assigned
	hasPermission, err := s.roleRepo.RoleHasPermission(ctx, roleID, permissionID)
	if err == nil && hasPermission {
		return fmt.Errorf("role already has this permission")
	}

	// Add permission to role
	if err := s.roleRepo.AddPermissionToRole(ctx, roleID, permissionID); err != nil {
		return fmt.Errorf("failed to add permission to role: %w", err)
	}

	// Audit log
	s.logAudit(ctx, "permission_added_to_role", roleID)

	return nil
}

func (s *roleService) RemovePermissionFromRole(ctx context.Context, roleID, permissionID string) error {
	// Verify role exists
	_, err := s.roleRepo.GetByID(ctx, roleID)
	if err != nil {
		return fmt.Errorf("role not found")
	}

	// Remove permission from role
	if err := s.roleRepo.RemovePermissionFromRole(ctx, roleID, permissionID); err != nil {
		return fmt.Errorf("failed to remove permission from role: %w", err)
	}

	// Audit log
	s.logAudit(ctx, "permission_removed_from_role", roleID)

	return nil
}

func (s *roleService) GetRolePermissions(ctx context.Context, roleID string) ([]*domain.Permission, error) {
	return s.roleRepo.GetRolePermissions(ctx, roleID)
}

// User-Role assignment

func (s *roleService) AssignRoleToUser(ctx context.Context, userID, roleID, assignedBy string) error {
	// Verify role exists
	role, err := s.roleRepo.GetByID(ctx, roleID)
	if err != nil {
		return fmt.Errorf("role not found")
	}

	// Check if user already has this role
	hasRole, err := s.roleRepo.UserHasRole(ctx, userID, roleID)
	if err == nil && hasRole {
		return fmt.Errorf("user already has this role")
	}

	// Create user-role assignment
	userRole := domain.NewUserRole(userID, roleID, &assignedBy, nil)

	if err := s.roleRepo.AssignRoleToUser(ctx, userRole); err != nil {
		return fmt.Errorf("failed to assign role to user: %w", err)
	}

	// Audit log
	metadata := map[string]interface{}{
		"user_id":   userID,
		"role_id":   roleID,
		"role_name": role.Name,
	}
	event := domain.NewAuthAuditEvent("role_assigned_to_user", &userID, "", "", true, nil, metadata)
	s.auditRepo.CreateAuditEvent(ctx, event)

	return nil
}

func (s *roleService) RemoveRoleFromUser(ctx context.Context, userID, roleID string) error {
	if err := s.roleRepo.RemoveRoleFromUser(ctx, userID, roleID); err != nil {
		return fmt.Errorf("failed to remove role from user: %w", err)
	}

	// Audit log
	metadata := map[string]interface{}{
		"user_id": userID,
		"role_id": roleID,
	}
	event := domain.NewAuthAuditEvent("role_removed_from_user", &userID, "", "", true, nil, metadata)
	s.auditRepo.CreateAuditEvent(ctx, event)

	return nil
}

func (s *roleService) GetUserRoles(ctx context.Context, userID string) ([]*domain.Role, error) {
	return s.roleRepo.GetUserRoles(ctx, userID)
}

func (s *roleService) GetUserPermissions(ctx context.Context, userID string) ([]*domain.Permission, error) {
	return s.roleRepo.GetUserPermissions(ctx, userID)
}

func (s *roleService) UserHasPermission(ctx context.Context, userID, resource, action string) (bool, error) {
	return s.roleRepo.UserHasPermission(ctx, userID, resource, action)
}

// ServiceAccount-Role assignment

func (s *roleService) AssignRoleToServiceAccount(ctx context.Context, serviceAccountID, roleID, assignedBy string) error {
	// Verify role exists
	role, err := s.roleRepo.GetByID(ctx, roleID)
	if err != nil {
		return fmt.Errorf("role not found")
	}

	// Check if service account already has this role
	hasRole, err := s.roleRepo.ServiceAccountHasRole(ctx, serviceAccountID, roleID)
	if err == nil && hasRole {
		return fmt.Errorf("service account already has this role")
	}

	// Create service account-role assignment
	serviceAccountRole := domain.NewServiceAccountRole(serviceAccountID, roleID, &assignedBy, nil)

	if err := s.roleRepo.AssignRoleToServiceAccount(ctx, serviceAccountRole); err != nil {
		return fmt.Errorf("failed to assign role to service account: %w", err)
	}

	// Audit log
	metadata := map[string]interface{}{
		"service_account_id": serviceAccountID,
		"role_id":            roleID,
		"role_name":          role.Name,
	}
	event := domain.NewAuthAuditEvent("role_assigned_to_service_account", nil, "", "", true, nil, metadata)
	s.auditRepo.CreateAuditEvent(ctx, event)

	return nil
}

func (s *roleService) RemoveRoleFromServiceAccount(ctx context.Context, serviceAccountID, roleID string) error {
	if err := s.roleRepo.RemoveRoleFromServiceAccount(ctx, serviceAccountID, roleID); err != nil {
		return fmt.Errorf("failed to remove role from service account: %w", err)
	}

	// Audit log
	metadata := map[string]interface{}{
		"service_account_id": serviceAccountID,
		"role_id":            roleID,
	}
	event := domain.NewAuthAuditEvent("role_removed_from_service_account", nil, "", "", true, nil, metadata)
	s.auditRepo.CreateAuditEvent(ctx, event)

	return nil
}

func (s *roleService) GetServiceAccountRoles(ctx context.Context, serviceAccountID string) ([]*domain.Role, error) {
	return s.roleRepo.GetServiceAccountRoles(ctx, serviceAccountID)
}

func (s *roleService) GetServiceAccountPermissions(ctx context.Context, serviceAccountID string) ([]*domain.Permission, error) {
	return s.roleRepo.GetServiceAccountPermissions(ctx, serviceAccountID)
}

func (s *roleService) ServiceAccountHasPermission(ctx context.Context, serviceAccountID, resource, action string) (bool, error) {
	return s.roleRepo.ServiceAccountHasPermission(ctx, serviceAccountID, resource, action)
}

func (s *roleService) logAudit(ctx context.Context, eventType, roleID string) {
	metadata := map[string]interface{}{
		"role_id": roleID,
	}
	event := domain.NewAuthAuditEvent(eventType, nil, "", "", true, nil, metadata)
	s.auditRepo.CreateAuditEvent(ctx, event)
}
