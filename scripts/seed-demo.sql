-- Demo data for screenshots and local walkthroughs (docs/screenshots, docs/tour).
--
-- Every person, email and application here is made up. Run it against a
-- freshly bootstrapped LOCAL database after the backend has started once
-- (so the schema and the default Gatekeeper/GitHub applications exist):
--
--   docker exec -i <postgres-container> psql -U gatekeeper -d gatekeeper < scripts/seed-demo.sql
--
-- Then sign in through the dev-only test login as ana.ruiz@example.com
-- (admin, app owner and manager) or jordan.blake@example.com (requester).
-- Safe to re-run: inserts are keyed on fixed IDs and skip existing rows.
-- Never run it against a shared or production database.

BEGIN;

-- People -------------------------------------------------------------------
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, location) VALUES
('d0000000-0000-4000-8000-000000000001', 'priya.nair@example.com',    'demo-g-01', 'Priya',  'Nair',    'Executive',   'Chief Technology Officer',   NULL,                                   'active', '2019-04-01', true, false, 'Remote'),
('d0000000-0000-4000-8000-000000000002', 'ana.ruiz@example.com',      'demo-g-02', 'Ana',    'Ruiz',    'Security',    'Head of Security',           'd0000000-0000-4000-8000-000000000001', 'active', '2020-02-17', true, true,  'Austin'),
('d0000000-0000-4000-8000-000000000003', 'marcus.lee@example.com',    'demo-g-03', 'Marcus', 'Lee',     'Engineering', 'Engineering Manager',        'd0000000-0000-4000-8000-000000000001', 'active', '2020-06-08', true, false, 'Denver'),
('d0000000-0000-4000-8000-000000000004', 'jordan.blake@example.com',  'demo-g-04', 'Jordan', 'Blake',   'Engineering', 'Backend Engineer',           'd0000000-0000-4000-8000-000000000003', 'active', '2023-09-11', true, false, 'Remote'),
('d0000000-0000-4000-8000-000000000005', 'sam.okafor@example.com',    'demo-g-05', 'Sam',    'Okafor',  'Data',        'Data Analyst',               'd0000000-0000-4000-8000-000000000003', 'active', '2024-01-22', true, false, 'Chicago'),
('d0000000-0000-4000-8000-000000000006', 'wei.chen@example.com',      'demo-g-06', 'Wei',    'Chen',    'Finance',     'Finance Lead',               'd0000000-0000-4000-8000-000000000001', 'active', '2021-03-15', true, false, 'Austin'),
('d0000000-0000-4000-8000-000000000007', 'kai.moreno@example.com',    'demo-g-07', 'Kai',    'Moreno',  'Security',    'Security Engineer',          'd0000000-0000-4000-8000-000000000002', 'active', '2022-11-07', true, false, 'Remote'),
('d0000000-0000-4000-8000-000000000008', 'elena.petrova@example.com', 'demo-g-08', 'Elena',  'Petrova', 'Support',     'Support Team Lead',          'd0000000-0000-4000-8000-000000000001', 'active', '2021-08-30', true, false, 'Lisbon'),
('d0000000-0000-4000-8000-000000000009', 'tom.hughes@example.com',    'demo-g-09', 'Tom',    'Hughes',  'Product',     'Product Designer',           'd0000000-0000-4000-8000-000000000003', 'active', '2022-05-02', true, false, 'Denver'),
('d0000000-0000-4000-8000-000000000010', 'lena.fischer@example.com',  'demo-g-10', 'Lena',   'Fischer', 'Engineering', 'Site Reliability Engineer',  'd0000000-0000-4000-8000-000000000003', 'active', '2023-02-13', true, false, 'Berlin')
ON CONFLICT (id) DO NOTHING;

-- Applications (made-up products; Gatekeeper and GitHub come from the backend's default seed)
INSERT INTO applications (id, name, description, app_type, owner_ids, data_sensitivity, tool_type, business_criticality, criticality_level, max_access_duration_hours, default_access_duration_hours) VALUES
('a0000000-0000-4000-8000-000000000001', 'Ledgerline',       'Accounts payable and invoicing',               'custom',ARRAY['d0000000-0000-4000-8000-000000000006','d0000000-0000-4000-8000-000000000002'], 'financial',         'external', 'mission_critical', 'critical',  168, 72),
('a0000000-0000-4000-8000-000000000002', 'Harbor Analytics', 'Product analytics warehouse and dashboards',   'custom',ARRAY['d0000000-0000-4000-8000-000000000002','d0000000-0000-4000-8000-000000000003'], 'pii',               'external', 'important',        'critical',  168, 72),
('a0000000-0000-4000-8000-000000000003', 'Orbit CRM',        'Customer accounts, contacts and tickets',      'custom',ARRAY['d0000000-0000-4000-8000-000000000008'],                                        'internal_business', 'external', 'important',        'sensitive', 336, 168),
('a0000000-0000-4000-8000-000000000004', 'Beacon On-Call',   'Paging, schedules and incident timelines',     'custom',ARRAY['d0000000-0000-4000-8000-000000000003','d0000000-0000-4000-8000-000000000010'], 'infrastructure',    'external', 'mission_critical', 'critical',  168, 72),
('a0000000-0000-4000-8000-000000000005', 'Quill Docs',       'Internal wiki and design docs',                'custom',ARRAY['d0000000-0000-4000-8000-000000000009'],                                        'none',              'internal', 'nice_to_have',     'standard',  720, 336)
ON CONFLICT (id) DO NOTHING;

-- The default seed names the real GitHub org in the description; replace it with a neutral one.
UPDATE applications SET owner_ids = ARRAY['d0000000-0000-4000-8000-000000000002','d0000000-0000-4000-8000-000000000001'],
       description = 'Access requests and approvals'
 WHERE name = 'Gatekeeper';
UPDATE applications SET owner_ids = ARRAY['d0000000-0000-4000-8000-000000000003','d0000000-0000-4000-8000-000000000002'],
       description = 'Engineering organization repositories and teams'
 WHERE name = 'GitHub';

INSERT INTO roles (id, application_id, name, description, permission) VALUES
('b0000000-0000-4000-8000-000000000001', 'a0000000-0000-4000-8000-000000000001', 'Viewer',        'Read invoices and reports',          'read'),
('b0000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000001', 'Approver',      'Approve payments up to policy limit','write'),
('b0000000-0000-4000-8000-000000000003', 'a0000000-0000-4000-8000-000000000002', 'Analyst',       'Query curated datasets',             'read'),
('b0000000-0000-4000-8000-000000000004', 'a0000000-0000-4000-8000-000000000002', 'Data Engineer', 'Manage pipelines and raw tables',    'write'),
('b0000000-0000-4000-8000-000000000005', 'a0000000-0000-4000-8000-000000000003', 'Agent',         'Work tickets and contacts',          'write'),
('b0000000-0000-4000-8000-000000000006', 'a0000000-0000-4000-8000-000000000003', 'Admin',         'Manage CRM settings',                'admin'),
('b0000000-0000-4000-8000-000000000007', 'a0000000-0000-4000-8000-000000000004', 'Responder',     'Join rotations and ack pages',       'write'),
('b0000000-0000-4000-8000-000000000008', 'a0000000-0000-4000-8000-000000000005', 'Editor',        'Create and edit pages',              'write')
ON CONFLICT (id) DO NOTHING;

-- Access requests in every stage of the dual (manager + owner) approval ----
INSERT INTO access_requests (id, requester_id, application_id, role_id, status, justification, requested_at, expires_at,
                             manager_status, manager_reviewed_by, manager_reviewed_at, manager_notes,
                             owner_status, owner_reviewed_by, owner_reviewed_at, owner_notes, reviewed_at, reviewed_by) VALUES
-- Waiting on Ana as application owner (manager already approved)
('c0000000-0000-4000-8000-000000000001', 'd0000000-0000-4000-8000-000000000005', 'a0000000-0000-4000-8000-000000000002', 'b0000000-0000-4000-8000-000000000003', 'pending',
 'Building the Q1 retention dashboard; need read access to the curated events tables.', now() - interval '3 hours', NULL,
 'approved', 'd0000000-0000-4000-8000-000000000003', now() - interval '2 hours', 'Approved, scoped to the retention project.',
 'pending', NULL, NULL, NULL, NULL, NULL),
-- Waiting on Ana as manager (Kai reports to Ana)
('c0000000-0000-4000-8000-000000000002', 'd0000000-0000-4000-8000-000000000007', 'a0000000-0000-4000-8000-000000000004', 'b0000000-0000-4000-8000-000000000007', 'pending',
 'Joining the security incident rotation starting next week.', now() - interval '50 minutes', NULL,
 'pending', NULL, NULL, NULL,
 'pending', NULL, NULL, NULL, NULL, NULL),
-- Waiting on both approvers
('c0000000-0000-4000-8000-000000000003', 'd0000000-0000-4000-8000-000000000004', 'a0000000-0000-4000-8000-000000000001', 'b0000000-0000-4000-8000-000000000001', 'pending',
 'Reconciling vendor invoices for the infrastructure cost review.', now() - interval '20 minutes', NULL,
 'pending', NULL, NULL, NULL,
 'pending', NULL, NULL, NULL, NULL, NULL),
-- Approved end to end
('c0000000-0000-4000-8000-000000000004', 'd0000000-0000-4000-8000-000000000004', 'a0000000-0000-4000-8000-000000000004', 'b0000000-0000-4000-8000-000000000007', 'approved',
 'On-call for the payments service this sprint.', now() - interval '2 days', now() + interval '1 day',
 'approved', 'd0000000-0000-4000-8000-000000000003', now() - interval '2 days' + interval '1 hour', 'Yes, he is on the rotation.',
 'approved', 'd0000000-0000-4000-8000-000000000010', now() - interval '2 days' + interval '3 hours', 'Added to the primary schedule.', now() - interval '2 days' + interval '3 hours', 'd0000000-0000-4000-8000-000000000010'),
('c0000000-0000-4000-8000-000000000005', 'd0000000-0000-4000-8000-000000000009', 'a0000000-0000-4000-8000-000000000005', 'b0000000-0000-4000-8000-000000000008', 'approved',
 'Documenting the new onboarding flow.', now() - interval '5 days', now() + interval '9 days',
 'approved', 'd0000000-0000-4000-8000-000000000003', now() - interval '5 days' + interval '2 hours', NULL,
 'approved', 'd0000000-0000-4000-8000-000000000009', now() - interval '5 days' + interval '2 hours', NULL, now() - interval '5 days' + interval '2 hours', 'd0000000-0000-4000-8000-000000000009'),
-- Ana's own requests: one granted, one waiting on her manager and the owner
('c0000000-0000-4000-8000-000000000007', 'd0000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000002', 'b0000000-0000-4000-8000-000000000003', 'approved',
 'Reviewing access patterns for the quarterly security report.', now() - interval '6 days', now() + interval '1 day',
 'approved', 'd0000000-0000-4000-8000-000000000001', now() - interval '6 days' + interval '1 hour', NULL,
 'approved', 'd0000000-0000-4000-8000-000000000003', now() - interval '6 days' + interval '2 hours', NULL, now() - interval '6 days' + interval '2 hours', 'd0000000-0000-4000-8000-000000000003'),
('c0000000-0000-4000-8000-000000000008', 'd0000000-0000-4000-8000-000000000002', 'a0000000-0000-4000-8000-000000000005', 'b0000000-0000-4000-8000-000000000008', 'pending',
 'Publishing the updated incident response runbook.', now() - interval '1 hour', NULL,
 'pending', NULL, NULL, NULL,
 'pending', NULL, NULL, NULL, NULL, NULL),
-- Rejected by the owner
('c0000000-0000-4000-8000-000000000006', 'd0000000-0000-4000-8000-000000000004', 'a0000000-0000-4000-8000-000000000003', 'b0000000-0000-4000-8000-000000000006', 'rejected',
 'Want to tweak ticket routing rules.', now() - interval '4 days', NULL,
 'approved', 'd0000000-0000-4000-8000-000000000003', now() - interval '4 days' + interval '1 hour', NULL,
 'rejected', 'd0000000-0000-4000-8000-000000000008', now() - interval '4 days' + interval '5 hours', 'Agent role covers this; admin is limited to Support leads.', now() - interval '4 days' + interval '5 hours', 'd0000000-0000-4000-8000-000000000008')
ON CONFLICT (id) DO NOTHING;

-- Active, time-bound grants -------------------------------------------------
INSERT INTO user_roles (user_id, role_id, granted_by, granted_at, expires_at, is_active, access_source, provisioning_status) VALUES
('d0000000-0000-4000-8000-000000000004', 'b0000000-0000-4000-8000-000000000007', 'd0000000-0000-4000-8000-000000000010', now() - interval '2 days', now() + interval '1 day',  true, 'request', 'provisioned'),
('d0000000-0000-4000-8000-000000000009', 'b0000000-0000-4000-8000-000000000008', 'd0000000-0000-4000-8000-000000000009', now() - interval '5 days', now() + interval '9 days', true, 'request', 'provisioned'),
('d0000000-0000-4000-8000-000000000002', 'b0000000-0000-4000-8000-000000000003', 'd0000000-0000-4000-8000-000000000003', now() - interval '6 days', now() + interval '1 day',  true, 'request', 'provisioned'),
('d0000000-0000-4000-8000-000000000002', 'b0000000-0000-4000-8000-000000000005', 'd0000000-0000-4000-8000-000000000008', now() - interval '9 days', now() + interval '5 days', true, 'request', 'provisioned'),
('d0000000-0000-4000-8000-000000000008', 'b0000000-0000-4000-8000-000000000006', 'd0000000-0000-4000-8000-000000000002', now() - interval '30 days', NULL,                   true, 'request', 'provisioned')
ON CONFLICT (user_id, role_id) DO NOTHING;

-- Audit trail ---------------------------------------------------------------
-- metadata is left NULL: GET /api/v1/audit-logs currently fails to scan a
-- non-NULL text metadata column into json.RawMessage, so the page would 500.
INSERT INTO audit_logs (id, user_id, action, resource_type, resource_id, ip_address, created_at) VALUES
('e0000000-0000-4000-8000-000000000001', 'd0000000-0000-4000-8000-000000000006', 'application.create',     'application',    'a0000000-0000-4000-8000-000000000001', '192.0.2.10', now() - interval '12 days'),
('e0000000-0000-4000-8000-000000000002', 'd0000000-0000-4000-8000-000000000009', 'access_request.create',  'access_request', 'c0000000-0000-4000-8000-000000000005', '192.0.2.21', now() - interval '5 days'),
('e0000000-0000-4000-8000-000000000003', 'd0000000-0000-4000-8000-000000000009', 'access_request.approve', 'access_request', 'c0000000-0000-4000-8000-000000000005', '192.0.2.21', now() - interval '5 days' + interval '2 hours'),
('e0000000-0000-4000-8000-000000000004', 'd0000000-0000-4000-8000-000000000004', 'access_request.create',  'access_request', 'c0000000-0000-4000-8000-000000000006', '192.0.2.34', now() - interval '4 days'),
('e0000000-0000-4000-8000-000000000005', 'd0000000-0000-4000-8000-000000000008', 'access_request.reject',  'access_request', 'c0000000-0000-4000-8000-000000000006', '192.0.2.45', now() - interval '4 days' + interval '5 hours'),
('e0000000-0000-4000-8000-000000000006', 'd0000000-0000-4000-8000-000000000004', 'access_request.create',  'access_request', 'c0000000-0000-4000-8000-000000000004', '192.0.2.34', now() - interval '2 days'),
('e0000000-0000-4000-8000-000000000007', 'd0000000-0000-4000-8000-000000000010', 'access_request.approve', 'access_request', 'c0000000-0000-4000-8000-000000000004', '192.0.2.56', now() - interval '2 days' + interval '3 hours'),
('e0000000-0000-4000-8000-000000000008', 'd0000000-0000-4000-8000-000000000010', 'role.grant',             'user_role',      'd0000000-0000-4000-8000-000000000004', '192.0.2.56', now() - interval '2 days' + interval '3 hours'),
('e0000000-0000-4000-8000-000000000009', NULL,                                   'role.expired',           'user_role',      'd0000000-0000-4000-8000-000000000005', NULL,         now() - interval '1 day'),
('e0000000-0000-4000-8000-000000000010', NULL,                                   'revocation.completed',   'user_role',      'd0000000-0000-4000-8000-000000000005', NULL,         now() - interval '1 day' + interval '2 minutes'),
('e0000000-0000-4000-8000-000000000011', 'd0000000-0000-4000-8000-000000000005', 'access_request.create',  'access_request', 'c0000000-0000-4000-8000-000000000001', '192.0.2.67', now() - interval '3 hours'),
('e0000000-0000-4000-8000-000000000012', 'd0000000-0000-4000-8000-000000000003', 'access_request.approve', 'access_request', 'c0000000-0000-4000-8000-000000000001', '192.0.2.78', now() - interval '2 hours'),
('e0000000-0000-4000-8000-000000000013', 'd0000000-0000-4000-8000-000000000007', 'access_request.create',  'access_request', 'c0000000-0000-4000-8000-000000000002', '192.0.2.89', now() - interval '50 minutes'),
('e0000000-0000-4000-8000-000000000014', 'd0000000-0000-4000-8000-000000000004', 'access_request.create',  'access_request', 'c0000000-0000-4000-8000-000000000003', '192.0.2.34', now() - interval '20 minutes')
ON CONFLICT (id) DO NOTHING;

COMMIT;
