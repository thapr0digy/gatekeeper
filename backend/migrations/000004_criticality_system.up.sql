-- Add three-factor criticality system columns to applications table
ALTER TABLE applications ADD COLUMN IF NOT EXISTS data_sensitivity VARCHAR(50) DEFAULT 'none';
ALTER TABLE applications ADD COLUMN IF NOT EXISTS tool_type VARCHAR(50) DEFAULT 'external';
ALTER TABLE applications ADD COLUMN IF NOT EXISTS business_criticality VARCHAR(50) DEFAULT 'important';
ALTER TABLE applications ADD COLUMN IF NOT EXISTS criticality_level VARCHAR(50) DEFAULT 'standard';
ALTER TABLE applications ADD COLUMN IF NOT EXISTS max_access_duration_hours INTEGER DEFAULT 336;
ALTER TABLE applications ADD COLUMN IF NOT EXISTS default_access_duration_hours INTEGER DEFAULT 168;
ALTER TABLE applications ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT true;

-- Add missing columns to roles table
ALTER TABLE roles ADD COLUMN IF NOT EXISTS application_id UUID REFERENCES applications(id);
ALTER TABLE roles ADD COLUMN IF NOT EXISTS permission VARCHAR(50);
ALTER TABLE roles ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT true;

-- Add indexes for the new columns
CREATE INDEX IF NOT EXISTS idx_applications_data_sensitivity ON applications(data_sensitivity);
CREATE INDEX IF NOT EXISTS idx_applications_tool_type ON applications(tool_type);
CREATE INDEX IF NOT EXISTS idx_applications_business_criticality ON applications(business_criticality);
CREATE INDEX IF NOT EXISTS idx_applications_criticality_level ON applications(criticality_level);
CREATE INDEX IF NOT EXISTS idx_applications_is_active ON applications(is_active);

CREATE INDEX IF NOT EXISTS idx_roles_application_id ON roles(application_id);
CREATE INDEX IF NOT EXISTS idx_roles_permission ON roles(permission);
CREATE INDEX IF NOT EXISTS idx_roles_is_active ON roles(is_active);