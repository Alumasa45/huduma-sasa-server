-- name: CreateUserSession :one
INSERT INTO
    user_sessions (
        user_id,
        session_token,
        ip_address,
        user_agent,
        expires_at
    )
VALUES ($1, $2, $3, $4, $5) RETURNING *;

-- name: GetSessionByToken :one
SELECT *
FROM user_sessions
WHERE
    session_token = $1
    AND is_active = true
    AND expires_at > NOW();

-- name: GetSessionByID :one
SELECT * FROM user_sessions WHERE id = $1;

-- name: ListSessionsByUserID :many
SELECT *
FROM user_sessions
WHERE
    user_id = $1
ORDER BY created_at DESC;

-- name: ListActiveSessionsByUserID :many
SELECT *
FROM user_sessions
WHERE
    user_id = $1
    AND is_active = true
    AND expires_at > NOW()
ORDER BY last_accessed_at DESC;

-- name: UpdateSessionActivity :exec
UPDATE user_sessions
SET
    last_accessed_at = NOW()
WHERE
    session_token = $1;

-- name: DeactivateSession :exec
UPDATE user_sessions
SET
    is_active = false
WHERE
    session_token = $1;

-- name: DeactivateAllUserSessions :exec
UPDATE user_sessions
SET
    is_active = false
WHERE
    user_id = $1
    AND is_active = true;

-- name: DeleteSession :exec
DELETE FROM user_sessions WHERE session_token = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM user_sessions WHERE expires_at < NOW();

-- name: DeleteInactiveSessions :exec
DELETE FROM user_sessions WHERE is_active = false;

-- name: CountActiveSessionsByUser :one
SELECT COUNT(*)
FROM user_sessions
WHERE
    user_id = $1
    AND is_active = true
    AND expires_at > NOW();

-- name: GetSessionStats :one
SELECT
    COUNT(*) as total_sessions,
    COUNT(
        CASE
            WHEN is_active = true
            AND expires_at > NOW() THEN 1
        END
    ) as active_sessions,
    COUNT(
        CASE
            WHEN is_active = false THEN 1
        END
    ) as inactive_sessions,
    MAX(last_accessed_at) as last_activity
FROM user_sessions
WHERE
    user_id = $1;