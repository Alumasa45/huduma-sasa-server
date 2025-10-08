-- name: CreatePasswordResetToken :one
INSERT INTO
    password_reset_tokens (
        user_id,
        token_hash,
        expires_at
    )
VALUES ($1, $2, $3) RETURNING *;

-- name: GetPasswordResetTokenByHash :one
SELECT *
FROM password_reset_tokens
WHERE
    token_hash = $1
    AND expires_at > NOW()
    AND used_at IS NULL;

-- name: GetPasswordResetTokenByID :one
SELECT * FROM password_reset_tokens WHERE id = $1;

-- name: ListPasswordResetTokensByUserID :many
SELECT *
FROM password_reset_tokens
WHERE
    user_id = $1
ORDER BY created_at DESC;

-- name: MarkPasswordResetTokenUsed :exec
UPDATE password_reset_tokens
SET
    used_at = NOW()
WHERE
    token_hash = $1;

-- name: DeletePasswordResetToken :exec
DELETE FROM password_reset_tokens WHERE id = $1;

-- name: DeleteExpiredPasswordResetTokens :exec
DELETE FROM password_reset_tokens WHERE expires_at < NOW();

-- name: DeleteUsedPasswordResetTokens :exec
DELETE FROM password_reset_tokens WHERE used_at IS NOT NULL;

-- name: DeleteAllUserPasswordResetTokens :exec
DELETE FROM password_reset_tokens WHERE user_id = $1;

-- name: CountActivePasswordResetTokensByUser :one
SELECT COUNT(*)
FROM password_reset_tokens
WHERE
    user_id = $1
    AND expires_at > NOW()
    AND used_at IS NULL;