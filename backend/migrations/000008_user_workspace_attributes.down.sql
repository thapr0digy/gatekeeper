-- Rollback workspace attributes from users table
-- This migration removes all workspace-specific columns from users

-- Drop indexes first
DROP INDEX IF EXISTS idx_users_employee_id_unique;
DROP INDEX IF EXISTS idx_users_last_workspace_sync;
DROP INDEX IF EXISTS idx_users_org_unit_id;
DROP INDEX IF EXISTS idx_users_location;
DROP INDEX IF EXISTS idx_users_employee_id;

-- Drop foreign key constraint
ALTER TABLE users DROP CONSTRAINT IF EXISTS fk_users_org_unit;

-- Drop columns
ALTER TABLE users
DROP COLUMN IF EXISTS last_workspace_sync,
DROP COLUMN IF EXISTS org_unit_id,
DROP COLUMN IF EXISTS phone_number,
DROP COLUMN IF EXISTS location,
DROP COLUMN IF EXISTS employee_id;