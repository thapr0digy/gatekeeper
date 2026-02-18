ALTER TABLE user_roles ADD COLUMN IF NOT EXISTS provisioning_status VARCHAR(30) DEFAULT 'none';
CREATE INDEX IF NOT EXISTS idx_user_roles_provisioning_status ON user_roles(provisioning_status);
