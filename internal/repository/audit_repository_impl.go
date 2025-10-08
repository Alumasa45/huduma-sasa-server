package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"telemed.com/huduma/internal/domain"
	"telemed.com/huduma/internal/repository/sqlc"
)

type auditRepository struct {
	queries *sqlc.Queries
	db      *pgxpool.Pool
}

func NewAuditRepository(db *pgxpool.Pool) AuditRepository {
	return &auditRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

func (r *auditRepository) CreateAuditEvent(ctx context.Context, event *domain.AuthAuditEvent) error {
	var userID pgtype.UUID
	if event.UserID != nil {
		userID = stringToUUID(*event.UserID)
	}

	_, err := r.queries.CreateAuthAuditLog(ctx, sqlc.CreateAuthAuditLogParams{
		UserID:       userID,
		EventType:    event.EventType,
		IpAddress:    stringToIP(event.IPAddress),
		UserAgent:    stringToText(event.UserAgent),
		Success:      event.Success,
		ErrorMessage: stringToText(stringValue(event.ErrorMessage)),
		Metadata:     toJSONB(event.Metadata),
	})
	return err
}

func (r *auditRepository) GetAuditLogsByUserID(ctx context.Context, userID string) ([]*domain.AuthAuditEvent, error) {
	results, err := r.queries.GetAuditLogsByUserID(ctx, stringToUUID(userID))
	if err != nil {
		return nil, err
	}

	return r.mapToDomainAuditEvents(results), nil
}

func (r *auditRepository) GetAuditLogsByUserIDAndType(ctx context.Context, userID string, eventType string) ([]*domain.AuthAuditEvent, error) {
	results, err := r.queries.GetAuditLogsByUserIDAndType(ctx, sqlc.GetAuditLogsByUserIDAndTypeParams{
		UserID:    stringToUUID(userID),
		EventType: eventType,
	})
	if err != nil {
		return nil, err
	}

	return r.mapToDomainAuditEvents(results), nil
}

func (r *auditRepository) GetAuditLogsByEventType(ctx context.Context, eventType string) ([]*domain.AuthAuditEvent, error) {
	results, err := r.queries.GetAuditLogsByEventType(ctx, eventType)
	if err != nil {
		return nil, err
	}

	return r.mapToDomainAuditEvents(results), nil
}

func (r *auditRepository) GetRecentAuditLogs(ctx context.Context, limit int32) ([]*domain.AuthAuditEvent, error) {
	results, err := r.queries.GetRecentAuditLogs(ctx, limit)
	if err != nil {
		return nil, err
	}

	return r.mapToDomainAuditEvents(results), nil
}

func (r *auditRepository) GetRecentAuditLogsByUser(ctx context.Context, userID string, limit int32) ([]*domain.AuthAuditEvent, error) {
	results, err := r.queries.GetRecentAuditLogsByUser(ctx, sqlc.GetRecentAuditLogsByUserParams{
		UserID: stringToUUID(userID),
		Limit:  limit,
	})
	if err != nil {
		return nil, err
	}

	return r.mapToDomainAuditEvents(results), nil
}

func (r *auditRepository) GetFailedLoginAttempts(ctx context.Context) ([]*domain.AuthAuditEvent, error) {
	results, err := r.queries.GetFailedLoginAttempts(ctx)
	if err != nil {
		return nil, err
	}

	return r.mapToDomainAuditEvents(results), nil
}

func (r *auditRepository) GetFailedLoginAttemptsByUser(ctx context.Context, userID string) ([]*domain.AuthAuditEvent, error) {
	results, err := r.queries.GetFailedLoginAttemptsByUser(ctx, stringToUUID(userID))
	if err != nil {
		return nil, err
	}

	return r.mapToDomainAuditEvents(results), nil
}

func (r *auditRepository) GetFailedLoginAttemptsByIP(ctx context.Context, ipAddress string) ([]*domain.AuthAuditEvent, error) {
	ip := stringToIP(ipAddress)
	if ip == nil {
		return []*domain.AuthAuditEvent{}, nil
	}

	results, err := r.queries.GetFailedLoginAttemptsByIP(ctx, ip)
	if err != nil {
		return nil, err
	}

	return r.mapToDomainAuditEvents(results), nil
}

func (r *auditRepository) CountFailedLoginAttemptsByUser(ctx context.Context, userID string) (int64, error) {
	count, err := r.queries.CountFailedLoginAttemptsByUser(ctx, stringToUUID(userID))
	return count, err
}

func (r *auditRepository) CountFailedLoginAttemptsByIP(ctx context.Context, ipAddress string) (int64, error) {
	ip := stringToIP(ipAddress)
	if ip == nil {
		return 0, nil
	}

	count, err := r.queries.CountFailedLoginAttemptsByIP(ctx, ip)
	return count, err
}

func (r *auditRepository) GetAuditLogStats(ctx context.Context) (*AuditStats, error) {
	result, err := r.queries.GetAuditLogStats(ctx)
	if err != nil {
		return nil, err
	}

	return &AuditStats{
		TotalEvents:      result.TotalEvents,
		SuccessfulEvents: result.SuccessfulEvents,
		FailedEvents:     result.FailedEvents,
		LoginAttempts:    result.LoginAttempts,
		LogoutEvents:     result.LogoutEvents,
		TokenRefreshes:   result.TokenRefreshes,
		APIKeyCreations:  result.ApiKeyCreations,
	}, nil
}

func (r *auditRepository) CleanupOldAuditLogs(ctx context.Context) error {
	return r.queries.CleanupOldAuditLogs(ctx)
}

func (r *auditRepository) mapToDomainAuditEvents(results []sqlc.AuthAuditLog) []*domain.AuthAuditEvent {
	events := make([]*domain.AuthAuditEvent, len(results))
	for i, result := range results {
		var userID *string
		if result.UserID.Valid {
			userIDStr := uuidToString(result.UserID)
			userID = &userIDStr
		}

		var metadata map[string]interface{}
		fromJSONB(result.Metadata, &metadata)

		events[i] = &domain.AuthAuditEvent{
			ID:           uuidToString(result.ID),
			UserID:       userID,
			EventType:    result.EventType,
			IPAddress:    ipToString(result.IpAddress),
			UserAgent:    textToString(result.UserAgent),
			Success:      result.Success,
			ErrorMessage: stringPtr(textToString(result.ErrorMessage)),
			Metadata:     metadata,
			CreatedAt:    result.CreatedAt.Time,
		}
	}

	return events
}
