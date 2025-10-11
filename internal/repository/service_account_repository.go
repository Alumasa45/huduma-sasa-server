package repository

import (
	"context"

	"telemed.com/huduma/internal/domain"
)

// ServiceAccountRepository defines the interface for service account data access
type ServiceAccountRepository interface {
	// Create creates a new service account
	Create(ctx context.Context, serviceAccount *domain.ServiceAccount) error

	// GetByID retrieves a service account by its ID
	GetByID(ctx context.Context, id string) (*domain.ServiceAccount, error)

	// GetByName retrieves a service account by tenant and name
	GetByName(ctx context.Context, tenantID, name string) (*domain.ServiceAccount, error)

	// List retrieves all service accounts for a tenant
	List(ctx context.Context, tenantID string) ([]*domain.ServiceAccount, error)

	// ListActive retrieves all active service accounts for a tenant
	ListActive(ctx context.Context, tenantID string) ([]*domain.ServiceAccount, error)

	// Update updates an existing service account
	Update(ctx context.Context, serviceAccount *domain.ServiceAccount) error

	// Activate activates a service account
	Activate(ctx context.Context, id string) error

	// Deactivate deactivates a service account
	Deactivate(ctx context.Context, id string) error

	// Delete deletes a service account by its ID
	Delete(ctx context.Context, id string) error

	// Count returns the total number of service accounts for a tenant
	Count(ctx context.Context, tenantID string) (int64, error)
}
