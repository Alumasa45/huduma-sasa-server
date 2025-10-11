-- Drop service accounts table
DROP INDEX IF EXISTS idx_service_accounts_is_active;

DROP INDEX IF EXISTS idx_service_accounts_created_by;

DROP INDEX IF EXISTS idx_service_accounts_tenant_id;

DROP TABLE IF EXISTS service_accounts;