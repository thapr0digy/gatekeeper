-- Fix users table schema
ALTER TABLE users ADD COLUMN IF NOT EXISTS git_hub_username VARCHAR(255);
ALTER TABLE users ADD COLUMN IF NOT EXISTS is_admin BOOLEAN DEFAULT false;

-- Create refresh_tokens table for JWT authentication
CREATE TABLE IF NOT EXISTS refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    token_hash VARCHAR(64) CONSTRAINT uni_refresh_tokens_token_hash UNIQUE NOT NULL,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    expires_at TIMESTAMP NOT NULL,
    revoked BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Add missing columns to user_roles table
ALTER TABLE user_roles ADD COLUMN IF NOT EXISTS access_source VARCHAR(50) DEFAULT 'request';
ALTER TABLE user_roles ADD COLUMN IF NOT EXISTS base_assignment_id UUID;

-- Create base_assignments table if it doesn't exist
CREATE TABLE IF NOT EXISTS base_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID REFERENCES applications(id) ON DELETE CASCADE,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    role_id UUID REFERENCES roles(id) ON DELETE CASCADE,
    condition_type VARCHAR(50) NOT NULL,
    condition_value JSONB,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(application_id, user_id, role_id, condition_type)
);

-- Add foreign key for base_assignment_id in user_roles
ALTER TABLE user_roles
ADD CONSTRAINT fk_user_roles_base_assignment
FOREIGN KEY (base_assignment_id) REFERENCES base_assignments(id) ON DELETE SET NULL;

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_users_git_hub_username ON users(git_hub_username);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_token_hash ON refresh_tokens(token_hash);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires_at ON refresh_tokens(expires_at);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_revoked ON refresh_tokens(revoked);
CREATE INDEX IF NOT EXISTS idx_user_roles_access_source ON user_roles(access_source);
CREATE INDEX IF NOT EXISTS idx_user_roles_base_assignment_id ON user_roles(base_assignment_id);
CREATE INDEX IF NOT EXISTS idx_base_assignments_application ON base_assignments(application_id);
CREATE INDEX IF NOT EXISTS idx_base_assignments_user ON base_assignments(user_id);
CREATE INDEX IF NOT EXISTS idx_base_assignments_role ON base_assignments(role_id);
CREATE INDEX IF NOT EXISTS idx_base_assignments_active ON base_assignments(is_active);