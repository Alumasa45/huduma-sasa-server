package repository

import (
	"context"

	"telemed.com/huduma/internal/domain"
)

type AuditRepository interface {
	// Audit logging
	CreateAuditEvent(ctx context.Context, event *domain.AuthAuditEvent) error
	GetAuditLogsByUserID(ctx context.Context, userID string) ([]*domain.AuthAuditEvent, error)
	GetAuditLogsByUserIDAndType(ctx context.Context, userID string, eventType string) ([]*domain.AuthAuditEvent, error)
	GetAuditLogsByEventType(ctx context.Context, eventType string) ([]*domain.AuthAuditEvent, error)
	GetRecentAuditLogs(ctx context.Context, limit int32) ([]*domain.AuthAuditEvent, error)
	GetRecentAuditLogsByUser(ctx context.Context, userID string, limit int32) ([]*domain.AuthAuditEvent, error)
	GetFailedLoginAttempts(ctx context.Context) ([]*domain.AuthAuditEvent, error)
	GetFailedLoginAttemptsByUser(ctx context.Context, userID string) ([]*domain.AuthAuditEvent, error)
	GetFailedLoginAttemptsByIP(ctx context.Context, ipAddress string) ([]*domain.AuthAuditEvent, error)
	CountFailedLoginAttemptsByUser(ctx context.Context, userID string) (int64, error)
	CountFailedLoginAttemptsByIP(ctx context.Context, ipAddress string) (int64, error)
	GetAuditLogStats(ctx context.Context) (*AuditStats, error)
	CleanupOldAuditLogs(ctx context.Context) error
}

type AuditStats struct {
	TotalEvents      int64 `json:"total_events"`
	SuccessfulEvents int64 `json:"successful_events"`
	FailedEvents     int64 `json:"failed_events"`
	LoginAttempts    int64 `json:"login_attempts"`
	LogoutEvents     int64 `json:"logout_events"`
	TokenRefreshes   int64 `json:"token_refreshes"`
	APIKeyCreations  int64 `json:"api_key_creations"`
}
