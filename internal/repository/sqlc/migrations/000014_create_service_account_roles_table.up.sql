-- Service Account-Role mapping table (many-to-many)
-- Links service accounts (AI agents) to their roles
CREATE TABLE service_account_roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    service_account_id UUID NOT NULL REFERENCES service_accounts (id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    assigned_by UUID REFERENCES users (id) ON DELETE SET NULL,
    assigned_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT NOW(),
        expires_at TIMESTAMP
    WITH
        TIME ZONE,
        UNIQUE (service_account_id, role_id)
);

-- Indexes
CREATE INDEX idx_service_account_roles_service_account_id ON service_account_roles (service_account_id);

CREATE INDEX idx_service_account_roles_role_id ON service_account_roles (role_id);

CREATE INDEX idx_service_account_roles_assigned_by ON service_account_roles (assigned_by);

CREATE INDEX idx_service_account_roles_expires_at ON service_account_roles (expires_at);

-- Comments
COMMENT ON
TABLE service_account_roles IS 'Maps service accounts (AI agents) to roles (many-to-many relationship)';

COMMENT ON COLUMN service_account_roles.service_account_id IS 'The service account being assigned a role';

COMMENT ON COLUMN service_account_roles.role_id IS 'The role being assigned to the service account';

COMMENT ON COLUMN service_account_roles.assigned_by IS 'The user who assigned this role (for audit trail)';

COMMENT ON COLUMN service_account_roles.expires_at IS 'Optional expiration date for time-bound role assignments';