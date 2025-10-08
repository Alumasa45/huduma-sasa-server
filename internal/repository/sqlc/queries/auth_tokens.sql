-- name: CreateAuthToken :one
INSERT INTO
    auth_tokens (
        user_id,
        token_type,
        token_hash,
        expires_at,
        client_info
    )
VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: GetAuthTokenByHash :one
SELECT *
FROM auth_tokens
WHERE
    token_hash = $1
    AND revoked_at IS NULL
    AND expires_at > NOW();

-- name: GetAuthTokensByUserID :many
SELECT *
FROM auth_tokens
WHERE
    user_id = $1
    AND revoked_at IS NULL
ORDER BY created_at DESC;

-- name: GetAuthTokensByUserIDAndType :many
SELECT *
FROM auth_tokens
WHERE
    user_id = $1
    AND token_type = $2
    AND revoked_at IS NULL
ORDER BY created_at DESC;

-- name: RevokeAuthToken :exec
UPDATE auth_tokens
SET
    revoked_at = NOW(),
    updated_at = NOW()
WHERE
    token_hash = $1;

-- name: RevokeAllUserTokens :exec
UPDATE auth_tokens
SET
    revoked_at = NOW(),
    updated_at = NOW()
WHERE
    user_id = $1
    AND revoked_at IS NULL;

-- name: RevokeAllUserTokensByType :exec
UPDATE auth_tokens
SET
    revoked_at = NOW(),
    updated_at = NOW()
WHERE
    user_id = $1
    AND token_type = $2
    AND revoked_at IS NULL;

-- name: DeleteExpiredTokens :exec
DELETE FROM auth_tokens WHERE expires_at < NOW();

-- name: DeleteRevokedTokens :exec
DELETE FROM auth_tokens WHERE revoked_at IS NOT NULL;

-- name: CountActiveTokensByUser :one
SELECT COUNT(*)
FROM auth_tokens
WHERE
    user_id = $1
    AND revoked_at IS NULL
    AND expires_at > NOW();

-- name: GetActiveTokensByUser :many
SELECT *
FROM auth_tokens
WHERE
    user_id = $1
    AND revoked_at IS NULL
    AND expires_at > NOW()
ORDER BY created_at DESC;