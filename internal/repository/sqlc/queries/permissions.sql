-- name: GetPermission :one
SELECT * FROM permissions WHERE id = $1 LIMIT 1;

-- name: GetPermissionByResourceAction :one
SELECT *
FROM permissions
WHERE
    resource = $1
    AND action = $2
LIMIT 1;

-- name: ListPermissions :many
SELECT * FROM permissions ORDER BY resource, action;

-- name: ListPermissionsByResource :many
SELECT * FROM permissions WHERE resource = $1 ORDER BY action;

-- name: CreatePermission :one
INSERT INTO
    permissions (resource, action, description)
VALUES ($1, $2, $3) RETURNING *;

-- name: UpdatePermission :one
UPDATE permissions
SET
    description = $2
WHERE
    id = $1 RETURNING *;

-- name: DeletePermission :exec
DELETE FROM permissions WHERE id = $1;

-- name: CountPermissions :one
SELECT COUNT(*) FROM permissions;