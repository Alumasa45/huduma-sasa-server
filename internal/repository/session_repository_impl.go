package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"telemed.com/huduma/internal/domain"
	"telemed.com/huduma/internal/repository/sqlc"
)

type sessionRepository struct {
	queries *sqlc.Queries
	db      *pgxpool.Pool
}

func NewSessionRepository(db *pgxpool.Pool) SessionRepository {
	return &sessionRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

func (r *sessionRepository) CreateSession(ctx context.Context, session *domain.UserSession) error {
	_, err := r.queries.CreateUserSession(ctx, sqlc.CreateUserSessionParams{
		UserID:       stringToUUID(session.UserID),
		SessionToken: session.SessionToken,
		IpAddress:    stringToIP(session.IPAddress),
		UserAgent:    stringToText(session.UserAgent),
		ExpiresAt:    toTimestamptz(session.ExpiresAt),
	})
	return err
}

func (r *sessionRepository) GetSessionByToken(ctx context.Context, sessionToken string) (*domain.UserSession, error) {
	result, err := r.queries.GetSessionByToken(ctx, sessionToken)
	if err != nil {
		return nil, err
	}

	return r.mapToDomainUserSession(result), nil
}

func (r *sessionRepository) GetSessionByID(ctx context.Context, id string) (*domain.UserSession, error) {
	result, err := r.queries.GetSessionByID(ctx, stringToUUID(id))
	if err != nil {
		return nil, err
	}

	return r.mapToDomainUserSession(result), nil
}

func (r *sessionRepository) ListSessionsByUserID(ctx context.Context, userID string) ([]*domain.UserSession, error) {
	results, err := r.queries.ListSessionsByUserID(ctx, stringToUUID(userID))
	if err != nil {
		return nil, err
	}

	return r.mapToDomainUserSessions(results), nil
}

func (r *sessionRepository) ListActiveSessionsByUserID(ctx context.Context, userID string) ([]*domain.UserSession, error) {
	results, err := r.queries.ListActiveSessionsByUserID(ctx, stringToUUID(userID))
	if err != nil {
		return nil, err
	}

	return r.mapToDomainUserSessions(results), nil
}

func (r *sessionRepository) UpdateSessionActivity(ctx context.Context, sessionToken string) error {
	return r.queries.UpdateSessionActivity(ctx, sessionToken)
}

func (r *sessionRepository) DeactivateSession(ctx context.Context, sessionToken string) error {
	return r.queries.DeactivateSession(ctx, sessionToken)
}

func (r *sessionRepository) DeactivateAllUserSessions(ctx context.Context, userID string) error {
	return r.queries.DeactivateAllUserSessions(ctx, stringToUUID(userID))
}

func (r *sessionRepository) DeleteSession(ctx context.Context, sessionToken string) error {
	return r.queries.DeleteSession(ctx, sessionToken)
}

func (r *sessionRepository) DeleteExpiredSessions(ctx context.Context) error {
	return r.queries.DeleteExpiredSessions(ctx)
}

func (r *sessionRepository) DeleteInactiveSessions(ctx context.Context) error {
	return r.queries.DeleteInactiveSessions(ctx)
}

func (r *sessionRepository) CountActiveSessionsByUser(ctx context.Context, userID string) (int64, error) {
	count, err := r.queries.CountActiveSessionsByUser(ctx, stringToUUID(userID))
	return count, err
}

func (r *sessionRepository) GetSessionStats(ctx context.Context, userID string) (*SessionStats, error) {
	result, err := r.queries.GetSessionStats(ctx, stringToUUID(userID))
	if err != nil {
		return nil, err
	}

	var lastActivity *time.Time
	if result.LastActivity != nil {
		if t, ok := result.LastActivity.(time.Time); ok {
			lastActivity = &t
		}
	}

	return &SessionStats{
		TotalSessions:    result.TotalSessions,
		ActiveSessions:   result.ActiveSessions,
		InactiveSessions: result.InactiveSessions,
		LastActivity:     lastActivity,
	}, nil
}

func (r *sessionRepository) mapToDomainUserSession(result sqlc.UserSession) *domain.UserSession {
	return &domain.UserSession{
		ID:             uuidToString(result.ID),
		UserID:         uuidToString(result.UserID),
		SessionToken:   result.SessionToken,
		IPAddress:      ipToString(result.IpAddress),
		UserAgent:      textToString(result.UserAgent),
		CreatedAt:      result.CreatedAt.Time,
		LastAccessedAt: result.LastAccessedAt.Time,
		ExpiresAt:      result.ExpiresAt.Time,
		IsActive:       boolToBool(result.IsActive),
	}
}

func (r *sessionRepository) mapToDomainUserSessions(results []sqlc.UserSession) []*domain.UserSession {
	sessions := make([]*domain.UserSession, len(results))
	for i, result := range results {
		sessions[i] = r.mapToDomainUserSession(result)
	}
	return sessions
}
