-- Add Google Workspace attributes to users table
-- This migration extends the users table with workspace-specific fields

-- Add new workspace-related columns to users table
ALTER TABLE users
ADD COLUMN employee_id VARCHAR(255),
ADD COLUMN location VARCHAR(255),
ADD COLUMN phone_number VARCHAR(255),
ADD COLUMN org_unit_id UUID,
ADD COLUMN last_workspace_sync TIMESTAMP;

-- Add foreign key constraint for org_unit_id
ALTER TABLE users
ADD CONSTRAINT fk_users_org_unit
FOREIGN KEY (org_unit_id) REFERENCES workspace_org_units(id) ON DELETE SET NULL;

-- Create indexes for performance
CREATE INDEX idx_users_employee_id ON users(employee_id);
CREATE INDEX idx_users_location ON users(location);
CREATE INDEX idx_users_org_unit_id ON users(org_unit_id);
CREATE INDEX idx_users_last_workspace_sync ON users(last_workspace_sync);

-- Add unique constraint on employee_id if not null
CREATE UNIQUE INDEX idx_users_employee_id_unique ON users(employee_id) WHERE employee_id IS NOT NULL;

-- Add comments for documentation
COMMENT ON COLUMN users.employee_id IS 'Employee ID from Google Workspace directory';
COMMENT ON COLUMN users.location IS 'Employee office location from Google Workspace';
COMMENT ON COLUMN users.phone_number IS 'Primary phone number from Google Workspace';
COMMENT ON COLUMN users.org_unit_id IS 'Reference to the organizational unit in Google Workspace';
COMMENT ON COLUMN users.last_workspace_sync IS 'Timestamp of last synchronization with Google Workspace';