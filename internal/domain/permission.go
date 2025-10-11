package domain

import (
	"time"

	"github.com/google/uuid"
)

// Permission represents a system-wide permission
type Permission struct {
	ID          string    `json:"id"`
	Resource    string    `json:"resource"` // e.g., 'users', 'appointments', 'agent'
	Action      string    `json:"action"`   // e.g., 'create', 'read', 'update', 'delete'
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

// NewPermission creates a new permission
func NewPermission(resource, action, description string) *Permission {
	return &Permission{
		ID:          uuid.New().String(),
		Resource:    resource,
		Action:      action,
		Description: description,
		CreatedAt:   time.Now(),
	}
}

// String returns the permission as a string in format "resource:action"
func (p *Permission) String() string {
	return p.Resource + ":" + p.Action
}

// Matches checks if the permission matches the given resource and action
func (p *Permission) Matches(resource, action string) bool {
	return p.Resource == resource && p.Action == action
}
