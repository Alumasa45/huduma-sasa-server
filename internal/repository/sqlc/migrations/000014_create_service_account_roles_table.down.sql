-- Drop service_account_roles table
DROP INDEX IF EXISTS idx_service_account_roles_expires_at;

DROP INDEX IF EXISTS idx_service_account_roles_assigned_by;

DROP INDEX IF EXISTS idx_service_account_roles_role_id;

DROP INDEX IF EXISTS idx_service_account_roles_service_account_id;

DROP TABLE IF EXISTS service_account_roles;