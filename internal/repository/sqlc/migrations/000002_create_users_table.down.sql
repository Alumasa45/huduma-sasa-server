-- 1. Drop indexes
DROP INDEX IF EXISTS idx_users_tenant_id;

DROP INDEX IF EXISTS idx_users_email;

-- 2. Drop constraints
ALTER TABLE users DROP CONSTRAINT IF EXISTS fk_users_tenant_id;

-- 3. Drop the table
DROP TABLE users;