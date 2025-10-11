-- name: GetServiceAccount :one
SELECT * FROM service_accounts WHERE id = $1 LIMIT 1;

-- name: GetServiceAccountByName :one
SELECT *
FROM service_accounts
WHERE
    tenant_id = $1
    AND name = $2
LIMIT 1;

-- name: ListServiceAccounts :many
SELECT *
FROM service_accounts
WHERE
    tenant_id = $1
ORDER BY created_at DESC;

-- name: ListActiveServiceAccounts :many
SELECT *
FROM service_accounts
WHERE
    tenant_id = $1
    AND is_active = true
ORDER BY created_at DESC;

-- name: CreateServiceAccount :one
INSERT INTO
    service_accounts (
        name,
        description,
        tenant_id,
        created_by
    )
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: UpdateServiceAccount :one
UPDATE service_accounts
SET
    name = $2,
    description = $3,
    updated_at = NOW()
WHERE
    id = $1 RETURNING *;

-- name: DeactivateServiceAccount :exec
UPDATE service_accounts
SET
    is_active = false,
    updated_at = NOW()
WHERE
    id = $1;

-- name: ActivateServiceAccount :exec
UPDATE service_accounts
SET
    is_active = true,
    updated_at = NOW()
WHERE
    id = $1;

-- name: DeleteServiceAccount :exec
DELETE FROM service_accounts WHERE id = $1;

-- name: CountServiceAccountsByTenant :one
SELECT COUNT(*) FROM service_accounts WHERE tenant_id = $1;