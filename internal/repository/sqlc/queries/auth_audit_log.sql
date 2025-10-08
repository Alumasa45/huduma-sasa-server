-- name: CreateAuthAuditLog :one
INSERT INTO
    auth_audit_log (
        user_id,
        event_type,
        ip_address,
        user_agent,
        success,
        error_message,
        metadata
    )
VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *;

-- name: GetAuditLogsByUserID :many
SELECT *
FROM auth_audit_log
WHERE
    user_id = $1
ORDER BY created_at DESC;

-- name: GetAuditLogsByUserIDAndType :many
SELECT *
FROM auth_audit_log
WHERE
    user_id = $1
    AND event_type = $2
ORDER BY created_at DESC;

-- name: GetAuditLogsByEventType :many
SELECT *
FROM auth_audit_log
WHERE
    event_type = $1
ORDER BY created_at DESC;

-- name: GetRecentAuditLogs :many
SELECT * FROM auth_audit_log ORDER BY created_at DESC LIMIT $1;

-- name: GetRecentAuditLogsByUser :many
SELECT *
FROM auth_audit_log
WHERE
    user_id = $1
ORDER BY created_at DESC
LIMIT $2;

-- name: GetFailedLoginAttempts :many
SELECT *
FROM auth_audit_log
WHERE
    event_type = 'login'
    AND success = false
ORDER BY created_at DESC;

-- name: GetFailedLoginAttemptsByUser :many
SELECT *
FROM auth_audit_log
WHERE
    user_id = $1
    AND event_type = 'login'
    AND success = false
ORDER BY created_at DESC;

-- name: GetFailedLoginAttemptsByIP :many
SELECT *
FROM auth_audit_log
WHERE
    ip_address = $1
    AND event_type = 'login'
    AND success = false
ORDER BY created_at DESC;

-- name: CountFailedLoginAttemptsByUser :one
SELECT COUNT(*)
FROM auth_audit_log
WHERE
    user_id = $1
    AND event_type = 'login'
    AND success = false
    AND created_at > NOW() - INTERVAL '15 minutes';

-- name: CountFailedLoginAttemptsByIP :one
SELECT COUNT(*)
FROM auth_audit_log
WHERE
    ip_address = $1
    AND event_type = 'login'
    AND success = false
    AND created_at > NOW() - INTERVAL '15 minutes';

-- name: GetAuditLogStats :one
SELECT
    COUNT(*) as total_events,
    COUNT(
        CASE
            WHEN success = true THEN 1
        END
    ) as successful_events,
    COUNT(
        CASE
            WHEN success = false THEN 1
        END
    ) as failed_events,
    COUNT(
        CASE
            WHEN event_type = 'login' THEN 1
        END
    ) as login_attempts,
    COUNT(
        CASE
            WHEN event_type = 'logout' THEN 1
        END
    ) as logout_events,
    COUNT(
        CASE
            WHEN event_type = 'token_refresh' THEN 1
        END
    ) as token_refreshes,
    COUNT(
        CASE
            WHEN event_type = 'api_key_created' THEN 1
        END
    ) as api_key_creations
FROM auth_audit_log
WHERE
    created_at > NOW() - INTERVAL '24 hours';

-- name: CleanupOldAuditLogs :exec
DELETE FROM auth_audit_log
WHERE
    created_at < NOW() - INTERVAL '90 days';