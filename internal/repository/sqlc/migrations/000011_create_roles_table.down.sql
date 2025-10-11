-- Drop roles table
DROP INDEX IF EXISTS idx_roles_is_system_role;

DROP INDEX IF EXISTS idx_roles_name;

DROP INDEX IF EXISTS idx_roles_tenant_id;

DROP TABLE IF EXISTS roles;