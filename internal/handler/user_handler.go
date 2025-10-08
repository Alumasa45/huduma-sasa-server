package handler

import (
	"encoding/json"
	"net/http"

	"telemed.com/huduma/internal/service"
	"telemed.com/huduma/internal/util"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

type RegisterUserRequest struct {
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Password  string `json:"password"`
	TenantID  string `json:"tenant_id"`
}

func (h *UserHandler) RegisterUser(w http.ResponseWriter, r *http.Request) {
	var req RegisterUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		util.BadRequestError(w, "Invalid request body", map[string]string{
			"error": "Request body must be valid JSON",
		})
		return
	}

	// Validate required fields
	missingFields := make(map[string]string)
	if req.Email == "" {
		missingFields["email"] = "Email is required"
	}
	if req.FirstName == "" {
		missingFields["first_name"] = "First name is required"
	}
	if req.LastName == "" {
		missingFields["last_name"] = "Last name is required"
	}
	if req.Password == "" {
		missingFields["password"] = "Password is required"
	}
	if req.TenantID == "" {
		missingFields["tenant_id"] = "Tenant ID is required"
	}

	if len(missingFields) > 0 {
		util.ValidationError(w, "Missing required fields", missingFields)
		return
	}

	user, err := h.userService.RegisterUser(r.Context(), req.Email, req.FirstName, req.LastName, req.Password, req.TenantID)
	if err != nil {
		if err == service.ErrUserAlreadyExists {
			util.ConflictError(w, util.ErrCodeUserAlreadyExists, "A user with this email already exists")
			return
		}
		util.InternalServerError(w, "Failed to register user")
		return
	}

	util.CreatedResponse(w, user)
}
