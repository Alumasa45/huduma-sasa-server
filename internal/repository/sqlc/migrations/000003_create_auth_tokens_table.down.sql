DROP INDEX IF EXISTS idx_auth_tokens_token_hash;

DROP INDEX IF EXISTS idx_auth_tokens_revoked_at;

DROP INDEX IF EXISTS idx_auth_tokens_expires_at;

DROP INDEX IF EXISTS idx_auth_tokens_user_id;

DROP TABLE IF EXISTS auth_tokens;