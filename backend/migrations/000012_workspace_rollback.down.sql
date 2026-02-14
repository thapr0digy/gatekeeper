-- Migration down: Workspace Rollback & Enhanced Audit System
-- This migration removes the workspace rollback system tables, views, and functions.

-- Drop views
DROP VIEW IF EXISTS workspace_rollback_metrics;
DROP VIEW IF EXISTS workspace_rollback_approvals;
DROP VIEW IF EXISTS workspace_active_rollbacks;

-- Drop functions and triggers
DROP TRIGGER IF EXISTS trigger_calculate_progress_percentage ON workspace_rollback_operations;
DROP TRIGGER IF EXISTS trigger_calculate_compression_ratio ON workspace_rollback_snapshots;
DROP TRIGGER IF EXISTS trigger_update_rollback_operation_updated_at ON workspace_rollback_operations;

DROP FUNCTION IF EXISTS calculate_progress_percentage();
DROP FUNCTION IF EXISTS calculate_compression_ratio();
DROP FUNCTION IF EXISTS update_rollback_operation_updated_at();
DROP FUNCTION IF EXISTS cleanup_expired_rollback_snapshots();

-- Drop tables in reverse dependency order
DROP TABLE IF EXISTS workspace_rollback_audit_entries;
DROP TABLE IF EXISTS workspace_rollback_validations;
DROP TABLE IF EXISTS workspace_rollback_operations;
DROP TABLE IF EXISTS workspace_rollback_snapshots;

-- Remove audit log entries related to rollback system initialization
DELETE FROM audit_logs WHERE action = 'workspace.rollback_system_initialized';