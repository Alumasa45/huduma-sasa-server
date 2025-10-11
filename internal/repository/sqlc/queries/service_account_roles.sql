-- name: GetServiceAccountRole :one
SELECT * FROM service_account_roles WHERE id = $1 LIMIT 1;

-- name: GetServiceAccountRoleByServiceAccountAndRole :one
SELECT *
FROM service_account_roles
WHERE
    service_account_id = $1
    AND role_id = $2
LIMIT 1;

-- name: ListRolesByServiceAccount :many
SELECT r.*
FROM
    service_account_roles sar
    JOIN roles r ON r.id = sar.role_id
WHERE
    sar.service_account_id = $1
    AND (
        sar.expires_at IS NULL
        OR sar.expires_at > NOW()
    )
ORDER BY r.name;

-- name: ListServiceAccountsByRole :many
SELECT sa.*
FROM
    service_account_roles sar
    JOIN service_accounts sa ON sa.id = sar.service_account_id
WHERE
    sar.role_id = $1
    AND (
        sar.expires_at IS NULL
        OR sar.expires_at > NOW()
    )
ORDER BY sa.name;

-- name: ListServiceAccountPermissions :many
SELECT DISTINCT
    p.*
FROM
    service_account_roles sar
    JOIN role_permissions rp ON rp.role_id = sar.role_id
    JOIN permissions p ON p.id = rp.permission_id
WHERE
    sar.service_account_id = $1
    AND (
        sar.expires_at IS NULL
        OR sar.expires_at > NOW()
    )
ORDER BY p.resource, p.action;

-- name: AssignRoleToServiceAccount :one
INSERT INTO
    service_account_roles (
        service_account_id,
        role_id,
        assigned_by,
        expires_at
    )
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: RemoveRoleFromServiceAccount :exec
DELETE FROM service_account_roles
WHERE
    service_account_id = $1
    AND role_id = $2;

-- name: RemoveAllRolesFromServiceAccount :exec
DELETE FROM service_account_roles WHERE service_account_id = $1;

-- name: UpdateServiceAccountRoleExpiry :one
UPDATE service_account_roles
SET
    expires_at = $3
WHERE
    service_account_id = $1
    AND role_id = $2 RETURNING *;

-- name: CountRolesByServiceAccount :one
SELECT COUNT(*)
FROM service_account_roles
WHERE
    service_account_id = $1
    AND (
        expires_at IS NULL
        OR expires_at > NOW()
    );

-- name: ServiceAccountHasRole :one
SELECT EXISTS (
        SELECT 1
        FROM service_account_roles
        WHERE
            service_account_id = $1
            AND role_id = $2
            AND (
                expires_at IS NULL
                OR expires_at > NOW()
            )
    );

-- name: ServiceAccountHasPermission :one
SELECT EXISTS (
        SELECT 1
        FROM
            service_account_roles sar
            JOIN role_permissions rp ON rp.role_id = sar.role_id
            JOIN permissions p ON p.id = rp.permission_id
        WHERE
            sar.service_account_id = $1
            AND p.resource = $2
            AND p.action = $3
            AND (
                sar.expires_at IS NULL
                OR sar.expires_at > NOW()
            )
    );