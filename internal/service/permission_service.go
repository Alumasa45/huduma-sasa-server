package service

import (
	"context"
	"fmt"

	"telemed.com/huduma/internal/domain"
	"telemed.com/huduma/internal/repository"
)

type PermissionService interface {
	// Create creates a new permission
	CreatePermission(ctx context.Context, resource, action, description string) (*domain.Permission, error)

	// GetPermission retrieves a permission by ID
	GetPermission(ctx context.Context, id string) (*domain.Permission, error)

	// GetPermissionByResourceAction retrieves a permission by resource and action
	GetPermissionByResourceAction(ctx context.Context, resource, action string) (*domain.Permission, error)

	// ListPermissions retrieves all permissions
	ListPermissions(ctx context.Context) ([]*domain.Permission, error)

	// ListPermissionsByResource retrieves permissions for a specific resource
	ListPermissionsByResource(ctx context.Context, resource string) ([]*domain.Permission, error)

	// UpdatePermission updates a permission's description
	UpdatePermission(ctx context.Context, id, description string) (*domain.Permission, error)

	// DeletePermission deletes a permission
	DeletePermission(ctx context.Context, id string) error
}

type permissionService struct {
	permissionRepo repository.PermissionRepository
	auditRepo      repository.AuditRepository
}

func NewPermissionService(
	permissionRepo repository.PermissionRepository,
	auditRepo repository.AuditRepository,
) PermissionService {
	return &permissionService{
		permissionRepo: permissionRepo,
		auditRepo:      auditRepo,
	}
}

func (s *permissionService) CreatePermission(ctx context.Context, resource, action, description string) (*domain.Permission, error) {
	// Check if permission already exists
	existing, err := s.permissionRepo.GetByResourceAction(ctx, resource, action)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("permission %s:%s already exists", resource, action)
	}

	// Create new permission
	permission := domain.NewPermission(resource, action, description)

	if err := s.permissionRepo.Create(ctx, permission); err != nil {
		return nil, fmt.Errorf("failed to create permission: %w", err)
	}

	// Audit log
	s.logAudit(ctx, "permission_created", permission.ID)

	return permission, nil
}

func (s *permissionService) GetPermission(ctx context.Context, id string) (*domain.Permission, error) {
	permission, err := s.permissionRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("permission not found")
	}
	return permission, nil
}

func (s *permissionService) GetPermissionByResourceAction(ctx context.Context, resource, action string) (*domain.Permission, error) {
	permission, err := s.permissionRepo.GetByResourceAction(ctx, resource, action)
	if err != nil {
		return nil, fmt.Errorf("permission not found")
	}
	return permission, nil
}

func (s *permissionService) ListPermissions(ctx context.Context) ([]*domain.Permission, error) {
	return s.permissionRepo.List(ctx)
}

func (s *permissionService) ListPermissionsByResource(ctx context.Context, resource string) ([]*domain.Permission, error) {
	return s.permissionRepo.ListByResource(ctx, resource)
}

func (s *permissionService) UpdatePermission(ctx context.Context, id, description string) (*domain.Permission, error) {
	// Get existing permission
	permission, err := s.permissionRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("permission not found")
	}

	// Update description
	permission.Description = description

	if err := s.permissionRepo.Update(ctx, permission); err != nil {
		return nil, fmt.Errorf("failed to update permission: %w", err)
	}

	// Audit log
	s.logAudit(ctx, "permission_updated", permission.ID)

	return permission, nil
}

func (s *permissionService) DeletePermission(ctx context.Context, id string) error {
	// Check if permission exists
	_, err := s.permissionRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("permission not found")
	}

	// Delete permission
	if err := s.permissionRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete permission: %w", err)
	}

	// Audit log
	s.logAudit(ctx, "permission_deleted", id)

	return nil
}

func (s *permissionService) logAudit(ctx context.Context, eventType, permissionID string) {
	metadata := map[string]interface{}{
		"permission_id": permissionID,
	}
	event := domain.NewAuthAuditEvent(eventType, nil, "", "", true, nil, metadata)
	s.auditRepo.CreateAuditEvent(ctx, event)
}
