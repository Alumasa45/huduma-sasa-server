-- Step 1: Add new service_account_id column (nullable initially)
ALTER TABLE api_keys
ADD COLUMN service_account_id UUID REFERENCES service_accounts (id) ON DELETE CASCADE;

-- Step 2: Delete any existing API keys (since we're early in development)
DELETE FROM api_keys;

-- Step 3: Drop the old foreign key constraint and user_id column
ALTER TABLE api_keys DROP CONSTRAINT IF EXISTS api_keys_user_id_fkey;

ALTER TABLE api_keys DROP COLUMN user_id;

-- Step 4: Make service_account_id NOT NULL
ALTER TABLE api_keys
ALTER COLUMN service_account_id
SET
    NOT NULL;

-- Step 5: Update indexes
DROP INDEX IF EXISTS idx_api_keys_user_id;

CREATE INDEX idx_api_keys_service_account_id ON api_keys (service_account_id);

-- Comment
COMMENT ON COLUMN api_keys.service_account_id IS 'Reference to the service account that owns this API key';