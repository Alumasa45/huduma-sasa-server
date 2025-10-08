package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"telemed.com/huduma/internal/domain"
	"telemed.com/huduma/internal/repository/sqlc"
)

type TenantRepository interface {
	Create(ctx context.Context, tenant *domain.Tenant) error
	GetByID(ctx context.Context, id string) (*domain.Tenant, error)
	GetByName(ctx context.Context, name string) (*domain.Tenant, error)
	Update(ctx context.Context, tenant *domain.Tenant) error
	Delete(ctx context.Context, id string) error
}

type tenantRepository struct {
	queries *sqlc.Queries
	db      *pgxpool.Pool
}

func NewTenantRepository(db *pgxpool.Pool) TenantRepository {
	return &tenantRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

func (r *tenantRepository) Create(ctx context.Context, tenant *domain.Tenant) error {
	_, err := r.queries.CreateTenant(ctx, sqlc.CreateTenantParams{
		ID:        stringToUUID(tenant.ID),
		Name:      tenant.Name,
		Slug:      tenant.Slug,
		Status:    string(tenant.Status),
		CreatedAt: pgtype.Timestamptz{Time: tenant.CreatedAt, Valid: true},
		UpdatedAt: pgtype.Timestamptz{Time: tenant.UpdatedAt, Valid: true},
	})
	return err
}

func (r *tenantRepository) GetByID(ctx context.Context, id string) (*domain.Tenant, error) {
	result, err := r.queries.GetTenantByID(ctx, stringToUUID(id))
	if err != nil {
		return nil, err
	}
	return &domain.Tenant{
		ID:        uuidToString(result.ID),
		Name:      result.Name,
		Slug:      result.Slug,
		Status:    domain.TenantStatus(result.Status),
		CreatedAt: result.CreatedAt.Time,
		UpdatedAt: result.UpdatedAt.Time,
	}, nil
}

func (r *tenantRepository) GetByName(ctx context.Context, name string) (*domain.Tenant, error) {
	result, err := r.queries.GetTenantByName(ctx, name)
	if err != nil {
		return nil, err
	}
	return &domain.Tenant{
		ID:        uuidToString(result.ID),
		Name:      result.Name,
		Slug:      result.Slug,
		Status:    domain.TenantStatus(result.Status),
		CreatedAt: result.CreatedAt.Time,
		UpdatedAt: result.UpdatedAt.Time,
	}, nil
}

func (r *tenantRepository) Update(ctx context.Context, tenant *domain.Tenant) error {
	_, err := r.queries.UpdateTenant(ctx, sqlc.UpdateTenantParams{
		ID:        stringToUUID(tenant.ID),
		Name:      tenant.Name,
		Slug:      tenant.Slug,
		Status:    string(tenant.Status),
		UpdatedAt: pgtype.Timestamptz{Time: tenant.UpdatedAt, Valid: true}})
	return err
}

func (r *tenantRepository) Delete(ctx context.Context, id string) error {
	return r.queries.DeleteTenant(ctx, stringToUUID(id))
}
