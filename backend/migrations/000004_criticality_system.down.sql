-- Remove indexes for criticality system columns
DROP INDEX IF EXISTS idx_roles_is_active;
DROP INDEX IF EXISTS idx_roles_permission;
DROP INDEX IF EXISTS idx_roles_application_id;

DROP INDEX IF EXISTS idx_applications_is_active;
DROP INDEX IF EXISTS idx_applications_criticality_level;
DROP INDEX IF EXISTS idx_applications_business_criticality;
DROP INDEX IF EXISTS idx_applications_tool_type;
DROP INDEX IF EXISTS idx_applications_data_sensitivity;

-- Remove criticality system columns from roles table
ALTER TABLE roles DROP COLUMN IF EXISTS is_active;
ALTER TABLE roles DROP COLUMN IF EXISTS permission;
ALTER TABLE roles DROP COLUMN IF EXISTS application_id;

-- Remove three-factor criticality system columns from applications table
ALTER TABLE applications DROP COLUMN IF EXISTS is_active;
ALTER TABLE applications DROP COLUMN IF EXISTS default_access_duration_hours;
ALTER TABLE applications DROP COLUMN IF EXISTS max_access_duration_hours;
ALTER TABLE applications DROP COLUMN IF EXISTS criticality_level;
ALTER TABLE applications DROP COLUMN IF EXISTS business_criticality;
ALTER TABLE applications DROP COLUMN IF EXISTS tool_type;
ALTER TABLE applications DROP COLUMN IF EXISTS data_sensitivity;