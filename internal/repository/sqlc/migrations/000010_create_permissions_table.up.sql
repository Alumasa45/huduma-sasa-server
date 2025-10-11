-- Permissions table (system-wide)
-- Permissions are global and not tenant-specific
CREATE TABLE permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    resource VARCHAR(50) NOT NULL,
    action VARCHAR(50) NOT NULL,
    description TEXT,
    created_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT NOW(),
        UNIQUE (resource, action)
);

-- Indexes
CREATE INDEX idx_permissions_resource ON permissions (resource);

CREATE INDEX idx_permissions_action ON permissions (action);

-- Comments
COMMENT ON
TABLE permissions IS 'System-wide permissions that can be assigned to roles';

COMMENT ON COLUMN permissions.resource IS 'The resource being protected (e.g., appointments, users, agent)';

COMMENT ON COLUMN permissions.action IS 'The action allowed on the resource (e.g., create, read, update, delete)';