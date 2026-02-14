-- Add back owner_id column
ALTER TABLE applications ADD COLUMN owner_id text;

-- Migrate first owner back to single field
UPDATE applications
SET owner_id = owner_ids[1]
WHERE array_length(owner_ids, 1) > 0;

-- Remove constraints and indexes
DROP INDEX IF EXISTS idx_applications_owners;
ALTER TABLE applications DROP CONSTRAINT IF EXISTS chk_applications_min_owners;

-- Remove owner_ids column
ALTER TABLE applications DROP COLUMN owner_ids;