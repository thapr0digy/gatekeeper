-- Drop auto-provisioning tables in reverse order

-- Drop triggers first
DROP TRIGGER IF EXISTS update_provisioning_rules_updated_at ON provisioning_rules;
DROP TRIGGER IF EXISTS update_group_application_mappings_updated_at ON group_application_mappings;

-- Drop tables in reverse dependency order
DROP TABLE IF EXISTS provisioning_events;
DROP TABLE IF EXISTS provisioning_jobs;
DROP TABLE IF EXISTS provisioning_rules;
DROP TABLE IF EXISTS group_application_mappings;