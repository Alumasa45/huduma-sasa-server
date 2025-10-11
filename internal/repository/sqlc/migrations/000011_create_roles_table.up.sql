-- Roles table (tenant-scoped)
-- Roles are created per tenant for flexibility
CREATE TABLE roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    tenant_id UUID NOT NULL REFERENCES tenants (id) ON DELETE CASCADE,
    name VARCHAR(50) NOT NULL,
    description TEXT,
    is_system_role BOOLEAN DEFAULT false,
    created_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT NOW(),
        updated_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT NOW(),
        UNIQUE (tenant_id, name)
);

-- Indexes
CREATE INDEX idx_roles_tenant_id ON roles (tenant_id);

CREATE INDEX idx_roles_name ON roles (name);

CREATE INDEX idx_roles_is_system_role ON roles (is_system_role);

-- Comments
COMMENT ON
TABLE roles IS 'Tenant-specific roles that group permissions together';

COMMENT ON COLUMN roles.tenant_id IS 'The tenant this role belongs to';

COMMENT ON COLUMN roles.name IS 'Unique name of the role within the tenant (e.g., admin, receptionist, ai_agent)';

COMMENT ON COLUMN roles.is_system_role IS 'System roles are protected and cannot be deleted or modified';