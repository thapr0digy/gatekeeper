-- Revert seed data by removing all seeded users and their role assignments
-- Remove role assignments first to avoid foreign key constraint violations

-- Remove user role assignments for all seeded users
DELETE FROM user_roles
WHERE user_id IN (
    'ceo-001', 'vp-eng-001', 'vp-product-001', 'vp-sales-001', 'vp-hr-001',
    'dir-eng-001', 'mgr-backend-001', 'mgr-frontend-001', 'mgr-infra-001',
    'sr-eng-001', 'sr-eng-002', 'eng-001', 'eng-002', 'eng-003',
    'sr-fe-001', 'fe-001', 'fe-002', 'devops-001', 'devops-002', 'sre-001',
    'pm-001', 'pm-002', 'pm-003', 'ux-001', 'ux-002',
    'sales-mgr-001', 'sales-001', 'sales-002', 'sales-003', 'sales-004',
    'mkt-mgr-001', 'mkt-001', 'mkt-002',
    'qa-mgr-001', 'qa-001', 'qa-002', 'qa-003',
    'data-mgr-001', 'data-001', 'data-002', 'sec-001', 'sec-002',
    'hr-001', 'hr-002',
    'support-mgr-001', 'support-001', 'support-002', 'support-003',
    'finance-001', 'finance-002'
);

-- Remove any access requests by these users
DELETE FROM access_requests
WHERE requester_id IN (
    'ceo-001', 'vp-eng-001', 'vp-product-001', 'vp-sales-001', 'vp-hr-001',
    'dir-eng-001', 'mgr-backend-001', 'mgr-frontend-001', 'mgr-infra-001',
    'sr-eng-001', 'sr-eng-002', 'eng-001', 'eng-002', 'eng-003',
    'sr-fe-001', 'fe-001', 'fe-002', 'devops-001', 'devops-002', 'sre-001',
    'pm-001', 'pm-002', 'pm-003', 'ux-001', 'ux-002',
    'sales-mgr-001', 'sales-001', 'sales-002', 'sales-003', 'sales-004',
    'mkt-mgr-001', 'mkt-001', 'mkt-002',
    'qa-mgr-001', 'qa-001', 'qa-002', 'qa-003',
    'data-mgr-001', 'data-001', 'data-002', 'sec-001', 'sec-002',
    'hr-001', 'hr-002',
    'support-mgr-001', 'support-001', 'support-002', 'support-003',
    'finance-001', 'finance-002'
);

-- Remove any audit logs for these users
DELETE FROM audit_logs
WHERE user_id IN (
    'ceo-001', 'vp-eng-001', 'vp-product-001', 'vp-sales-001', 'vp-hr-001',
    'dir-eng-001', 'mgr-backend-001', 'mgr-frontend-001', 'mgr-infra-001',
    'sr-eng-001', 'sr-eng-002', 'eng-001', 'eng-002', 'eng-003',
    'sr-fe-001', 'fe-001', 'fe-002', 'devops-001', 'devops-002', 'sre-001',
    'pm-001', 'pm-002', 'pm-003', 'ux-001', 'ux-002',
    'sales-mgr-001', 'sales-001', 'sales-002', 'sales-003', 'sales-004',
    'mkt-mgr-001', 'mkt-001', 'mkt-002',
    'qa-mgr-001', 'qa-001', 'qa-002', 'qa-003',
    'data-mgr-001', 'data-001', 'data-002', 'sec-001', 'sec-002',
    'hr-001', 'hr-002',
    'support-mgr-001', 'support-001', 'support-002', 'support-003',
    'finance-001', 'finance-002'
);

-- Update manager references to NULL for dependent users before deleting managers
-- This prevents foreign key constraint violations when deleting managers
UPDATE users SET manager_id = NULL WHERE manager_id IN (
    'ceo-001', 'vp-eng-001', 'vp-product-001', 'vp-sales-001', 'vp-hr-001',
    'dir-eng-001', 'mgr-backend-001', 'mgr-frontend-001', 'mgr-infra-001',
    'sales-mgr-001', 'mkt-mgr-001', 'qa-mgr-001', 'data-mgr-001',
    'support-mgr-001', 'finance-001', 'pm-001'
);

-- Now delete all seeded users
DELETE FROM users
WHERE id IN (
    'ceo-001', 'vp-eng-001', 'vp-product-001', 'vp-sales-001', 'vp-hr-001',
    'dir-eng-001', 'mgr-backend-001', 'mgr-frontend-001', 'mgr-infra-001',
    'sr-eng-001', 'sr-eng-002', 'eng-001', 'eng-002', 'eng-003',
    'sr-fe-001', 'fe-001', 'fe-002', 'devops-001', 'devops-002', 'sre-001',
    'pm-001', 'pm-002', 'pm-003', 'ux-001', 'ux-002',
    'sales-mgr-001', 'sales-001', 'sales-002', 'sales-003', 'sales-004',
    'mkt-mgr-001', 'mkt-001', 'mkt-002',
    'qa-mgr-001', 'qa-001', 'qa-002', 'qa-003',
    'data-mgr-001', 'data-001', 'data-002', 'sec-001', 'sec-002',
    'hr-001', 'hr-002',
    'support-mgr-001', 'support-001', 'support-002', 'support-003',
    'finance-001', 'finance-002'
);