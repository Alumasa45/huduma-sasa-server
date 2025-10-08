-- API keys for AI agents
CREATE TABLE api_keys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    key_hash VARCHAR(255) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    expires_at TIMESTAMP
    WITH
        TIME ZONE,
        created_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT NOW(),
        updated_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT NOW(),
        last_used_at TIMESTAMP
    WITH
        TIME ZONE,
        revoked_at TIMESTAMP
    WITH
        TIME ZONE,
        is_active BOOLEAN DEFAULT true
);

-- Performance indexes
CREATE INDEX idx_api_keys_user_id ON api_keys (user_id);

CREATE INDEX idx_api_keys_key_hash ON api_keys (key_hash);

CREATE INDEX idx_api_keys_expires_at ON api_keys (expires_at);

CREATE INDEX idx_api_keys_is_active ON api_keys (is_active);