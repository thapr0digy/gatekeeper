-- Workspace Conflict Resolution Schema
-- This migration adds comprehensive conflict detection and resolution capabilities for workspace synchronization

-- Create workspace_conflicts table for tracking detected conflicts
CREATE TABLE workspace_conflicts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sync_status_id UUID NOT NULL,
    resource_type VARCHAR(20) NOT NULL,
    resource_id VARCHAR(255) NOT NULL,
    conflict_type VARCHAR(30) NOT NULL,
    severity VARCHAR(20) NOT NULL,

    -- Conflict sources and data
    source_count INTEGER NOT NULL,
    conflict_data TEXT,
    conflict_sources TEXT,

    -- Resolution tracking
    resolution_status VARCHAR(20) DEFAULT 'pending',
    resolution_strategy VARCHAR(30),
    resolution_data TEXT,
    resolved_at TIMESTAMP,
    resolved_by UUID,

    -- Auto-resolution tracking
    auto_resolution BOOLEAN DEFAULT false,
    auto_resolution_rule VARCHAR(100),
    retry_count INTEGER DEFAULT 0,
    next_retry_at TIMESTAMP,

    -- Escalation
    escalation_level INTEGER DEFAULT 0,
    escalated_at TIMESTAMP,
    escalated_by UUID,
    escalation_reason TEXT,

    -- Error tracking
    last_error TEXT,
    error_count INTEGER DEFAULT 0,

    -- Metadata
    detected_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create workspace_conflict_rules table for automated conflict resolution rules
CREATE TABLE workspace_conflict_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    resource_type VARCHAR(20),
    conflict_type VARCHAR(30) NOT NULL,
    strategy VARCHAR(30) NOT NULL,
    priority INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT true,
    max_severity VARCHAR(20),

    -- Rule configuration
    rule_config TEXT,
    success_count INTEGER DEFAULT 0,
    failure_count INTEGER DEFAULT 0,
    last_applied_at TIMESTAMP,

    -- Metadata
    created_by UUID NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create workspace_conflict_notifications table for conflict escalation notifications
CREATE TABLE workspace_conflict_notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conflict_id UUID NOT NULL,
    recipient_id UUID NOT NULL,
    notification_type VARCHAR(30) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',

    -- Notification content
    subject VARCHAR(200),
    message TEXT,
    notification_data TEXT,

    -- Delivery tracking
    sent_at TIMESTAMP,
    read_at TIMESTAMP,
    responded_at TIMESTAMP,
    delivery_attempts INTEGER DEFAULT 0,
    last_error TEXT,

    -- Metadata
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Add foreign key constraints
ALTER TABLE workspace_conflicts
    ADD CONSTRAINT fk_workspace_conflicts_sync_status
    FOREIGN KEY (sync_status_id) REFERENCES workspace_sync_statuses(id) ON DELETE CASCADE;

ALTER TABLE workspace_conflicts
    ADD CONSTRAINT fk_workspace_conflicts_resolved_by
    FOREIGN KEY (resolved_by) REFERENCES users(id) ON DELETE SET NULL;

ALTER TABLE workspace_conflicts
    ADD CONSTRAINT fk_workspace_conflicts_escalated_by
    FOREIGN KEY (escalated_by) REFERENCES users(id) ON DELETE SET NULL;

ALTER TABLE workspace_conflict_rules
    ADD CONSTRAINT fk_workspace_conflict_rules_created_by
    FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE RESTRICT;

ALTER TABLE workspace_conflict_notifications
    ADD CONSTRAINT fk_workspace_conflict_notifications_conflict
    FOREIGN KEY (conflict_id) REFERENCES workspace_conflicts(id) ON DELETE CASCADE;

ALTER TABLE workspace_conflict_notifications
    ADD CONSTRAINT fk_workspace_conflict_notifications_recipient
    FOREIGN KEY (recipient_id) REFERENCES users(id) ON DELETE CASCADE;

-- Create indexes for performance
-- Conflict indexes
CREATE INDEX idx_workspace_conflicts_sync_status ON workspace_conflicts(sync_status_id);
CREATE INDEX idx_workspace_conflicts_resource ON workspace_conflicts(resource_type, resource_id);
CREATE INDEX idx_workspace_conflicts_type ON workspace_conflicts(conflict_type);
CREATE INDEX idx_workspace_conflicts_severity ON workspace_conflicts(severity);
CREATE INDEX idx_workspace_conflicts_resolution_status ON workspace_conflicts(resolution_status);
CREATE INDEX idx_workspace_conflicts_auto_resolution ON workspace_conflicts(auto_resolution);
CREATE INDEX idx_workspace_conflicts_escalation ON workspace_conflicts(escalation_level);
CREATE INDEX idx_workspace_conflicts_detected_at ON workspace_conflicts(detected_at);
CREATE INDEX idx_workspace_conflicts_resolved_by ON workspace_conflicts(resolved_by);
CREATE INDEX idx_workspace_conflicts_escalated_by ON workspace_conflicts(escalated_by);

-- Composite indexes for efficient querying
CREATE INDEX idx_workspace_conflicts_pending ON workspace_conflicts(resolution_status, severity, detected_at)
    WHERE resolution_status = 'pending';

CREATE INDEX idx_workspace_conflicts_critical ON workspace_conflicts(severity, resolution_status, detected_at)
    WHERE severity = 'critical';

CREATE INDEX idx_workspace_conflicts_escalated ON workspace_conflicts(resolution_status, escalation_level)
    WHERE resolution_status = 'escalated';

CREATE INDEX idx_workspace_conflicts_retry ON workspace_conflicts(resolution_status, next_retry_at, retry_count)
    WHERE resolution_status IN ('failed', 'pending') AND next_retry_at IS NOT NULL AND retry_count < 5;

CREATE INDEX idx_workspace_conflicts_auto_resolve ON workspace_conflicts(resolution_status, severity, error_count, escalation_level)
    WHERE resolution_status = 'pending' AND severity = 'low' AND error_count < 3 AND escalation_level = 0;

-- Rule indexes
CREATE INDEX idx_workspace_conflict_rules_type ON workspace_conflict_rules(conflict_type);
CREATE INDEX idx_workspace_conflict_rules_resource_type ON workspace_conflict_rules(resource_type);
CREATE INDEX idx_workspace_conflict_rules_strategy ON workspace_conflict_rules(strategy);
CREATE INDEX idx_workspace_conflict_rules_active ON workspace_conflict_rules(is_active);
CREATE INDEX idx_workspace_conflict_rules_priority ON workspace_conflict_rules(priority DESC);
CREATE INDEX idx_workspace_conflict_rules_created_by ON workspace_conflict_rules(created_by);

-- Composite index for rule matching
CREATE INDEX idx_workspace_conflict_rules_matching ON workspace_conflict_rules(is_active, conflict_type, priority DESC)
    WHERE is_active = true;

-- Notification indexes
CREATE INDEX idx_workspace_conflict_notifications_conflict ON workspace_conflict_notifications(conflict_id);
CREATE INDEX idx_workspace_conflict_notifications_recipient ON workspace_conflict_notifications(recipient_id);
CREATE INDEX idx_workspace_conflict_notifications_type ON workspace_conflict_notifications(notification_type);
CREATE INDEX idx_workspace_conflict_notifications_status ON workspace_conflict_notifications(status);
CREATE INDEX idx_workspace_conflict_notifications_created_at ON workspace_conflict_notifications(created_at);

-- Composite indexes for notification queries
CREATE INDEX idx_workspace_conflict_notifications_pending ON workspace_conflict_notifications(status, created_at)
    WHERE status = 'pending';

CREATE INDEX idx_workspace_conflict_notifications_failed_retry ON workspace_conflict_notifications(status, delivery_attempts)
    WHERE status = 'failed' AND delivery_attempts < 3;

CREATE INDEX idx_workspace_conflict_notifications_unread ON workspace_conflict_notifications(recipient_id, status, created_at DESC)
    WHERE status IN ('sent', 'pending');

-- Add check constraints for data integrity
ALTER TABLE workspace_conflicts
    ADD CONSTRAINT chk_workspace_conflicts_resource_type
    CHECK (resource_type IN ('users', 'groups', 'org_units', 'members'));

ALTER TABLE workspace_conflicts
    ADD CONSTRAINT chk_workspace_conflicts_conflict_type
    CHECK (conflict_type IN (
        'field_mismatch', 'hierarchy_loop', 'parent_mismatch', 'duplicate',
        'access_denied', 'data_inconsistency', 'timestamp', 'group_nesting',
        'membership_loop', 'quota_violation'
    ));

ALTER TABLE workspace_conflicts
    ADD CONSTRAINT chk_workspace_conflicts_severity
    CHECK (severity IN ('low', 'medium', 'high', 'critical'));

ALTER TABLE workspace_conflicts
    ADD CONSTRAINT chk_workspace_conflicts_resolution_status
    CHECK (resolution_status IN ('pending', 'processing', 'resolved', 'failed', 'skipped', 'escalated', 'ignored'));

ALTER TABLE workspace_conflicts
    ADD CONSTRAINT chk_workspace_conflicts_resolution_strategy
    CHECK (resolution_strategy IN (
        'last_write_wins', 'priority_based', 'manual_review', 'merge',
        'source_preference', 'field_level', 'ignore', 'fallback'
    ) OR resolution_strategy IS NULL);

ALTER TABLE workspace_conflicts
    ADD CONSTRAINT chk_workspace_conflicts_source_count_positive
    CHECK (source_count > 0);

ALTER TABLE workspace_conflicts
    ADD CONSTRAINT chk_workspace_conflicts_escalation_level_positive
    CHECK (escalation_level >= 0);

ALTER TABLE workspace_conflicts
    ADD CONSTRAINT chk_workspace_conflicts_retry_count_positive
    CHECK (retry_count >= 0);

ALTER TABLE workspace_conflicts
    ADD CONSTRAINT chk_workspace_conflicts_error_count_positive
    CHECK (error_count >= 0);

ALTER TABLE workspace_conflict_rules
    ADD CONSTRAINT chk_workspace_conflict_rules_resource_type
    CHECK (resource_type IN ('users', 'groups', 'org_units', 'members') OR resource_type IS NULL);

ALTER TABLE workspace_conflict_rules
    ADD CONSTRAINT chk_workspace_conflict_rules_conflict_type
    CHECK (conflict_type IN (
        'field_mismatch', 'hierarchy_loop', 'parent_mismatch', 'duplicate',
        'access_denied', 'data_inconsistency', 'timestamp', 'group_nesting',
        'membership_loop', 'quota_violation'
    ));

ALTER TABLE workspace_conflict_rules
    ADD CONSTRAINT chk_workspace_conflict_rules_strategy
    CHECK (strategy IN (
        'last_write_wins', 'priority_based', 'manual_review', 'merge',
        'source_preference', 'field_level', 'ignore', 'fallback'
    ));

ALTER TABLE workspace_conflict_rules
    ADD CONSTRAINT chk_workspace_conflict_rules_max_severity
    CHECK (max_severity IN ('low', 'medium', 'high', 'critical') OR max_severity IS NULL);

ALTER TABLE workspace_conflict_rules
    ADD CONSTRAINT chk_workspace_conflict_rules_counts_positive
    CHECK (success_count >= 0 AND failure_count >= 0);

ALTER TABLE workspace_conflict_notifications
    ADD CONSTRAINT chk_workspace_conflict_notifications_type
    CHECK (notification_type IN ('escalation', 'critical', 'resolved', 'retry_failed', 'manual_action'));

ALTER TABLE workspace_conflict_notifications
    ADD CONSTRAINT chk_workspace_conflict_notifications_status
    CHECK (status IN ('pending', 'sent', 'read', 'responded', 'failed', 'cancelled'));

ALTER TABLE workspace_conflict_notifications
    ADD CONSTRAINT chk_workspace_conflict_notifications_delivery_attempts_positive
    CHECK (delivery_attempts >= 0);

-- Apply updated_at triggers to conflict tables
CREATE TRIGGER update_workspace_conflicts_updated_at
    BEFORE UPDATE ON workspace_conflicts
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_workspace_conflict_rules_updated_at
    BEFORE UPDATE ON workspace_conflict_rules
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_workspace_conflict_notifications_updated_at
    BEFORE UPDATE ON workspace_conflict_notifications
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Create functions for conflict management

-- Function to get conflict statistics
CREATE OR REPLACE FUNCTION get_workspace_conflict_stats(
    sync_status_id_param UUID DEFAULT NULL,
    resource_type_param VARCHAR(20) DEFAULT NULL,
    since_param TIMESTAMP DEFAULT (CURRENT_TIMESTAMP - INTERVAL '24 hours')
)
RETURNS TABLE (
    total_conflicts BIGINT,
    pending_conflicts BIGINT,
    resolved_conflicts BIGINT,
    escalated_conflicts BIGINT,
    critical_conflicts BIGINT,
    auto_resolution_rate DECIMAL(5,2),
    avg_resolution_time_minutes DECIMAL(10,2)
) AS $$
BEGIN
    RETURN QUERY
    WITH conflict_counts AS (
        SELECT
            COUNT(*) as total,
            COUNT(*) FILTER (WHERE resolution_status = 'pending') as pending,
            COUNT(*) FILTER (WHERE resolution_status = 'resolved') as resolved,
            COUNT(*) FILTER (WHERE resolution_status = 'escalated') as escalated,
            COUNT(*) FILTER (WHERE severity = 'critical') as critical,
            COUNT(*) FILTER (WHERE resolution_status = 'resolved' AND auto_resolution = true) as auto_resolved
        FROM workspace_conflicts
        WHERE detected_at >= since_param
        AND (sync_status_id_param IS NULL OR sync_status_id = sync_status_id_param)
        AND (resource_type_param IS NULL OR resource_type = resource_type_param)
    ),
    resolution_times AS (
        SELECT
            AVG(EXTRACT(EPOCH FROM (resolved_at - detected_at)) / 60.0) as avg_minutes
        FROM workspace_conflicts
        WHERE resolved_at IS NOT NULL
        AND detected_at >= since_param
        AND (sync_status_id_param IS NULL OR sync_status_id = sync_status_id_param)
        AND (resource_type_param IS NULL OR resource_type = resource_type_param)
    )
    SELECT
        cc.total,
        cc.pending,
        cc.resolved,
        cc.escalated,
        cc.critical,
        CASE WHEN cc.total > 0 THEN (cc.auto_resolved::DECIMAL / cc.total) * 100 ELSE 0 END,
        COALESCE(rt.avg_minutes, 0)
    FROM conflict_counts cc, resolution_times rt;
END;
$$ LANGUAGE plpgsql;

-- Function to clean up old resolved conflicts
CREATE OR REPLACE FUNCTION cleanup_old_workspace_conflicts(retention_days INTEGER DEFAULT 90)
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM workspace_conflicts
    WHERE resolution_status = 'resolved'
    AND resolved_at < CURRENT_TIMESTAMP - INTERVAL '1 day' * retention_days;

    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Function to get conflict resolution recommendations
CREATE OR REPLACE FUNCTION get_conflict_resolution_recommendations(conflict_id_param UUID)
RETURNS TABLE (
    rule_id UUID,
    rule_name VARCHAR(100),
    strategy VARCHAR(30),
    priority INTEGER,
    success_rate DECIMAL(5,2),
    recommendation_score INTEGER
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        r.id,
        r.name,
        r.strategy,
        r.priority,
        CASE
            WHEN (r.success_count + r.failure_count) > 0
            THEN (r.success_count::DECIMAL / (r.success_count + r.failure_count)) * 100
            ELSE 0
        END as success_rate,
        -- Recommendation score based on priority and success rate
        r.priority +
        CASE
            WHEN (r.success_count + r.failure_count) > 0
            THEN ROUND((r.success_count::DECIMAL / (r.success_count + r.failure_count)) * 10)::INTEGER
            ELSE 5
        END as recommendation_score
    FROM workspace_conflict_rules r
    JOIN workspace_conflicts c ON c.id = conflict_id_param
    WHERE r.is_active = true
    AND r.conflict_type = c.conflict_type
    AND (r.resource_type IS NULL OR r.resource_type = c.resource_type)
    AND (r.max_severity IS NULL OR
         CASE r.max_severity
             WHEN 'low' THEN c.severity IN ('low')
             WHEN 'medium' THEN c.severity IN ('low', 'medium')
             WHEN 'high' THEN c.severity IN ('low', 'medium', 'high')
             WHEN 'critical' THEN c.severity IN ('low', 'medium', 'high', 'critical')
         END)
    ORDER BY recommendation_score DESC, r.priority DESC;
END;
$$ LANGUAGE plpgsql;

-- Function to auto-escalate long-running conflicts
CREATE OR REPLACE FUNCTION auto_escalate_stale_conflicts(max_age_hours INTEGER DEFAULT 24)
RETURNS INTEGER AS $$
DECLARE
    escalated_count INTEGER := 0;
    conflict_record RECORD;
BEGIN
    FOR conflict_record IN
        SELECT id, detected_at, conflict_type, severity
        FROM workspace_conflicts
        WHERE resolution_status = 'pending'
        AND escalation_level = 0
        AND detected_at < CURRENT_TIMESTAMP - INTERVAL '1 hour' * max_age_hours
        AND severity IN ('high', 'critical')
    LOOP
        UPDATE workspace_conflicts
        SET
            resolution_status = 'escalated',
            escalation_level = 1,
            escalated_at = CURRENT_TIMESTAMP,
            escalation_reason = 'Auto-escalated due to age (' || max_age_hours || ' hours)'
        WHERE id = conflict_record.id;

        escalated_count := escalated_count + 1;
    END LOOP;

    RETURN escalated_count;
END;
$$ LANGUAGE plpgsql;

-- Function to get conflict trend analysis
CREATE OR REPLACE FUNCTION get_workspace_conflict_trends(
    days_back INTEGER DEFAULT 30,
    resource_type_param VARCHAR(20) DEFAULT NULL
)
RETURNS TABLE (
    date_bucket DATE,
    conflict_type VARCHAR(30),
    severity VARCHAR(20),
    conflict_count BIGINT,
    resolution_rate DECIMAL(5,2)
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        DATE(detected_at) as date_bucket,
        c.conflict_type,
        c.severity,
        COUNT(*) as conflict_count,
        (COUNT(*) FILTER (WHERE resolution_status = 'resolved')::DECIMAL / COUNT(*)) * 100 as resolution_rate
    FROM workspace_conflicts c
    WHERE detected_at >= CURRENT_DATE - INTERVAL '1 day' * days_back
    AND (resource_type_param IS NULL OR resource_type = resource_type_param)
    GROUP BY DATE(detected_at), c.conflict_type, c.severity
    ORDER BY date_bucket DESC, conflict_count DESC;
END;
$$ LANGUAGE plpgsql;

-- Add comments for documentation
COMMENT ON TABLE workspace_conflicts IS 'Tracks data conflicts detected during workspace synchronization';
COMMENT ON TABLE workspace_conflict_rules IS 'Rules for automated conflict resolution';
COMMENT ON TABLE workspace_conflict_notifications IS 'Notifications for conflict escalations and status updates';

COMMENT ON COLUMN workspace_conflicts.conflict_type IS 'Type of conflict detected (field_mismatch, hierarchy_loop, etc.)';
COMMENT ON COLUMN workspace_conflicts.severity IS 'Severity level of the conflict (low, medium, high, critical)';
COMMENT ON COLUMN workspace_conflicts.resolution_status IS 'Current status of conflict resolution';
COMMENT ON COLUMN workspace_conflicts.auto_resolution IS 'Whether conflict was resolved automatically';
COMMENT ON COLUMN workspace_conflicts.escalation_level IS 'Number of times conflict has been escalated';

COMMENT ON COLUMN workspace_conflict_rules.strategy IS 'Resolution strategy to apply (last_write_wins, priority_based, etc.)';
COMMENT ON COLUMN workspace_conflict_rules.priority IS 'Rule priority (higher values processed first)';
COMMENT ON COLUMN workspace_conflict_rules.max_severity IS 'Maximum conflict severity this rule applies to';

COMMENT ON COLUMN workspace_conflict_notifications.notification_type IS 'Type of notification (escalation, critical, etc.)';
COMMENT ON COLUMN workspace_conflict_notifications.delivery_attempts IS 'Number of delivery attempts made';

COMMENT ON FUNCTION get_workspace_conflict_stats(UUID, VARCHAR, TIMESTAMP) IS 'Returns comprehensive conflict statistics for analysis';
COMMENT ON FUNCTION cleanup_old_workspace_conflicts(INTEGER) IS 'Removes old resolved conflicts to prevent table bloat';
COMMENT ON FUNCTION get_conflict_resolution_recommendations(UUID) IS 'Returns recommended resolution rules for a specific conflict';
COMMENT ON FUNCTION auto_escalate_stale_conflicts(INTEGER) IS 'Automatically escalates conflicts that have been pending too long';
COMMENT ON FUNCTION get_workspace_conflict_trends(INTEGER, VARCHAR) IS 'Returns trend analysis of conflicts over time';