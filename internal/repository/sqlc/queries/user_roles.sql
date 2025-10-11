-- name: GetUserRole :one
SELECT * FROM user_roles WHERE id = $1 LIMIT 1;

-- name: GetUserRoleByUserAndRole :one
SELECT *
FROM user_roles
WHERE
    user_id = $1
    AND role_id = $2
LIMIT 1;

-- name: ListRolesByUser :many
SELECT r.*
FROM user_roles ur
    JOIN roles r ON r.id = ur.role_id
WHERE
    ur.user_id = $1
    AND (
        ur.expires_at IS NULL
        OR ur.expires_at > NOW()
    )
ORDER BY r.name;

-- name: ListUsersByRole :many
SELECT u.*
FROM user_roles ur
    JOIN users u ON u.id = ur.user_id
WHERE
    ur.role_id = $1
    AND (
        ur.expires_at IS NULL
        OR ur.expires_at > NOW()
    )
ORDER BY u.email;

-- name: ListUserPermissions :many
SELECT DISTINCT
    p.*
FROM
    user_roles ur
    JOIN role_permissions rp ON rp.role_id = ur.role_id
    JOIN permissions p ON p.id = rp.permission_id
WHERE
    ur.user_id = $1
    AND (
        ur.expires_at IS NULL
        OR ur.expires_at > NOW()
    )
ORDER BY p.resource, p.action;

-- name: AssignRoleToUser :one
INSERT INTO
    user_roles (
        user_id,
        role_id,
        assigned_by,
        expires_at
    )
VALUES ($1, $2, $3, $4) RETURNING *;

-- name: RemoveRoleFromUser :exec
DELETE FROM user_roles WHERE user_id = $1 AND role_id = $2;

-- name: RemoveAllRolesFromUser :exec
DELETE FROM user_roles WHERE user_id = $1;

-- name: UpdateUserRoleExpiry :one
UPDATE user_roles
SET
    expires_at = $3
WHERE
    user_id = $1
    AND role_id = $2 RETURNING *;

-- name: CountRolesByUser :one
SELECT COUNT(*)
FROM user_roles
WHERE
    user_id = $1
    AND (
        expires_at IS NULL
        OR expires_at > NOW()
    );

-- name: UserHasRole :one
SELECT EXISTS (
        SELECT 1
        FROM user_roles
        WHERE
            user_id = $1
            AND role_id = $2
            AND (
                expires_at IS NULL
                OR expires_at > NOW()
            )
    );

-- name: UserHasPermission :one
SELECT EXISTS (
        SELECT 1
        FROM
            user_roles ur
            JOIN role_permissions rp ON rp.role_id = ur.role_id
            JOIN permissions p ON p.id = rp.permission_id
        WHERE
            ur.user_id = $1
            AND p.resource = $2
            AND p.action = $3
            AND (
                ur.expires_at IS NULL
                OR ur.expires_at > NOW()
            )
    );