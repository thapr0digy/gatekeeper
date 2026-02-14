-- Approval workflows tables for group-based approval system

-- Approval workflows table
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

-- Indexes for approval workflows
CREATE INDEX idx_approval_workflows_application ON approval_workflows(application_id);
CREATE INDEX idx_approval_workflows_role ON approval_workflows(role_id);
CREATE INDEX idx_approval_workflows_workspace_group ON approval_workflows(workspace_group_id);
CREATE INDEX idx_approval_workflows_org_unit ON approval_workflows(org_unit_id);
CREATE INDEX idx_approval_workflows_active ON approval_workflows(is_active);
CREATE INDEX idx_approval_workflows_priority ON approval_workflows(priority);
CREATE INDEX idx_approval_workflows_created_by ON approval_workflows(created_by);

-- Approval steps table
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

    UNIQUE(workflow_id, step_order)
);

-- Indexes for approval steps
CREATE INDEX idx_approval_steps_workflow ON approval_steps(workflow_id);
CREATE INDEX idx_approval_steps_order ON approval_steps(workflow_id, step_order);
CREATE INDEX idx_approval_steps_type ON approval_steps(step_type);

-- Approval approvers table
CREATE TABLE approval_approvers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    step_id UUID NOT NULL REFERENCES approval_steps(id) ON DELETE CASCADE,
    approver_type VARCHAR(20) NOT NULL,
    approver_id UUID NOT NULL,
    can_delegate BOOLEAN DEFAULT false,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Indexes for approval approvers
CREATE INDEX idx_approval_approvers_step ON approval_approvers(step_id);
CREATE INDEX idx_approval_approvers_type_id ON approval_approvers(approver_type, approver_id);
CREATE INDEX idx_approval_approvers_active ON approval_approvers(is_active);

-- Access request approvals table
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

    UNIQUE(access_request_id, step_id)
);

-- Indexes for access request approvals
CREATE INDEX idx_access_request_approvals_request ON access_request_approvals(access_request_id);
CREATE INDEX idx_access_request_approvals_workflow ON access_request_approvals(workflow_id);
CREATE INDEX idx_access_request_approvals_step ON access_request_approvals(step_id);
CREATE INDEX idx_access_request_approvals_status ON access_request_approvals(status);
CREATE INDEX idx_access_request_approvals_approver ON access_request_approvals(approver_id);
CREATE INDEX idx_access_request_approvals_delegated ON access_request_approvals(delegated_to);
CREATE INDEX idx_access_request_approvals_timeout ON access_request_approvals(timeout_at);
CREATE INDEX idx_access_request_approvals_created_at ON access_request_approvals(created_at);

-- Approval delegations table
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

-- Indexes for approval delegations
CREATE INDEX idx_approval_delegations_delegator ON approval_delegations(delegator_id);
CREATE INDEX idx_approval_delegations_delegate ON approval_delegations(delegate_id);
CREATE INDEX idx_approval_delegations_workflow ON approval_delegations(workflow_id);
CREATE INDEX idx_approval_delegations_application ON approval_delegations(application_id);
CREATE INDEX idx_approval_delegations_active ON approval_delegations(is_active);
CREATE INDEX idx_approval_delegations_dates ON approval_delegations(start_date, end_date);
CREATE INDEX idx_approval_delegations_created_by ON approval_delegations(created_by);

-- Update triggers for updated_at timestamps
CREATE TRIGGER update_approval_workflows_updated_at BEFORE UPDATE ON approval_workflows FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_approval_steps_updated_at BEFORE UPDATE ON approval_steps FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
CREATE TRIGGER update_access_request_approvals_updated_at BEFORE UPDATE ON access_request_approvals FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Add constraints for valid step types
ALTER TABLE approval_steps ADD CONSTRAINT check_step_type
    CHECK (step_type IN ('manager', 'group_owner', 'org_unit_manager', 'specific_user', 'any_group_member'));

-- Add constraints for valid approver types
ALTER TABLE approval_approvers ADD CONSTRAINT check_approver_type
    CHECK (approver_type IN ('user', 'group', 'org_unit', 'role'));

-- Add constraints for valid approval statuses
ALTER TABLE access_request_approvals ADD CONSTRAINT check_approval_status
    CHECK (status IN ('pending', 'approved', 'rejected', 'timeout', 'delegated'));

-- Add constraints for timeout logic
ALTER TABLE access_request_approvals ADD CONSTRAINT check_timeout_logic
    CHECK (
        (status = 'pending' AND timeout_at IS NULL) OR
        (status = 'pending' AND timeout_at > created_at) OR
        (status != 'pending')
    );

-- Add constraints for approval timestamps
ALTER TABLE access_request_approvals ADD CONSTRAINT check_approval_timestamps
    CHECK (
        (status = 'approved' AND approved_at IS NOT NULL) OR
        (status = 'rejected' AND rejected_at IS NOT NULL) OR
        (status NOT IN ('approved', 'rejected'))
    );