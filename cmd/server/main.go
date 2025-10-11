package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"telemed.com/huduma/internal/handler"
	"telemed.com/huduma/internal/middleware"
	"telemed.com/huduma/internal/repository"
	"telemed.com/huduma/internal/router"
	"telemed.com/huduma/internal/service"
	"telemed.com/huduma/internal/util"
)

func main() {
	// Load configuration
	config, err := util.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Initialize database connection
	dbPool, err := initDatabase(config.Database.URL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer dbPool.Close()

	log.Println("Database connection established")

	// Initialize repositories
	userRepo := repository.NewUserRepository(dbPool)
	tenantRepo := repository.NewTenantRepository(dbPool)
	authRepo := repository.NewAuthRepository(dbPool)
	sessionRepo := repository.NewSessionRepository(dbPool)
	auditRepo := repository.NewAuditRepository(dbPool)
	apiKeyRepo := repository.NewAPIKeyRepository(dbPool)
	permissionRepo := repository.NewPermissionRepository(dbPool)
	roleRepo := repository.NewRoleRepository(dbPool)
	serviceAccountRepo := repository.NewServiceAccountRepository(dbPool)

	log.Println("Repositories initialized")

	// Initialize services
	userService := service.NewUserService(userRepo)
	tenantService := service.NewTenantService(tenantRepo)
	authService := service.NewAuthService(
		userRepo,
		authRepo,
		sessionRepo,
		auditRepo,
		config.JWT.Secret,
		config.JWT.Issuer,
		config.JWT.Audience,
	)
	apiKeyService := service.NewAPIKeyService(apiKeyRepo, auditRepo)
	permissionService := service.NewPermissionService(permissionRepo, auditRepo)
	roleService := service.NewRoleService(roleRepo, permissionRepo, auditRepo)
	serviceAccountService := service.NewServiceAccountService(serviceAccountRepo, apiKeyService, auditRepo)

	log.Println("Services initialized")

	// Initialize handlers
	userHandler := handler.NewUserHandler(userService)
	tenantHandler := handler.NewTenantHandler(tenantService)
	authHandler := handler.NewAuthHandler(authService)
	apiKeyHandler := handler.NewAPIKeyHandler(apiKeyService)
	permissionHandler := handler.NewPermissionHandler(permissionService)
	roleHandler := handler.NewRoleHandler(roleService)
	serviceAccountHandler := handler.NewServiceAccountHandler(serviceAccountService, roleService)

	log.Println("Handlers initialized")

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(authService)

	log.Println("Middleware initialized")

	// Initialize router and setup routes
	appRouter := router.NewRouter(authHandler, userHandler, tenantHandler, apiKeyHandler, permissionHandler, roleHandler, serviceAccountHandler, authMiddleware)
	mux := appRouter.SetupRoutes()

	log.Println("Routes configured")

	// Create server
	server := &http.Server{
		Addr:         ":" + config.Server.Port,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server starting on :%s", config.Server.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed to start:", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Server shutting down...")

	// Give outstanding requests 30 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}

// initDatabase initializes the database connection pool
func initDatabase(databaseURL string) (*pgxpool.Pool, error) {
	ctx := context.Background()

	poolConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("unable to parse database URL: %w", err)
	}

	// Configure connection pool
	poolConfig.MaxConns = 25
	poolConfig.MinConns = 5
	poolConfig.MaxConnLifetime = time.Hour
	poolConfig.MaxConnIdleTime = 30 * time.Minute
	poolConfig.HealthCheckPeriod = time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	// Ping database to verify connection
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	return pool, nil
}
