-- Rollback workspace integration foundation
-- This migration removes all workspace-related tables and constraints

-- Drop triggers first
DROP TRIGGER IF EXISTS update_workspace_groups_updated_at ON workspace_groups;
DROP TRIGGER IF EXISTS update_workspace_org_units_updated_at ON workspace_org_units;
DROP TRIGGER IF EXISTS update_workspace_sync_statuses_updated_at ON workspace_sync_statuses;

-- Drop the trigger function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop tables in reverse dependency order
DROP TABLE IF EXISTS workspace_sync_statuses;
DROP TABLE IF EXISTS workspace_group_members;
DROP TABLE IF EXISTS workspace_org_units;
DROP TABLE IF EXISTS workspace_groups;