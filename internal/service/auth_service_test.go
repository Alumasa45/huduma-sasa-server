package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"golang.org/x/crypto/bcrypt"
	"telemed.com/huduma/internal/domain"
	mock_repository "telemed.com/huduma/internal/repository/mock"
)

func TestLogin(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	// Create mocks
	mockUserRepo := mock_repository.NewMockUserRepository(ctrl)
	mockAuthRepo := mock_repository.NewMockAuthRepository(ctrl)
	mockSessionRepo := mock_repository.NewMockSessionRepository(ctrl)
	mockAuditRepo := mock_repository.NewMockAuditRepository(ctrl)

	// Create service with mocks
	authService := NewAuthService(
		mockUserRepo,
		mockAuthRepo,
		mockSessionRepo,
		mockAuditRepo,
		"test-jwt-secret",
		"test-issuer",
		"test-audience",
	)

	// Test data
	email := "test@example.com"
	password := "password123"
	tenantID := "tenant-123"
	clientInfo := &domain.ClientInfo{
		IPAddress: "127.0.0.1",
		UserAgent: "test-agent",
	}

	// Create test user (with hashed password)
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	user := &domain.User{
		ID:        "user-123",
		Email:     email,
		FirstName: "Test",
		LastName:  "User",
		Password:  string(hashedPassword),
		TenantID:  tenantID,
	}

	userWithTenant := &domain.UserWithTenant{
		User:         user,
		TenantStatus: domain.TenantStatusActive,
	}

	t.Run("success", func(t *testing.T) {
		// Setup expectations
		mockUserRepo.EXPECT().
			GetUserByEmailAndTenantWithTenant(gomock.Any(), email, tenantID).
			Times(1).
			Return(userWithTenant, nil)

		mockSessionRepo.EXPECT().
			CreateSession(gomock.Any(), gomock.Any()).
			Times(1).
			Return(nil)

		mockAuthRepo.EXPECT().
			CreateToken(gomock.Any(), gomock.Any()).
			Times(2). // access token + refresh token
			Return(nil)

		mockUserRepo.EXPECT().
			UpdateUserLastLogin(gomock.Any(), user.ID).
			Times(1).
			Return(nil)

		// CreateAuditEvent is called at various points in the login flow
		mockAuditRepo.EXPECT().
			CreateAuditEvent(gomock.Any(), gomock.Any()).
			AnyTimes().
			Return(nil)

		// Execute
		result, err := authService.Login(context.Background(), email, password, tenantID, clientInfo)

		// Assert
		require.NoError(t, err)
		require.NotNil(t, result)
		require.NotEmpty(t, result.AccessToken)
		require.NotEmpty(t, result.RefreshToken)
		require.Equal(t, "Bearer", result.TokenType)
		require.Equal(t, user, result.User)
	})

	t.Run("user_not_found", func(t *testing.T) {
		mockUserRepo.EXPECT().
			GetUserByEmailAndTenantWithTenant(gomock.Any(), email, tenantID).
			Times(1).
			Return(nil, domain.ErrUserNotFound)

		mockAuditRepo.EXPECT().
			CreateAuditEvent(gomock.Any(), gomock.Any()).
			AnyTimes().
			Return(nil)

		result, err := authService.Login(context.Background(), email, password, tenantID, clientInfo)

		require.Error(t, err)
		require.Nil(t, result)
		require.Contains(t, err.Error(), "invalid credentials")
	})

	t.Run("tenant_not_active", func(t *testing.T) {
		inactiveUserWithTenant := &domain.UserWithTenant{
			User:         user,
			TenantStatus: domain.TenantStatusSuspended,
		}

		mockUserRepo.EXPECT().
			GetUserByEmailAndTenantWithTenant(gomock.Any(), email, tenantID).
			Times(1).
			Return(inactiveUserWithTenant, nil)

		mockAuditRepo.EXPECT().
			CreateAuditEvent(gomock.Any(), gomock.Any()).
			AnyTimes().
			Return(nil)

		result, err := authService.Login(context.Background(), email, password, tenantID, clientInfo)

		require.Error(t, err)
		require.Nil(t, result)
		require.Contains(t, err.Error(), "tenant not active")
	})
}
