-- Service accounts table for AI agents and automated systems
CREATE TABLE service_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    is_active BOOLEAN DEFAULT true,
    created_by UUID REFERENCES users (id) ON DELETE SET NULL,
    created_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT NOW(),
        updated_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_service_accounts_tenant_id ON service_accounts (tenant_id);

CREATE INDEX idx_service_accounts_created_by ON service_accounts (created_by);

CREATE INDEX idx_service_accounts_is_active ON service_accounts (is_active);

-- Comments
COMMENT ON
TABLE service_accounts IS 'Service accounts for AI agents and automated systems';

COMMENT ON COLUMN service_accounts.name IS 'Human-readable name for the service account';

COMMENT ON COLUMN service_accounts.created_by IS 'User who created this service account';