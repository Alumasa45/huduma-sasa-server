package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"telemed.com/huduma/internal/domain"
	"telemed.com/huduma/internal/repository/sqlc"
)

type permissionRepository struct {
	queries *sqlc.Queries
	db      *pgxpool.Pool
}

func NewPermissionRepository(db *pgxpool.Pool) PermissionRepository {
	return &permissionRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

func (r *permissionRepository) Create(ctx context.Context, permission *domain.Permission) error {
	_, err := r.queries.CreatePermission(ctx, sqlc.CreatePermissionParams{
		Resource:    permission.Resource,
		Action:      permission.Action,
		Description: stringToText(permission.Description),
	})
	return err
}

func (r *permissionRepository) GetByID(ctx context.Context, id string) (*domain.Permission, error) {
	result, err := r.queries.GetPermission(ctx, stringToUUID(id))
	if err != nil {
		return nil, err
	}
	return r.mapToDomain(result), nil
}

func (r *permissionRepository) GetByResourceAction(ctx context.Context, resource, action string) (*domain.Permission, error) {
	result, err := r.queries.GetPermissionByResourceAction(ctx, sqlc.GetPermissionByResourceActionParams{
		Resource: resource,
		Action:   action,
	})
	if err != nil {
		return nil, err
	}
	return r.mapToDomain(result), nil
}

func (r *permissionRepository) List(ctx context.Context) ([]*domain.Permission, error) {
	results, err := r.queries.ListPermissions(ctx)
	if err != nil {
		return nil, err
	}
	return r.mapToDomainList(results), nil
}

func (r *permissionRepository) ListByResource(ctx context.Context, resource string) ([]*domain.Permission, error) {
	results, err := r.queries.ListPermissionsByResource(ctx, resource)
	if err != nil {
		return nil, err
	}
	return r.mapToDomainList(results), nil
}

func (r *permissionRepository) Update(ctx context.Context, permission *domain.Permission) error {
	_, err := r.queries.UpdatePermission(ctx, sqlc.UpdatePermissionParams{
		ID:          stringToUUID(permission.ID),
		Description: stringToText(permission.Description),
	})
	return err
}

func (r *permissionRepository) Delete(ctx context.Context, id string) error {
	return r.queries.DeletePermission(ctx, stringToUUID(id))
}

func (r *permissionRepository) Count(ctx context.Context) (int64, error) {
	return r.queries.CountPermissions(ctx)
}

// Mapping functions

func (r *permissionRepository) mapToDomain(p sqlc.Permission) *domain.Permission {
	return &domain.Permission{
		ID:          uuidToString(p.ID),
		Resource:    p.Resource,
		Action:      p.Action,
		Description: textToString(p.Description),
		CreatedAt:   p.CreatedAt.Time,
	}
}

func (r *permissionRepository) mapToDomainList(results []sqlc.Permission) []*domain.Permission {
	permissions := make([]*domain.Permission, len(results))
	for i, result := range results {
		permissions[i] = r.mapToDomain(result)
	}
	return permissions
}
