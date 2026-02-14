-- Rollback enhanced permission system
-- This migration removes all permission-related tables and constraints

-- Drop triggers first
DROP TRIGGER IF EXISTS update_permission_groups_updated_at ON permission_groups;
DROP TRIGGER IF EXISTS update_user_permissions_updated_at ON user_permissions;
DROP TRIGGER IF EXISTS update_user_permission_groups_updated_at ON user_permission_groups;

-- Drop tables in reverse dependency order
DROP TABLE IF EXISTS user_permission_groups;
DROP TABLE IF EXISTS user_permissions;
DROP TABLE IF EXISTS permission_groups;