package router

import (
	"net/http"
	"time"

	"telemed.com/huduma/internal/handler"
	"telemed.com/huduma/internal/middleware"
)

type Router struct {
	authHandler    *handler.AuthHandler
	userHandler    *handler.UserHandler
	tenantHandler  *handler.TenantHandler
	apiKeyHandler  *handler.APIKeyHandler
	authMiddleware *middleware.AuthMiddleware
}

func NewRouter(
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	tenantHandler *handler.TenantHandler,
	apiKeyHandler *handler.APIKeyHandler,
	authMiddleware *middleware.AuthMiddleware,
) *Router {
	return &Router{
		authHandler:    authHandler,
		userHandler:    userHandler,
		tenantHandler:  tenantHandler,
		apiKeyHandler:  apiKeyHandler,
		authMiddleware: authMiddleware,
	}
}

func (r *Router) SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("GET /health", r.healthCheck)

	// Auth routes (public)
	mux.HandleFunc("POST /api/auth/login", r.authHandler.Login)
	mux.HandleFunc("POST /api/auth/refresh", r.authHandler.RefreshToken)
	mux.HandleFunc("POST /api/auth/validate", r.authHandler.ValidateToken)

	// Auth routes (protected)
	mux.HandleFunc("POST /api/auth/logout", r.authMiddleware.RequireAuth(http.HandlerFunc(r.authHandler.Logout)).ServeHTTP)
	mux.HandleFunc("GET /api/auth/sessions", r.authMiddleware.RequireAuth(http.HandlerFunc(r.authHandler.ListActiveSessions)).ServeHTTP)
	mux.HandleFunc("POST /api/auth/sessions/revoke", r.authMiddleware.RequireAuth(http.HandlerFunc(r.authHandler.RevokeSession)).ServeHTTP)
	mux.HandleFunc("POST /api/auth/sessions/revoke-all", r.authMiddleware.RequireAuth(http.HandlerFunc(r.authHandler.RevokeAllSessions)).ServeHTTP)

	// User routes
	mux.HandleFunc("POST /api/users/register", r.userHandler.RegisterUser)

	// Tenant routes (protected)
	mux.HandleFunc("POST /api/tenants", r.authMiddleware.RequireAuth(http.HandlerFunc(r.tenantHandler.CreateTenant)).ServeHTTP)
	mux.HandleFunc("GET /api/tenants/get", r.authMiddleware.RequireAuth(http.HandlerFunc(r.tenantHandler.GetTenant)).ServeHTTP)
	mux.HandleFunc("GET /api/tenants/get-by-name", r.authMiddleware.RequireAuth(http.HandlerFunc(r.tenantHandler.GetTenantByName)).ServeHTTP)
	mux.HandleFunc("PUT /api/tenants/update", r.authMiddleware.RequireAuth(http.HandlerFunc(r.tenantHandler.UpdateTenant)).ServeHTTP)
	mux.HandleFunc("POST /api/tenants/activate", r.authMiddleware.RequireAuth(http.HandlerFunc(r.tenantHandler.ActivateTenant)).ServeHTTP)
	mux.HandleFunc("POST /api/tenants/suspend", r.authMiddleware.RequireAuth(http.HandlerFunc(r.tenantHandler.SuspendTenant)).ServeHTTP)
	mux.HandleFunc("DELETE /api/tenants/delete", r.authMiddleware.RequireAuth(http.HandlerFunc(r.tenantHandler.DeleteTenant)).ServeHTTP)

	// API Key routes (protected)
	mux.HandleFunc("POST /api/keys", r.authMiddleware.RequireAuth(http.HandlerFunc(r.apiKeyHandler.CreateAPIKey)).ServeHTTP)
	mux.HandleFunc("GET /api/keys/list", r.authMiddleware.RequireAuth(http.HandlerFunc(r.apiKeyHandler.ListAPIKeys)).ServeHTTP)
	mux.HandleFunc("GET /api/keys/get", r.authMiddleware.RequireAuth(http.HandlerFunc(r.apiKeyHandler.GetAPIKey)).ServeHTTP)
	mux.HandleFunc("PUT /api/keys/update", r.authMiddleware.RequireAuth(http.HandlerFunc(r.apiKeyHandler.UpdateAPIKey)).ServeHTTP)
	mux.HandleFunc("POST /api/keys/revoke", r.authMiddleware.RequireAuth(http.HandlerFunc(r.apiKeyHandler.RevokeAPIKey)).ServeHTTP)
	mux.HandleFunc("POST /api/keys/revoke-all", r.authMiddleware.RequireAuth(http.HandlerFunc(r.apiKeyHandler.RevokeAllAPIKeys)).ServeHTTP)
	mux.HandleFunc("GET /api/keys/stats", r.authMiddleware.RequireAuth(http.HandlerFunc(r.apiKeyHandler.GetUsageStats)).ServeHTTP)

	return mux
}

// healthCheck handles the health check endpoint
func (r *Router) healthCheck(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy","timestamp":"` + time.Now().Format(time.RFC3339) + `"}`))
}
