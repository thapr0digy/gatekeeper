-- Migration: Add Google Workspace columns to users table
-- This migration adds columns needed for Google Workspace integration
-- Created: 2026-02-13

-- Add Google Workspace specific columns to users table
ALTER TABLE users ADD COLUMN IF NOT EXISTS employee_id TEXT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS location TEXT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS phone_number TEXT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS org_unit_id TEXT;
ALTER TABLE users ADD COLUMN IF NOT EXISTS last_workspace_sync TIMESTAMPTZ;

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_users_employee_id ON users (employee_id);
CREATE INDEX IF NOT EXISTS idx_users_org_unit_id ON users (org_unit_id);
CREATE INDEX IF NOT EXISTS idx_users_last_workspace_sync ON users (last_workspace_sync);