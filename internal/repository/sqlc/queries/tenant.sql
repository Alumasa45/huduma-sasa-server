-- name: CreateTenant :one
INSERT INTO
    tenants (
        id,
        name,
        slug,
        status,
        created_at,
        updated_at
    )
VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: GetTenantByID :one
SELECT * FROM tenants WHERE id = $1;

-- name: GetTenantBySlug :one
SELECT * FROM tenants WHERE slug = $1;

-- name: GetTenantByName :one
SELECT * FROM tenants WHERE name = $1;

-- name: ListTenants :many
SELECT * FROM tenants ORDER BY created_at DESC;

-- name: ListActiveTenants :many
SELECT *
FROM tenants
WHERE
    status = 'active'
ORDER BY created_at DESC;

-- name: UpdateTenant :one
UPDATE tenants
SET
    name = $2,
    slug = $3,
    status = $4,
    updated_at = $5
WHERE
    id = $1 RETURNING *;

-- name: UpdateTenantStatus :one
UPDATE tenants
SET
    status = $2,
    updated_at = $3
WHERE
    id = $1 RETURNING *;

-- name: DeleteTenant :exec
DELETE FROM tenants WHERE id = $1;