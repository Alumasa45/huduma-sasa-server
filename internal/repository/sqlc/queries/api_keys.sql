-- name: CreateAPIKey :one
INSERT INTO
    api_keys (
        user_id,
        key_hash,
        name,
        description,
        expires_at
    )
VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: GetAPIKeyByHash :one
SELECT *
FROM api_keys
WHERE
    key_hash = $1
    AND is_active = true
    AND revoked_at IS NULL
    AND (
        expires_at IS NULL
        OR expires_at > NOW()
    );

-- name: GetAPIKeyByID :one
SELECT * FROM api_keys WHERE id = $1;

-- name: ListAPIKeysByUserID :many
SELECT * FROM api_keys WHERE user_id = $1 ORDER BY created_at DESC;

-- name: ListActiveAPIKeysByUserID :many
SELECT *
FROM api_keys
WHERE
    user_id = $1
    AND is_active = true
    AND revoked_at IS NULL
ORDER BY created_at DESC;

-- name: UpdateAPIKeyLastUsed :exec
UPDATE api_keys
SET
    last_used_at = NOW(),
    updated_at = NOW()
WHERE
    id = $1;

-- name: UpdateAPIKeyName :one
UPDATE api_keys
SET
    name = $2,
    description = $3,
    updated_at = NOW()
WHERE
    id = $1 RETURNING *;

-- name: RevokeAPIKey :exec
UPDATE api_keys
SET
    is_active = false,
    revoked_at = NOW(),
    updated_at = NOW()
WHERE
    id = $1;

-- name: RevokeAllUserAPIKeys :exec
UPDATE api_keys
SET
    is_active = false,
    revoked_at = NOW(),
    updated_at = NOW()
WHERE
    user_id = $1
    AND is_active = true;

-- name: DeleteAPIKey :exec
DELETE FROM api_keys WHERE id = $1;

-- name: DeleteExpiredAPIKeys :exec
DELETE FROM api_keys
WHERE
    expires_at IS NOT NULL
    AND expires_at < NOW();

-- name: CountActiveAPIKeysByUser :one
SELECT COUNT(*)
FROM api_keys
WHERE
    user_id = $1
    AND is_active = true
    AND revoked_at IS NULL
    AND (
        expires_at IS NULL
        OR expires_at > NOW()
    );

-- name: GetAPIKeyUsageStats :one
SELECT
    COUNT(*) as total_keys,
    COUNT(
        CASE
            WHEN is_active = true
            AND revoked_at IS NULL THEN 1
        END
    ) as active_keys,
    COUNT(
        CASE
            WHEN last_used_at IS NOT NULL THEN 1
        END
    ) as used_keys,
    MAX(last_used_at) as last_used
FROM api_keys
WHERE
    user_id = $1;