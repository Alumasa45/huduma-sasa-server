-- name: CreateUser :one
INSERT INTO
    users (
        id,
        email,
        first_name,
        last_name,
        password,
        tenant_id
    )
VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: GetUserByEmailAndTenant :one
SELECT * FROM users WHERE email = $1 AND tenant_id = $2;

-- name: ListUsersByTenant :many
SELECT *
FROM users
WHERE
    tenant_id = $1
ORDER BY first_name, last_name;

-- name: ListAllUsers :many
SELECT * FROM users ORDER BY first_name, last_name;

-- name: UpdateUser :one
UPDATE users
SET
    first_name = $2,
    last_name = $3,
    updated_at = $4
WHERE
    id = $1 RETURNING *;

-- name: UpdateUserPassword :one
UPDATE users
SET password = $2,
updated_at = $3
WHERE
    id = $1 RETURNING *;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;

-- name: DeleteUsersByTenant :exec
DELETE FROM users WHERE tenant_id = $1;

-- name: UpdateUserLastLogin :exec
UPDATE users SET updated_at = NOW() WHERE id = $1;

-- name: GetUserWithTenant :one
SELECT
    u.*,
    t.name as tenant_name,
    t.slug as tenant_slug,
    t.status as tenant_status
FROM users u
    JOIN tenants t ON u.tenant_id = t.id
WHERE
    u.id = $1;

-- name: GetUserByEmailAndTenantWithTenant :one
SELECT
    u.*,
    t.name as tenant_name,
    t.slug as tenant_slug,
    t.status as tenant_status
FROM users u
    JOIN tenants t ON u.tenant_id = t.id
WHERE
    u.email = $1
    AND u.tenant_id = $2;