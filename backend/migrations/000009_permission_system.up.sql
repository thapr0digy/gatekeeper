-- Enhanced Permission System Migration
-- This migration creates tables for granular permission management

-- Create permission_groups table for grouping related permissions
CREATE TABLE permission_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) CONSTRAINT uni_permission_groups_name UNIQUE NOT NULL,
    description TEXT,
    permissions TEXT[] NOT NULL, -- Array of permission strings
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create user_permissions table for direct permission grants
CREATE TABLE user_permissions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    permission VARCHAR(100) NOT NULL,
    scope VARCHAR(20) NOT NULL DEFAULT 'global',
    resource_id UUID, -- Optional reference to specific resource
    granted_by UUID,
    granted_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create user_permission_groups table for group-based permission assignments
CREATE TABLE user_permission_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    permission_group_id UUID NOT NULL,
    scope VARCHAR(20) NOT NULL DEFAULT 'global',
    resource_id UUID, -- Optional reference to specific resource
    granted_by UUID,
    granted_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Add foreign key constraints
ALTER TABLE user_permissions
    ADD CONSTRAINT fk_user_permissions_user
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE user_permissions
    ADD CONSTRAINT fk_user_permissions_granter
    FOREIGN KEY (granted_by) REFERENCES users(id) ON DELETE SET NULL;

ALTER TABLE user_permission_groups
    ADD CONSTRAINT fk_user_permission_groups_user
    FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE user_permission_groups
    ADD CONSTRAINT fk_user_permission_groups_group
    FOREIGN KEY (permission_group_id) REFERENCES permission_groups(id) ON DELETE CASCADE;

ALTER TABLE user_permission_groups
    ADD CONSTRAINT fk_user_permission_groups_granter
    FOREIGN KEY (granted_by) REFERENCES users(id) ON DELETE SET NULL;

-- Create indexes for performance
-- Note: unique constraint uni_permission_groups_name already creates an index on name
CREATE INDEX idx_permission_groups_active ON permission_groups(is_active);

-- GIN index for searching within permission arrays
CREATE INDEX idx_permission_groups_permissions ON permission_groups USING GIN(permissions);

CREATE INDEX idx_user_permissions_user ON user_permissions(user_id);
CREATE INDEX idx_user_permissions_permission ON user_permissions(permission);
CREATE INDEX idx_user_permissions_scope ON user_permissions(scope);
CREATE INDEX idx_user_permissions_resource ON user_permissions(resource_id);
CREATE INDEX idx_user_permissions_active ON user_permissions(is_active);
CREATE INDEX idx_user_permissions_expires ON user_permissions(expires_at);
CREATE INDEX idx_user_permissions_granted ON user_permissions(granted_at);

-- Composite indexes for common permission checks
CREATE INDEX idx_user_permissions_lookup ON user_permissions(user_id, permission, scope, resource_id)
    WHERE is_active = true;
CREATE INDEX idx_user_permissions_active_unexpired ON user_permissions(user_id, is_active)
    WHERE expires_at IS NULL OR expires_at > CURRENT_TIMESTAMP;

CREATE INDEX idx_user_permission_groups_user ON user_permission_groups(user_id);
CREATE INDEX idx_user_permission_groups_group ON user_permission_groups(permission_group_id);
CREATE INDEX idx_user_permission_groups_scope ON user_permission_groups(scope);
CREATE INDEX idx_user_permission_groups_resource ON user_permission_groups(resource_id);
CREATE INDEX idx_user_permission_groups_active ON user_permission_groups(is_active);
CREATE INDEX idx_user_permission_groups_expires ON user_permission_groups(expires_at);

-- Composite indexes for group-based permission checks
CREATE INDEX idx_user_permission_groups_lookup ON user_permission_groups(user_id, permission_group_id, scope, resource_id)
    WHERE is_active = true;
CREATE INDEX idx_user_permission_groups_active_unexpired ON user_permission_groups(user_id, is_active)
    WHERE expires_at IS NULL OR expires_at > CURRENT_TIMESTAMP;

-- Add check constraints for data integrity
ALTER TABLE user_permissions
    ADD CONSTRAINT chk_user_permissions_scope
    CHECK (scope IN ('global', 'application', 'role', 'group', 'orgunit', 'user'));

ALTER TABLE user_permission_groups
    ADD CONSTRAINT chk_user_permission_groups_scope
    CHECK (scope IN ('global', 'application', 'role', 'group', 'orgunit', 'user'));

-- Ensure permissions array is not empty
ALTER TABLE permission_groups
    ADD CONSTRAINT chk_permission_groups_permissions_not_empty
    CHECK (array_length(permissions, 1) > 0);

-- Create updated_at trigger functions for automatic timestamp updates
-- (Reuse existing function from workspace migration)

-- Apply updated_at triggers to permission tables
CREATE TRIGGER update_permission_groups_updated_at
    BEFORE UPDATE ON permission_groups
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_user_permissions_updated_at
    BEFORE UPDATE ON user_permissions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_user_permission_groups_updated_at
    BEFORE UPDATE ON user_permission_groups
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Add comments for documentation
COMMENT ON TABLE permission_groups IS 'Groups of related permissions for role-based access control';
COMMENT ON TABLE user_permissions IS 'Direct permission grants to individual users';
COMMENT ON TABLE user_permission_groups IS 'User assignments to permission groups';

COMMENT ON COLUMN permission_groups.permissions IS 'Array of permission strings that belong to this group';
COMMENT ON COLUMN user_permissions.permission IS 'Specific permission string (e.g., application:edit)';
COMMENT ON COLUMN user_permissions.scope IS 'Scope of the permission: global, application, role, group, orgunit, or user';
COMMENT ON COLUMN user_permissions.resource_id IS 'Optional ID of the specific resource this permission applies to';
COMMENT ON COLUMN user_permission_groups.scope IS 'Scope of the group assignment';
COMMENT ON COLUMN user_permission_groups.resource_id IS 'Optional ID of the specific resource this group assignment applies to';

-- Insert default permission groups
INSERT INTO permission_groups (name, description, permissions) VALUES
(
    'Standard User',
    'Basic user permissions for viewing and accessing the system',
    ARRAY[
        'user:view',
        'application:view',
        'role:view',
        'access_request:view',
        'workspace:view'
    ]
),
(
    'Application Manager',
    'Permissions to manage applications and roles',
    ARRAY[
        'user:view',
        'application:view',
        'application:edit',
        'application:create',
        'role:view',
        'role:edit',
        'role:create',
        'role:assign',
        'access_request:view',
        'access_request:approve',
        'workspace:view',
        'audit:view'
    ]
),
(
    'Workspace Admin',
    'Permissions to manage Google Workspace integration',
    ARRAY[
        'user:view',
        'user:edit',
        'application:view',
        'role:view',
        'access_request:view',
        'workspace:view',
        'workspace:sync',
        'workspace:group:manage',
        'workspace:orgunit:view',
        'workspace:admin',
        'audit:view'
    ]
),
(
    'System Administrator',
    'Full system administration permissions',
    ARRAY[
        'user:view',
        'user:edit',
        'user:delete',
        'user:admin',
        'application:view',
        'application:edit',
        'application:create',
        'application:delete',
        'application:admin',
        'role:view',
        'role:edit',
        'role:create',
        'role:delete',
        'role:assign',
        'access_request:view',
        'access_request:approve',
        'access_request:admin',
        'workspace:view',
        'workspace:sync',
        'workspace:group:manage',
        'workspace:orgunit:view',
        'workspace:admin',
        'audit:view',
        'audit:admin',
        'system:config',
        'system:admin',
        'terraform:view',
        'terraform:sync',
        'terraform:admin'
    ]
);