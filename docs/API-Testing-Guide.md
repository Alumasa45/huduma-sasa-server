# API Testing Guide

This guide shows you how to test the Huduma Sasa API using Postman or curl.

## Prerequisites

1. Server running on `http://localhost:8080`
2. Database migrations applied
3. Postman installed (or use curl)

## Quick Start

```bash
# Start the server
make server

# Or run directly
go run cmd/server/main.go
```

## Testing Workflow

### 1. Create a Tenant (Admin Operation)

**Endpoint:** `POST /api/tenants`  
**Auth:** Required (Bearer token)  
**Note:** For first tenant, you may need to bypass auth or create via DB

```bash
# Using curl
curl -X POST http://localhost:8080/api/tenants \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -d '{
    "name": "Acme Corporation",
    "slug": "acme"
  }'
```

**Response:**

```json
{
  "id": "tenant-uuid",
  "name": "Acme Corporation",
  "slug": "acme",
  "status": "active",
  "created_at": "2025-10-07T14:30:00Z",
  "updated_at": "2025-10-07T14:30:00Z"
}
```

### 2. Register a User

**Endpoint:** `POST /api/users/register`  
**Auth:** Not required

```bash
curl -X POST http://localhost:8080/api/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@acme.com",
    "first_name": "John",
    "last_name": "Doe",
    "password": "SecurePassword123!",
    "tenant_id": "tenant-uuid"
  }'
```

**Response:**

```json
{
  "id": "user-uuid",
  "email": "john@acme.com",
  "first_name": "John",
  "last_name": "Doe",
  "tenant_id": "tenant-uuid"
}
```

### 3. Login

**Endpoint:** `POST /api/auth/login`  
**Auth:** Not required

```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@acme.com",
    "password": "SecurePassword123!",
    "tenant_id": "tenant-uuid"
  }'
```

**Response:**

```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_in": 3600,
  "token_type": "Bearer",
  "user": {
    "id": "user-uuid",
    "email": "john@acme.com",
    "first_name": "John",
    "last_name": "Doe",
    "tenant_id": "tenant-uuid"
  }
}
```

**💡 Save the `access_token` - you'll need it for protected endpoints!**

### 4. Validate Token

**Endpoint:** `POST /api/auth/validate`  
**Auth:** Not required

```bash
curl -X POST http://localhost:8080/api/auth/validate \
  -H "Content-Type: application/json" \
  -d '{
    "token": "YOUR_ACCESS_TOKEN"
  }'
```

**Response:**

```json
{
  "valid": true,
  "claims": {
    "user_id": "user-uuid",
    "tenant_id": "tenant-uuid",
    "email": "john@acme.com",
    "token_type": "access"
  }
}
```

### 5. List Active Sessions (Protected)

**Endpoint:** `GET /api/auth/sessions`  
**Auth:** Required (Bearer token)

```bash
curl -X GET http://localhost:8080/api/auth/sessions \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

**Response:**

```json
{
  "sessions": [
    {
      "id": "session-uuid",
      "user_id": "user-uuid",
      "session_token": "session-token-hash",
      "ip_address": "127.0.0.1",
      "user_agent": "curl/7.68.0",
      "is_active": true,
      "expires_at": "2025-10-08T14:30:00Z",
      "created_at": "2025-10-07T14:30:00Z",
      "last_activity_at": "2025-10-07T14:30:00Z"
    }
  ]
}
```

### 6. Refresh Token

**Endpoint:** `POST /api/auth/refresh`  
**Auth:** Not required (uses refresh token)

```bash
curl -X POST http://localhost:8080/api/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{
    "refresh_token": "YOUR_REFRESH_TOKEN"
  }'
```

**Response:** Same as login response with new tokens

### 7. Logout (Protected)

**Endpoint:** `POST /api/auth/logout`  
**Auth:** Required (Bearer token)

```bash
curl -X POST http://localhost:8080/api/auth/logout \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -d '{
    "token": "YOUR_ACCESS_TOKEN"
  }'
```

**Response:**

```json
{
  "message": "Logged out successfully"
}
```

### 8. Get Tenant (Protected)

**Endpoint:** `GET /api/tenants/get?id=TENANT_ID`  
**Auth:** Required (Bearer token)

```bash
curl -X GET "http://localhost:8080/api/tenants/get?id=tenant-uuid" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

**Response:**

```json
{
  "id": "tenant-uuid",
  "name": "Acme Corporation",
  "slug": "acme",
  "status": "active",
  "created_at": "2025-10-07T14:30:00Z",
  "updated_at": "2025-10-07T14:30:00Z"
}
```

## Common Testing Scenarios

### Scenario 1: Complete User Journey

1. ✅ Register user → `POST /api/users/register`
2. ✅ Login → `POST /api/auth/login` (get tokens)
3. ✅ Access protected resource → `GET /api/auth/sessions`
4. ✅ Refresh token when needed → `POST /api/auth/refresh`
5. ✅ Logout → `POST /api/auth/logout`

### Scenario 2: Tenant Management

1. ✅ Create tenant → `POST /api/tenants` (requires auth)
2. ✅ Get tenant → `GET /api/tenants/get?id=X`
3. ✅ Update tenant → `PUT /api/tenants/update?id=X`
4. ✅ Suspend tenant → `POST /api/tenants/suspend?id=X`
5. ✅ Activate tenant → `POST /api/tenants/activate?id=X`

### Scenario 3: Session Management

1. ✅ Login from multiple devices (creates multiple sessions)
2. ✅ List all sessions → `GET /api/auth/sessions`
3. ✅ Revoke specific session → `POST /api/auth/sessions/revoke`
4. ✅ Revoke all sessions → `POST /api/auth/sessions/revoke-all`

## Error Responses

### 400 Bad Request

```json
{
  "error": "Invalid request body"
}
```

### 401 Unauthorized

```json
{
  "error": "Invalid token"
}
```

### 404 Not Found

```json
{
  "error": "Tenant not found"
}
```

### 409 Conflict

```json
{
  "error": "User already exists"
}
```

### 500 Internal Server Error

```json
{
  "error": "Internal server error"
}
```

## Tips for Testing

1. **Save your tokens**: After login, copy the `access_token` for use in protected endpoints
2. **Check health**: `GET http://localhost:8080/health` to verify server is running
3. **Use environment variables**: In Postman, create variables for `base_url`, `access_token`, etc.
4. **Test expiry**: Access tokens expire after 1 hour, refresh tokens after 7 days
5. **Multi-tenant**: Always include correct `tenant_id` when registering/logging in

## Postman Tips

1. Create a **collection** for "Huduma Sasa API"
2. Set **collection variables**:
   - `base_url`: `http://localhost:8080`
   - `access_token`: (set after login)
   - `refresh_token`: (set after login)
   - `tenant_id`: (set after creating tenant)
3. Use **Pre-request Scripts** to auto-set tokens
4. Use **Tests** to auto-save response tokens to variables

Example Postman Test Script (add to Login request):

```javascript
// Save tokens from login response
if (pm.response.code === 200) {
  var jsonData = pm.response.json();
  pm.collectionVariables.set("access_token", jsonData.access_token);
  pm.collectionVariables.set("refresh_token", jsonData.refresh_token);
  pm.collectionVariables.set("user_id", jsonData.user.id);
}
```

## Health Check

Always available to verify server is running:

```bash
curl http://localhost:8080/health
```

**Response:**

```json
{
  "status": "healthy",
  "timestamp": "2025-10-07T14:30:00Z"
}
```
