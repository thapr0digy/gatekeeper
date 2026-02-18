-- Google Workspace Integration Foundation
-- This migration creates the foundational tables for Google Workspace integration

-- Create workspace_groups table
CREATE TABLE workspace_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    google_group_id VARCHAR(255) CONSTRAINT uni_workspace_groups_google_group_id UNIQUE NOT NULL,
    email VARCHAR(255) CONSTRAINT uni_workspace_groups_email UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    direct_members_count INTEGER DEFAULT 0,
    group_type VARCHAR(50) DEFAULT 'user',
    is_active BOOLEAN DEFAULT true,
    last_synced_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create workspace_group_members table
CREATE TABLE workspace_group_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_id UUID NOT NULL,
    user_id UUID NOT NULL,
    member_type VARCHAR(20) DEFAULT 'MEMBER',
    joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    synced_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(group_id, user_id)
);

-- Create workspace_org_units table
CREATE TABLE workspace_org_units (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    google_org_unit_id VARCHAR(255) CONSTRAINT uni_workspace_org_units_google_org_unit_id UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    org_unit_path TEXT NOT NULL,
    parent_org_unit_id UUID,
    is_active BOOLEAN DEFAULT true,
    last_synced_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create workspace_sync_statuses table
CREATE TABLE workspace_sync_statuses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sync_type VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL,
    started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP,
    last_activity TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    error_message TEXT,
    total_records INTEGER DEFAULT 0,
    processed_records INTEGER DEFAULT 0,
    failed_records INTEGER DEFAULT 0,
    trigger_user UUID,
    sync_details TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Add foreign key constraints
ALTER TABLE workspace_group_members
    ADD CONSTRAINT fk_workspace_group_members_group
    FOREIGN KEY (group_id) REFERENCES workspace_groups(id) ON DELETE CASCADE;

ALTER TABLE workspace_group_members
    ADD CONSTRAINT fk_workspace_group_members_user
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE workspace_org_units
    ADD CONSTRAINT fk_workspace_org_units_parent
    FOREIGN KEY (parent_org_unit_id) REFERENCES workspace_org_units(id) ON DELETE SET NULL;

ALTER TABLE workspace_sync_statuses
    ADD CONSTRAINT fk_workspace_sync_statuses_trigger
    FOREIGN KEY (trigger_user) REFERENCES users(id) ON DELETE SET NULL;

-- Create indexes for performance
CREATE INDEX idx_workspace_groups_email ON workspace_groups(email);
CREATE INDEX idx_workspace_groups_google_id ON workspace_groups(google_group_id);
CREATE INDEX idx_workspace_groups_active ON workspace_groups(is_active);
CREATE INDEX idx_workspace_groups_type ON workspace_groups(group_type);
CREATE INDEX idx_workspace_groups_synced ON workspace_groups(last_synced_at);

CREATE INDEX idx_workspace_group_members_group ON workspace_group_members(group_id);
CREATE INDEX idx_workspace_group_members_user ON workspace_group_members(user_id);
CREATE INDEX idx_workspace_group_members_type ON workspace_group_members(member_type);
CREATE INDEX idx_workspace_group_members_synced ON workspace_group_members(synced_at);

CREATE INDEX idx_workspace_org_units_google_id ON workspace_org_units(google_org_unit_id);
CREATE INDEX idx_workspace_org_units_path ON workspace_org_units(org_unit_path);
CREATE INDEX idx_workspace_org_units_parent ON workspace_org_units(parent_org_unit_id);
CREATE INDEX idx_workspace_org_units_active ON workspace_org_units(is_active);
CREATE INDEX idx_workspace_org_units_synced ON workspace_org_units(last_synced_at);

CREATE INDEX idx_workspace_sync_statuses_type ON workspace_sync_statuses(sync_type);
CREATE INDEX idx_workspace_sync_statuses_status ON workspace_sync_statuses(status);
CREATE INDEX idx_workspace_sync_statuses_started ON workspace_sync_statuses(started_at);
CREATE INDEX idx_workspace_sync_statuses_trigger ON workspace_sync_statuses(trigger_user);

-- Add GIN indexes for efficient array operations (if needed for future features)
-- These are prepared for potential array-based group membership queries
CREATE INDEX idx_workspace_groups_search ON workspace_groups USING gin(to_tsvector('english', name || ' ' || COALESCE(description, '')));

-- Add check constraints for data integrity
ALTER TABLE workspace_group_members
    ADD CONSTRAINT chk_workspace_group_members_type
    CHECK (member_type IN ('MEMBER', 'MANAGER', 'OWNER'));

ALTER TABLE workspace_sync_statuses
    ADD CONSTRAINT chk_workspace_sync_statuses_type
    CHECK (sync_type IN ('full_sync', 'users_only', 'groups_only', 'org_units_only', 'delta_sync'));

ALTER TABLE workspace_sync_statuses
    ADD CONSTRAINT chk_workspace_sync_statuses_status
    CHECK (status IN ('pending', 'running', 'completed', 'failed', 'cancelled'));

ALTER TABLE workspace_sync_statuses
    ADD CONSTRAINT chk_workspace_sync_statuses_records_positive
    CHECK (total_records >= 0 AND processed_records >= 0 AND failed_records >= 0);

ALTER TABLE workspace_sync_statuses
    ADD CONSTRAINT chk_workspace_sync_statuses_processed_not_exceed_total
    CHECK (processed_records <= total_records);

-- Create updated_at trigger functions for automatic timestamp updates
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Apply updated_at triggers to all workspace tables
CREATE TRIGGER update_workspace_groups_updated_at
    BEFORE UPDATE ON workspace_groups
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_workspace_org_units_updated_at
    BEFORE UPDATE ON workspace_org_units
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_workspace_sync_statuses_updated_at
    BEFORE UPDATE ON workspace_sync_statuses
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Add comments for documentation
COMMENT ON TABLE workspace_groups IS 'Google Workspace groups synchronized from Google Admin API';
COMMENT ON TABLE workspace_group_members IS 'Membership relationships between users and workspace groups';
COMMENT ON TABLE workspace_org_units IS 'Google Workspace organizational units hierarchy';
COMMENT ON TABLE workspace_sync_statuses IS 'Status tracking for workspace synchronization operations';

COMMENT ON COLUMN workspace_groups.google_group_id IS 'Unique identifier from Google Workspace';
COMMENT ON COLUMN workspace_groups.direct_members_count IS 'Count of direct members (not including nested groups)';
COMMENT ON COLUMN workspace_groups.group_type IS 'Type of group: user, security, or distribution';

COMMENT ON COLUMN workspace_group_members.member_type IS 'Role in group: MEMBER, MANAGER, or OWNER';
COMMENT ON COLUMN workspace_group_members.joined_at IS 'When the user joined the group';
COMMENT ON COLUMN workspace_group_members.synced_at IS 'When this membership was last synchronized';

COMMENT ON COLUMN workspace_org_units.google_org_unit_id IS 'Unique identifier from Google Workspace';
COMMENT ON COLUMN workspace_org_units.org_unit_path IS 'Full hierarchical path (e.g., /Engineering/Backend)';

COMMENT ON COLUMN workspace_sync_statuses.sync_type IS 'Type of synchronization: full_sync, users_only, groups_only, org_units_only, or delta_sync';
COMMENT ON COLUMN workspace_sync_statuses.status IS 'Current status: pending, running, completed, failed, or cancelled';
COMMENT ON COLUMN workspace_sync_statuses.sync_details IS 'JSON metadata about the synchronization operation';