-- Drop approval workflows tables in reverse order

-- Drop triggers first
DROP TRIGGER IF EXISTS update_access_request_approvals_updated_at ON access_request_approvals;
DROP TRIGGER IF EXISTS update_approval_steps_updated_at ON approval_steps;
DROP TRIGGER IF EXISTS update_approval_workflows_updated_at ON approval_workflows;

-- Drop tables in reverse dependency order
DROP TABLE IF EXISTS approval_delegations;
DROP TABLE IF EXISTS access_request_approvals;
DROP TABLE IF EXISTS approval_approvers;
DROP TABLE IF EXISTS approval_steps;
DROP TABLE IF EXISTS approval_workflows;