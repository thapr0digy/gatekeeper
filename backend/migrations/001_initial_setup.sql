-- Migration: Initial setup for fresh databases
-- This migration ensures all required tables and columns exist
-- Created: 2026-02-13

-- Create workspace tables if they don't exist (from auto-migration)
CREATE TABLE IF NOT EXISTS workspace_groups (
    id TEXT PRIMARY KEY,
    email TEXT CONSTRAINT uni_workspace_groups_email UNIQUE NOT NULL,
    name TEXT NOT NULL,
    description TEXT,
    direct_members_count INTEGER DEFAULT 0,
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS workspace_group_members (
    id TEXT PRIMARY KEY,
    group_id TEXT NOT NULL,
    user_id TEXT NOT NULL,
    role TEXT DEFAULT 'MEMBER',
    type TEXT DEFAULT 'USER',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (group_id) REFERENCES workspace_groups(id),
    FOREIGN KEY (user_id) REFERENCES users(id),
    UNIQUE(group_id, user_id)
);

-- Create permission_groups table if it doesn't exist
CREATE TABLE IF NOT EXISTS permission_groups (
    id TEXT PRIMARY KEY,
    name TEXT CONSTRAINT uni_permission_groups_name UNIQUE NOT NULL,
    description TEXT,
    permissions TEXT[], -- PostgreSQL array for permissions
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes
CREATE INDEX IF NOT EXISTS idx_workspace_groups_email ON workspace_groups (email);
CREATE INDEX IF NOT EXISTS idx_workspace_group_members_group_id ON workspace_group_members (group_id);
CREATE INDEX IF NOT EXISTS idx_workspace_group_members_user_id ON workspace_group_members (user_id);
CREATE INDEX IF NOT EXISTS idx_permission_groups_name ON permission_groups (name);