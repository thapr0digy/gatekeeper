DROP INDEX IF EXISTS idx_user_roles_provisioning_status;
ALTER TABLE user_roles DROP COLUMN IF EXISTS provisioning_status;
