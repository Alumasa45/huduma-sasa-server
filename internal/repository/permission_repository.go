package repository

import (
	"context"

	"telemed.com/huduma/internal/domain"
)

// PermissionRepository defines the interface for permission data access
type PermissionRepository interface {
	// Create creates a new permission
	Create(ctx context.Context, permission *domain.Permission) error

	// GetByID retrieves a permission by its ID
	GetByID(ctx context.Context, id string) (*domain.Permission, error)

	// GetByResourceAction retrieves a permission by resource and action
	GetByResourceAction(ctx context.Context, resource, action string) (*domain.Permission, error)

	// List retrieves all permissions
	List(ctx context.Context) ([]*domain.Permission, error)

	// ListByResource retrieves all permissions for a specific resource
	ListByResource(ctx context.Context, resource string) ([]*domain.Permission, error)

	// Update updates an existing permission
	Update(ctx context.Context, permission *domain.Permission) error

	// Delete deletes a permission by its ID
	Delete(ctx context.Context, id string) error

	// Count returns the total number of permissions
	Count(ctx context.Context) (int64, error)
}
