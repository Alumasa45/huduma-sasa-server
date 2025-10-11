package service

import (
	"context"
	"fmt"

	"telemed.com/huduma/internal/domain"
	"telemed.com/huduma/internal/repository"
)

type ServiceAccountService interface {
	// CreateServiceAccount creates a new service account
	CreateServiceAccount(ctx context.Context, name, description, tenantID string, createdBy *string) (*domain.ServiceAccount, error)

	// GetServiceAccount retrieves a service account by ID
	GetServiceAccount(ctx context.Context, id string) (*domain.ServiceAccount, error)

	// GetServiceAccountByName retrieves a service account by name within a tenant
	GetServiceAccountByName(ctx context.Context, tenantID, name string) (*domain.ServiceAccount, error)

	// ListServiceAccounts lists all service accounts for a tenant
	ListServiceAccounts(ctx context.Context, tenantID string) ([]*domain.ServiceAccount, error)

	// ListActiveServiceAccounts lists active service accounts for a tenant
	ListActiveServiceAccounts(ctx context.Context, tenantID string) ([]*domain.ServiceAccount, error)

	// UpdateServiceAccount updates a service account
	UpdateServiceAccount(ctx context.Context, id, name, description string) (*domain.ServiceAccount, error)

	// ActivateServiceAccount activates a service account
	ActivateServiceAccount(ctx context.Context, id string) error

	// DeactivateServiceAccount deactivates a service account
	DeactivateServiceAccount(ctx context.Context, id string) error

	// DeleteServiceAccount deletes a service account
	DeleteServiceAccount(ctx context.Context, id string) error

	// CreateAPIKeyForServiceAccount creates an API key for a service account
	CreateAPIKeyForServiceAccount(ctx context.Context, serviceAccountID, name, description string, expiresInDays *int) (*domain.APIKeyResponse, error)

	// ListAPIKeys lists all API keys for a service account
	ListAPIKeys(ctx context.Context, serviceAccountID string) ([]*domain.APIKey, error)

	// RevokeAPIKey revokes an API key
	RevokeAPIKey(ctx context.Context, serviceAccountID, keyID string) error
}

type serviceAccountService struct {
	serviceAccountRepo repository.ServiceAccountRepository
	apiKeyService      APIKeyService
	auditRepo          repository.AuditRepository
}

func NewServiceAccountService(
	serviceAccountRepo repository.ServiceAccountRepository,
	apiKeyService APIKeyService,
	auditRepo repository.AuditRepository,
) ServiceAccountService {
	return &serviceAccountService{
		serviceAccountRepo: serviceAccountRepo,
		apiKeyService:      apiKeyService,
		auditRepo:          auditRepo,
	}
}

func (s *serviceAccountService) CreateServiceAccount(ctx context.Context, name, description, tenantID string, createdBy *string) (*domain.ServiceAccount, error) {
	// Check if service account with same name exists in tenant
	existing, err := s.serviceAccountRepo.GetByName(ctx, tenantID, name)
	if err == nil && existing != nil {
		return nil, fmt.Errorf("service account with name '%s' already exists in this tenant", name)
	}

	// Create service account
	serviceAccount := domain.NewServiceAccount(name, description, tenantID, createdBy)

	if err := s.serviceAccountRepo.Create(ctx, serviceAccount); err != nil {
		return nil, fmt.Errorf("failed to create service account: %w", err)
	}

	// Audit log
	s.logAudit(ctx, "service_account_created", serviceAccount.ID)

	return serviceAccount, nil
}

func (s *serviceAccountService) GetServiceAccount(ctx context.Context, id string) (*domain.ServiceAccount, error) {
	serviceAccount, err := s.serviceAccountRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service account not found")
	}
	return serviceAccount, nil
}

func (s *serviceAccountService) GetServiceAccountByName(ctx context.Context, tenantID, name string) (*domain.ServiceAccount, error) {
	serviceAccount, err := s.serviceAccountRepo.GetByName(ctx, tenantID, name)
	if err != nil {
		return nil, fmt.Errorf("service account not found")
	}
	return serviceAccount, nil
}

func (s *serviceAccountService) ListServiceAccounts(ctx context.Context, tenantID string) ([]*domain.ServiceAccount, error) {
	return s.serviceAccountRepo.List(ctx, tenantID)
}

func (s *serviceAccountService) ListActiveServiceAccounts(ctx context.Context, tenantID string) ([]*domain.ServiceAccount, error) {
	return s.serviceAccountRepo.ListActive(ctx, tenantID)
}

func (s *serviceAccountService) UpdateServiceAccount(ctx context.Context, id, name, description string) (*domain.ServiceAccount, error) {
	// Get existing service account
	serviceAccount, err := s.serviceAccountRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("service account not found")
	}

	// Update fields
	serviceAccount.Update(name, description)

	if err := s.serviceAccountRepo.Update(ctx, serviceAccount); err != nil {
		return nil, fmt.Errorf("failed to update service account: %w", err)
	}

	// Audit log
	s.logAudit(ctx, "service_account_updated", serviceAccount.ID)

	return serviceAccount, nil
}

func (s *serviceAccountService) ActivateServiceAccount(ctx context.Context, id string) error {
	// Check if exists
	_, err := s.serviceAccountRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("service account not found")
	}

	if err := s.serviceAccountRepo.Activate(ctx, id); err != nil {
		return fmt.Errorf("failed to activate service account: %w", err)
	}

	// Audit log
	s.logAudit(ctx, "service_account_activated", id)

	return nil
}

func (s *serviceAccountService) DeactivateServiceAccount(ctx context.Context, id string) error {
	// Check if exists
	_, err := s.serviceAccountRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("service account not found")
	}

	if err := s.serviceAccountRepo.Deactivate(ctx, id); err != nil {
		return fmt.Errorf("failed to deactivate service account: %w", err)
	}

	// Revoke all API keys
	s.apiKeyService.RevokeAllAPIKeys(ctx, id)

	// Audit log
	s.logAudit(ctx, "service_account_deactivated", id)

	return nil
}

func (s *serviceAccountService) DeleteServiceAccount(ctx context.Context, id string) error {
	// Check if exists
	_, err := s.serviceAccountRepo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("service account not found")
	}

	// Delete service account (cascades to API keys)
	if err := s.serviceAccountRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete service account: %w", err)
	}

	// Audit log
	s.logAudit(ctx, "service_account_deleted", id)

	return nil
}

func (s *serviceAccountService) CreateAPIKeyForServiceAccount(ctx context.Context, serviceAccountID, name, description string, expiresInDays *int) (*domain.APIKeyResponse, error) {
	// Verify service account exists and is active
	serviceAccount, err := s.serviceAccountRepo.GetByID(ctx, serviceAccountID)
	if err != nil {
		return nil, fmt.Errorf("service account not found")
	}

	if !serviceAccount.IsActive {
		return nil, fmt.Errorf("cannot create API key for inactive service account")
	}

	// Create API key using API key service
	return s.apiKeyService.CreateAPIKey(ctx, serviceAccountID, name, description, expiresInDays)
}

func (s *serviceAccountService) ListAPIKeys(ctx context.Context, serviceAccountID string) ([]*domain.APIKey, error) {
	// Verify service account exists
	_, err := s.serviceAccountRepo.GetByID(ctx, serviceAccountID)
	if err != nil {
		return nil, fmt.Errorf("service account not found")
	}

	return s.apiKeyService.ListAPIKeys(ctx, serviceAccountID)
}

func (s *serviceAccountService) RevokeAPIKey(ctx context.Context, serviceAccountID, keyID string) error {
	// Verify service account exists
	_, err := s.serviceAccountRepo.GetByID(ctx, serviceAccountID)
	if err != nil {
		return fmt.Errorf("service account not found")
	}

	return s.apiKeyService.RevokeAPIKey(ctx, serviceAccountID, keyID)
}

func (s *serviceAccountService) logAudit(ctx context.Context, eventType, serviceAccountID string) {
	metadata := map[string]interface{}{
		"service_account_id": serviceAccountID,
	}
	event := domain.NewAuthAuditEvent(eventType, nil, "", "", true, nil, metadata)
	s.auditRepo.CreateAuditEvent(ctx, event)
}
