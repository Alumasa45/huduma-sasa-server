-- name: GetRole :one
SELECT * FROM roles WHERE id = $1 LIMIT 1;

-- name: GetRoleByName :one
SELECT *
FROM roles
WHERE
    tenant_id = $1
    AND name = $2
LIMIT 1;

-- name: ListRoles :many
SELECT * FROM roles WHERE tenant_id = $1 ORDER BY name;

-- name: ListAllRoles :many
SELECT * FROM roles ORDER BY tenant_id, name;

-- name: ListSystemRoles :many
SELECT *
FROM roles
WHERE
    tenant_id = $1
    AND is_system_role = true
ORDER BY name;

-- name: CreateRole :one
INSERT INTO
    roles (
        tenant_id,
        name,
        description,
        is_system_role
    )
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: UpdateRole :one
UPDATE roles
SET
    name = $2,
    description = $3,
    updated_at = NOW()
WHERE
    id = $1
    AND is_system_role = false RETURNING *;

-- name: DeleteRole :exec
DELETE FROM roles WHERE id = $1 AND is_system_role = false;

-- name: CountRolesByTenant :one
SELECT COUNT(*) FROM roles WHERE tenant_id = $1;

-- name: GetRoleWithPermissions :many
SELECT
    r.*,
    p.id AS permission_id,
    p.resource,
    p.action,
    p.description AS permission_description
FROM
    roles r
    LEFT JOIN role_permissions rp ON rp.role_id = r.id
    LEFT JOIN permissions p ON p.id = rp.permission_id
WHERE
    r.id = $1;