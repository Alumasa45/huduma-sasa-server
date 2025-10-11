package router

import (
	"net/http"
	"time"

	"telemed.com/huduma/internal/handler"
	"telemed.com/huduma/internal/middleware"
)

type Router struct {
	authHandler           *handler.AuthHandler
	userHandler           *handler.UserHandler
	tenantHandler         *handler.TenantHandler
	apiKeyHandler         *handler.APIKeyHandler
	permissionHandler     *handler.PermissionHandler
	roleHandler           *handler.RoleHandler
	serviceAccountHandler *handler.ServiceAccountHandler
	authMiddleware        *middleware.AuthMiddleware
}

func NewRouter(
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	tenantHandler *handler.TenantHandler,
	apiKeyHandler *handler.APIKeyHandler,
	permissionHandler *handler.PermissionHandler,
	roleHandler *handler.RoleHandler,
	serviceAccountHandler *handler.ServiceAccountHandler,
	authMiddleware *middleware.AuthMiddleware,
) *Router {
	return &Router{
		authHandler:           authHandler,
		userHandler:           userHandler,
		tenantHandler:         tenantHandler,
		apiKeyHandler:         apiKeyHandler,
		permissionHandler:     permissionHandler,
		roleHandler:           roleHandler,
		serviceAccountHandler: serviceAccountHandler,
		authMiddleware:        authMiddleware,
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

	// Permission routes (protected - admin only)
	mux.HandleFunc("POST /api/permissions", r.authMiddleware.RequireAuth(http.HandlerFunc(r.permissionHandler.CreatePermission)).ServeHTTP)
	mux.HandleFunc("GET /api/permissions", r.authMiddleware.RequireAuth(http.HandlerFunc(r.permissionHandler.ListPermissions)).ServeHTTP)
	mux.HandleFunc("GET /api/permissions/get", r.authMiddleware.RequireAuth(http.HandlerFunc(r.permissionHandler.GetPermission)).ServeHTTP)
	mux.HandleFunc("PUT /api/permissions/update", r.authMiddleware.RequireAuth(http.HandlerFunc(r.permissionHandler.UpdatePermission)).ServeHTTP)
	mux.HandleFunc("DELETE /api/permissions/delete", r.authMiddleware.RequireAuth(http.HandlerFunc(r.permissionHandler.DeletePermission)).ServeHTTP)

	// Role routes (protected - admin only)
	mux.HandleFunc("POST /api/roles", r.authMiddleware.RequireAuth(http.HandlerFunc(r.roleHandler.CreateRole)).ServeHTTP)
	mux.HandleFunc("GET /api/roles", r.authMiddleware.RequireAuth(http.HandlerFunc(r.roleHandler.ListRoles)).ServeHTTP)
	mux.HandleFunc("GET /api/roles/get", r.authMiddleware.RequireAuth(http.HandlerFunc(r.roleHandler.GetRole)).ServeHTTP)
	mux.HandleFunc("PUT /api/roles/update", r.authMiddleware.RequireAuth(http.HandlerFunc(r.roleHandler.UpdateRole)).ServeHTTP)
	mux.HandleFunc("DELETE /api/roles/delete", r.authMiddleware.RequireAuth(http.HandlerFunc(r.roleHandler.DeleteRole)).ServeHTTP)
	mux.HandleFunc("GET /api/roles/permissions", r.authMiddleware.RequireAuth(http.HandlerFunc(r.roleHandler.GetRolePermissions)).ServeHTTP)
	mux.HandleFunc("POST /api/roles/permissions/add", r.authMiddleware.RequireAuth(http.HandlerFunc(r.roleHandler.AddPermissionToRole)).ServeHTTP)
	mux.HandleFunc("DELETE /api/roles/permissions/remove", r.authMiddleware.RequireAuth(http.HandlerFunc(r.roleHandler.RemovePermissionFromRole)).ServeHTTP)

	// User role assignment routes (protected - admin only)
	mux.HandleFunc("POST /api/users/roles/assign", r.authMiddleware.RequireAuth(http.HandlerFunc(r.roleHandler.AssignRoleToUser)).ServeHTTP)
	mux.HandleFunc("DELETE /api/users/roles/remove", r.authMiddleware.RequireAuth(http.HandlerFunc(r.roleHandler.RemoveRoleFromUser)).ServeHTTP)
	mux.HandleFunc("GET /api/users/roles", r.authMiddleware.RequireAuth(http.HandlerFunc(r.roleHandler.GetUserRoles)).ServeHTTP)
	mux.HandleFunc("GET /api/users/permissions", r.authMiddleware.RequireAuth(http.HandlerFunc(r.roleHandler.GetUserPermissions)).ServeHTTP)

	// Service Account routes (protected - admin only)
	mux.HandleFunc("POST /api/service-accounts", r.authMiddleware.RequireAuth(http.HandlerFunc(r.serviceAccountHandler.CreateServiceAccount)).ServeHTTP)
	mux.HandleFunc("GET /api/service-accounts", r.authMiddleware.RequireAuth(http.HandlerFunc(r.serviceAccountHandler.ListServiceAccounts)).ServeHTTP)
	mux.HandleFunc("GET /api/service-accounts/get", r.authMiddleware.RequireAuth(http.HandlerFunc(r.serviceAccountHandler.GetServiceAccount)).ServeHTTP)
	mux.HandleFunc("PUT /api/service-accounts/update", r.authMiddleware.RequireAuth(http.HandlerFunc(r.serviceAccountHandler.UpdateServiceAccount)).ServeHTTP)
	mux.HandleFunc("POST /api/service-accounts/activate", r.authMiddleware.RequireAuth(http.HandlerFunc(r.serviceAccountHandler.ActivateServiceAccount)).ServeHTTP)
	mux.HandleFunc("POST /api/service-accounts/deactivate", r.authMiddleware.RequireAuth(http.HandlerFunc(r.serviceAccountHandler.DeactivateServiceAccount)).ServeHTTP)
	mux.HandleFunc("DELETE /api/service-accounts/delete", r.authMiddleware.RequireAuth(http.HandlerFunc(r.serviceAccountHandler.DeleteServiceAccount)).ServeHTTP)

	// Service Account API Key routes (protected - admin only)
	mux.HandleFunc("POST /api/service-accounts/keys", r.authMiddleware.RequireAuth(http.HandlerFunc(r.serviceAccountHandler.CreateAPIKey)).ServeHTTP)
	mux.HandleFunc("GET /api/service-accounts/keys/list", r.authMiddleware.RequireAuth(http.HandlerFunc(r.serviceAccountHandler.ListAPIKeys)).ServeHTTP)
	mux.HandleFunc("POST /api/service-accounts/keys/revoke", r.authMiddleware.RequireAuth(http.HandlerFunc(r.serviceAccountHandler.RevokeAPIKey)).ServeHTTP)

	// Service Account role assignment routes (protected - admin only)
	mux.HandleFunc("POST /api/service-accounts/roles/assign", r.authMiddleware.RequireAuth(http.HandlerFunc(r.serviceAccountHandler.AssignRoleToServiceAccount)).ServeHTTP)
	mux.HandleFunc("DELETE /api/service-accounts/roles/remove", r.authMiddleware.RequireAuth(http.HandlerFunc(r.serviceAccountHandler.RemoveRoleFromServiceAccount)).ServeHTTP)
	mux.HandleFunc("GET /api/service-accounts/roles", r.authMiddleware.RequireAuth(http.HandlerFunc(r.serviceAccountHandler.GetServiceAccountRoles)).ServeHTTP)
	mux.HandleFunc("GET /api/service-accounts/permissions", r.authMiddleware.RequireAuth(http.HandlerFunc(r.serviceAccountHandler.GetServiceAccountPermissions)).ServeHTTP)

	return mux
}

// healthCheck handles the health check endpoint
func (r *Router) healthCheck(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"status":"healthy","timestamp":"` + time.Now().Format(time.RFC3339) + `"}`))
}
