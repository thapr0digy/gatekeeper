-- Auto-provisioning tables for workspace integration

-- Group to application mapping table
CREATE TABLE group_application_mappings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workspace_group_id UUID NOT NULL REFERENCES workspace_groups(id) ON DELETE CASCADE,
    application_id UUID NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    role_id UUID REFERENCES roles(id) ON DELETE SET NULL,
    auto_create_role BOOLEAN DEFAULT false,
    role_name_template VARCHAR(255) DEFAULT '{group_name}',
    is_active BOOLEAN DEFAULT true,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_provisioned_at TIMESTAMP,
    provisioning_errors INTEGER DEFAULT 0,
    last_error TEXT,

    UNIQUE(workspace_group_id, application_id)
);

-- Indexes for group application mappings
CREATE INDEX idx_group_app_mappings_workspace_group ON group_application_mappings(workspace_group_id);
CREATE INDEX idx_group_app_mappings_application ON group_application_mappings(application_id);
CREATE INDEX idx_group_app_mappings_role ON group_application_mappings(role_id);
CREATE INDEX idx_group_app_mappings_active ON group_application_mappings(is_active);
CREATE INDEX idx_group_app_mappings_created_by ON group_application_mappings(created_by);

-- Provisioning rules table
CREATE TABLE provisioning_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    rule_type VARCHAR(50) NOT NULL,
    conditions JSONB NOT NULL,
    actions JSONB NOT NULL,
    priority INTEGER DEFAULT 100,
    is_active BOOLEAN DEFAULT true,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_executed_at TIMESTAMP,
    execution_count INTEGER DEFAULT 0,
    success_count INTEGER DEFAULT 0,
    error_count INTEGER DEFAULT 0,
    last_error TEXT
);

-- Indexes for provisioning rules
CREATE INDEX idx_provisioning_rules_type ON provisioning_rules(rule_type);
CREATE INDEX idx_provisioning_rules_active ON provisioning_rules(is_active);
CREATE INDEX idx_provisioning_rules_priority ON provisioning_rules(priority);
CREATE INDEX idx_provisioning_rules_created_by ON provisioning_rules(created_by);

-- Provisioning jobs table
CREATE TABLE provisioning_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_type VARCHAR(50) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    trigger_type VARCHAR(50) NOT NULL,
    trigger_resource_id UUID,
    started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP,
    total_mappings INTEGER DEFAULT 0,
    processed_mappings INTEGER DEFAULT 0,
    successful_provisions INTEGER DEFAULT 0,
    failed_provisions INTEGER DEFAULT 0,
    created_roles INTEGER DEFAULT 0,
    assigned_users INTEGER DEFAULT 0,
    removed_users INTEGER DEFAULT 0,
    error_messages JSONB,
    executed_by UUID NOT NULL REFERENCES users(id)
);

-- Indexes for provisioning jobs
CREATE INDEX idx_provisioning_jobs_status ON provisioning_jobs(status);
CREATE INDEX idx_provisioning_jobs_type ON provisioning_jobs(job_type);
CREATE INDEX idx_provisioning_jobs_trigger ON provisioning_jobs(trigger_type);
CREATE INDEX idx_provisioning_jobs_started_at ON provisioning_jobs(started_at);
CREATE INDEX idx_provisioning_jobs_executed_by ON provisioning_jobs(executed_by);

-- Provisioning events table
CREATE TABLE provisioning_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES provisioning_jobs(id) ON DELETE CASCADE,
    mapping_id UUID NOT NULL REFERENCES group_application_mappings(id) ON DELETE CASCADE,
    event_type VARCHAR(50) NOT NULL,
    user_id UUID REFERENCES users(id),
    role_id UUID REFERENCES roles(id),
    application_id UUID NOT NULL REFERENCES applications(id),
    workspace_group_id UUID NOT NULL REFERENCES workspace_groups(id),
    success BOOLEAN DEFAULT true,
    error_message TEXT,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for provisioning events
CREATE INDEX idx_provisioning_events_job ON provisioning_events(job_id);
CREATE INDEX idx_provisioning_events_mapping ON provisioning_events(mapping_id);
CREATE INDEX idx_provisioning_events_event_type ON provisioning_events(event_type);
CREATE INDEX idx_provisioning_events_user ON provisioning_events(user_id);
CREATE INDEX idx_provisioning_events_role ON provisioning_events(role_id);
CREATE INDEX idx_provisioning_events_application ON provisioning_events(application_id);
CREATE INDEX idx_provisioning_events_workspace_group ON provisioning_events(workspace_group_id);
CREATE INDEX idx_provisioning_events_success ON provisioning_events(success);
CREATE INDEX idx_provisioning_events_created_at ON provisioning_events(created_at);

-- Update triggers for updated_at timestamps
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_group_application_mappings_updated_at BEFORE UPDATE ON group_application_mappings FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_provisioning_rules_updated_at BEFORE UPDATE ON provisioning_rules FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();