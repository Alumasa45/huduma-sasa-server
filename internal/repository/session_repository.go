package repository

import (
	"context"
	"time"

	"telemed.com/huduma/internal/domain"
)

type SessionRepository interface {
	// Session management
	CreateSession(ctx context.Context, session *domain.UserSession) error
	GetSessionByToken(ctx context.Context, sessionToken string) (*domain.UserSession, error)
	GetSessionByID(ctx context.Context, id string) (*domain.UserSession, error)
	ListSessionsByUserID(ctx context.Context, userID string) ([]*domain.UserSession, error)
	ListActiveSessionsByUserID(ctx context.Context, userID string) ([]*domain.UserSession, error)
	UpdateSessionActivity(ctx context.Context, sessionToken string) error
	DeactivateSession(ctx context.Context, sessionToken string) error
	DeactivateAllUserSessions(ctx context.Context, userID string) error
	DeleteSession(ctx context.Context, sessionToken string) error
	DeleteExpiredSessions(ctx context.Context) error
	DeleteInactiveSessions(ctx context.Context) error
	CountActiveSessionsByUser(ctx context.Context, userID string) (int64, error)
	GetSessionStats(ctx context.Context, userID string) (*SessionStats, error)
}

type SessionStats struct {
	TotalSessions    int64      `json:"total_sessions"`
	ActiveSessions   int64      `json:"active_sessions"`
	InactiveSessions int64      `json:"inactive_sessions"`
	LastActivity     *time.Time `json:"last_activity"`
}
