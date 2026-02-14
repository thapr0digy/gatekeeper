-- Seed database with 50 realistic users with proper UUIDs
-- Users will have access to GitHub and Gatekeeper (Michael Rodriguez will be an admin)

-- CEO (top level)
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440010', 'sarah.chen@company.com', 'google_001', 'Sarah', 'Chen', 'Executive', 'Chief Executive Officer', NULL, 'active', '2020-01-15', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- C-Level and VPs (report to CEO)
-- Michael Rodriguez is set as admin for testing purposes
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440011', 'michael.rodriguez@company.com', 'google_002', 'Michael', 'Rodriguez', 'Engineering', 'VP of Engineering', '550e8400-e29b-41d4-a716-446655440010', 'active', '2020-03-20', true, true, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440012', 'jennifer.wong@company.com', 'google_003', 'Jennifer', 'Wong', 'Product', 'VP of Product', '550e8400-e29b-41d4-a716-446655440010', 'active', '2020-06-10', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440013', 'david.thompson@company.com', 'google_004', 'David', 'Thompson', 'Sales & Marketing', 'VP of Sales & Marketing', '550e8400-e29b-41d4-a716-446655440010', 'active', '2020-08-05', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440014', 'amanda.patel@company.com', 'google_005', 'Amanda', 'Patel', 'Operations', 'VP of Operations', '550e8400-e29b-41d4-a716-446655440010', 'active', '2021-01-12', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- ENGINEERING DIVISION
-- Engineering Directors (report to VP of Engineering)
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440015', 'robert.kim@company.com', 'google_006', 'Robert', 'Kim', 'Engineering', 'Director of Engineering', '550e8400-e29b-41d4-a716-446655440011', 'active', '2020-09-14', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Engineering Managers (report to Director of Engineering)
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440016', 'lisa.johnson@company.com', 'google_007', 'Lisa', 'Johnson', 'Engineering - Backend', 'Backend Engineering Manager', '550e8400-e29b-41d4-a716-446655440015', 'active', '2021-02-18', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440017', 'carlos.martinez@company.com', 'google_008', 'Carlos', 'Martinez', 'Engineering - Frontend', 'Frontend Engineering Manager', '550e8400-e29b-41d4-a716-446655440015', 'active', '2021-04-22', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440018', 'emily.davis@company.com', 'google_009', 'Emily', 'Davis', 'Engineering - Infrastructure', 'Infrastructure Engineering Manager', '550e8400-e29b-41d4-a716-446655440015', 'active', '2021-06-30', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440019', 'gregory.mitchell@company.com', 'google_010', 'Gregory', 'Mitchell', 'Engineering - Quality Assurance', 'QA Engineering Manager', '550e8400-e29b-41d4-a716-446655440015', 'active', '2021-05-20', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440020', 'victor.phillips@company.com', 'google_011', 'Victor', 'Phillips', 'Engineering - Data', 'Data Engineering Manager', '550e8400-e29b-41d4-a716-446655440015', 'active', '2021-07-02', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440021', 'benjamin.edwards@company.com', 'google_012', 'Benjamin', 'Edwards', 'Engineering - Security', 'Security Engineering Manager', '550e8400-e29b-41d4-a716-446655440015', 'active', '2021-08-18', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Backend Engineering Team
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440022', 'alex.zhang@company.com', 'google_013', 'Alex', 'Zhang', 'Engineering - Backend', 'Senior Backend Engineer', '550e8400-e29b-41d4-a716-446655440016', 'active', '2021-08-15', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440023', 'natalie.brown@company.com', 'google_014', 'Natalie', 'Brown', 'Engineering - Backend', 'Senior Backend Engineer', '550e8400-e29b-41d4-a716-446655440016', 'active', '2021-10-20', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440024', 'thomas.wilson@company.com', 'google_015', 'Thomas', 'Wilson', 'Engineering - Backend', 'Backend Engineer', '550e8400-e29b-41d4-a716-446655440016', 'active', '2022-01-10', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440025', 'sophie.miller@company.com', 'google_016', 'Sophie', 'Miller', 'Engineering - Backend', 'Backend Engineer', '550e8400-e29b-41d4-a716-446655440016', 'active', '2022-03-14', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440026', 'jason.taylor@company.com', 'google_017', 'Jason', 'Taylor', 'Engineering - Backend', 'Backend Engineer', '550e8400-e29b-41d4-a716-446655440016', 'active', '2022-05-18', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Frontend Engineering Team
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440027', 'maria.garcia@company.com', 'google_018', 'Maria', 'Garcia', 'Engineering - Frontend', 'Senior Frontend Engineer', '550e8400-e29b-41d4-a716-446655440017', 'active', '2021-07-12', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440028', 'kevin.lee@company.com', 'google_019', 'Kevin', 'Lee', 'Engineering - Frontend', 'Frontend Engineer', '550e8400-e29b-41d4-a716-446655440017', 'active', '2022-02-28', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440029', 'rachel.anderson@company.com', 'google_020', 'Rachel', 'Anderson', 'Engineering - Frontend', 'Frontend Engineer', '550e8400-e29b-41d4-a716-446655440017', 'active', '2022-06-20', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Infrastructure Engineering Team
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440030', 'jessica.hall@company.com', 'google_021', 'Jessica', 'Hall', 'Engineering - Infrastructure', 'Senior Infrastructure Engineer', '550e8400-e29b-41d4-a716-446655440018', 'active', '2021-09-01', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440031', 'ryan.clark@company.com', 'google_022', 'Ryan', 'Clark', 'Engineering - Infrastructure', 'DevOps Engineer', '550e8400-e29b-41d4-a716-446655440018', 'active', '2022-04-05', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440032', 'lauren.white@company.com', 'google_023', 'Lauren', 'White', 'Engineering - Infrastructure', 'Cloud Engineer', '550e8400-e29b-41d4-a716-446655440018', 'active', '2022-07-11', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Quality Assurance Team
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440033', 'lindsey.perez@company.com', 'google_024', 'Lindsey', 'Perez', 'Engineering - Quality Assurance', 'Senior QA Engineer', '550e8400-e29b-41d4-a716-446655440019', 'active', '2021-11-15', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440034', 'jordan.harris@company.com', 'google_025', 'Jordan', 'Harris', 'Engineering - Quality Assurance', 'QA Engineer', '550e8400-e29b-41d4-a716-446655440019', 'active', '2022-08-20', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440035', 'nicole.martin@company.com', 'google_026', 'Nicole', 'Martin', 'Engineering - Quality Assurance', 'QA Engineer', '550e8400-e29b-41d4-a716-446655440019', 'active', '2022-12-01', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Data Engineering Team
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440036', 'ashley.campbell@company.com', 'google_027', 'Ashley', 'Campbell', 'Engineering - Data', 'Senior Data Engineer', '550e8400-e29b-41d4-a716-446655440020', 'active', '2021-12-10', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440037', 'bryan.scott@company.com', 'google_028', 'Bryan', 'Scott', 'Engineering - Data', 'Data Engineer', '550e8400-e29b-41d4-a716-446655440020', 'active', '2022-09-05', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Security Engineering Team
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440038', 'megan.evans@company.com', 'google_029', 'Megan', 'Evans', 'Engineering - Security', 'Senior Security Engineer', '550e8400-e29b-41d4-a716-446655440021', 'active', '2022-01-20', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440039', 'tyler.torres@company.com', 'google_030', 'Tyler', 'Torres', 'Engineering - Security', 'Security Engineer', '550e8400-e29b-41d4-a716-446655440021', 'active', '2022-10-15', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- PRODUCT DIVISION
-- Product Management
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440040', 'stephanie.lewis@company.com', 'google_031', 'Stephanie', 'Lewis', 'Product', 'Senior Product Manager', '550e8400-e29b-41d4-a716-446655440012', 'active', '2021-03-08', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440041', 'derek.rivera@company.com', 'google_032', 'Derek', 'Rivera', 'Product', 'Product Manager', '550e8400-e29b-41d4-a716-446655440012', 'active', '2021-11-22', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440042', 'michelle.cooper@company.com', 'google_033', 'Michelle', 'Cooper', 'Product', 'Product Manager', '550e8400-e29b-41d4-a716-446655440012', 'active', '2022-04-18', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- UX/Design
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440043', 'vanessa.king@company.com', 'google_034', 'Vanessa', 'King', 'Product', 'Senior UX Designer', '550e8400-e29b-41d4-a716-446655440012', 'active', '2021-05-30', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440044', 'austin.ward@company.com', 'google_035', 'Austin', 'Ward', 'Product', 'UX Designer', '550e8400-e29b-41d4-a716-446655440012', 'active', '2022-01-25', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- SALES & MARKETING DIVISION
-- Sales Management
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440045', 'matthew.wright@company.com', 'google_036', 'Matthew', 'Wright', 'Sales & Marketing', 'Sales Manager', '550e8400-e29b-41d4-a716-446655440013', 'active', '2020-11-10', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Sales Representatives
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440046', 'samantha.adams@company.com', 'google_037', 'Samantha', 'Adams', 'Sales & Marketing', 'Senior Sales Representative', '550e8400-e29b-41d4-a716-446655440045', 'active', '2021-06-15', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440047', 'christopher.baker@company.com', 'google_038', 'Christopher', 'Baker', 'Sales & Marketing', 'Sales Representative', '550e8400-e29b-41d4-a716-446655440045', 'active', '2021-09-20', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440048', 'patricia.green@company.com', 'google_039', 'Patricia', 'Green', 'Sales & Marketing', 'Sales Representative', '550e8400-e29b-41d4-a716-446655440045', 'active', '2022-02-14', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Marketing Management
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440049', 'crystal.gonzalez@company.com', 'google_040', 'Crystal', 'Gonzalez', 'Sales & Marketing', 'Marketing Manager', '550e8400-e29b-41d4-a716-446655440013', 'active', '2021-01-28', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Marketing Team
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440050', 'brittany.nelson@company.com', 'google_041', 'Brittany', 'Nelson', 'Sales & Marketing', 'Content Marketing Specialist', '550e8400-e29b-41d4-a716-446655440049', 'active', '2021-07-05', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440051', 'andrew.carter@company.com', 'google_042', 'Andrew', 'Carter', 'Sales & Marketing', 'Digital Marketing Specialist', '550e8400-e29b-41d4-a716-446655440049', 'active', '2021-12-20', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440052', 'heather.mitchell@company.com', 'google_043', 'Heather', 'Mitchell', 'Sales & Marketing', 'Marketing Coordinator', '550e8400-e29b-41d4-a716-446655440049', 'active', '2022-03-12', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- OPERATIONS DIVISION
-- Support Management
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440053', 'tracy.sanchez@company.com', 'google_044', 'Tracy', 'Sanchez', 'Operations', 'Customer Support Manager', '550e8400-e29b-41d4-a716-446655440014', 'active', '2021-04-12', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Customer Support
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440054', 'jonathan.murphy@company.com', 'google_045', 'Jonathan', 'Murphy', 'Operations', 'Senior Customer Support Specialist', '550e8400-e29b-41d4-a716-446655440053', 'active', '2021-08-30', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440055', 'kimberly.price@company.com', 'google_046', 'Kimberly', 'Price', 'Operations', 'Customer Support Specialist', '550e8400-e29b-41d4-a716-446655440053', 'active', '2022-05-08', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440056', 'anthony.bell@company.com', 'google_047', 'Anthony', 'Bell', 'Operations', 'Customer Support Specialist', '550e8400-e29b-41d4-a716-446655440053', 'active', '2022-11-14', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Human Resources
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440057', 'diana.collins@company.com', 'google_048', 'Diana', 'Collins', 'Operations', 'HR Manager', '550e8400-e29b-41d4-a716-446655440014', 'active', '2020-12-07', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
('550e8400-e29b-41d4-a716-446655440058', 'mark.watson@company.com', 'google_049', 'Mark', 'Watson', 'Operations', 'HR Specialist', '550e8400-e29b-41d4-a716-446655440057', 'active', '2021-10-03', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

-- Finance
INSERT INTO users (id, email, google_id, first_name, last_name, department, job_title, manager_id, employment_status, start_date, is_active, is_admin, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440059', 'courtney.cook@company.com', 'google_050', 'Courtney', 'Cook', 'Operations', 'Finance Manager', '550e8400-e29b-41d4-a716-446655440014', 'active', '2021-02-25', true, false, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);