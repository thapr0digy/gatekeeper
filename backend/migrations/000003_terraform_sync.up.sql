-- Add terraform sync fields to roles table
ALTER TABLE roles ADD COLUMN IF NOT EXISTS terraform_key VARCHAR(255);
ALTER TABLE roles ADD COLUMN IF NOT EXISTS external_resource_id VARCHAR(255);
ALTER TABLE roles ADD COLUMN IF NOT EXISTS parent_role_id UUID REFERENCES roles(id);
ALTER TABLE roles ADD COLUMN IF NOT EXISTS sync_status VARCHAR(50) DEFAULT 'pending';
ALTER TABLE roles ADD COLUMN IF NOT EXISTS last_synced_at TIMESTAMP;

-- Track terraform resources from terraform outputs
CREATE TABLE terraform_resources (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider VARCHAR(50) NOT NULL,           -- 'github', 'google_workspace'
    resource_type VARCHAR(100) NOT NULL,     -- 'team', 'group', 'repository'
    terraform_key VARCHAR(255) NOT NULL,     -- Key from terraform outputs (e.g., 'backend_developers')
    external_id VARCHAR(255) NOT NULL,       -- Provider's ID (team.id, group.id)
    name VARCHAR(255) NOT NULL,              -- Human readable name
    description TEXT,                        -- Resource description
    parent_resource_id UUID REFERENCES terraform_resources(id),
    metadata JSONB,                          -- Provider-specific metadata
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT idx_provider_external_id UNIQUE(provider, external_id),
    CONSTRAINT idx_provider_terraform_key UNIQUE(provider, terraform_key)
);

-- Track terraform sync operations for audit
CREATE TABLE terraform_sync_operations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    operation_type VARCHAR(50) NOT NULL,     -- 'sync_all', 'sync_provider'
    provider VARCHAR(50),                    -- specific provider or NULL for all
    status VARCHAR(50) DEFAULT 'running',    -- 'running', 'completed', 'failed'
    started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP,
    duration_ms INTEGER,                     -- operation duration in milliseconds
    resources_created INTEGER DEFAULT 0,
    resources_updated INTEGER DEFAULT 0,
    resources_deleted INTEGER DEFAULT 0,
    roles_created INTEGER DEFAULT 0,
    roles_updated INTEGER DEFAULT 0,
    error_message TEXT,                      -- error details if failed
    triggered_by VARCHAR(50) DEFAULT 'scheduled', -- 'manual', 'scheduled', 'startup'
    metadata JSONB                           -- additional operation metadata
);

-- Indexes for efficient terraform resource queries
CREATE INDEX idx_terraform_resources_provider ON terraform_resources(provider);
CREATE INDEX idx_terraform_resources_type ON terraform_resources(provider, resource_type);
CREATE INDEX idx_terraform_resources_key ON terraform_resources(terraform_key);
CREATE INDEX idx_terraform_resources_external_id ON terraform_resources(external_id);
CREATE INDEX idx_terraform_resources_parent ON terraform_resources(parent_resource_id);

-- Indexes for efficient role queries
CREATE INDEX idx_roles_terraform_key ON roles(terraform_key);
CREATE INDEX idx_roles_external_resource_id ON roles(external_resource_id);
CREATE INDEX idx_roles_parent_role ON roles(parent_role_id);
CREATE INDEX idx_roles_sync_status ON roles(sync_status);

-- Indexes for sync operations
CREATE INDEX idx_terraform_sync_operations_status ON terraform_sync_operations(status);
CREATE INDEX idx_terraform_sync_operations_started_at ON terraform_sync_operations(started_at);
CREATE INDEX idx_terraform_sync_operations_provider ON terraform_sync_operations(provider);