package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"telemed.com/huduma/internal/domain"
	mock_service "telemed.com/huduma/internal/service/mock"
)

func TestLoginHandler(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockAuthService := mock_service.NewMockAuthService(ctrl)
	handler := NewAuthHandler(mockAuthService)

	t.Run("success", func(t *testing.T) {
		// Test data
		loginReq := LoginRequest{
			Email:    "test@example.com",
			Password: "password123",
			TenantID: "tenant-123",
		}

		expectedResponse := &domain.AuthResponse{
			AccessToken:  "access-token",
			RefreshToken: "refresh-token",
			ExpiresIn:    3600,
			TokenType:    "Bearer",
			User: &domain.User{
				ID:        "user-123",
				Email:     loginReq.Email,
				FirstName: "Test",
				LastName:  "User",
			},
		}

		// Setup expectations
		mockAuthService.EXPECT().
			Login(gomock.Any(), loginReq.Email, loginReq.Password, loginReq.TenantID, gomock.Any()).
			Times(1).
			Return(expectedResponse, nil)

		// Create request
		body, _ := json.Marshal(loginReq)
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		// Execute
		handler.Login(w, req)

		// Assert
		require.Equal(t, http.StatusOK, w.Code)

		var response domain.AuthResponse
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)
		require.Equal(t, expectedResponse.AccessToken, response.AccessToken)
		require.Equal(t, expectedResponse.RefreshToken, response.RefreshToken)
	})

	t.Run("invalid_request_body", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString("invalid-json"))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.Login(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("missing_required_fields", func(t *testing.T) {
		loginReq := LoginRequest{
			Email: "test@example.com",
			// Missing password and tenant_id
		}

		body, _ := json.Marshal(loginReq)
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.Login(w, req)

		require.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("invalid_credentials", func(t *testing.T) {
		loginReq := LoginRequest{
			Email:    "test@example.com",
			Password: "wrong-password",
			TenantID: "tenant-123",
		}

		mockAuthService.EXPECT().
			Login(gomock.Any(), loginReq.Email, loginReq.Password, loginReq.TenantID, gomock.Any()).
			Times(1).
			Return(nil, domain.ErrInvalidCredentials)

		body, _ := json.Marshal(loginReq)
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		handler.Login(w, req)

		require.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("method_not_allowed", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/auth/login", nil)
		w := httptest.NewRecorder()

		handler.Login(w, req)

		require.Equal(t, http.StatusMethodNotAllowed, w.Code)
	})
}
