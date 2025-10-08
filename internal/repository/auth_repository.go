package repository

import (
	"context"

	"telemed.com/huduma/internal/domain"
)

type AuthRepository interface {
	// Token management
	CreateToken(ctx context.Context, token *domain.AuthToken) error
	GetTokenByHash(ctx context.Context, tokenHash string) (*domain.AuthToken, error)
	GetTokensByUserID(ctx context.Context, userID string) ([]*domain.AuthToken, error)
	GetTokensByUserIDAndType(ctx context.Context, userID string, tokenType domain.TokenType) ([]*domain.AuthToken, error)
	RevokeToken(ctx context.Context, tokenHash string) error
	RevokeAllUserTokens(ctx context.Context, userID string) error
	RevokeAllUserTokensByType(ctx context.Context, userID string, tokenType domain.TokenType) error
	DeleteExpiredTokens(ctx context.Context) error
	DeleteRevokedTokens(ctx context.Context) error
	CountActiveTokensByUser(ctx context.Context, userID string) (int64, error)
	GetActiveTokensByUser(ctx context.Context, userID string) ([]*domain.AuthToken, error)
}
