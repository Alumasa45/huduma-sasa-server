package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"telemed.com/huduma/internal/domain"
	"telemed.com/huduma/internal/repository/sqlc"
)

type serviceAccountRepository struct {
	queries *sqlc.Queries
	db      *pgxpool.Pool
}

func NewServiceAccountRepository(db *pgxpool.Pool) ServiceAccountRepository {
	return &serviceAccountRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

func (r *serviceAccountRepository) Create(ctx context.Context, serviceAccount *domain.ServiceAccount) error {
	_, err := r.queries.CreateServiceAccount(ctx, sqlc.CreateServiceAccountParams{
		Name:        serviceAccount.Name,
		Description: stringToText(serviceAccount.Description),
		TenantID:    stringToUUID(serviceAccount.TenantID),
		CreatedBy:   uuidPtrFromStringPtr(serviceAccount.CreatedBy),
	})
	return err
}

func (r *serviceAccountRepository) GetByID(ctx context.Context, id string) (*domain.ServiceAccount, error) {
	result, err := r.queries.GetServiceAccount(ctx, stringToUUID(id))
	if err != nil {
		return nil, err
	}
	return r.mapToDomain(result), nil
}

func (r *serviceAccountRepository) GetByName(ctx context.Context, tenantID, name string) (*domain.ServiceAccount, error) {
	result, err := r.queries.GetServiceAccountByName(ctx, sqlc.GetServiceAccountByNameParams{
		TenantID: stringToUUID(tenantID),
		Name:     name,
	})
	if err != nil {
		return nil, err
	}
	return r.mapToDomain(result), nil
}

func (r *serviceAccountRepository) List(ctx context.Context, tenantID string) ([]*domain.ServiceAccount, error) {
	results, err := r.queries.ListServiceAccounts(ctx, stringToUUID(tenantID))
	if err != nil {
		return nil, err
	}
	return r.mapToDomainList(results), nil
}

func (r *serviceAccountRepository) ListActive(ctx context.Context, tenantID string) ([]*domain.ServiceAccount, error) {
	results, err := r.queries.ListActiveServiceAccounts(ctx, stringToUUID(tenantID))
	if err != nil {
		return nil, err
	}
	return r.mapToDomainList(results), nil
}

func (r *serviceAccountRepository) Update(ctx context.Context, serviceAccount *domain.ServiceAccount) error {
	_, err := r.queries.UpdateServiceAccount(ctx, sqlc.UpdateServiceAccountParams{
		ID:          stringToUUID(serviceAccount.ID),
		Name:        serviceAccount.Name,
		Description: stringToText(serviceAccount.Description),
	})
	return err
}

func (r *serviceAccountRepository) Activate(ctx context.Context, id string) error {
	return r.queries.ActivateServiceAccount(ctx, stringToUUID(id))
}

func (r *serviceAccountRepository) Deactivate(ctx context.Context, id string) error {
	return r.queries.DeactivateServiceAccount(ctx, stringToUUID(id))
}

func (r *serviceAccountRepository) Delete(ctx context.Context, id string) error {
	return r.queries.DeleteServiceAccount(ctx, stringToUUID(id))
}

func (r *serviceAccountRepository) Count(ctx context.Context, tenantID string) (int64, error) {
	return r.queries.CountServiceAccountsByTenant(ctx, stringToUUID(tenantID))
}

// Mapping functions

func (r *serviceAccountRepository) mapToDomain(sa sqlc.ServiceAccount) *domain.ServiceAccount {
	return &domain.ServiceAccount{
		ID:          uuidToString(sa.ID),
		Name:        sa.Name,
		Description: textToString(sa.Description),
		TenantID:    uuidToString(sa.TenantID),
		IsActive:    boolToBool(sa.IsActive),
		CreatedBy:   stringPtrFromUUIDPtr(sa.CreatedBy),
		CreatedAt:   sa.CreatedAt.Time,
		UpdatedAt:   sa.UpdatedAt.Time,
	}
}

func (r *serviceAccountRepository) mapToDomainList(results []sqlc.ServiceAccount) []*domain.ServiceAccount {
	accounts := make([]*domain.ServiceAccount, len(results))
	for i, result := range results {
		accounts[i] = r.mapToDomain(result)
	}
	return accounts
}
