-- Audit log for authentication events
CREATE TABLE auth_audit_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    user_id UUID REFERENCES users (id) ON DELETE SET NULL,
    event_type VARCHAR(50) NOT NULL, -- login, logout, token_refresh, key_created, etc.
    ip_address INET,
    user_agent TEXT,
    success BOOLEAN NOT NULL,
    error_message TEXT,
    metadata JSONB,
    created_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT NOW()
);

-- Performance indexes
CREATE INDEX idx_auth_audit_log_user_id ON auth_audit_log (user_id);

CREATE INDEX idx_auth_audit_log_created_at ON auth_audit_log (created_at);

CREATE INDEX idx_auth_audit_log_event_type ON auth_audit_log (event_type);

CREATE INDEX idx_auth_audit_log_success ON auth_audit_log (success);

CREATE INDEX idx_auth_audit_log_ip_address ON auth_audit_log (ip_address);