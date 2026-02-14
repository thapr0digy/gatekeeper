-- Rollback Workspace Conflict Resolution Schema
-- This migration removes all conflict resolution capabilities

-- Drop functions
DROP FUNCTION IF EXISTS get_workspace_conflict_trends(INTEGER, VARCHAR);
DROP FUNCTION IF EXISTS auto_escalate_stale_conflicts(INTEGER);
DROP FUNCTION IF EXISTS get_conflict_resolution_recommendations(UUID);
DROP FUNCTION IF EXISTS cleanup_old_workspace_conflicts(INTEGER);
DROP FUNCTION IF EXISTS get_workspace_conflict_stats(UUID, VARCHAR, TIMESTAMP);

-- Drop triggers
DROP TRIGGER IF EXISTS update_workspace_conflict_notifications_updated_at ON workspace_conflict_notifications;
DROP TRIGGER IF EXISTS update_workspace_conflict_rules_updated_at ON workspace_conflict_rules;
DROP TRIGGER IF EXISTS update_workspace_conflicts_updated_at ON workspace_conflicts;

-- Drop indexes
-- Notification indexes
DROP INDEX IF EXISTS idx_workspace_conflict_notifications_unread;
DROP INDEX IF EXISTS idx_workspace_conflict_notifications_failed_retry;
DROP INDEX IF EXISTS idx_workspace_conflict_notifications_pending;
DROP INDEX IF EXISTS idx_workspace_conflict_notifications_created_at;
DROP INDEX IF EXISTS idx_workspace_conflict_notifications_status;
DROP INDEX IF EXISTS idx_workspace_conflict_notifications_type;
DROP INDEX IF EXISTS idx_workspace_conflict_notifications_recipient;
DROP INDEX IF EXISTS idx_workspace_conflict_notifications_conflict;

-- Rule indexes
DROP INDEX IF EXISTS idx_workspace_conflict_rules_matching;
DROP INDEX IF EXISTS idx_workspace_conflict_rules_created_by;
DROP INDEX IF EXISTS idx_workspace_conflict_rules_priority;
DROP INDEX IF EXISTS idx_workspace_conflict_rules_active;
DROP INDEX IF EXISTS idx_workspace_conflict_rules_strategy;
DROP INDEX IF EXISTS idx_workspace_conflict_rules_resource_type;
DROP INDEX IF EXISTS idx_workspace_conflict_rules_type;

-- Conflict indexes
DROP INDEX IF EXISTS idx_workspace_conflicts_auto_resolve;
DROP INDEX IF EXISTS idx_workspace_conflicts_retry;
DROP INDEX IF EXISTS idx_workspace_conflicts_escalated;
DROP INDEX IF EXISTS idx_workspace_conflicts_critical;
DROP INDEX IF EXISTS idx_workspace_conflicts_pending;
DROP INDEX IF EXISTS idx_workspace_conflicts_escalated_by;
DROP INDEX IF EXISTS idx_workspace_conflicts_resolved_by;
DROP INDEX IF EXISTS idx_workspace_conflicts_detected_at;
DROP INDEX IF EXISTS idx_workspace_conflicts_escalation;
DROP INDEX IF EXISTS idx_workspace_conflicts_auto_resolution;
DROP INDEX IF EXISTS idx_workspace_conflicts_resolution_status;
DROP INDEX IF EXISTS idx_workspace_conflicts_severity;
DROP INDEX IF EXISTS idx_workspace_conflicts_type;
DROP INDEX IF EXISTS idx_workspace_conflicts_resource;
DROP INDEX IF EXISTS idx_workspace_conflicts_sync_status;

-- Remove foreign key constraints
ALTER TABLE workspace_conflict_notifications
    DROP CONSTRAINT IF EXISTS fk_workspace_conflict_notifications_recipient;

ALTER TABLE workspace_conflict_notifications
    DROP CONSTRAINT IF EXISTS fk_workspace_conflict_notifications_conflict;

ALTER TABLE workspace_conflict_rules
    DROP CONSTRAINT IF EXISTS fk_workspace_conflict_rules_created_by;

ALTER TABLE workspace_conflicts
    DROP CONSTRAINT IF EXISTS fk_workspace_conflicts_escalated_by;

ALTER TABLE workspace_conflicts
    DROP CONSTRAINT IF EXISTS fk_workspace_conflicts_resolved_by;

ALTER TABLE workspace_conflicts
    DROP CONSTRAINT IF EXISTS fk_workspace_conflicts_sync_status;

-- Drop tables
DROP TABLE IF EXISTS workspace_conflict_notifications;
DROP TABLE IF EXISTS workspace_conflict_rules;
DROP TABLE IF EXISTS workspace_conflicts;