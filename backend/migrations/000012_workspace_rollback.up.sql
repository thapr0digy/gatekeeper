-- Migration: Workspace Rollback & Enhanced Audit System
-- This migration adds comprehensive rollback capabilities and enhanced audit trails
-- for the Enhanced Workspace Sync Service.

-- Create workspace rollback snapshots table
CREATE TABLE workspace_rollback_snapshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sync_status_id UUID NOT NULL,
    snapshot_type VARCHAR(30) NOT NULL,
    resource_type VARCHAR(20) NOT NULL,
    trigger_type VARCHAR(20) NOT NULL,

    -- Snapshot data (compressed JSON)
    snapshot_data TEXT,
    data_checksum VARCHAR(64) NOT NULL,
    compressed_size BIGINT NOT NULL DEFAULT 0,
    uncompressed_size BIGINT NOT NULL DEFAULT 0,
    compression_ratio DECIMAL(5,4) NOT NULL DEFAULT 0,

    -- State metadata
    record_count INTEGER NOT NULL DEFAULT 0,
    state_description TEXT,
    delta_token VARCHAR(255),
    previous_snapshot_id UUID,

    -- Rollback metadata
    is_rollback_target BOOLEAN NOT NULL DEFAULT FALSE,
    rollback_requirement VARCHAR(20) NOT NULL DEFAULT 'none',

    -- Lifecycle tracking
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP NULL,
    archived_at TIMESTAMP NULL,

    -- Constraints
    CONSTRAINT fk_workspace_rollback_snapshots_sync_status
        FOREIGN KEY (sync_status_id) REFERENCES workspace_sync_statuses(id) ON DELETE CASCADE,
    CONSTRAINT fk_workspace_rollback_snapshots_previous
        FOREIGN KEY (previous_snapshot_id) REFERENCES workspace_rollback_snapshots(id) ON DELETE SET NULL,

    -- Check constraints
    CONSTRAINT chk_snapshot_type CHECK (snapshot_type IN (
        'pre_sync', 'post_sync', 'conflict_state', 'manual', 'milestone', 'scheduled', 'recovery'
    )),
    CONSTRAINT chk_resource_type CHECK (resource_type IN ('users', 'groups', 'org_units', 'members')),
    CONSTRAINT chk_trigger_type CHECK (trigger_type IN (
        'automatic', 'manual', 'scheduled', 'conflict', 'error', 'milestone'
    )),
    CONSTRAINT chk_rollback_requirement CHECK (rollback_requirement IN (
        'none', 'approval', 'admin', 'critical'
    )),
    CONSTRAINT chk_compression_ratio CHECK (compression_ratio >= 0 AND compression_ratio <= 1),
    CONSTRAINT chk_sizes CHECK (compressed_size >= 0 AND uncompressed_size >= 0)
);

-- Create indexes for workspace rollback snapshots
CREATE INDEX idx_workspace_rollback_snapshots_sync_status ON workspace_rollback_snapshots(sync_status_id);
CREATE INDEX idx_workspace_rollback_snapshots_type_resource ON workspace_rollback_snapshots(snapshot_type, resource_type);
CREATE INDEX idx_workspace_rollback_snapshots_created ON workspace_rollback_snapshots(created_at DESC);
CREATE INDEX idx_workspace_rollback_snapshots_rollback_target ON workspace_rollback_snapshots(is_rollback_target, resource_type) WHERE is_rollback_target = TRUE;
CREATE INDEX idx_workspace_rollback_snapshots_archived ON workspace_rollback_snapshots(archived_at) WHERE archived_at IS NULL;
CREATE INDEX idx_workspace_rollback_snapshots_expires ON workspace_rollback_snapshots(expires_at) WHERE expires_at IS NOT NULL;
CREATE INDEX idx_workspace_rollback_snapshots_previous ON workspace_rollback_snapshots(previous_snapshot_id);

-- Create workspace rollback operations table
CREATE TABLE workspace_rollback_operations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    target_snapshot_id UUID NOT NULL,
    initiated_by UUID NOT NULL,
    approved_by UUID,
    operation_status VARCHAR(20) NOT NULL DEFAULT 'pending',
    operation_type VARCHAR(30) NOT NULL,

    -- Operation details
    rollback_strategy VARCHAR(30) NOT NULL,
    resources_affected TEXT[], -- Array of resource IDs
    conflict_resolution VARCHAR(30) NOT NULL DEFAULT 'last_write_wins',
    dry_run BOOLEAN NOT NULL DEFAULT FALSE,
    force_rollback BOOLEAN NOT NULL DEFAULT FALSE,

    -- Progress tracking
    total_steps INTEGER NOT NULL DEFAULT 0,
    completed_steps INTEGER NOT NULL DEFAULT 0,
    failed_steps INTEGER NOT NULL DEFAULT 0,
    progress_percentage DECIMAL(5,2) NOT NULL DEFAULT 0,
    estimated_duration INTERVAL,
    actual_duration INTERVAL,

    -- Error tracking
    error_count INTEGER NOT NULL DEFAULT 0,
    last_error TEXT,
    error_details TEXT,

    -- Rollback results
    result_summary TEXT,
    data_changes TEXT, -- JSON record of changes
    conflicts_detected INTEGER NOT NULL DEFAULT 0,
    conflicts_resolved INTEGER NOT NULL DEFAULT 0,

    -- Validation and safety
    pre_rollback_checksum VARCHAR(64),
    post_rollback_checksum VARCHAR(64),
    validation_passed BOOLEAN NOT NULL DEFAULT FALSE,
    safety_checks_passed BOOLEAN NOT NULL DEFAULT FALSE,

    -- Timing
    initiated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    approved_at TIMESTAMP,
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,

    -- Constraints
    CONSTRAINT fk_workspace_rollback_operations_snapshot
        FOREIGN KEY (target_snapshot_id) REFERENCES workspace_rollback_snapshots(id) ON DELETE CASCADE,
    CONSTRAINT fk_workspace_rollback_operations_initiator
        FOREIGN KEY (initiated_by) REFERENCES users(id) ON DELETE RESTRICT,
    CONSTRAINT fk_workspace_rollback_operations_approver
        FOREIGN KEY (approved_by) REFERENCES users(id) ON DELETE RESTRICT,

    -- Check constraints
    CONSTRAINT chk_operation_status CHECK (operation_status IN (
        'pending', 'approved', 'in_progress', 'completed', 'failed', 'cancelled', 'paused', 'validating'
    )),
    CONSTRAINT chk_operation_type CHECK (operation_type IN (
        'complete', 'partial', 'incremental', 'transaction', 'conflict', 'emergency'
    )),
    CONSTRAINT chk_rollback_strategy CHECK (rollback_strategy IN (
        'replace', 'merge', 'incremental', 'transaction', 'compensating'
    )),
    CONSTRAINT chk_progress_percentage CHECK (progress_percentage >= 0 AND progress_percentage <= 100),
    CONSTRAINT chk_steps_consistency CHECK (
        completed_steps >= 0 AND failed_steps >= 0 AND
        (completed_steps + failed_steps) <= total_steps
    )
);

-- Create indexes for workspace rollback operations
CREATE INDEX idx_workspace_rollback_operations_snapshot ON workspace_rollback_operations(target_snapshot_id);
CREATE INDEX idx_workspace_rollback_operations_initiator ON workspace_rollback_operations(initiated_by);
CREATE INDEX idx_workspace_rollback_operations_approver ON workspace_rollback_operations(approved_by);
CREATE INDEX idx_workspace_rollback_operations_status ON workspace_rollback_operations(operation_status);
CREATE INDEX idx_workspace_rollback_operations_type ON workspace_rollback_operations(operation_type);
CREATE INDEX idx_workspace_rollback_operations_initiated ON workspace_rollback_operations(initiated_at DESC);
CREATE INDEX idx_workspace_rollback_operations_active ON workspace_rollback_operations(operation_status)
    WHERE operation_status IN ('in_progress', 'validating', 'paused');
CREATE INDEX idx_workspace_rollback_operations_pending ON workspace_rollback_operations(operation_status)
    WHERE operation_status = 'pending';

-- Create workspace rollback validations table
CREATE TABLE workspace_rollback_validations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rollback_operation_id UUID NOT NULL,
    validation_type VARCHAR(30) NOT NULL,
    validation_status VARCHAR(20) NOT NULL DEFAULT 'pending',

    -- Validation details
    check_name VARCHAR(100) NOT NULL,
    check_description TEXT,
    expected_value TEXT,
    actual_value TEXT,
    validation_result BOOLEAN NOT NULL DEFAULT FALSE,
    error_message TEXT,

    -- Timing
    started_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP,
    duration INTERVAL,

    -- Constraints
    CONSTRAINT fk_workspace_rollback_validations_operation
        FOREIGN KEY (rollback_operation_id) REFERENCES workspace_rollback_operations(id) ON DELETE CASCADE,

    -- Check constraints
    CONSTRAINT chk_validation_type CHECK (validation_type IN (
        'integrity', 'checksum', 'consistency', 'constraints', 'references', 'business', 'performance'
    )),
    CONSTRAINT chk_validation_status CHECK (validation_status IN (
        'pending', 'running', 'passed', 'failed', 'skipped', 'error'
    ))
);

-- Create indexes for workspace rollback validations
CREATE INDEX idx_workspace_rollback_validations_operation ON workspace_rollback_validations(rollback_operation_id);
CREATE INDEX idx_workspace_rollback_validations_type ON workspace_rollback_validations(validation_type);
CREATE INDEX idx_workspace_rollback_validations_status ON workspace_rollback_validations(validation_status);
CREATE INDEX idx_workspace_rollback_validations_started ON workspace_rollback_validations(started_at DESC);

-- Create workspace rollback audit entries table (detailed audit trail)
CREATE TABLE workspace_rollback_audit_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rollback_operation_id UUID NOT NULL,
    audit_action VARCHAR(30) NOT NULL,
    resource_type VARCHAR(20),
    resource_id VARCHAR(255),

    -- Change tracking
    change_type VARCHAR(20),
    previous_state TEXT, -- JSON snapshot of previous state
    new_state TEXT,      -- JSON snapshot of new state
    change_metadata TEXT, -- JSON additional metadata

    -- Context
    step_number INTEGER NOT NULL DEFAULT 0,
    step_description TEXT,
    performed_by UUID,
    automated_action BOOLEAN NOT NULL DEFAULT TRUE,

    -- Result tracking
    action_result VARCHAR(20) NOT NULL,
    error_message TEXT,
    retry_count INTEGER NOT NULL DEFAULT 0,

    -- Timing
    timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    duration INTERVAL,

    -- Constraints
    CONSTRAINT fk_workspace_rollback_audit_operation
        FOREIGN KEY (rollback_operation_id) REFERENCES workspace_rollback_operations(id) ON DELETE CASCADE,
    CONSTRAINT fk_workspace_rollback_audit_performer
        FOREIGN KEY (performed_by) REFERENCES users(id) ON DELETE SET NULL,

    -- Check constraints
    CONSTRAINT chk_audit_action CHECK (audit_action IN (
        'rollback_initiated', 'snapshot_created', 'data_restored', 'conflict_resolved',
        'validation_performed', 'rollback_completed', 'rollback_failed',
        'manual_intervention', 'approval_granted', 'operation_cancelled'
    )),
    CONSTRAINT chk_change_type CHECK (change_type IN ('created', 'updated', 'deleted', 'moved')),
    CONSTRAINT chk_action_result CHECK (action_result IN ('success', 'failed', 'skipped', 'pending', 'retrying'))
);

-- Create indexes for workspace rollback audit entries
CREATE INDEX idx_workspace_rollback_audit_operation ON workspace_rollback_audit_entries(rollback_operation_id);
CREATE INDEX idx_workspace_rollback_audit_action ON workspace_rollback_audit_entries(audit_action);
CREATE INDEX idx_workspace_rollback_audit_resource ON workspace_rollback_audit_entries(resource_type, resource_id);
CREATE INDEX idx_workspace_rollback_audit_performer ON workspace_rollback_audit_entries(performed_by);
CREATE INDEX idx_workspace_rollback_audit_timestamp ON workspace_rollback_audit_entries(timestamp DESC);
CREATE INDEX idx_workspace_rollback_audit_result ON workspace_rollback_audit_entries(action_result);
CREATE INDEX idx_workspace_rollback_audit_automated ON workspace_rollback_audit_entries(automated_action);

-- Extend existing audit_logs table with new workspace rollback actions
-- Add new audit actions for workspace rollback operations
INSERT INTO audit_logs (id, user_id, action, resource_type, resource_id, metadata, ip_address, user_agent, created_at)
SELECT
    'sample-audit-rollback-' || gen_random_uuid()::text,
    NULL,
    'workspace.rollback_system_initialized',
    'system',
    NULL,
    '{"message": "Workspace rollback system initialized", "migration": "000012_workspace_rollback"}'::json,
    '127.0.0.1',
    'Migration Script',
    CURRENT_TIMESTAMP
WHERE NOT EXISTS (
    SELECT 1 FROM audit_logs WHERE action = 'workspace.rollback_system_initialized'
);

-- Create trigger to update updated_at timestamp for rollback operations
CREATE OR REPLACE FUNCTION update_rollback_operation_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_rollback_operation_updated_at
    BEFORE UPDATE ON workspace_rollback_operations
    FOR EACH ROW
    EXECUTE FUNCTION update_rollback_operation_updated_at();

-- Create a function to automatically calculate compression ratio
CREATE OR REPLACE FUNCTION calculate_compression_ratio()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.uncompressed_size > 0 THEN
        NEW.compression_ratio = 1.0 - (NEW.compressed_size::DECIMAL / NEW.uncompressed_size::DECIMAL);
    ELSE
        NEW.compression_ratio = 0.0;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_calculate_compression_ratio
    BEFORE INSERT OR UPDATE ON workspace_rollback_snapshots
    FOR EACH ROW
    EXECUTE FUNCTION calculate_compression_ratio();

-- Create a function to automatically calculate progress percentage
CREATE OR REPLACE FUNCTION calculate_progress_percentage()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.total_steps > 0 THEN
        NEW.progress_percentage = (NEW.completed_steps::DECIMAL / NEW.total_steps::DECIMAL) * 100.0;
    ELSE
        NEW.progress_percentage = 0.0;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_calculate_progress_percentage
    BEFORE INSERT OR UPDATE ON workspace_rollback_operations
    FOR EACH ROW
    EXECUTE FUNCTION calculate_progress_percentage();

-- Create views for common rollback queries

-- View for active rollback operations with snapshot details
CREATE VIEW workspace_active_rollbacks AS
SELECT
    ro.id,
    ro.operation_status,
    ro.operation_type,
    ro.rollback_strategy,
    ro.progress_percentage,
    ro.initiated_at,
    ro.started_at,
    ro.estimated_duration,
    ro.actual_duration,
    rs.resource_type,
    rs.snapshot_type,
    rs.state_description,
    u.email as initiated_by_email,
    u.first_name || ' ' || u.last_name as initiated_by_name
FROM workspace_rollback_operations ro
JOIN workspace_rollback_snapshots rs ON ro.target_snapshot_id = rs.id
JOIN users u ON ro.initiated_by = u.id
WHERE ro.operation_status IN ('pending', 'approved', 'in_progress', 'validating', 'paused');

-- View for rollback operations requiring approval
CREATE VIEW workspace_rollback_approvals AS
SELECT
    ro.id,
    ro.operation_type,
    ro.rollback_strategy,
    ro.initiated_at,
    ro.dry_run,
    ro.force_rollback,
    rs.resource_type,
    rs.snapshot_type,
    rs.rollback_requirement,
    u.email as initiated_by_email,
    u.first_name || ' ' || u.last_name as initiated_by_name
FROM workspace_rollback_operations ro
JOIN workspace_rollback_snapshots rs ON ro.target_snapshot_id = rs.id
JOIN users u ON ro.initiated_by = u.id
WHERE ro.operation_status = 'pending';

-- View for rollback metrics and statistics
CREATE VIEW workspace_rollback_metrics AS
SELECT
    rs.resource_type,
    ro.operation_status,
    ro.rollback_strategy,
    COUNT(*) as operation_count,
    AVG(EXTRACT(EPOCH FROM ro.actual_duration)/60) as avg_duration_minutes,
    AVG(ro.progress_percentage) as avg_progress,
    SUM(CASE WHEN ro.validation_passed THEN 1 ELSE 0 END) as validations_passed,
    SUM(ro.conflicts_detected) as total_conflicts_detected,
    SUM(ro.conflicts_resolved) as total_conflicts_resolved
FROM workspace_rollback_operations ro
JOIN workspace_rollback_snapshots rs ON ro.target_snapshot_id = rs.id
GROUP BY rs.resource_type, ro.operation_status, ro.rollback_strategy;

-- Create a function to clean up expired snapshots
CREATE OR REPLACE FUNCTION cleanup_expired_rollback_snapshots()
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    -- Delete snapshots that have been expired for more than 24 hours
    DELETE FROM workspace_rollback_snapshots
    WHERE expires_at IS NOT NULL
      AND expires_at < (CURRENT_TIMESTAMP - INTERVAL '24 hours');

    GET DIAGNOSTICS deleted_count = ROW_COUNT;

    -- Log the cleanup operation
    INSERT INTO audit_logs (id, user_id, action, resource_type, resource_id, metadata, ip_address, user_agent, created_at)
    VALUES (
        'cleanup-' || gen_random_uuid()::text,
        NULL,
        'workspace.snapshot_cleanup_auto',
        'system',
        NULL,
        json_build_object('snapshots_deleted', deleted_count, 'cleanup_type', 'automatic'),
        '127.0.0.1',
        'System Cleanup Job',
        CURRENT_TIMESTAMP
    );

    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Add comments for documentation
COMMENT ON TABLE workspace_rollback_snapshots IS 'Stores state snapshots for workspace rollback operations with compression and integrity checking';
COMMENT ON TABLE workspace_rollback_operations IS 'Tracks rollback operations with detailed progress, validation, and audit capabilities';
COMMENT ON TABLE workspace_rollback_validations IS 'Stores validation results for rollback operations ensuring data integrity';
COMMENT ON TABLE workspace_rollback_audit_entries IS 'Detailed audit trail for rollback operations tracking every step and change';

COMMENT ON VIEW workspace_active_rollbacks IS 'View of currently active rollback operations with user and snapshot details';
COMMENT ON VIEW workspace_rollback_approvals IS 'View of rollback operations pending approval';
COMMENT ON VIEW workspace_rollback_metrics IS 'Aggregated metrics for rollback operation analysis and monitoring';

COMMENT ON FUNCTION cleanup_expired_rollback_snapshots() IS 'Automatically cleans up expired snapshots and logs the operation';
COMMENT ON FUNCTION calculate_compression_ratio() IS 'Automatically calculates compression ratio for snapshots';
COMMENT ON FUNCTION calculate_progress_percentage() IS 'Automatically calculates progress percentage for rollback operations';

-- Grant permissions (assuming standard role structure)
-- These would be customized based on your specific permission model
GRANT SELECT ON workspace_rollback_snapshots TO gatekeeper_read;
GRANT SELECT ON workspace_rollback_operations TO gatekeeper_read;
GRANT SELECT ON workspace_rollback_validations TO gatekeeper_read;
GRANT SELECT ON workspace_rollback_audit_entries TO gatekeeper_read;

GRANT SELECT ON workspace_active_rollbacks TO gatekeeper_read;
GRANT SELECT ON workspace_rollback_approvals TO gatekeeper_read;
GRANT SELECT ON workspace_rollback_metrics TO gatekeeper_read;

-- Grant full access to the application role
GRANT ALL PRIVILEGES ON workspace_rollback_snapshots TO gatekeeper_app;
GRANT ALL PRIVILEGES ON workspace_rollback_operations TO gatekeeper_app;
GRANT ALL PRIVILEGES ON workspace_rollback_validations TO gatekeeper_app;
GRANT ALL PRIVILEGES ON workspace_rollback_audit_entries TO gatekeeper_app;

GRANT ALL PRIVILEGES ON workspace_active_rollbacks TO gatekeeper_app;
GRANT ALL PRIVILEGES ON workspace_rollback_approvals TO gatekeeper_app;
GRANT ALL PRIVILEGES ON workspace_rollback_metrics TO gatekeeper_app;