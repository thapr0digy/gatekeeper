-- Add owner_ids column as text array
ALTER TABLE applications ADD COLUMN owner_ids text[] DEFAULT '{}';

-- Migrate existing single owners to array format
UPDATE applications
SET owner_ids = ARRAY[owner_id]
WHERE owner_id IS NOT NULL;

-- Create efficient GIN index for array operations
CREATE INDEX idx_applications_owners
ON applications USING GIN (owner_ids);

-- Add constraint: at least one owner required
ALTER TABLE applications ADD CONSTRAINT chk_applications_min_owners
CHECK (array_length(owner_ids, 1) > 0);

-- Remove old owner_id column after data migration
ALTER TABLE applications DROP COLUMN owner_id;