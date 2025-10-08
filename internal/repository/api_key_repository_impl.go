package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"telemed.com/huduma/internal/domain"
	"telemed.com/huduma/internal/repository/sqlc"
)

type apiKeyRepository struct {
	queries *sqlc.Queries
	db      *pgxpool.Pool
}

func NewAPIKeyRepository(db *pgxpool.Pool) APIKeyRepository {
	return &apiKeyRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

func (r *apiKeyRepository) CreateAPIKey(ctx context.Context, apiKey *domain.APIKey) error {
	_, err := r.queries.CreateAPIKey(ctx, sqlc.CreateAPIKeyParams{
		UserID:      stringToUUID(apiKey.UserID),
		KeyHash:     apiKey.KeyHash,
		Name:        apiKey.Name,
		Description: stringToText(apiKey.Description),
		ExpiresAt:   toTimestamptz(apiKey.ExpiresAt),
	})
	return err
}

func (r *apiKeyRepository) GetAPIKeyByHash(ctx context.Context, keyHash string) (*domain.APIKey, error) {
	result, err := r.queries.GetAPIKeyByHash(ctx, keyHash)
	if err != nil {
		return nil, err
	}

	return r.mapToDomainAPIKey(result), nil
}

func (r *apiKeyRepository) GetAPIKeyByID(ctx context.Context, id string) (*domain.APIKey, error) {
	result, err := r.queries.GetAPIKeyByID(ctx, stringToUUID(id))
	if err != nil {
		return nil, err
	}

	return r.mapToDomainAPIKey(result), nil
}

func (r *apiKeyRepository) ListAPIKeysByUserID(ctx context.Context, userID string) ([]*domain.APIKey, error) {
	results, err := r.queries.ListAPIKeysByUserID(ctx, stringToUUID(userID))
	if err != nil {
		return nil, err
	}

	return r.mapToDomainAPIKeys(results), nil
}

func (r *apiKeyRepository) ListActiveAPIKeysByUserID(ctx context.Context, userID string) ([]*domain.APIKey, error) {
	results, err := r.queries.ListActiveAPIKeysByUserID(ctx, stringToUUID(userID))
	if err != nil {
		return nil, err
	}

	return r.mapToDomainAPIKeys(results), nil
}

func (r *apiKeyRepository) UpdateAPIKeyLastUsed(ctx context.Context, id string) error {
	return r.queries.UpdateAPIKeyLastUsed(ctx, stringToUUID(id))
}

func (r *apiKeyRepository) UpdateAPIKeyName(ctx context.Context, id, name, description string) (*domain.APIKey, error) {
	result, err := r.queries.UpdateAPIKeyName(ctx, sqlc.UpdateAPIKeyNameParams{
		ID:          stringToUUID(id),
		Name:        name,
		Description: stringToText(description),
	})
	if err != nil {
		return nil, err
	}

	return r.mapToDomainAPIKey(result), nil
}

func (r *apiKeyRepository) RevokeAPIKey(ctx context.Context, id string) error {
	return r.queries.RevokeAPIKey(ctx, stringToUUID(id))
}

func (r *apiKeyRepository) RevokeAllUserAPIKeys(ctx context.Context, userID string) error {
	return r.queries.RevokeAllUserAPIKeys(ctx, stringToUUID(userID))
}

func (r *apiKeyRepository) DeleteAPIKey(ctx context.Context, id string) error {
	return r.queries.DeleteAPIKey(ctx, stringToUUID(id))
}

func (r *apiKeyRepository) DeleteExpiredAPIKeys(ctx context.Context) error {
	return r.queries.DeleteExpiredAPIKeys(ctx)
}

func (r *apiKeyRepository) CountActiveAPIKeysByUser(ctx context.Context, userID string) (int64, error) {
	count, err := r.queries.CountActiveAPIKeysByUser(ctx, stringToUUID(userID))
	return count, err
}

func (r *apiKeyRepository) GetAPIKeyUsageStats(ctx context.Context, userID string) (*APIKeyStats, error) {
	result, err := r.queries.GetAPIKeyUsageStats(ctx, stringToUUID(userID))
	if err != nil {
		return nil, err
	}

	var lastUsed *time.Time
	if result.LastUsed != nil {
		if t, ok := result.LastUsed.(time.Time); ok {
			lastUsed = &t
		}
	}

	return &APIKeyStats{
		TotalKeys:  result.TotalKeys,
		ActiveKeys: result.ActiveKeys,
		UsedKeys:   result.UsedKeys,
		LastUsed:   lastUsed,
	}, nil
}

func (r *apiKeyRepository) mapToDomainAPIKey(result sqlc.ApiKey) *domain.APIKey {
	return &domain.APIKey{
		ID:          uuidToString(result.ID),
		UserID:      uuidToString(result.UserID),
		KeyHash:     result.KeyHash,
		Name:        result.Name,
		Description: textToString(result.Description),
		ExpiresAt:   fromTimestamptz(result.ExpiresAt),
		CreatedAt:   result.CreatedAt.Time,
		UpdatedAt:   result.UpdatedAt.Time,
		LastUsedAt:  fromTimestamptz(result.LastUsedAt),
		RevokedAt:   fromTimestamptz(result.RevokedAt),
		IsActive:    boolToBool(result.IsActive),
	}
}

func (r *apiKeyRepository) mapToDomainAPIKeys(results []sqlc.ApiKey) []*domain.APIKey {
	apiKeys := make([]*domain.APIKey, len(results))
	for i, result := range results {
		apiKeys[i] = r.mapToDomainAPIKey(result)
	}
	return apiKeys
}
