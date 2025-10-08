-- Authentication tokens for human users
CREATE TABLE auth_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_type VARCHAR(20) NOT NULL CHECK (
        token_type IN ('access', 'refresh')
    ),
    token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP
    WITH
        TIME ZONE NOT NULL,
        created_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT NOW(),
        updated_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT NOW(),
        revoked_at TIMESTAMP
    WITH
        TIME ZONE,
        client_info JSONB, -- IP, user agent, etc.
        UNIQUE (
            user_id,
            token_type,
            token_hash
        )
);

-- Performance indexes
CREATE INDEX idx_auth_tokens_user_id ON auth_tokens (user_id);

CREATE INDEX idx_auth_tokens_expires_at ON auth_tokens (expires_at);

CREATE INDEX idx_auth_tokens_revoked_at ON auth_tokens (revoked_at);

CREATE INDEX idx_auth_tokens_token_hash ON auth_tokens (token_hash);