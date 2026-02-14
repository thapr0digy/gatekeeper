-- Migration: Fix missing columns and tables
-- This migration adds missing created_at/updated_at columns and application_owners table
-- Created: 2026-02-13

-- Add missing timestamp columns to access_requests table
ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP;
ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP;

-- Create application_owners table for multiple owners feature
CREATE TABLE IF NOT EXISTS application_owners (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL,
    user_id UUID NOT NULL,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (application_id) REFERENCES applications(id),
    FOREIGN KEY (user_id) REFERENCES users(id),
    UNIQUE(application_id, user_id)
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_access_requests_created_at ON access_requests (created_at);
CREATE INDEX IF NOT EXISTS idx_access_requests_updated_at ON access_requests (updated_at);
CREATE INDEX IF NOT EXISTS idx_application_owners_application_id ON application_owners (application_id);
CREATE INDEX IF NOT EXISTS idx_application_owners_user_id ON application_owners (user_id);