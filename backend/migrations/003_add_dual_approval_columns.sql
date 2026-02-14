-- Migration: Add dual approval workflow columns to access_requests table
-- This migration adds columns needed for manager and owner approval workflow
-- Created: 2026-02-13

-- Add dual approval workflow columns to access_requests table
ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS manager_status VARCHAR(50) DEFAULT 'pending';
ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS manager_reviewed_by UUID;
ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS manager_reviewed_at TIMESTAMPTZ;
ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS manager_notes TEXT;
ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS owner_status VARCHAR(50) DEFAULT 'pending';
ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS owner_reviewed_by UUID;
ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS owner_reviewed_at TIMESTAMPTZ;
ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS owner_notes TEXT;
ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS rejection_message TEXT;

-- Add foreign key constraints for the new reviewed_by columns
ALTER TABLE access_requests ADD CONSTRAINT access_requests_manager_reviewed_by_fkey
    FOREIGN KEY (manager_reviewed_by) REFERENCES users(id);
ALTER TABLE access_requests ADD CONSTRAINT access_requests_owner_reviewed_by_fkey
    FOREIGN KEY (owner_reviewed_by) REFERENCES users(id);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_access_requests_manager_status ON access_requests (manager_status);
CREATE INDEX IF NOT EXISTS idx_access_requests_owner_status ON access_requests (owner_status);
CREATE INDEX IF NOT EXISTS idx_access_requests_manager_reviewed_by ON access_requests (manager_reviewed_by);
CREATE INDEX IF NOT EXISTS idx_access_requests_owner_reviewed_by ON access_requests (owner_reviewed_by);