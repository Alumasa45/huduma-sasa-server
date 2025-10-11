package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	"telemed.com/huduma/internal/domain"
	"telemed.com/huduma/internal/repository"
)

type APIKeyService interface {
	// API Key management
	CreateAPIKey(ctx context.Context, serviceAccountID, name, description string, expiresInDays *int) (*domain.APIKeyResponse, error)
	GetAPIKey(ctx context.Context, serviceAccountID, keyID string) (*domain.APIKey, error)
	ListAPIKeys(ctx context.Context, serviceAccountID string) ([]*domain.APIKey, error)
	ListActiveAPIKeys(ctx context.Context, serviceAccountID string) ([]*domain.APIKey, error)
	UpdateAPIKey(ctx context.Context, serviceAccountID, keyID, name, description string) (*domain.APIKey, error)
	RevokeAPIKey(ctx context.Context, serviceAccountID, keyID string) error
	RevokeAllAPIKeys(ctx context.Context, serviceAccountID string) error
	ValidateAPIKey(ctx context.Context, rawKey string) (*domain.APIKey, error)
	GetUsageStats(ctx context.Context, serviceAccountID string) (*repository.APIKeyStats, error)
}

type apiKeyService struct {
	apiKeyRepo repository.APIKeyRepository
	auditRepo  repository.AuditRepository
}

func NewAPIKeyService(apiKeyRepo repository.APIKeyRepository, auditRepo repository.AuditRepository) APIKeyService {
	return &apiKeyService{
		apiKeyRepo: apiKeyRepo,
		auditRepo:  auditRepo,
	}
}

func (s *apiKeyService) CreateAPIKey(ctx context.Context, serviceAccountID, name, description string, expiresInDays *int) (*domain.APIKeyResponse, error) {
	rawKey, err := generateAPIKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate API key: %w", err)
	}

	keyHash := hashAPIKey(rawKey)

	var expiresAt *time.Time
	if expiresInDays != nil {
		expiry := time.Now().AddDate(0, 0, *expiresInDays)
		expiresAt = &expiry
	}

	apiKey := domain.NewAPIKey(serviceAccountID, keyHash, name, description, expiresAt)

	// Store in database
	if err := s.apiKeyRepo.CreateAPIKey(ctx, apiKey); err != nil {
		return nil, fmt.Errorf("failed to store API key: %w", err)
	}

	// Log audit event
	s.logAuditEvent(ctx, &serviceAccountID, domain.EventTypeAPIKeyCreated, true, nil)

	// Return response with raw key (only shown once!)
	return &domain.APIKeyResponse{
		APIKey: apiKey,
		RawKey: rawKey,
	}, nil
}

// GetAPIKey retrieves an API key by ID (validates ownership)
func (s *apiKeyService) GetAPIKey(ctx context.Context, serviceAccountID, keyID string) (*domain.APIKey, error) {
	apiKey, err := s.apiKeyRepo.GetAPIKeyByID(ctx, keyID)
	if err != nil {
		return nil, fmt.Errorf("API key not found")
	}

	// Verify ownership
	if apiKey.ServiceAccountID != serviceAccountID {
		return nil, fmt.Errorf("access denied")
	}

	return apiKey, nil
}

// ListAPIKeys returns all API keys for a service account
func (s *apiKeyService) ListAPIKeys(ctx context.Context, serviceAccountID string) ([]*domain.APIKey, error) {
	return s.apiKeyRepo.ListAPIKeysByServiceAccountID(ctx, serviceAccountID)
}

// ListActiveAPIKeys returns only active API keys
func (s *apiKeyService) ListActiveAPIKeys(ctx context.Context, serviceAccountID string) ([]*domain.APIKey, error) {
	return s.apiKeyRepo.ListActiveAPIKeysByServiceAccountID(ctx, serviceAccountID)
}

// UpdateAPIKey updates API key name and description
func (s *apiKeyService) UpdateAPIKey(ctx context.Context, serviceAccountID, keyID, name, description string) (*domain.APIKey, error) {
	// Verify ownership
	existingKey, err := s.GetAPIKey(ctx, serviceAccountID, keyID)
	if err != nil {
		return nil, err
	}

	// Check if revoked
	if existingKey.IsRevoked() {
		return nil, fmt.Errorf("cannot update revoked API key")
	}

	// Update
	return s.apiKeyRepo.UpdateAPIKeyName(ctx, keyID, name, description)
}

// RevokeAPIKey revokes a specific API key
func (s *apiKeyService) RevokeAPIKey(ctx context.Context, serviceAccountID, keyID string) error {
	// Verify ownership
	_, err := s.GetAPIKey(ctx, serviceAccountID, keyID)
	if err != nil {
		return err
	}

	// Revoke
	if err := s.apiKeyRepo.RevokeAPIKey(ctx, keyID); err != nil {
		return fmt.Errorf("failed to revoke API key: %w", err)
	}

	// Log audit event
	s.logAuditEvent(ctx, &serviceAccountID, domain.EventTypeAPIKeyRevoked, true, nil)

	return nil
}

// RevokeAllAPIKeys revokes all API keys for a service account
func (s *apiKeyService) RevokeAllAPIKeys(ctx context.Context, serviceAccountID string) error {
	if err := s.apiKeyRepo.RevokeAllServiceAccountAPIKeys(ctx, serviceAccountID); err != nil {
		return fmt.Errorf("failed to revoke all API keys: %w", err)
	}

	// Log audit event
	s.logAuditEvent(ctx, &serviceAccountID, domain.EventTypeAPIKeyRevoked, true, nil)

	return nil
}

// ValidateAPIKey validates a raw API key and returns the key info
func (s *apiKeyService) ValidateAPIKey(ctx context.Context, rawKey string) (*domain.APIKey, error) {
	// Hash the provided key
	keyHash := hashAPIKey(rawKey)

	// Look up in database
	apiKey, err := s.apiKeyRepo.GetAPIKeyByHash(ctx, keyHash)
	if err != nil {
		s.logAuditEvent(ctx, nil, domain.EventTypeAPIKeyUsed, false, apiKeyStringPtr("Invalid API key"))
		return nil, fmt.Errorf("invalid API key")
	}

	// Check if valid
	if !apiKey.IsValid() {
		s.logAuditEvent(ctx, &apiKey.ServiceAccountID, domain.EventTypeAPIKeyUsed, false, apiKeyStringPtr("API key expired or revoked"))
		return nil, fmt.Errorf("API key expired or revoked")
	}

	// Update last used timestamp
	s.apiKeyRepo.UpdateAPIKeyLastUsed(ctx, apiKey.ID)

	// Log successful use
	s.logAuditEvent(ctx, &apiKey.ServiceAccountID, domain.EventTypeAPIKeyUsed, true, nil)

	return apiKey, nil
}

// GetUsageStats returns API key usage statistics
func (s *apiKeyService) GetUsageStats(ctx context.Context, serviceAccountID string) (*repository.APIKeyStats, error) {
	return s.apiKeyRepo.GetAPIKeyUsageStats(ctx, serviceAccountID)
}

// Helper functions

func generateAPIKey() (string, error) {
	// Generate 32 random bytes
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	// Encode as base64 with a prefix
	rawKey := "hsk_" + base64.URLEncoding.EncodeToString(bytes)
	return rawKey, nil
}

func hashAPIKey(rawKey string) string {
	hash := sha256.Sum256([]byte(rawKey))
	return hex.EncodeToString(hash[:])
}

func (s *apiKeyService) logAuditEvent(ctx context.Context, userID *string, eventType string, success bool, errorMessage *string) {
	event := domain.NewAuthAuditEvent(eventType, userID, "", "", success, errorMessage, nil)
	s.auditRepo.CreateAuditEvent(ctx, event)
}

// Helper to create string pointer
func apiKeyStringPtr(s string) *string {
	return &s
}
