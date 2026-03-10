-- Gatekeeper Database Bootstrap Migration
-- Creates all tables for a fresh installation.
-- Only runs when the database is empty (no 'users' table).
-- For existing installations, incremental migrations handle schema updates.

-- ============================================================================
-- 1. UTILITY FUNCTIONS
-- ============================================================================

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- ============================================================================
-- 2. CORE TABLES
-- ============================================================================

-- Workspace Org Units (created before users due to FK dependency)
CREATE TABLE workspace_org_units (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    google_org_unit_id VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    org_unit_path TEXT NOT NULL,
    parent_org_unit_id UUID REFERENCES workspace_org_units(id) ON DELETE SET NULL,
    is_active BOOLEAN DEFAULT true,
    last_synced_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_workspace_org_units_google_id ON workspace_org_units(google_org_unit_id);
CREATE INDEX idx_workspace_org_units_path ON workspace_org_units(org_unit_path);
CREATE INDEX idx_workspace_org_units_parent ON workspace_org_units(parent_org_unit_id);
CREATE INDEX idx_workspace_org_units_active ON workspace_org_units(is_active);
CREATE INDEX idx_workspace_org_units_synced ON workspace_org_units(last_synced_at);

CREATE TRIGGER update_workspace_org_units_updated_at
    BEFORE UPDATE ON workspace_org_units
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Users
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    google_id VARCHAR(255) UNIQUE NOT NULL,
    rippling_id VARCHAR(255) UNIQUE,
    git_hub_username VARCHAR(255),
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    department VARCHAR(100),
    job_title VARCHAR(100),
    manager_id UUID REFERENCES users(id),
    employment_status VARCHAR(50),
    start_date DATE,
    is_active BOOLEAN DEFAULT true,
    is_admin BOOLEAN DEFAULT false,
    employee_id VARCHAR(255),
    location VARCHAR(255),
    phone_number VARCHAR(255),
    org_unit_id UUID REFERENCES workspace_org_units(id) ON DELETE SET NULL,
    last_workspace_sync TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_manager ON users(manager_id);
CREATE INDEX idx_users_git_hub_username ON users(git_hub_username);
CREATE INDEX idx_users_rippling_id ON users(rippling_id);
CREATE INDEX idx_users_employment_status ON users(employment_status);
CREATE INDEX idx_users_employee_id ON users(employee_id);
CREATE UNIQUE INDEX idx_users_employee_id_unique ON users(employee_id) WHERE employee_id IS NOT NULL;
CREATE INDEX idx_users_location ON users(location);
CREATE INDEX idx_users_org_unit_id ON users(org_unit_id);
CREATE INDEX idx_users_last_workspace_sync ON users(last_workspace_sync);

-- Applications
CREATE TABLE applications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    app_type VARCHAR(50),
    external_id VARCHAR(255),
    owner_ids TEXT[] DEFAULT '{}',
    requires_approval BOOLEAN DEFAULT true,
    auto_approval_rules TEXT,
    is_active BOOLEAN DEFAULT true,
    data_sensitivity VARCHAR(50) DEFAULT 'none',
    tool_type VARCHAR(50) DEFAULT 'external',
    business_criticality VARCHAR(50) DEFAULT 'important',
    criticality_level VARCHAR(50) DEFAULT 'standard',
    max_access_duration_hours INTEGER DEFAULT 336,
    default_access_duration_hours INTEGER DEFAULT 168,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_applications_app_type ON applications(app_type);
CREATE INDEX idx_applications_owners ON applications USING GIN (owner_ids);
CREATE INDEX idx_applications_data_sensitivity ON applications(data_sensitivity);
CREATE INDEX idx_applications_tool_type ON applications(tool_type);
CREATE INDEX idx_applications_business_criticality ON applications(business_criticality);
CREATE INDEX idx_applications_criticality_level ON applications(criticality_level);
CREATE INDEX idx_applications_is_active ON applications(is_active);

-- Roles
CREATE TABLE roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID REFERENCES applications(id),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    terraform_resource VARCHAR(255),
    permission VARCHAR(50) DEFAULT 'pull',
    is_active BOOLEAN DEFAULT true,
    terraform_key VARCHAR(255),
    external_resource_id VARCHAR(255),
    parent_role_id UUID REFERENCES roles(id),
    sync_status VARCHAR(50) DEFAULT 'pending',
    last_synced_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_roles_application_id ON roles(application_id);
CREATE INDEX idx_roles_terraform_key ON roles(terraform_key);
CREATE INDEX idx_roles_external_resource_id ON roles(external_resource_id);
CREATE INDEX idx_roles_parent_role ON roles(parent_role_id);
CREATE INDEX idx_roles_sync_status ON roles(sync_status);
CREATE INDEX idx_roles_permission ON roles(permission);
CREATE INDEX idx_roles_is_active ON roles(is_active);

-- Application Roles (join table)
CREATE TABLE application_roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID REFERENCES applications(id) ON DELETE CASCADE,
    role_id UUID REFERENCES roles(id) ON DELETE CASCADE,
    access_level VARCHAR(50),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(application_id, role_id)
);

-- ============================================================================
-- 3. ASSIGNMENT AND ACCESS TABLES
-- ============================================================================

-- Base Application Assignments
CREATE TABLE base_application_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL REFERENCES applications(id),
    assignment_type VARCHAR(20) NOT NULL,
    assignment_value VARCHAR(255) NOT NULL,
    access_level VARCHAR(50) DEFAULT 'read',
    assigned_by UUID REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_base_application_assignments_application ON base_application_assignments(application_id);
CREATE INDEX idx_base_application_assignments_type ON base_application_assignments(assignment_type);

-- User Roles (explicit join table with metadata)
CREATE TABLE user_roles (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    granted_by UUID REFERENCES users(id),
    granted_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP,
    is_active BOOLEAN DEFAULT true,
    access_source VARCHAR(20) DEFAULT 'request',
    base_assignment_id UUID REFERENCES base_application_assignments(id) ON DELETE SET NULL,
    provisioning_status VARCHAR(30) DEFAULT 'none',
    UNIQUE(user_id, role_id)
);

CREATE INDEX idx_user_roles_user ON user_roles(user_id);
CREATE INDEX idx_user_roles_role ON user_roles(role_id);
CREATE INDEX idx_user_roles_active ON user_roles(is_active);
CREATE INDEX idx_user_roles_access_source ON user_roles(access_source);
CREATE INDEX idx_user_roles_base_assignment_id ON user_roles(base_assignment_id);
CREATE INDEX idx_user_roles_provisioning_status ON user_roles(provisioning_status);
CREATE INDEX idx_user_roles_expires_at ON user_roles(expires_at) WHERE is_active = true AND expires_at IS NOT NULL;

-- Access Requests (with dual approval columns)
CREATE TABLE access_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    requester_id UUID NOT NULL REFERENCES users(id),
    application_id UUID NOT NULL REFERENCES applications(id),
    role_id UUID NOT NULL REFERENCES roles(id),
    status VARCHAR(50) DEFAULT 'pending',
    justification TEXT NOT NULL,
    requested_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP,
    manager_status VARCHAR(50) DEFAULT 'pending',
    manager_reviewed_by UUID REFERENCES users(id),
    manager_reviewed_at TIMESTAMP,
    manager_notes TEXT,
    owner_status VARCHAR(50) DEFAULT 'pending',
    owner_reviewed_by UUID REFERENCES users(id),
    owner_reviewed_at TIMESTAMP,
    owner_notes TEXT,
    rejection_message TEXT,
    reviewed_at TIMESTAMP,
    reviewed_by UUID REFERENCES users(id),
    review_notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_access_requests_requester ON access_requests(requester_id);
CREATE INDEX idx_access_requests_application ON access_requests(application_id);
CREATE INDEX idx_access_requests_status ON access_requests(status);
CREATE INDEX idx_access_requests_requested_at ON access_requests(requested_at);
CREATE INDEX idx_access_requests_manager_status ON access_requests(manager_status);
CREATE INDEX idx_access_requests_owner_status ON access_requests(owner_status);
CREATE INDEX idx_access_requests_created_at ON access_requests(created_at);
CREATE INDEX idx_access_requests_updated_at ON access_requests(updated_at);

-- Audit Logs
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id),
    action VARCHAR(100) NOT NULL,
    resource_type VARCHAR(50),
    resource_id VARCHAR(255),
    metadata TEXT,
    ip_address VARCHAR(45),
    user_agent TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_audit_logs_user ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_action ON audit_logs(action);
CREATE INDEX idx_audit_logs_resource ON audit_logs(resource_type, resource_id);
CREATE INDEX idx_audit_logs_created ON audit_logs(created_at);

-- ============================================================================
-- 4. AUTHENTICATION TABLES
-- ============================================================================

-- Refresh Tokens
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(64) UNIQUE NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    revoked BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_token_hash ON refresh_tokens(token_hash);
CREATE INDEX idx_refresh_tokens_expires_at ON refresh_tokens(expires_at);

-- Application Owners (many-to-many join table)
CREATE TABLE application_owners (
    application_id UUID NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    PRIMARY KEY (application_id, user_id)
);

-- ============================================================================
-- 5. TERRAFORM TABLES
-- ============================================================================

-- Terraform Resources
CREATE TABLE terraform_resources (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider VARCHAR(50) NOT NULL,
    resource_type VARCHAR(100) NOT NULL,
    terraform_key VARCHAR(255) NOT NULL,
    external_id VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    parent_resource_id UUID REFERENCES terraform_resources(id),
    metadata JSONB,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(provider, external_id),
    UNIQUE(provider, terraform_key)
);

CREATE INDEX idx_terraform_resources_provider ON terraform_resources(provider);
CREATE INDEX idx_terraform_resources_type ON terraform_resources(provider, resource_type);
CREATE INDEX idx_terraform_resources_key ON terraform_resources(terraform_key);
CREATE INDEX idx_terraform_resources_external_id ON terraform_resources(external_id);
CREATE INDEX idx_terraform_resources_parent ON terraform_resources(parent_resource_id);

-- Terraform Sync Operations
CREATE TABLE terraform_sync_operations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    operation_type VARCHAR(50) NOT NULL,
    provider VARCHAR(50),
    status VARCHAR(50) DEFAULT 'running',
    started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP,
    duration_ms INTEGER,
    resources_created INTEGER DEFAULT 0,
    resources_updated INTEGER DEFAULT 0,
    resources_deleted INTEGER DEFAULT 0,
    roles_created INTEGER DEFAULT 0,
    roles_updated INTEGER DEFAULT 0,
    error_message TEXT,
    triggered_by VARCHAR(50) DEFAULT 'scheduled',
    metadata JSONB
);

CREATE INDEX idx_terraform_sync_operations_status ON terraform_sync_operations(status);
CREATE INDEX idx_terraform_sync_operations_started_at ON terraform_sync_operations(started_at);
CREATE INDEX idx_terraform_sync_operations_provider ON terraform_sync_operations(provider);

-- ============================================================================
-- 6. WORKSPACE TABLES
-- ============================================================================

-- Workspace Groups
CREATE TABLE workspace_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    google_group_id VARCHAR(255) UNIQUE NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    direct_members_count INTEGER DEFAULT 0,
    group_type VARCHAR(50) DEFAULT 'user',
    is_active BOOLEAN DEFAULT true,
    last_synced_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_workspace_groups_email ON workspace_groups(email);
CREATE INDEX idx_workspace_groups_google_id ON workspace_groups(google_group_id);
CREATE INDEX idx_workspace_groups_active ON workspace_groups(is_active);
CREATE INDEX idx_workspace_groups_type ON workspace_groups(group_type);
CREATE INDEX idx_workspace_groups_synced ON workspace_groups(last_synced_at);

CREATE TRIGGER update_workspace_groups_updated_at
    BEFORE UPDATE ON workspace_groups
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Workspace Group Members
CREATE TABLE workspace_group_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    group_id UUID NOT NULL REFERENCES workspace_groups(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    member_type VARCHAR(20) DEFAULT 'MEMBER',
    joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    synced_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(group_id, user_id),
    CHECK (member_type IN ('MEMBER', 'MANAGER', 'OWNER'))
);

CREATE INDEX idx_workspace_group_members_group ON workspace_group_members(group_id);
CREATE INDEX idx_workspace_group_members_user ON workspace_group_members(user_id);
CREATE INDEX idx_workspace_group_members_type ON workspace_group_members(member_type);
CREATE INDEX idx_workspace_group_members_synced ON workspace_group_members(synced_at);

-- Workspace Sync Statuses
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
    trigger_user UUID REFERENCES users(id) ON DELETE SET NULL,
    sync_details TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CHECK (sync_type IN ('full_sync', 'users_only', 'groups_only', 'org_units_only', 'delta_sync')),
    CHECK (status IN ('pending', 'running', 'completed', 'failed', 'cancelled')),
    CHECK (total_records >= 0 AND processed_records >= 0 AND failed_records >= 0),
    CHECK (processed_records <= total_records)
);

CREATE INDEX idx_workspace_sync_statuses_type ON workspace_sync_statuses(sync_type);
CREATE INDEX idx_workspace_sync_statuses_status ON workspace_sync_statuses(status);
CREATE INDEX idx_workspace_sync_statuses_started ON workspace_sync_statuses(started_at);
CREATE INDEX idx_workspace_sync_statuses_trigger ON workspace_sync_statuses(trigger_user);

CREATE TRIGGER update_workspace_sync_statuses_updated_at
    BEFORE UPDATE ON workspace_sync_statuses
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ============================================================================
-- 7. PERMISSION TABLES
-- ============================================================================

-- Permission Groups
CREATE TABLE permission_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) UNIQUE NOT NULL,
    description TEXT,
    permissions TEXT[] NOT NULL,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CHECK (array_length(permissions, 1) > 0)
);

CREATE INDEX idx_permission_groups_active ON permission_groups(is_active);
CREATE INDEX idx_permission_groups_permissions ON permission_groups USING GIN(permissions);

CREATE TRIGGER update_permission_groups_updated_at
    BEFORE UPDATE ON permission_groups
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- User Permissions
CREATE TABLE user_permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    permission VARCHAR(100) NOT NULL,
    scope VARCHAR(20) NOT NULL DEFAULT 'global',
    resource_id UUID,
    granted_by UUID REFERENCES users(id) ON DELETE SET NULL,
    granted_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CHECK (scope IN ('global', 'application', 'role', 'group', 'orgunit', 'user'))
);

CREATE INDEX idx_user_permissions_user ON user_permissions(user_id);
CREATE INDEX idx_user_permissions_permission ON user_permissions(permission);
CREATE INDEX idx_user_permissions_scope ON user_permissions(scope);
CREATE INDEX idx_user_permissions_resource ON user_permissions(resource_id);
CREATE INDEX idx_user_permissions_active ON user_permissions(is_active);
CREATE INDEX idx_user_permissions_expires ON user_permissions(expires_at);
CREATE INDEX idx_user_permissions_lookup ON user_permissions(user_id, permission, scope, resource_id) WHERE is_active = true;

CREATE TRIGGER update_user_permissions_updated_at
    BEFORE UPDATE ON user_permissions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- User Permission Groups
CREATE TABLE user_permission_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    permission_group_id UUID NOT NULL REFERENCES permission_groups(id) ON DELETE CASCADE,
    scope VARCHAR(20) NOT NULL DEFAULT 'global',
    resource_id UUID,
    granted_by UUID REFERENCES users(id) ON DELETE SET NULL,
    granted_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CHECK (scope IN ('global', 'application', 'role', 'group', 'orgunit', 'user'))
);

CREATE INDEX idx_user_permission_groups_user ON user_permission_groups(user_id);
CREATE INDEX idx_user_permission_groups_group ON user_permission_groups(permission_group_id);
CREATE INDEX idx_user_permission_groups_scope ON user_permission_groups(scope);
CREATE INDEX idx_user_permission_groups_active ON user_permission_groups(is_active);
CREATE INDEX idx_user_permission_groups_lookup ON user_permission_groups(user_id, permission_group_id, scope, resource_id) WHERE is_active = true;

CREATE TRIGGER update_user_permission_groups_updated_at
    BEFORE UPDATE ON user_permission_groups
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ============================================================================
-- 8. AUTO-PROVISIONING TABLES
-- ============================================================================

-- Group Application Mappings (workspace group to application provisioning)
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

CREATE INDEX idx_group_app_mappings_workspace_group ON group_application_mappings(workspace_group_id);
CREATE INDEX idx_group_app_mappings_application ON group_application_mappings(application_id);
CREATE INDEX idx_group_app_mappings_role ON group_application_mappings(role_id);
CREATE INDEX idx_group_app_mappings_active ON group_application_mappings(is_active);

CREATE TRIGGER update_group_application_mappings_updated_at
    BEFORE UPDATE ON group_application_mappings
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Provisioning Rules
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

CREATE INDEX idx_provisioning_rules_type ON provisioning_rules(rule_type);
CREATE INDEX idx_provisioning_rules_active ON provisioning_rules(is_active);
CREATE INDEX idx_provisioning_rules_priority ON provisioning_rules(priority);

CREATE TRIGGER update_provisioning_rules_updated_at
    BEFORE UPDATE ON provisioning_rules
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Provisioning Jobs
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

CREATE INDEX idx_provisioning_jobs_status ON provisioning_jobs(status);
CREATE INDEX idx_provisioning_jobs_type ON provisioning_jobs(job_type);
CREATE INDEX idx_provisioning_jobs_started_at ON provisioning_jobs(started_at);

-- Provisioning Events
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

CREATE INDEX idx_provisioning_events_job ON provisioning_events(job_id);
CREATE INDEX idx_provisioning_events_mapping ON provisioning_events(mapping_id);
CREATE INDEX idx_provisioning_events_event_type ON provisioning_events(event_type);
CREATE INDEX idx_provisioning_events_user ON provisioning_events(user_id);
CREATE INDEX idx_provisioning_events_application ON provisioning_events(application_id);

-- ============================================================================
-- 9. APPROVAL WORKFLOW TABLES
-- ============================================================================

-- Approval Workflows
CREATE TABLE approval_workflows (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description TEXT,
    application_id UUID REFERENCES applications(id) ON DELETE CASCADE,
    role_id UUID REFERENCES roles(id) ON DELETE CASCADE,
    workspace_group_id UUID REFERENCES workspace_groups(id) ON DELETE CASCADE,
    org_unit_id UUID REFERENCES workspace_org_units(id) ON DELETE CASCADE,
    priority INTEGER DEFAULT 100,
    is_active BOOLEAN DEFAULT true,
    require_all_steps BOOLEAN DEFAULT true,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_approval_workflows_application ON approval_workflows(application_id);
CREATE INDEX idx_approval_workflows_role ON approval_workflows(role_id);
CREATE INDEX idx_approval_workflows_active ON approval_workflows(is_active);
CREATE INDEX idx_approval_workflows_priority ON approval_workflows(priority);

CREATE TRIGGER update_approval_workflows_updated_at
    BEFORE UPDATE ON approval_workflows
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Approval Steps
CREATE TABLE approval_steps (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    workflow_id UUID NOT NULL REFERENCES approval_workflows(id) ON DELETE CASCADE,
    step_order INTEGER NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    step_type VARCHAR(50) NOT NULL,
    is_required BOOLEAN DEFAULT true,
    timeout_hours INTEGER,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(workflow_id, step_order),
    CHECK (step_type IN ('manager', 'group_owner', 'org_unit_manager', 'specific_user', 'any_group_member'))
);

CREATE INDEX idx_approval_steps_workflow ON approval_steps(workflow_id);
CREATE INDEX idx_approval_steps_type ON approval_steps(step_type);

CREATE TRIGGER update_approval_steps_updated_at
    BEFORE UPDATE ON approval_steps
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Approval Approvers
CREATE TABLE approval_approvers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    step_id UUID NOT NULL REFERENCES approval_steps(id) ON DELETE CASCADE,
    approver_type VARCHAR(20) NOT NULL,
    approver_id UUID NOT NULL,
    can_delegate BOOLEAN DEFAULT false,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CHECK (approver_type IN ('user', 'group', 'org_unit', 'role'))
);

CREATE INDEX idx_approval_approvers_step ON approval_approvers(step_id);
CREATE INDEX idx_approval_approvers_type_id ON approval_approvers(approver_type, approver_id);
CREATE INDEX idx_approval_approvers_active ON approval_approvers(is_active);

-- Access Request Approvals
CREATE TABLE access_request_approvals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    access_request_id UUID NOT NULL REFERENCES access_requests(id) ON DELETE CASCADE,
    workflow_id UUID NOT NULL REFERENCES approval_workflows(id) ON DELETE CASCADE,
    step_id UUID NOT NULL REFERENCES approval_steps(id) ON DELETE CASCADE,
    status VARCHAR(20) DEFAULT 'pending',
    approver_id UUID REFERENCES users(id),
    delegated_to UUID REFERENCES users(id),
    approved_at TIMESTAMP,
    rejected_at TIMESTAMP,
    notes TEXT,
    timeout_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(access_request_id, step_id),
    CHECK (status IN ('pending', 'approved', 'rejected', 'timeout', 'delegated'))
);

CREATE INDEX idx_access_request_approvals_request ON access_request_approvals(access_request_id);
CREATE INDEX idx_access_request_approvals_workflow ON access_request_approvals(workflow_id);
CREATE INDEX idx_access_request_approvals_step ON access_request_approvals(step_id);
CREATE INDEX idx_access_request_approvals_status ON access_request_approvals(status);
CREATE INDEX idx_access_request_approvals_approver ON access_request_approvals(approver_id);

CREATE TRIGGER update_access_request_approvals_updated_at
    BEFORE UPDATE ON access_request_approvals
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Approval Delegations
CREATE TABLE approval_delegations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    delegator_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    delegate_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    workflow_id UUID REFERENCES approval_workflows(id) ON DELETE CASCADE,
    application_id UUID REFERENCES applications(id) ON DELETE CASCADE,
    start_date TIMESTAMP NOT NULL,
    end_date TIMESTAMP NOT NULL,
    is_active BOOLEAN DEFAULT true,
    reason TEXT,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CHECK (end_date > start_date)
);

CREATE INDEX idx_approval_delegations_delegator ON approval_delegations(delegator_id);
CREATE INDEX idx_approval_delegations_delegate ON approval_delegations(delegate_id);
CREATE INDEX idx_approval_delegations_active ON approval_delegations(is_active);
CREATE INDEX idx_approval_delegations_dates ON approval_delegations(start_date, end_date);

-- ============================================================================
-- 10. DELTA SYNC TABLES
-- ============================================================================

-- Workspace Delta States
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
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CHECK (resource_type IN ('users', 'groups', 'org_units', 'members')),
    CHECK (sync_state IN ('ready', 'syncing', 'error', 'full_needed')),
    CHECK (error_count >= 0)
);

CREATE INDEX idx_workspace_delta_states_resource_type ON workspace_delta_states(resource_type);
CREATE INDEX idx_workspace_delta_states_sync_state ON workspace_delta_states(sync_state);

CREATE TRIGGER update_workspace_delta_states_updated_at
    BEFORE UPDATE ON workspace_delta_states
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Seed default delta states
INSERT INTO workspace_delta_states (resource_type, is_full_sync_required, sync_state)
VALUES
    ('users', true, 'ready'),
    ('groups', true, 'ready'),
    ('org_units', true, 'ready'),
    ('members', true, 'ready')
ON CONFLICT (resource_type) DO NOTHING;

-- Workspace Delta Changes
CREATE TABLE workspace_delta_changes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sync_status_id UUID NOT NULL REFERENCES workspace_sync_statuses(id) ON DELETE CASCADE,
    resource_type VARCHAR(20) NOT NULL,
    resource_id VARCHAR(255) NOT NULL,
    change_type VARCHAR(20) NOT NULL,
    change_data TEXT,
    processed_at TIMESTAMP,
    process_status VARCHAR(20) DEFAULT 'pending',
    error_message TEXT,
    detected_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CHECK (resource_type IN ('users', 'groups', 'org_units', 'members')),
    CHECK (change_type IN ('created', 'updated', 'deleted', 'moved')),
    CHECK (process_status IN ('pending', 'processed', 'failed', 'skipped'))
);

CREATE INDEX idx_workspace_delta_changes_sync_status ON workspace_delta_changes(sync_status_id);
CREATE INDEX idx_workspace_delta_changes_resource_type ON workspace_delta_changes(resource_type);
CREATE INDEX idx_workspace_delta_changes_resource_id ON workspace_delta_changes(resource_id);
CREATE INDEX idx_workspace_delta_changes_process_status ON workspace_delta_changes(process_status);
CREATE INDEX idx_workspace_delta_changes_pending ON workspace_delta_changes(sync_status_id, process_status, detected_at) WHERE process_status = 'pending';

CREATE TRIGGER update_workspace_delta_changes_updated_at
    BEFORE UPDATE ON workspace_delta_changes
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Workspace Delta Sync Metrics
CREATE TABLE workspace_delta_sync_metrics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sync_status_id UUID NOT NULL REFERENCES workspace_sync_statuses(id) ON DELETE CASCADE,
    resource_type VARCHAR(20) NOT NULL,
    delta_query_duration BIGINT,
    processing_duration BIGINT,
    total_duration BIGINT,
    changes_detected INTEGER DEFAULT 0,
    changes_created INTEGER DEFAULT 0,
    changes_updated INTEGER DEFAULT 0,
    changes_deleted INTEGER DEFAULT 0,
    changes_skipped INTEGER DEFAULT 0,
    changes_failed INTEGER DEFAULT 0,
    percentage_saved DECIMAL(5,2) DEFAULT 0.0,
    resources_processed INTEGER DEFAULT 0,
    api_calls_saved INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CHECK (resource_type IN ('users', 'groups', 'org_units', 'members'))
);

CREATE INDEX idx_workspace_delta_sync_metrics_sync_status ON workspace_delta_sync_metrics(sync_status_id);
CREATE INDEX idx_workspace_delta_sync_metrics_resource_type ON workspace_delta_sync_metrics(resource_type);
CREATE INDEX idx_workspace_delta_sync_metrics_created_at ON workspace_delta_sync_metrics(created_at);

-- ============================================================================
-- 11. CONFLICT RESOLUTION TABLES
-- ============================================================================

-- Workspace Conflicts
CREATE TABLE workspace_conflicts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sync_status_id UUID NOT NULL REFERENCES workspace_sync_statuses(id) ON DELETE CASCADE,
    resource_type VARCHAR(20) NOT NULL,
    resource_id VARCHAR(255) NOT NULL,
    conflict_type VARCHAR(30) NOT NULL,
    severity VARCHAR(20) NOT NULL,
    source_count INTEGER NOT NULL,
    conflict_data TEXT,
    conflict_sources TEXT,
    resolution_status VARCHAR(20) DEFAULT 'pending',
    resolution_strategy VARCHAR(30),
    resolution_data TEXT,
    resolved_at TIMESTAMP,
    resolved_by UUID REFERENCES users(id) ON DELETE SET NULL,
    auto_resolution BOOLEAN DEFAULT false,
    auto_resolution_rule VARCHAR(100),
    retry_count INTEGER DEFAULT 0,
    next_retry_at TIMESTAMP,
    escalation_level INTEGER DEFAULT 0,
    escalated_at TIMESTAMP,
    escalated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    escalation_reason TEXT,
    last_error TEXT,
    error_count INTEGER DEFAULT 0,
    detected_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_workspace_conflicts_sync_status ON workspace_conflicts(sync_status_id);
CREATE INDEX idx_workspace_conflicts_resource ON workspace_conflicts(resource_type, resource_id);
CREATE INDEX idx_workspace_conflicts_type ON workspace_conflicts(conflict_type);
CREATE INDEX idx_workspace_conflicts_severity ON workspace_conflicts(severity);
CREATE INDEX idx_workspace_conflicts_resolution_status ON workspace_conflicts(resolution_status);
CREATE INDEX idx_workspace_conflicts_detected_at ON workspace_conflicts(detected_at);
CREATE INDEX idx_workspace_conflicts_pending ON workspace_conflicts(resolution_status, severity, detected_at) WHERE resolution_status = 'pending';

CREATE TRIGGER update_workspace_conflicts_updated_at
    BEFORE UPDATE ON workspace_conflicts
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Workspace Conflict Rules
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
    rule_config TEXT,
    success_count INTEGER DEFAULT 0,
    failure_count INTEGER DEFAULT 0,
    last_applied_at TIMESTAMP,
    created_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_workspace_conflict_rules_type ON workspace_conflict_rules(conflict_type);
CREATE INDEX idx_workspace_conflict_rules_active ON workspace_conflict_rules(is_active);
CREATE INDEX idx_workspace_conflict_rules_priority ON workspace_conflict_rules(priority DESC);
CREATE INDEX idx_workspace_conflict_rules_matching ON workspace_conflict_rules(is_active, conflict_type, priority DESC) WHERE is_active = true;

CREATE TRIGGER update_workspace_conflict_rules_updated_at
    BEFORE UPDATE ON workspace_conflict_rules
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Workspace Conflict Notifications
CREATE TABLE workspace_conflict_notifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conflict_id UUID NOT NULL REFERENCES workspace_conflicts(id) ON DELETE CASCADE,
    recipient_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    notification_type VARCHAR(30) NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    subject VARCHAR(200),
    message TEXT,
    notification_data TEXT,
    sent_at TIMESTAMP,
    read_at TIMESTAMP,
    responded_at TIMESTAMP,
    delivery_attempts INTEGER DEFAULT 0,
    last_error TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    CHECK (notification_type IN ('escalation', 'critical', 'resolved', 'retry_failed', 'manual_action')),
    CHECK (status IN ('pending', 'sent', 'read', 'responded', 'failed', 'cancelled'))
);

CREATE INDEX idx_workspace_conflict_notifications_conflict ON workspace_conflict_notifications(conflict_id);
CREATE INDEX idx_workspace_conflict_notifications_recipient ON workspace_conflict_notifications(recipient_id);
CREATE INDEX idx_workspace_conflict_notifications_status ON workspace_conflict_notifications(status);

CREATE TRIGGER update_workspace_conflict_notifications_updated_at
    BEFORE UPDATE ON workspace_conflict_notifications
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ============================================================================
-- 12. ROLLBACK TABLES
-- ============================================================================

-- Rollback helper functions
CREATE OR REPLACE FUNCTION calculate_compression_ratio()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.uncompressed_size > 0 THEN
        NEW.compression_ratio = ROUND(NEW.compressed_size::DECIMAL / NEW.uncompressed_size, 4);
    ELSE
        NEW.compression_ratio = 0;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION calculate_progress_percentage()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.total_steps > 0 THEN
        NEW.progress_percentage = ROUND((NEW.completed_steps::DECIMAL / NEW.total_steps) * 100, 2);
    ELSE
        NEW.progress_percentage = 0;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Workspace Rollback Snapshots
CREATE TABLE workspace_rollback_snapshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sync_status_id UUID NOT NULL REFERENCES workspace_sync_statuses(id) ON DELETE CASCADE,
    snapshot_type VARCHAR(30) NOT NULL,
    resource_type VARCHAR(20) NOT NULL,
    trigger_type VARCHAR(20) NOT NULL,
    snapshot_data TEXT,
    data_checksum VARCHAR(64) NOT NULL,
    compressed_size BIGINT NOT NULL DEFAULT 0,
    uncompressed_size BIGINT NOT NULL DEFAULT 0,
    compression_ratio DECIMAL(5,4) NOT NULL DEFAULT 0,
    record_count INTEGER NOT NULL DEFAULT 0,
    state_description TEXT,
    delta_token VARCHAR(255),
    previous_snapshot_id UUID REFERENCES workspace_rollback_snapshots(id) ON DELETE SET NULL,
    is_rollback_target BOOLEAN NOT NULL DEFAULT false,
    rollback_requirement VARCHAR(20) NOT NULL DEFAULT 'none',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP,
    archived_at TIMESTAMP,
    CHECK (snapshot_type IN ('pre_sync', 'post_sync', 'conflict_state', 'manual', 'milestone', 'scheduled', 'recovery')),
    CHECK (resource_type IN ('users', 'groups', 'org_units', 'members')),
    CHECK (trigger_type IN ('automatic', 'manual', 'scheduled', 'conflict', 'error', 'milestone')),
    CHECK (rollback_requirement IN ('none', 'approval', 'admin', 'critical'))
);

CREATE INDEX idx_workspace_rollback_snapshots_sync_status ON workspace_rollback_snapshots(sync_status_id);
CREATE INDEX idx_workspace_rollback_snapshots_type_resource ON workspace_rollback_snapshots(snapshot_type, resource_type);
CREATE INDEX idx_workspace_rollback_snapshots_created ON workspace_rollback_snapshots(created_at DESC);
CREATE INDEX idx_workspace_rollback_snapshots_rollback_target ON workspace_rollback_snapshots(is_rollback_target, resource_type) WHERE is_rollback_target = TRUE;
CREATE INDEX idx_workspace_rollback_snapshots_previous ON workspace_rollback_snapshots(previous_snapshot_id);

CREATE TRIGGER trigger_calculate_compression_ratio
    BEFORE INSERT OR UPDATE ON workspace_rollback_snapshots
    FOR EACH ROW EXECUTE FUNCTION calculate_compression_ratio();

-- Workspace Rollback Operations
CREATE TABLE workspace_rollback_operations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    target_snapshot_id UUID NOT NULL REFERENCES workspace_rollback_snapshots(id) ON DELETE CASCADE,
    initiated_by UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    approved_by UUID REFERENCES users(id) ON DELETE RESTRICT,
    operation_status VARCHAR(20) NOT NULL DEFAULT 'pending',
    operation_type VARCHAR(30) NOT NULL,
    rollback_strategy VARCHAR(30) NOT NULL,
    resources_affected TEXT[],
    conflict_resolution VARCHAR(30) NOT NULL DEFAULT 'last_write_wins',
    dry_run BOOLEAN NOT NULL DEFAULT false,
    force_rollback BOOLEAN NOT NULL DEFAULT false,
    total_steps INTEGER NOT NULL DEFAULT 0,
    completed_steps INTEGER NOT NULL DEFAULT 0,
    failed_steps INTEGER NOT NULL DEFAULT 0,
    progress_percentage DECIMAL(5,2) NOT NULL DEFAULT 0,
    estimated_duration INTERVAL,
    actual_duration INTERVAL,
    error_count INTEGER NOT NULL DEFAULT 0,
    last_error TEXT,
    error_details TEXT,
    result_summary TEXT,
    data_changes TEXT,
    conflicts_detected INTEGER NOT NULL DEFAULT 0,
    conflicts_resolved INTEGER NOT NULL DEFAULT 0,
    pre_rollback_checksum VARCHAR(64),
    post_rollback_checksum VARCHAR(64),
    validation_passed BOOLEAN NOT NULL DEFAULT false,
    safety_checks_passed BOOLEAN NOT NULL DEFAULT false,
    initiated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    approved_at TIMESTAMP,
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_workspace_rollback_operations_snapshot ON workspace_rollback_operations(target_snapshot_id);
CREATE INDEX idx_workspace_rollback_operations_initiator ON workspace_rollback_operations(initiated_by);
CREATE INDEX idx_workspace_rollback_operations_status ON workspace_rollback_operations(operation_status);
CREATE INDEX idx_workspace_rollback_operations_initiated ON workspace_rollback_operations(initiated_at DESC);
CREATE INDEX idx_workspace_rollback_operations_active ON workspace_rollback_operations(operation_status) WHERE operation_status IN ('in_progress', 'validating', 'paused');

CREATE OR REPLACE FUNCTION update_rollback_operation_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trigger_update_rollback_operation_updated_at
    BEFORE UPDATE ON workspace_rollback_operations
    FOR EACH ROW EXECUTE FUNCTION update_rollback_operation_updated_at();

CREATE TRIGGER trigger_calculate_progress_percentage
    BEFORE INSERT OR UPDATE ON workspace_rollback_operations
    FOR EACH ROW EXECUTE FUNCTION calculate_progress_percentage();

-- Workspace Rollback Validations
CREATE TABLE workspace_rollback_validations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rollback_operation_id UUID NOT NULL REFERENCES workspace_rollback_operations(id) ON DELETE CASCADE,
    validation_type VARCHAR(30) NOT NULL,
    validation_status VARCHAR(20) NOT NULL DEFAULT 'pending',
    check_name VARCHAR(100) NOT NULL,
    check_description TEXT,
    expected_value TEXT,
    actual_value TEXT,
    validation_result BOOLEAN NOT NULL DEFAULT false,
    error_message TEXT,
    started_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP,
    duration INTERVAL,
    CHECK (validation_type IN ('integrity', 'checksum', 'consistency', 'constraints', 'references', 'business', 'performance')),
    CHECK (validation_status IN ('pending', 'running', 'passed', 'failed', 'skipped', 'error'))
);

CREATE INDEX idx_workspace_rollback_validations_operation ON workspace_rollback_validations(rollback_operation_id);
CREATE INDEX idx_workspace_rollback_validations_type ON workspace_rollback_validations(validation_type);
CREATE INDEX idx_workspace_rollback_validations_status ON workspace_rollback_validations(validation_status);

-- Workspace Rollback Audit Entries
CREATE TABLE workspace_rollback_audit_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rollback_operation_id UUID NOT NULL REFERENCES workspace_rollback_operations(id) ON DELETE CASCADE,
    audit_action VARCHAR(30) NOT NULL,
    resource_type VARCHAR(20),
    resource_id VARCHAR(255),
    change_type VARCHAR(20),
    previous_state TEXT,
    new_state TEXT,
    change_metadata TEXT,
    step_number INTEGER NOT NULL DEFAULT 0,
    step_description TEXT,
    performed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    automated_action BOOLEAN NOT NULL DEFAULT true,
    action_result VARCHAR(20) NOT NULL,
    error_message TEXT,
    retry_count INTEGER NOT NULL DEFAULT 0,
    timestamp TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    duration INTERVAL
);

CREATE INDEX idx_workspace_rollback_audit_operation ON workspace_rollback_audit_entries(rollback_operation_id);
CREATE INDEX idx_workspace_rollback_audit_action ON workspace_rollback_audit_entries(audit_action);
CREATE INDEX idx_workspace_rollback_audit_resource ON workspace_rollback_audit_entries(resource_type, resource_id);
CREATE INDEX idx_workspace_rollback_audit_timestamp ON workspace_rollback_audit_entries(timestamp DESC);

-- ============================================================================
-- 13. APPLICATION GROUP MAPPING TABLE
-- ============================================================================

-- Application Group Mappings (role to Google group email for access events)
CREATE TABLE application_group_mappings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    google_group_email VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(application_id, role_id)
);

CREATE INDEX idx_application_group_mappings_group_email ON application_group_mappings(google_group_email);

CREATE TRIGGER update_application_group_mappings_updated_at
    BEFORE UPDATE ON application_group_mappings
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ============================================================================
-- 14. DRIFT EVENTS TABLE
-- ============================================================================

-- Drift Events (tracks discrepancies between external providers and Gatekeeper state)
CREATE TABLE drift_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider VARCHAR(50) NOT NULL DEFAULT 'github',
    drift_type VARCHAR(50) NOT NULL,
    external_user VARCHAR(255) NOT NULL,
    external_resource VARCHAR(255) NOT NULL,
    google_group_email VARCHAR(255),
    role_id UUID REFERENCES roles(id) ON DELETE SET NULL,
    application_id UUID REFERENCES applications(id) ON DELETE SET NULL,
    detected_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    remediation_status VARCHAR(50) NOT NULL DEFAULT 'pending',
    remediation_action VARCHAR(50),
    remediated_at TIMESTAMP,
    remediated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_drift_events_status ON drift_events(remediation_status);
CREATE INDEX idx_drift_events_detected_at ON drift_events(detected_at);
CREATE INDEX idx_drift_events_dedup ON drift_events(external_user, external_resource, remediation_status);
