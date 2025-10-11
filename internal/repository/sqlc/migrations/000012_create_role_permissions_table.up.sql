-- Role-Permission mapping table (many-to-many)
-- Links roles to their permissions
CREATE TABLE role_permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    role_id UUID NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES permissions (id) ON DELETE CASCADE,
    created_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT NOW(),
        UNIQUE (role_id, permission_id)
);

-- Indexes
CREATE INDEX idx_role_permissions_role_id ON role_permissions (role_id);

CREATE INDEX idx_role_permissions_permission_id ON role_permissions (permission_id);

-- Comments
COMMENT ON
TABLE role_permissions IS 'Maps roles to permissions (many-to-many relationship)';

COMMENT ON COLUMN role_permissions.role_id IS 'The role being granted permissions';

COMMENT ON COLUMN role_permissions.permission_id IS 'The permission being granted to the role';