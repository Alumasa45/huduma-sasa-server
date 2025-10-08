package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"telemed.com/huduma/internal/domain"
	"telemed.com/huduma/internal/repository/sqlc"
)

type authRepository struct {
	queries *sqlc.Queries
	db      *pgxpool.Pool
}

func NewAuthRepository(db *pgxpool.Pool) AuthRepository {
	return &authRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

func (r *authRepository) CreateToken(ctx context.Context, token *domain.AuthToken) error {
	_, err := r.queries.CreateAuthToken(ctx, sqlc.CreateAuthTokenParams{
		UserID:     stringToUUID(token.UserID),
		TokenType:  string(token.TokenType),
		TokenHash:  token.TokenHash,
		ExpiresAt:  toTimestamptz(token.ExpiresAt),
		ClientInfo: toJSONB(token.ClientInfo),
	})
	return err
}

func (r *authRepository) GetTokenByHash(ctx context.Context, tokenHash string) (*domain.AuthToken, error) {
	result, err := r.queries.GetAuthTokenByHash(ctx, tokenHash)
	if err != nil {
		return nil, err
	}

	return r.mapToDomainAuthToken(result), nil
}

func (r *authRepository) GetTokensByUserID(ctx context.Context, userID string) ([]*domain.AuthToken, error) {
	results, err := r.queries.GetAuthTokensByUserID(ctx, stringToUUID(userID))
	if err != nil {
		return nil, err
	}

	return r.mapToDomainAuthTokens(results), nil
}

func (r *authRepository) GetTokensByUserIDAndType(ctx context.Context, userID string, tokenType domain.TokenType) ([]*domain.AuthToken, error) {
	results, err := r.queries.GetAuthTokensByUserIDAndType(ctx, sqlc.GetAuthTokensByUserIDAndTypeParams{
		UserID:    stringToUUID(userID),
		TokenType: string(tokenType),
	})
	if err != nil {
		return nil, err
	}

	return r.mapToDomainAuthTokens(results), nil
}

func (r *authRepository) RevokeToken(ctx context.Context, tokenHash string) error {
	return r.queries.RevokeAuthToken(ctx, tokenHash)
}

func (r *authRepository) RevokeAllUserTokens(ctx context.Context, userID string) error {
	return r.queries.RevokeAllUserTokens(ctx, stringToUUID(userID))
}

func (r *authRepository) RevokeAllUserTokensByType(ctx context.Context, userID string, tokenType domain.TokenType) error {
	return r.queries.RevokeAllUserTokensByType(ctx, sqlc.RevokeAllUserTokensByTypeParams{
		UserID:    stringToUUID(userID),
		TokenType: string(tokenType),
	})
}

func (r *authRepository) DeleteExpiredTokens(ctx context.Context) error {
	return r.queries.DeleteExpiredTokens(ctx)
}

func (r *authRepository) DeleteRevokedTokens(ctx context.Context) error {
	return r.queries.DeleteRevokedTokens(ctx)
}

func (r *authRepository) CountActiveTokensByUser(ctx context.Context, userID string) (int64, error) {
	count, err := r.queries.CountActiveTokensByUser(ctx, stringToUUID(userID))
	return count, err
}

func (r *authRepository) GetActiveTokensByUser(ctx context.Context, userID string) ([]*domain.AuthToken, error) {
	results, err := r.queries.GetActiveTokensByUser(ctx, stringToUUID(userID))
	if err != nil {
		return nil, err
	}

	return r.mapToDomainAuthTokens(results), nil
}

func (r *authRepository) mapToDomainAuthToken(result sqlc.AuthToken) *domain.AuthToken {
	var clientInfo *domain.ClientInfo
	fromJSONB(result.ClientInfo, &clientInfo)

	return &domain.AuthToken{
		ID:         uuidToString(result.ID),
		UserID:     uuidToString(result.UserID),
		TokenType:  domain.TokenType(result.TokenType),
		TokenHash:  result.TokenHash,
		ExpiresAt:  result.ExpiresAt.Time,
		CreatedAt:  result.CreatedAt.Time,
		UpdatedAt:  result.UpdatedAt.Time,
		RevokedAt:  fromTimestamptz(result.RevokedAt),
		ClientInfo: clientInfo,
	}
}

func (r *authRepository) mapToDomainAuthTokens(results []sqlc.AuthToken) []*domain.AuthToken {
	tokens := make([]*domain.AuthToken, len(results))
	for i, result := range results {
		tokens[i] = r.mapToDomainAuthToken(result)
	}
	return tokens
}
