-- Reverse migration: Change back from service_account_id to user_id
-- WARNING: This will lose the service_account associations

-- Step 1: Add back user_id column (nullable initially)
ALTER TABLE api_keys
ADD COLUMN user_id UUID REFERENCES users (id) ON DELETE CASCADE;

-- Step 2: Drop service_account_id foreign key and column
ALTER TABLE api_keys
DROP CONSTRAINT IF EXISTS api_keys_service_account_id_fkey;

ALTER TABLE api_keys DROP COLUMN service_account_id;

-- Step 3: Update indexes
DROP INDEX IF EXISTS idx_api_keys_service_account_id;

CREATE INDEX idx_api_keys_user_id ON api_keys (user_id);

-- Note: user_id will be NULL for all existing records after rollback
-- You'll need to manually fix or delete API keys