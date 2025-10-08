package service

import (
	"context"
	"errors"

	"telemed.com/huduma/internal/domain"
	"telemed.com/huduma/internal/repository"
)

var (
	ErrTenantAlreadyExists = errors.New("tenant with this name or slug already exists")
	ErrTenantNotFound      = errors.New("tenant not found")
	ErrTenantInactive      = errors.New("tenant is not active")
)

type TenantService struct {
	repo repository.TenantRepository
}

func NewTenantService(repo repository.TenantRepository) *TenantService {
	return &TenantService{
		repo: repo,
	}
}

func (s *TenantService) CreateTenant(ctx context.Context, name, slug string) (*domain.Tenant, error) {
	// Check if tenant with same name or slug already exists
	existingByName, err := s.repo.GetByName(ctx, name)
	if err == nil && existingByName != nil {
		return nil, ErrTenantAlreadyExists
	}

	// Create new tenant
	tenant := domain.NewTenant(name, slug)

	// Save tenant to repository
	if err := s.repo.Create(ctx, tenant); err != nil {
		return nil, err
	}

	return tenant, nil
}

func (s *TenantService) GetTenant(ctx context.Context, id string) (*domain.Tenant, error) {
	tenant, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if tenant == nil {
		return nil, ErrTenantNotFound
	}
	return tenant, nil
}

func (s *TenantService) GetTenantByName(ctx context.Context, name string) (*domain.Tenant, error) {
	tenant, err := s.repo.GetByName(ctx, name)
	if err != nil {
		return nil, err
	}
	if tenant == nil {
		return nil, ErrTenantNotFound
	}
	return tenant, nil
}

func (s *TenantService) UpdateTenant(ctx context.Context, tenant *domain.Tenant) error {
	// Check if tenant exists
	existing, err := s.repo.GetByID(ctx, tenant.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrTenantNotFound
	}

	return s.repo.Update(ctx, tenant)
}

func (s *TenantService) ActivateTenant(ctx context.Context, id string) error {
	tenant, err := s.GetTenant(ctx, id)
	if err != nil {
		return err
	}

	tenant.Activate()
	return s.repo.Update(ctx, tenant)
}

func (s *TenantService) SuspendTenant(ctx context.Context, id string) error {
	tenant, err := s.GetTenant(ctx, id)
	if err != nil {
		return err
	}

	tenant.Suspend()
	return s.repo.Update(ctx, tenant)
}

func (s *TenantService) DeactivateTenant(ctx context.Context, id string) error {
	tenant, err := s.GetTenant(ctx, id)
	if err != nil {
		return err
	}

	tenant.Deactivate()
	return s.repo.Update(ctx, tenant)
}

func (s *TenantService) DeleteTenant(ctx context.Context, id string) error {
	// Check if tenant exists
	_, err := s.GetTenant(ctx, id)
	if err != nil {
		return err
	}

	return s.repo.Delete(ctx, id)
}

func (s *TenantService) ValidateTenantActive(ctx context.Context, tenantID string) error {
	tenant, err := s.GetTenant(ctx, tenantID)
	if err != nil {
		return err
	}

	if !tenant.IsActive() {
		return ErrTenantInactive
	}

	return nil
}
