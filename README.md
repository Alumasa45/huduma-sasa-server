# Huduma Sasa

Multi-tenant authentication service built with Go and PostgreSQL.

## 🚀 Quick Start

See [Quick Start Guide](./docs/QUICKSTART.md) to get up and running in 5 minutes!

## 📖 Documentation

- [Quick Start Guide](./docs/QUICKSTART.md) - Get started quickly
- [API Testing Guide](./docs/API-Testing-Guide.md) - Test with Postman/curl
- [Postman Collection](./docs/Huduma-Sasa-API.postman_collection.json) - Import into Postman

## Setup

### 1. Clone and Configure

```bash
# Copy configuration files
cp config.example.yaml config.yaml
cp Makefile.example Makefile

# Update config.yaml and Makefile with your local values
```

### 2. Start PostgreSQL

```bash
make postgres
```

### 3. Run Migrations

```bash
make migrateup
```

### 4. Generate Database Code

```bash
make sqlc
```

### 5. Generate Mocks (for testing)

```bash
make mock
```

### 6. Create Test Tenant

```bash
make create-test-tenant
```

This creates a test tenant "Acme Corporation" in the database. **Copy the tenant ID** from the output!

### 7. Run Server

```bash
make server
```

The server will start on `http://localhost:8080`

### 8. Test the API

See the [Quick Start Guide](./docs/QUICKSTART.md) or [API Testing Guide](./docs/API-Testing-Guide.md) for how to test with Postman or curl.

## Available Make Commands

```bash
make help              # Show all available commands
make postgres          # Start postgres container
make postgres-stop     # Stop and remove postgres container
make migrateup         # Run all migrations
make migratedown       # Rollback all migrations
make sqlc              # Generate sqlc code
make mock              # Generate all mocks
make server            # Run the server
make build             # Build the server binary
make test              # Run tests
make test-coverage     # Run tests with coverage
make psql              # Access postgres shell
make show-tables       # Show all database tables
make setup             # Full setup (postgres + migrations + sqlc)
```

## Configuration

Configuration can be set via:

1. `config.yaml` file (local development)
2. Environment variables with `HUDUMA_` prefix (production)

Example environment variables:

```bash
export HUDUMA_DATABASE_URL="postgres://user:pass@localhost:5432/huduma?sslmode=disable"
export HUDUMA_JWT_SECRET="your-secret-key"
export HUDUMA_JWT_ISSUER="huduma-auth-service"
export HUDUMA_JWT_AUDIENCE="huduma-api"
export HUDUMA_SERVER_PORT="8080"
```

## Project Structure

```
.
├── cmd/server/          # Application entry point
├── internal/
│   ├── domain/          # Domain models and business logic
│   ├── handler/         # HTTP handlers
│   ├── middleware/      # HTTP middleware
│   ├── repository/      # Data access layer
│   │   └── sqlc/        # Generated database code
│   ├── router/          # Route definitions
│   ├── service/         # Business logic services
│   └── util/            # Utility functions (config, etc.)
├── config.yaml          # Local configuration (gitignored)
├── Makefile             # Build and development commands (gitignored)
└── sqlc.yaml            # SQLC configuration
```

## API Endpoints

### Public Endpoints

- `POST /api/auth/login` - User login
- `POST /api/auth/refresh` - Refresh access token
- `POST /api/auth/validate` - Validate token
- `POST /api/users/register` - Register new user

### Protected Endpoints (require Bearer token)

- `POST /api/auth/logout` - Logout user
- `GET /api/auth/sessions` - List active sessions
- `POST /api/auth/sessions/revoke` - Revoke specific session
- `POST /api/auth/sessions/revoke-all` - Revoke all sessions
- `POST /api/tenants` - Create tenant
- `GET /api/tenants/get` - Get tenant by ID
- `GET /api/tenants/get-by-name` - Get tenant by name
- `PUT /api/tenants/update` - Update tenant
- `POST /api/tenants/activate` - Activate tenant
- `POST /api/tenants/suspend` - Suspend tenant
- `DELETE /api/tenants/delete` - Delete tenant

## Development

### Adding New Migrations

```bash
# Create new migration files
migrate create -ext sql -dir internal/repository/sqlc/migrations -seq your_migration_name

# Edit the .up.sql and .down.sql files, then apply
make migrateup
```

### Updating Database Schema

After modifying SQL files in `internal/repository/sqlc/queries/`:

```bash
make sqlc
```

## Testing

The project uses [gomock](https://github.com/uber-go/mock) for mocking dependencies in tests.

### Test Structure

```
internal/
├── handler/
│   ├── auth_handler.go
│   └── auth_handler_test.go      # Handler tests (mock services)
├── service/
│   ├── auth_service.go
│   └── auth_service_test.go      # Service tests (mock repositories)
├── repository/
│   └── mock/                      # Generated mocks
│       ├── user_repository.go
│       ├── auth_repository.go
│       └── ...
└── service/
    └── mock/                      # Generated mocks
        └── auth_service.go
```

### Running Tests

```bash
# Generate mocks (do this after interface changes)
make mock

# Run all tests
make test

# Run specific package tests
go test ./internal/handler -v
go test ./internal/service -v

# Run tests with coverage
make test-coverage

# Run specific test
go test ./internal/handler -v -run TestLoginHandler
```

### Writing Tests

**Service Tests (Mock Repositories):**

```go
func TestAuthService(t *testing.T) {
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()

    mockUserRepo := mock.NewMockUserRepository(ctrl)
    mockAuthRepo := mock.NewMockAuthRepository(ctrl)

    // Setup expectations
    mockUserRepo.EXPECT().
        GetUserByEmail(gomock.Any(), "test@example.com").
        Return(expectedUser, nil)

    // Test service
    authService := NewAuthService(mockUserRepo, mockAuthRepo, ...)
    result, err := authService.Login(...)
}
```

**Handler Tests (Mock Services):**

```go
func TestLoginHandler(t *testing.T) {
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()

    mockAuthService := mock.NewMockAuthService(ctrl)

    // Setup expectations
    mockAuthService.EXPECT().
        Login(gomock.Any(), email, password, tenantID, gomock.Any()).
        Return(expectedResponse, nil)

    // Test handler
    handler := NewAuthHandler(mockAuthService)
    // Make HTTP request and assert...
}
```
