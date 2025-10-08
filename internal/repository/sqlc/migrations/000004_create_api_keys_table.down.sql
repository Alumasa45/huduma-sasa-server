DROP INDEX IF EXISTS idx_api_keys_is_active;

DROP INDEX IF EXISTS idx_api_keys_expires_at;

DROP INDEX IF EXISTS idx_api_keys_key_hash;

DROP INDEX IF EXISTS idx_api_keys_user_id;

DROP TABLE IF EXISTS api_keys;