-- Workspace Delta Synchronization Schema
-- This migration adds support for incremental (delta) synchronization of Google Workspace data

-- Create workspace_delta_states table for tracking sync state per resource type
CREATE TABLE workspace_delta_states (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    resource_type VARCHAR(20) UNIQUE NOT NULL,
    last_sync_token TEXT,
    last_sync_time TIMESTAMP,
    last_full_sync_time TIMESTAMP,
    is_full_sync_required BOOLEAN DEFAULT true,
    sync_state VARCHAR(20) DEFAULT 'ready',
    error_count INTEGER DEFAULT 0,
    last_error TEXT,
    sync_details TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create workspace_delta_changes table for tracking individual resource changes
CREATE TABLE workspace_delta_changes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sync_status_id UUID NOT NULL,
    resource_type VARCHAR(20) NOT NULL,
    resource_id VARCHAR(255) NOT NULL,
    change_type VARCHAR(20) NOT NULL,
    change_data TEXT,
    processed_at TIMESTAMP,
    process_status VARCHAR(20) DEFAULT 'pending',
    error_message TEXT,
    detected_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create workspace_delta_sync_metrics table for performance tracking
CREATE TABLE workspace_delta_sync_metrics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sync_status_id UUID NOT NULL,
    resource_type VARCHAR(20) NOT NULL,
    delta_query_duration BIGINT, -- nanoseconds
    processing_duration BIGINT,  -- nanoseconds
    total_duration BIGINT,       -- nanoseconds
    changes_detected INTEGER DEFAULT 0,
    changes_created INTEGER DEFAULT 0,
    changes_updated INTEGER DEFAULT 0,
    changes_deleted INTEGER DEFAULT 0,
    changes_skipped INTEGER DEFAULT 0,
    changes_failed INTEGER DEFAULT 0,
    percentage_saved DECIMAL(5,2) DEFAULT 0.0,
    resources_processed INTEGER DEFAULT 0,
    api_calls_saved INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Add foreign key constraints
ALTER TABLE workspace_delta_changes
    ADD CONSTRAINT fk_workspace_delta_changes_sync_status
    FOREIGN KEY (sync_status_id) REFERENCES workspace_sync_statuses(id) ON DELETE CASCADE;

ALTER TABLE workspace_delta_sync_metrics
    ADD CONSTRAINT fk_workspace_delta_sync_metrics_sync_status
    FOREIGN KEY (sync_status_id) REFERENCES workspace_sync_statuses(id) ON DELETE CASCADE;

-- Create indexes for performance
CREATE INDEX idx_workspace_delta_states_resource_type ON workspace_delta_states(resource_type);
CREATE INDEX idx_workspace_delta_states_sync_state ON workspace_delta_states(sync_state);
CREATE INDEX idx_workspace_delta_states_full_sync_required ON workspace_delta_states(is_full_sync_required);
CREATE INDEX idx_workspace_delta_states_last_sync_time ON workspace_delta_states(last_sync_time);
CREATE INDEX idx_workspace_delta_states_error_count ON workspace_delta_states(error_count);

CREATE INDEX idx_workspace_delta_changes_sync_status ON workspace_delta_changes(sync_status_id);
CREATE INDEX idx_workspace_delta_changes_resource_type ON workspace_delta_changes(resource_type);
CREATE INDEX idx_workspace_delta_changes_resource_id ON workspace_delta_changes(resource_id);
CREATE INDEX idx_workspace_delta_changes_change_type ON workspace_delta_changes(change_type);
CREATE INDEX idx_workspace_delta_changes_process_status ON workspace_delta_changes(process_status);
CREATE INDEX idx_workspace_delta_changes_detected_at ON workspace_delta_changes(detected_at);
CREATE INDEX idx_workspace_delta_changes_processed_at ON workspace_delta_changes(processed_at);

-- Composite index for efficient querying of pending changes
CREATE INDEX idx_workspace_delta_changes_pending ON workspace_delta_changes(sync_status_id, process_status, detected_at)
    WHERE process_status = 'pending';

-- Composite index for failed changes
CREATE INDEX idx_workspace_delta_changes_failed ON workspace_delta_changes(sync_status_id, process_status)
    WHERE process_status = 'failed';

CREATE INDEX idx_workspace_delta_sync_metrics_sync_status ON workspace_delta_sync_metrics(sync_status_id);
CREATE INDEX idx_workspace_delta_sync_metrics_resource_type ON workspace_delta_sync_metrics(resource_type);
CREATE INDEX idx_workspace_delta_sync_metrics_created_at ON workspace_delta_sync_metrics(created_at);

-- Composite index for efficiency queries
CREATE INDEX idx_workspace_delta_sync_metrics_efficiency ON workspace_delta_sync_metrics(resource_type, created_at, percentage_saved);

-- Add check constraints for data integrity
ALTER TABLE workspace_delta_states
    ADD CONSTRAINT chk_workspace_delta_states_resource_type
    CHECK (resource_type IN ('users', 'groups', 'org_units', 'members'));

ALTER TABLE workspace_delta_states
    ADD CONSTRAINT chk_workspace_delta_states_sync_state
    CHECK (sync_state IN ('ready', 'syncing', 'error', 'full_needed'));

ALTER TABLE workspace_delta_states
    ADD CONSTRAINT chk_workspace_delta_states_error_count_positive
    CHECK (error_count >= 0);

ALTER TABLE workspace_delta_changes
    ADD CONSTRAINT chk_workspace_delta_changes_resource_type
    CHECK (resource_type IN ('users', 'groups', 'org_units', 'members'));

ALTER TABLE workspace_delta_changes
    ADD CONSTRAINT chk_workspace_delta_changes_change_type
    CHECK (change_type IN ('created', 'updated', 'deleted', 'moved'));

ALTER TABLE workspace_delta_changes
    ADD CONSTRAINT chk_workspace_delta_changes_process_status
    CHECK (process_status IN ('pending', 'processed', 'failed', 'skipped'));

ALTER TABLE workspace_delta_sync_metrics
    ADD CONSTRAINT chk_workspace_delta_sync_metrics_resource_type
    CHECK (resource_type IN ('users', 'groups', 'org_units', 'members'));

ALTER TABLE workspace_delta_sync_metrics
    ADD CONSTRAINT chk_workspace_delta_sync_metrics_positive_counts
    CHECK (
        changes_detected >= 0 AND
        changes_created >= 0 AND
        changes_updated >= 0 AND
        changes_deleted >= 0 AND
        changes_skipped >= 0 AND
        changes_failed >= 0 AND
        resources_processed >= 0 AND
        api_calls_saved >= 0
    );

ALTER TABLE workspace_delta_sync_metrics
    ADD CONSTRAINT chk_workspace_delta_sync_metrics_percentage_range
    CHECK (percentage_saved >= 0.0 AND percentage_saved <= 100.0);

ALTER TABLE workspace_delta_sync_metrics
    ADD CONSTRAINT chk_workspace_delta_sync_metrics_duration_positive
    CHECK (
        (delta_query_duration IS NULL OR delta_query_duration >= 0) AND
        (processing_duration IS NULL OR processing_duration >= 0) AND
        (total_duration IS NULL OR total_duration >= 0)
    );

-- Apply updated_at triggers to delta tables
CREATE TRIGGER update_workspace_delta_states_updated_at
    BEFORE UPDATE ON workspace_delta_states
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_workspace_delta_changes_updated_at
    BEFORE UPDATE ON workspace_delta_changes
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Create a function to initialize delta states for all resource types
CREATE OR REPLACE FUNCTION initialize_workspace_delta_states()
RETURNS VOID AS $$
BEGIN
    INSERT INTO workspace_delta_states (resource_type, is_full_sync_required, sync_state)
    VALUES
        ('users', true, 'ready'),
        ('groups', true, 'ready'),
        ('org_units', true, 'ready'),
        ('members', true, 'ready')
    ON CONFLICT (resource_type) DO NOTHING;
END;
$$ LANGUAGE plpgsql;

-- Initialize default delta states
SELECT initialize_workspace_delta_states();

-- Create a function to clean up old delta changes (for maintenance)
CREATE OR REPLACE FUNCTION cleanup_old_workspace_delta_changes(retention_days INTEGER DEFAULT 30)
RETURNS INTEGER AS $$
DECLARE
    deleted_count INTEGER;
BEGIN
    DELETE FROM workspace_delta_changes
    WHERE detected_at < CURRENT_TIMESTAMP - INTERVAL '1 day' * retention_days
    AND process_status IN ('processed', 'skipped');

    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    RETURN deleted_count;
END;
$$ LANGUAGE plpgsql;

-- Create a function to get delta sync efficiency summary
CREATE OR REPLACE FUNCTION get_delta_sync_efficiency_summary(
    resource_type_param VARCHAR(20) DEFAULT NULL,
    days_back INTEGER DEFAULT 7
)
RETURNS TABLE (
    resource_type VARCHAR(20),
    total_syncs BIGINT,
    avg_percentage_saved DECIMAL(7,2),
    total_api_calls_saved BIGINT,
    avg_processing_time_ms DECIMAL(10,2)
) AS $$
BEGIN
    RETURN QUERY
    SELECT
        m.resource_type,
        COUNT(*) as total_syncs,
        AVG(m.percentage_saved) as avg_percentage_saved,
        SUM(m.api_calls_saved) as total_api_calls_saved,
        AVG(m.total_duration / 1000000.0) as avg_processing_time_ms -- Convert nanoseconds to milliseconds
    FROM workspace_delta_sync_metrics m
    WHERE m.created_at > CURRENT_TIMESTAMP - INTERVAL '1 day' * days_back
    AND (resource_type_param IS NULL OR m.resource_type = resource_type_param)
    GROUP BY m.resource_type
    ORDER BY avg_percentage_saved DESC;
END;
$$ LANGUAGE plpgsql;

-- Add comments for documentation
COMMENT ON TABLE workspace_delta_states IS 'Tracks the synchronization state for each Google Workspace resource type to enable incremental sync';
COMMENT ON TABLE workspace_delta_changes IS 'Records individual resource changes detected during delta synchronization';
COMMENT ON TABLE workspace_delta_sync_metrics IS 'Performance metrics for delta synchronization operations';

COMMENT ON COLUMN workspace_delta_states.resource_type IS 'Type of workspace resource: users, groups, org_units, or members';
COMMENT ON COLUMN workspace_delta_states.last_sync_token IS 'Google API sync token for incremental queries';
COMMENT ON COLUMN workspace_delta_states.last_sync_time IS 'Timestamp of last successful synchronization';
COMMENT ON COLUMN workspace_delta_states.last_full_sync_time IS 'Timestamp of last complete full synchronization';
COMMENT ON COLUMN workspace_delta_states.is_full_sync_required IS 'Whether a full sync is required (vs incremental)';
COMMENT ON COLUMN workspace_delta_states.sync_state IS 'Current sync state: ready, syncing, error, or full_needed';
COMMENT ON COLUMN workspace_delta_states.error_count IS 'Consecutive error count (triggers full sync after threshold)';

COMMENT ON COLUMN workspace_delta_changes.sync_status_id IS 'Reference to the sync operation that detected this change';
COMMENT ON COLUMN workspace_delta_changes.resource_type IS 'Type of resource that changed';
COMMENT ON COLUMN workspace_delta_changes.resource_id IS 'Google ID of the changed resource';
COMMENT ON COLUMN workspace_delta_changes.change_type IS 'Type of change: created, updated, deleted, or moved';
COMMENT ON COLUMN workspace_delta_changes.change_data IS 'JSON representation of the change details';
COMMENT ON COLUMN workspace_delta_changes.process_status IS 'Processing status: pending, processed, failed, or skipped';

COMMENT ON COLUMN workspace_delta_sync_metrics.delta_query_duration IS 'Time spent querying Google API for changes (nanoseconds)';
COMMENT ON COLUMN workspace_delta_sync_metrics.processing_duration IS 'Time spent processing detected changes (nanoseconds)';
COMMENT ON COLUMN workspace_delta_sync_metrics.percentage_saved IS 'Percentage of work saved compared to full synchronization';
COMMENT ON COLUMN workspace_delta_sync_metrics.api_calls_saved IS 'Number of API calls saved compared to full sync';

COMMENT ON FUNCTION cleanup_old_workspace_delta_changes(INTEGER) IS 'Removes old processed delta changes to prevent table bloat';
COMMENT ON FUNCTION get_delta_sync_efficiency_summary(VARCHAR, INTEGER) IS 'Returns efficiency metrics for delta synchronization over a time period';
COMMENT ON FUNCTION initialize_workspace_delta_states() IS 'Initializes delta sync state records for all resource types';