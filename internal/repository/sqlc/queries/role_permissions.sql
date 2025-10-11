-- name: GetRolePermission :one
SELECT * FROM role_permissions WHERE id = $1 LIMIT 1;

-- name: GetRolePermissionByRoleAndPermission :one
SELECT *
FROM role_permissions
WHERE
    role_id = $1
    AND permission_id = $2
LIMIT 1;

-- name: ListPermissionsByRole :many
SELECT p.*
FROM
    role_permissions rp
    JOIN permissions p ON p.id = rp.permission_id
WHERE
    rp.role_id = $1
ORDER BY p.resource, p.action;

-- name: ListRolesByPermission :many
SELECT r.*
FROM role_permissions rp
    JOIN roles r ON r.id = rp.role_id
WHERE
    rp.permission_id = $1
ORDER BY r.name;

-- name: AddPermissionToRole :one
INSERT INTO
    role_permissions (role_id, permission_id)
VALUES ($1, $2) RETURNING *;

-- name: RemovePermissionFromRole :exec
DELETE FROM role_permissions
WHERE
    role_id = $1
    AND permission_id = $2;

-- name: RemoveAllPermissionsFromRole :exec
DELETE FROM role_permissions WHERE role_id = $1;

-- name: CountPermissionsByRole :one
SELECT COUNT(*) FROM role_permissions WHERE role_id = $1;

-- name: RoleHasPermission :one
SELECT EXISTS (
        SELECT 1
        FROM role_permissions
        WHERE
            role_id = $1
            AND permission_id = $2
    );