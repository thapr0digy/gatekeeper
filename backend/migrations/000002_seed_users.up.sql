-- Seed database with 50 users with granular department separation
-- Users will have access to GitHub and Gatekeeper (Michael Rodriguez will be an admin)
-- Updated: 2026-02-04 - Fixed user_roles table schema compatibility (removed granted_by, granted_at, is_active columns)
--
-- NOTE: This migration is designed for fresh databases. Running on existing databases with these users
-- will result in UNIQUE constraint failures, which is expected behavior.

-- Insert users with realistic nested department structure and manager hierarchy
-- CEO (top level)
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('ceo-001', 'sarah.chen@company.com', 'google_001', 'Sarah', 'Chen', 'Executive', 'Chief Executive Officer', NULL, 'active', '2020-01-15', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- C-Level and VPs (report to CEO)
-- Michael Rodriguez is set as admin for testing purposes
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('vp-eng-001', 'michael.rodriguez@company.com', 'google_002', 'Michael', 'Rodriguez', 'Engineering', 'VP of Engineering', 'ceo-001', 'active', '2020-03-20', true, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('vp-product-001', 'jennifer.wong@company.com', 'google_003', 'Jennifer', 'Wong', 'Product', 'VP of Product', 'ceo-001', 'active', '2020-06-10', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('vp-sales-001', 'david.thompson@company.com', 'google_004', 'David', 'Thompson', 'Sales & Marketing', 'VP of Sales & Marketing', 'ceo-001', 'active', '2020-08-05', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('vp-ops-001', 'amanda.patel@company.com', 'google_005', 'Amanda', 'Patel', 'Operations', 'VP of Operations', 'ceo-001', 'active', '2021-01-12', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- ENGINEERING DIVISION
-- Engineering Directors (report to VP of Engineering)
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('dir-eng-001', 'robert.kim@company.com', 'google_006', 'Robert', 'Kim', 'Engineering', 'Director of Engineering', 'vp-eng-001', 'active', '2020-09-14', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Engineering Managers (report to Director of Engineering)
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('mgr-backend-001', 'lisa.johnson@company.com', 'google_007', 'Lisa', 'Johnson', 'Engineering - Backend', 'Backend Engineering Manager', 'dir-eng-001', 'active', '2021-02-18', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('mgr-frontend-001', 'carlos.martinez@company.com', 'google_008', 'Carlos', 'Martinez', 'Engineering - Frontend', 'Frontend Engineering Manager', 'dir-eng-001', 'active', '2021-04-22', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('mgr-infra-001', 'emily.davis@company.com', 'google_009', 'Emily', 'Davis', 'Engineering - Infrastructure', 'Infrastructure Engineering Manager', 'dir-eng-001', 'active', '2021-06-30', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('mgr-qa-001', 'gregory.mitchell@company.com', 'google_010', 'Gregory', 'Mitchell', 'Engineering - Quality Assurance', 'QA Engineering Manager', 'dir-eng-001', 'active', '2021-05-20', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('mgr-data-001', 'victor.phillips@company.com', 'google_011', 'Victor', 'Phillips', 'Engineering - Data', 'Data Engineering Manager', 'dir-eng-001', 'active', '2021-07-02', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('mgr-security-001', 'benjamin.edwards@company.com', 'google_012', 'Benjamin', 'Edwards', 'Engineering - Security', 'Security Engineering Manager', 'dir-eng-001', 'active', '2021-08-18', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Backend Engineering Team
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, created_at, updated_at) VALUES
('sr-backend-001', 'alex.zhang@company.com', 'google_013', 'Alex', 'Zhang', 'Engineering - Backend', 'Senior Backend Engineer', 'mgr-backend-001', 'active', '2021-08-15', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('sr-backend-002', 'natalie.brown@company.com', 'google_014', 'Natalie', 'Brown', 'Engineering - Backend', 'Senior Backend Engineer', 'mgr-backend-001', 'active', '2021-10-20', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('backend-001', 'thomas.wilson@company.com', 'google_015', 'Thomas', 'Wilson', 'Engineering - Backend', 'Backend Engineer', 'mgr-backend-001', 'active', '2022-01-10', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('backend-002', 'sophie.miller@company.com', 'google_016', 'Sophie', 'Miller', 'Engineering - Backend', 'Backend Engineer', 'mgr-backend-001', 'active', '2022-03-14', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('backend-003', 'jason.taylor@company.com', 'google_017', 'Jason', 'Taylor', 'Engineering - Backend', 'Backend Engineer', 'mgr-backend-001', 'active', '2022-05-18', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Frontend Engineering Team
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, created_at, updated_at) VALUES
('sr-frontend-001', 'maria.garcia@company.com', 'google_018', 'Maria', 'Garcia', 'Engineering - Frontend', 'Senior Frontend Engineer', 'mgr-frontend-001', 'active', '2021-07-12', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('frontend-001', 'kevin.lee@company.com', 'google_019', 'Kevin', 'Lee', 'Engineering - Frontend', 'Frontend Engineer', 'mgr-frontend-001', 'active', '2022-02-28', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('frontend-002', 'rachel.anderson@company.com', 'google_020', 'Rachel', 'Anderson', 'Engineering - Frontend', 'Frontend Engineer', 'mgr-frontend-001', 'active', '2022-06-20', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Infrastructure Engineering Team
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, created_at, updated_at) VALUES
('sr-infra-001', 'jessica.hall@company.com', 'google_021', 'Jessica', 'Hall', 'Engineering - Infrastructure', 'Senior Infrastructure Engineer', 'mgr-infra-001', 'active', '2021-09-25', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('devops-001', 'andrew.white@company.com', 'google_022', 'Andrew', 'White', 'Engineering - Infrastructure', 'DevOps Engineer', 'mgr-infra-001', 'active', '2021-11-08', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('sre-001', 'daniel.clark@company.com', 'google_023', 'Daniel', 'Clark', 'Engineering - Infrastructure', 'Site Reliability Engineer', 'mgr-infra-001', 'active', '2022-04-12', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- QA Engineering Team
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, created_at, updated_at) VALUES
('sr-qa-001', 'lindsey.perez@company.com', 'google_024', 'Lindsey', 'Perez', 'Engineering - Quality Assurance', 'Senior QA Engineer', 'mgr-qa-001', 'active', '2021-09-08', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('qa-001', 'jacob.roberts@company.com', 'google_025', 'Jacob', 'Roberts', 'Engineering - Quality Assurance', 'QA Engineer', 'mgr-qa-001', 'active', '2022-02-14', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('qa-002', 'hannah.turner@company.com', 'google_026', 'Hannah', 'Turner', 'Engineering - Quality Assurance', 'QA Engineer', 'mgr-qa-001', 'active', '2022-06-09', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Data Engineering Team
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, created_at, updated_at) VALUES
('sr-data-001', 'ashley.campbell@company.com', 'google_027', 'Ashley', 'Campbell', 'Engineering - Data', 'Senior Data Engineer', 'mgr-data-001', 'active', '2021-10-15', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('data-001', 'nicholas.parker@company.com', 'google_028', 'Nicholas', 'Parker', 'Engineering - Data', 'Data Engineer', 'mgr-data-001', 'active', '2022-03-22', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Security Engineering Team
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, created_at, updated_at) VALUES
('sr-security-001', 'megan.evans@company.com', 'google_029', 'Megan', 'Evans', 'Engineering - Security', 'Senior Security Engineer', 'mgr-security-001', 'active', '2021-12-10', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('security-001', 'christopher.allen@company.com', 'google_030', 'Christopher', 'Allen', 'Engineering - Security', 'Security Engineer', 'mgr-security-001', 'active', '2022-07-25', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- PRODUCT DIVISION
-- Product Managers (report to VP of Product)
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, created_at, updated_at) VALUES
('sr-pm-001', 'stephanie.lewis@company.com', 'google_031', 'Stephanie', 'Lewis', 'Product - Management', 'Senior Product Manager', 'vp-product-001', 'active', '2021-03-05', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('pm-001', 'brian.walker@company.com', 'google_032', 'Brian', 'Walker', 'Product - Management', 'Product Manager', 'vp-product-001', 'active', '2021-09-15', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('pm-002', 'lauren.young@company.com', 'google_033', 'Lauren', 'Young', 'Product - Management', 'Product Manager', 'vp-product-001', 'active', '2022-01-20', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- UX Design Team (report to Senior Product Manager)
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, created_at, updated_at) VALUES
('sr-ux-001', 'vanessa.king@company.com', 'google_034', 'Vanessa', 'King', 'Product - Design', 'Senior UX Designer', 'sr-pm-001', 'active', '2021-05-18', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('ux-001', 'eric.morris@company.com', 'google_035', 'Eric', 'Morris', 'Product - Design', 'UX Designer', 'sr-pm-001', 'active', '2021-12-03', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- SALES & MARKETING DIVISION
-- Sales Team (report to VP of Sales & Marketing)
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, created_at, updated_at) VALUES
('mgr-sales-001', 'matthew.wright@company.com', 'google_036', 'Matthew', 'Wright', 'Sales & Marketing - Sales', 'Sales Manager', 'vp-sales-001', 'active', '2021-02-10', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('sr-sales-001', 'olivia.scott@company.com', 'google_037', 'Olivia', 'Scott', 'Sales & Marketing - Sales', 'Senior Account Executive', 'mgr-sales-001', 'active', '2021-06-25', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('sales-001', 'ryan.green@company.com', 'google_038', 'Ryan', 'Green', 'Sales & Marketing - Sales', 'Account Executive', 'mgr-sales-001', 'active', '2021-11-12', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('sales-002', 'michelle.adams@company.com', 'google_039', 'Michelle', 'Adams', 'Sales & Marketing - Sales', 'Account Executive', 'mgr-sales-001', 'active', '2022-03-08', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('sdr-001', 'anthony.baker@company.com', 'google_040', 'Anthony', 'Baker', 'Sales & Marketing - Sales', 'Sales Development Representative', 'mgr-sales-001', 'active', '2022-07-14', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Marketing Team (report to VP of Sales & Marketing)
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, created_at, updated_at) VALUES
('mgr-marketing-001', 'crystal.gonzalez@company.com', 'google_041', 'Crystal', 'Gonzalez', 'Sales & Marketing - Marketing', 'Marketing Manager', 'vp-sales-001', 'active', '2021-04-07', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('marketing-001', 'joshua.nelson@company.com', 'google_042', 'Joshua', 'Nelson', 'Sales & Marketing - Marketing', 'Digital Marketing Specialist', 'mgr-marketing-001', 'active', '2021-08-30', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('marketing-002', 'samantha.carter@company.com', 'google_043', 'Samantha', 'Carter', 'Sales & Marketing - Marketing', 'Content Marketing Manager', 'mgr-marketing-001', 'active', '2022-01-25', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- OPERATIONS DIVISION
-- Customer Support Team (report to VP of Operations)
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, created_at, updated_at) VALUES
('mgr-support-001', 'tracy.sanchez@company.com', 'google_044', 'Tracy', 'Sanchez', 'Operations - Customer Support', 'Customer Support Manager', 'vp-ops-001', 'active', '2021-09-20', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('sr-support-001', 'brooke.rogers@company.com', 'google_045', 'Brooke', 'Rogers', 'Operations - Customer Support', 'Senior Support Engineer', 'mgr-support-001', 'active', '2022-01-05', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('support-001', 'keith.reed@company.com', 'google_046', 'Keith', 'Reed', 'Operations - Customer Support', 'Support Engineer', 'mgr-support-001', 'active', '2022-04-18', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('support-002', 'tyler.bailey@company.com', 'google_047', 'Tyler', 'Bailey', 'Operations - Customer Support', 'Support Engineer', 'mgr-support-001', 'active', '2022-08-01', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Human Resources Team (report to VP of Operations)
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, created_at, updated_at) VALUES
('mgr-hr-001', 'diana.collins@company.com', 'google_048', 'Diana', 'Collins', 'Operations - Human Resources', 'HR Manager', 'vp-ops-001', 'active', '2021-06-16', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('hr-001', 'patrick.stewart@company.com', 'google_049', 'Patrick', 'Stewart', 'Operations - Human Resources', 'Talent Acquisition Specialist', 'mgr-hr-001', 'active', '2021-11-28', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Finance Team (report to VP of Operations)
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, created_at, updated_at) VALUES
('mgr-finance-001', 'courtney.cook@company.com', 'google_050', 'Courtney', 'Cook', 'Operations - Finance', 'Finance Manager', 'vp-ops-001', 'active', '2021-01-28', true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Assign all users to "Gatekeeper User" role
INSERT INTO user_roles (user_id, role_id)
SELECT
    u.id,
    r.id
FROM users u
CROSS JOIN roles r
WHERE u.id IN (
    'ceo-001', 'vp-eng-001', 'vp-product-001', 'vp-sales-001', 'vp-ops-001',
    'dir-eng-001', 'mgr-backend-001', 'mgr-frontend-001', 'mgr-infra-001', 'mgr-qa-001', 'mgr-data-001', 'mgr-security-001',
    'sr-backend-001', 'sr-backend-002', 'backend-001', 'backend-002', 'backend-003',
    'sr-frontend-001', 'frontend-001', 'frontend-002',
    'sr-infra-001', 'devops-001', 'sre-001',
    'sr-qa-001', 'qa-001', 'qa-002',
    'sr-data-001', 'data-001',
    'sr-security-001', 'security-001',
    'sr-pm-001', 'pm-001', 'pm-002', 'sr-ux-001', 'ux-001',
    'mgr-sales-001', 'sr-sales-001', 'sales-001', 'sales-002', 'sdr-001',
    'mgr-marketing-001', 'marketing-001', 'marketing-002',
    'mgr-support-001', 'sr-support-001', 'support-001', 'support-002',
    'mgr-hr-001', 'hr-001', 'mgr-finance-001'
)
AND r.name = 'Gatekeeper User';

-- Assign GitHub team roles based on engineering sub-departments
-- Backend and Frontend Development teams get dev-team role
INSERT INTO user_roles (user_id, role_id)
SELECT
    u.id,
    r.id
FROM users u
CROSS JOIN roles r
WHERE u.id IN (
    'mgr-backend-001', 'sr-backend-001', 'sr-backend-002', 'backend-001', 'backend-002', 'backend-003',
    'mgr-frontend-001', 'sr-frontend-001', 'frontend-001', 'frontend-002'
)
AND r.name = 'dev-team';

-- Infrastructure team gets infra-team role
INSERT INTO user_roles (user_id, role_id)
SELECT
    u.id,
    r.id
FROM users u
CROSS JOIN roles r
WHERE u.id IN ('mgr-infra-001', 'sr-infra-001', 'devops-001', 'sre-001')
AND r.name = 'infra-team';

-- Security team gets security-team role
INSERT INTO user_roles (user_id, role_id)
SELECT
    u.id,
    r.id
FROM users u
CROSS JOIN roles r
WHERE u.id IN ('mgr-security-001', 'sr-security-001', 'security-001')
AND r.name = 'security-team';

-- QA team gets qa-team role
INSERT INTO user_roles (user_id, role_id)
SELECT
    u.id,
    r.id
FROM users u
CROSS JOIN roles r
WHERE u.id IN ('mgr-qa-001', 'sr-qa-001', 'qa-001', 'qa-002')
AND r.name = 'qa-team';

-- Data team gets data-and-automation-team role
INSERT INTO user_roles (user_id, role_id)
SELECT
    u.id,
    r.id
FROM users u
CROSS JOIN roles r
WHERE u.id IN ('mgr-data-001', 'sr-data-001', 'data-001')
AND r.name = 'data-and-automation-team';

-- Product team gets product-team role
INSERT INTO user_roles (user_id, role_id)
SELECT
    u.id,
    r.id
FROM users u
CROSS JOIN roles r
WHERE u.id IN ('vp-product-001', 'sr-pm-001', 'pm-001', 'pm-002', 'sr-ux-001', 'ux-001')
AND r.name = 'product-team';

-- Support team gets support-team role
INSERT INTO user_roles (user_id, role_id)
SELECT
    u.id,
    r.id
FROM users u
CROSS JOIN roles r
WHERE u.id IN ('mgr-support-001', 'sr-support-001', 'support-001', 'support-002')
AND r.name = 'support-team';