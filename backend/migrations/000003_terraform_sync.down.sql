-- Drop indexes
DROP INDEX IF EXISTS idx_terraform_sync_operations_provider;
DROP INDEX IF EXISTS idx_terraform_sync_operations_started_at;
DROP INDEX IF EXISTS idx_terraform_sync_operations_status;
DROP INDEX IF EXISTS idx_roles_sync_status;
DROP INDEX IF EXISTS idx_roles_parent_role;
DROP INDEX IF EXISTS idx_roles_external_resource_id;
DROP INDEX IF EXISTS idx_roles_terraform_key;
DROP INDEX IF EXISTS idx_terraform_resources_parent;
DROP INDEX IF EXISTS idx_terraform_resources_external_id;
DROP INDEX IF EXISTS idx_terraform_resources_key;
DROP INDEX IF EXISTS idx_terraform_resources_type;
DROP INDEX IF EXISTS idx_terraform_resources_provider;

-- Drop tables (in reverse dependency order)
DROP TABLE IF EXISTS terraform_sync_operations;
DROP TABLE IF EXISTS terraform_resources;

-- Remove terraform sync columns from roles table
ALTER TABLE roles DROP COLUMN IF EXISTS last_synced_at;
ALTER TABLE roles DROP COLUMN IF EXISTS sync_status;
ALTER TABLE roles DROP COLUMN IF EXISTS parent_role_id;
ALTER TABLE roles DROP COLUMN IF EXISTS external_resource_id;
ALTER TABLE roles DROP COLUMN IF EXISTS terraform_key;