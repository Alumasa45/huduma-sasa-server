package domain

import (
	"time"

	"github.com/google/uuid"
)

// ServiceAccount represents an AI agent or automated service account
type ServiceAccount struct {
	ID          string        `json:"id"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	TenantID    string        `json:"tenant_id"`
	IsActive    bool          `json:"is_active"`
	CreatedBy   *string       `json:"created_by,omitempty"`
	CreatedAt   time.Time     `json:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at"`
	Roles       []*Role       `json:"roles,omitempty"`       // Loaded via joins
	Permissions []*Permission `json:"permissions,omitempty"` // Loaded via joins
}

// NewServiceAccount creates a new service account
func NewServiceAccount(name, description, tenantID string, createdBy *string) *ServiceAccount {
	now := time.Now()
	return &ServiceAccount{
		ID:          uuid.New().String(),
		Name:        name,
		Description: description,
		TenantID:    tenantID,
		IsActive:    true,
		CreatedBy:   createdBy,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

// Activate activates the service account
func (sa *ServiceAccount) Activate() {
	sa.IsActive = true
	sa.UpdatedAt = time.Now()
}

// Deactivate deactivates the service account
func (sa *ServiceAccount) Deactivate() {
	sa.IsActive = false
	sa.UpdatedAt = time.Now()
}

// Update updates the service account details
func (sa *ServiceAccount) Update(name, description string) {
	sa.Name = name
	sa.Description = description
	sa.UpdatedAt = time.Now()
}

// ServiceAccountWithAPIKeys represents a service account with its API keys
type ServiceAccountWithAPIKeys struct {
	ServiceAccount *ServiceAccount `json:"service_account"`
	APIKeys        []*APIKey       `json:"api_keys"`
}

// ServiceAccountWithRoles represents a service account with its roles
type ServiceAccountWithRoles struct {
	ServiceAccount *ServiceAccount `json:"service_account"`
	Roles          []*Role         `json:"roles"`
}
