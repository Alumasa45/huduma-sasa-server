package repository

import (
	"context"
	"time"

	"telemed.com/huduma/internal/domain"
)

type APIKeyRepository interface {
	// API key management
	CreateAPIKey(ctx context.Context, apiKey *domain.APIKey) error
	GetAPIKeyByHash(ctx context.Context, keyHash string) (*domain.APIKey, error)
	GetAPIKeyByID(ctx context.Context, id string) (*domain.APIKey, error)
	ListAPIKeysByServiceAccountID(ctx context.Context, serviceAccountID string) ([]*domain.APIKey, error)
	ListActiveAPIKeysByServiceAccountID(ctx context.Context, serviceAccountID string) ([]*domain.APIKey, error)
	UpdateAPIKeyLastUsed(ctx context.Context, id string) error
	UpdateAPIKeyName(ctx context.Context, id, name, description string) (*domain.APIKey, error)
	RevokeAPIKey(ctx context.Context, id string) error
	RevokeAllServiceAccountAPIKeys(ctx context.Context, serviceAccountID string) error
	DeleteAPIKey(ctx context.Context, id string) error
	DeleteExpiredAPIKeys(ctx context.Context) error
	CountActiveAPIKeysByServiceAccount(ctx context.Context, serviceAccountID string) (int64, error)
	GetAPIKeyUsageStats(ctx context.Context, serviceAccountID string) (*APIKeyStats, error)
}

type APIKeyStats struct {
	TotalKeys  int64      `json:"total_keys"`
	ActiveKeys int64      `json:"active_keys"`
	UsedKeys   int64      `json:"used_keys"`
	LastUsed   *time.Time `json:"last_used"`
}
