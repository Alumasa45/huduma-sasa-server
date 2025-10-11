-- User-Role mapping table (many-to-many)
-- Links human users to their roles
CREATE TABLE user_roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    assigned_by UUID REFERENCES users (id) ON DELETE SET NULL,
    assigned_at TIMESTAMP
    WITH
        TIME ZONE DEFAULT NOW(),
        expires_at TIMESTAMP
    WITH
        TIME ZONE,
        UNIQUE (user_id, role_id)
);

-- Indexes
CREATE INDEX idx_user_roles_user_id ON user_roles (user_id);

CREATE INDEX idx_user_roles_role_id ON user_roles (role_id);

CREATE INDEX idx_user_roles_assigned_by ON user_roles (assigned_by);

CREATE INDEX idx_user_roles_expires_at ON user_roles (expires_at);

-- Comments
COMMENT ON
TABLE user_roles IS 'Maps human users to roles (many-to-many relationship)';

COMMENT ON COLUMN user_roles.user_id IS 'The human user being assigned a role';

COMMENT ON COLUMN user_roles.role_id IS 'The role being assigned to the user';

COMMENT ON COLUMN user_roles.assigned_by IS 'The user who assigned this role (for audit trail)';

COMMENT ON COLUMN user_roles.expires_at IS 'Optional expiration date for time-bound role assignments';