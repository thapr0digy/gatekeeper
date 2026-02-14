-- Drop indexes
DROP INDEX IF EXISTS idx_audit_logs_created;
DROP INDEX IF EXISTS idx_audit_logs_resource;
DROP INDEX IF EXISTS idx_audit_logs_action;
DROP INDEX IF EXISTS idx_audit_logs_user;
DROP INDEX IF EXISTS idx_access_requests_requested_at;
DROP INDEX IF EXISTS idx_access_requests_status;
DROP INDEX IF EXISTS idx_access_requests_application;
DROP INDEX IF EXISTS idx_access_requests_requester;
DROP INDEX IF EXISTS idx_user_roles_active;
DROP INDEX IF EXISTS idx_user_roles_role;
DROP INDEX IF EXISTS idx_user_roles_user;
DROP INDEX IF EXISTS idx_applications_app_type;
DROP INDEX IF EXISTS idx_applications_owner;
DROP INDEX IF EXISTS idx_users_employment_status;
DROP INDEX IF EXISTS idx_users_rippling_id;
DROP INDEX IF EXISTS idx_users_github_username;
DROP INDEX IF EXISTS idx_users_manager;
DROP INDEX IF EXISTS idx_users_email;

-- Drop tables in reverse order of dependencies
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS access_requests;
DROP TABLE IF EXISTS user_roles;
DROP TABLE IF EXISTS application_roles;
DROP TABLE IF EXISTS roles;
DROP TABLE IF EXISTS applications;
DROP TABLE IF EXISTS users;
