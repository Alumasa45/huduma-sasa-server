# Quick Start Guide

Get the Huduma Sasa API up and running in 5 minutes!

## Prerequisites

- Docker installed
- Go 1.24+ installed
- Postman installed (optional)

## Step-by-Step Setup

### 1. Start Database

```bash
make postgres
```

**What it does:** Starts PostgreSQL 18 container on port 5432

### 2. Run Migrations

```bash
make migrateup
```

**What it does:** Creates all database tables (tenants, users, sessions, etc.)

### 3. Generate Code

```bash
make sqlc
make mock
```

**What it does:**

- Generates type-safe database code
- Generates mocks for testing

### 4. Create First Tenant

```bash
make create-test-tenant
```

**What it does:** Creates "Acme Corporation" tenant in the database  
**Output:** You'll see the tenant ID - **copy this!**

Example output:

```
                  id                  |       name        | slug |  status
--------------------------------------+-------------------+------+----------
 a1b2c3d4-e5f6-4a5b-8c9d-0e1f2a3b4c5d | Acme Corporation | acme | active
```

Copy the `id` value!

### 5. Start Server

```bash
make server
```

**What it does:** Starts the API server on http://localhost:8080

**Check it's running:**

```bash
curl http://localhost:8080/health
```

You should see:

```json
{ "status": "healthy", "timestamp": "2025-10-07T14:30:00Z" }
```

## Testing with Postman

### Option 1: Import Collection

1. Open Postman
2. Click **Import**
3. Select `docs/Huduma-Sasa-API.postman_collection.json`
4. Click **Import**

### Option 2: Manual Setup

1. Create new collection: "Huduma Sasa API"
2. Add collection variable `base_url` = `http://localhost:8080`
3. Add collection variable `tenant_id` = (the ID from step 4)

## Your First API Calls

### 1. Register a User

**Request:**

```
POST http://localhost:8080/api/users/register
Content-Type: application/json

{
  "email": "john@acme.com",
  "first_name": "John",
  "last_name": "Doe",
  "password": "SecurePassword123!",
  "tenant_id": "YOUR_TENANT_ID_HERE"
}
```

**Expected Response:** `201 Created` with user details

### 2. Login

**Request:**

```
POST http://localhost:8080/api/auth/login
Content-Type: application/json

{
  "email": "john@acme.com",
  "password": "SecurePassword123!",
  "tenant_id": "YOUR_TENANT_ID_HERE"
}
```

**Expected Response:** `200 OK` with tokens:

```json
{
  "access_token": "eyJhbGciOiJIUz...",
  "refresh_token": "eyJhbGciOiJIUz...",
  "expires_in": 3600,
  "token_type": "Bearer",
  "user": { ... }
}
```

**💡 IMPORTANT: Copy the `access_token` - you'll need it for protected endpoints!**

### 3. Access Protected Endpoint

**Request:**

```
GET http://localhost:8080/api/auth/sessions
Authorization: Bearer YOUR_ACCESS_TOKEN
```

**Expected Response:** `200 OK` with list of active sessions

## Testing with curl

### Register User

```bash
curl -X POST http://localhost:8080/api/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@acme.com",
    "first_name": "John",
    "last_name": "Doe",
    "password": "SecurePassword123!",
    "tenant_id": "YOUR_TENANT_ID_HERE"
  }'
```

### Login

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@acme.com",
    "password": "SecurePassword123!",
    "tenant_id": "YOUR_TENANT_ID_HERE"
  }'
```

### List Sessions (Protected)

```bash
curl -X GET http://localhost:8080/api/auth/sessions \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

## Common Issues

### "connection refused"

**Solution:** Make sure server is running with `make server`

### "tenant not found"

**Solution:** Run `make create-test-tenant` and use the correct tenant ID

### "invalid credentials"

**Solution:**

- Check password is correct
- Check user is registered
- Check tenant_id matches

### "Database migrations not applied"

**Solution:** Run `make migrateup`

## Next Steps

- 📖 Read full [API Testing Guide](./API-Testing-Guide.md)
- 🧪 Run tests with `make test`
- 🔍 View all commands with `make help`
- 📝 Check [README](../README.md) for architecture details

## Complete Test Workflow

```bash
# 1. Setup everything
make setup                    # Sets up DB, migrations, code generation

# 2. Create test tenant
make create-test-tenant       # Note the tenant ID!

# 3. Start server (in separate terminal)
make server

# 4. Test with Postman or curl
# - Register user
# - Login (get tokens)
# - Access protected endpoints
# - Logout

# 5. Stop when done
# Ctrl+C to stop server
make postgres-stop           # Stop database
```

## Development Workflow

```bash
# Terminal 1: Server (auto-restarts when you change code)
make server

# Terminal 2: Development commands
make test                    # Run tests
make fmt                     # Format code
make build                   # Build binary

# When you change SQL queries:
make sqlc                    # Regenerate database code
make mock                    # Regenerate mocks
```

Happy coding! 🚀
