-- Rollback Workspace Delta Synchronization Schema
-- This migration removes delta synchronization support

-- Drop helper functions
DROP FUNCTION IF EXISTS get_delta_sync_efficiency_summary(VARCHAR, INTEGER);
DROP FUNCTION IF EXISTS cleanup_old_workspace_delta_changes(INTEGER);
DROP FUNCTION IF EXISTS initialize_workspace_delta_states();

-- Drop triggers
DROP TRIGGER IF EXISTS update_workspace_delta_states_updated_at ON workspace_delta_states;
DROP TRIGGER IF EXISTS update_workspace_delta_changes_updated_at ON workspace_delta_changes;

-- Drop tables (foreign key constraints will be dropped automatically)
DROP TABLE IF EXISTS workspace_delta_sync_metrics;
DROP TABLE IF EXISTS workspace_delta_changes;
DROP TABLE IF EXISTS workspace_delta_states;