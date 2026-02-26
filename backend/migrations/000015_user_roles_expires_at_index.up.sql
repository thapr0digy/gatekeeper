-- Add partial index for efficient expired role queries
CREATE INDEX idx_user_roles_expires_at ON user_roles(expires_at) WHERE is_active = true AND expires_at IS NOT NULL;
