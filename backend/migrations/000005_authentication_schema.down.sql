-- Remove indexes
DROP INDEX IF EXISTS idx_base_assignments_active;
DROP INDEX IF EXISTS idx_base_assignments_role;
DROP INDEX IF EXISTS idx_base_assignments_user;
DROP INDEX IF EXISTS idx_base_assignments_application;
DROP INDEX IF EXISTS idx_user_roles_base_assignment_id;
DROP INDEX IF EXISTS idx_user_roles_access_source;
DROP INDEX IF EXISTS idx_refresh_tokens_revoked;
DROP INDEX IF EXISTS idx_refresh_tokens_expires_at;
DROP INDEX IF EXISTS idx_refresh_tokens_token_hash;
DROP INDEX IF EXISTS idx_refresh_tokens_user_id;
DROP INDEX IF EXISTS idx_users_git_hub_username;

-- Remove foreign key constraint
ALTER TABLE user_roles DROP CONSTRAINT IF EXISTS fk_user_roles_base_assignment;

-- Drop tables
DROP TABLE IF EXISTS base_assignments;
DROP TABLE IF EXISTS refresh_tokens;

-- Remove columns from user_roles table
ALTER TABLE user_roles DROP COLUMN IF EXISTS base_assignment_id;
ALTER TABLE user_roles DROP COLUMN IF EXISTS access_source;

-- Remove columns from users table
ALTER TABLE users DROP COLUMN IF EXISTS is_admin;
ALTER TABLE users DROP COLUMN IF EXISTS git_hub_username;