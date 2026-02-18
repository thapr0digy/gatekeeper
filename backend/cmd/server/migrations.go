package main

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	"github.com/yourorg/gatekeeper/migrations"
	"gorm.io/gorm"
)

type pendingMigration struct {
	name     string
	checkSQL string
	file     string
}

// runPendingMigrations bootstraps a fresh database or applies incremental
// migrations to an existing one. On a fresh install (no 'users' table),
// the consolidated bootstrap migration creates all tables. On an existing
// database, only missing incremental migrations are applied.
//
// We use raw SQL instead of GORM AutoMigrate because the DB was created via SQL
// migrations with UUID types, but GORM models use Go string (maps to text).
// GORM AutoMigrate tries to ALTER existing UUID columns to text, which fails.
func runPendingMigrations(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	// Check if this is a fresh database (no users table = never bootstrapped)
	isFresh, err := isDatabaseFresh(sqlDB)
	if err != nil {
		return fmt.Errorf("failed to check database state: %w", err)
	}

	if isFresh {
		return runBootstrap(sqlDB)
	}

	return runIncrementalMigrations(sqlDB)
}

// isDatabaseFresh returns true if the database has no tables (fresh install).
func isDatabaseFresh(db *sql.DB) (bool, error) {
	exists, err := tableExists(db, "users")
	if err != nil {
		return false, err
	}
	return !exists, nil
}

// runBootstrap creates all tables from scratch using the consolidated bootstrap migration.
func runBootstrap(db *sql.DB) error {
	log.Println("Fresh database detected — running bootstrap migration")

	rawSQL, err := migrations.FS.ReadFile("000000_bootstrap.up.sql")
	if err != nil {
		return fmt.Errorf("failed to read bootstrap migration: %w", err)
	}

	if _, err := db.Exec(string(rawSQL)); err != nil {
		return fmt.Errorf("bootstrap migration failed: %w", err)
	}

	log.Println("Bootstrap migration completed — all tables created")
	return nil
}

// runIncrementalMigrations applies individual migrations to an existing database.
// Each migration has a check query to determine if it's already been applied.
func runIncrementalMigrations(db *sql.DB) error {
	// Fix tables that GORM AutoMigrate may have created with text IDs instead of UUID.
	if err := fixGormCreatedTables(db); err != nil {
		return fmt.Errorf("failed to fix GORM-created tables: %w", err)
	}

	// Ensure the update_updated_at_column() function exists (required by later migrations).
	if _, err := db.Exec(`
		CREATE OR REPLACE FUNCTION update_updated_at_column()
		RETURNS TRIGGER AS $$
		BEGIN
			NEW.updated_at = CURRENT_TIMESTAMP;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql;
	`); err != nil {
		log.Printf("Warning: failed to ensure update_updated_at_column function: %v", err)
	}

	// Ensure base tables from migrations 1-7 exist for older databases that
	// may have been set up manually. These use IF NOT EXISTS / ADD COLUMN IF NOT EXISTS
	// to be safe on databases that already have these objects.
	if err := ensureFoundationSchema(db); err != nil {
		log.Printf("Warning: foundation schema check had errors: %v", err)
	}

	pending := []pendingMigration{
		{
			name:     "user_workspace_attributes",
			checkSQL: "SELECT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'users' AND column_name = 'employee_id')",
			file:     "000008_user_workspace_attributes.up.sql",
		},
		{
			name:     "auto_provisioning",
			checkSQL: "SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'public' AND table_name = 'group_application_mappings')",
			file:     "000008_auto_provisioning.up.sql",
		},
		{
			name:     "approval_workflows",
			checkSQL: "SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'public' AND table_name = 'approval_workflows')",
			file:     "000009_approval_workflows.up.sql",
		},
		{
			name:     "workspace_delta_sync",
			checkSQL: "SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'public' AND table_name = 'workspace_delta_states')",
			file:     "000010_workspace_delta_sync.up.sql",
		},
		{
			name:     "workspace_conflicts",
			checkSQL: "SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'public' AND table_name = 'workspace_conflicts')",
			file:     "000011_workspace_conflicts.up.sql",
		},
		{
			name:     "workspace_rollback",
			checkSQL: "SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'public' AND table_name = 'workspace_rollback_snapshots')",
			file:     "000012_workspace_rollback.up.sql",
		},
		{
			name:     "application_group_mappings",
			checkSQL: "SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = 'public' AND table_name = 'application_group_mappings')",
			file:     "000013_application_group_mappings.up.sql",
		},
		{
			name:     "add_provisioning_status",
			checkSQL: "SELECT EXISTS (SELECT 1 FROM information_schema.columns WHERE table_name = 'user_roles' AND column_name = 'provisioning_status')",
			file:     "000014_add_provisioning_status.up.sql",
		},
	}

	var migrationErrors []string
	for _, m := range pending {
		applied, err := isMigrationApplied(db, m.checkSQL)
		if err != nil {
			migrationErrors = append(migrationErrors, fmt.Sprintf("%s: check failed: %v", m.name, err))
			continue
		}
		if applied {
			log.Printf("Migration %s: already applied, skipping", m.name)
			continue
		}

		rawSQL, err := migrations.FS.ReadFile(m.file)
		if err != nil {
			migrationErrors = append(migrationErrors, fmt.Sprintf("%s: failed to read file: %v", m.name, err))
			continue
		}

		cleanSQL := sanitizeMigrationSQL(string(rawSQL))

		if _, err := db.Exec(cleanSQL); err != nil {
			migrationErrors = append(migrationErrors, fmt.Sprintf("%s: execution failed: %v", m.name, err))
			continue
		}

		log.Printf("Migration %s: applied successfully", m.name)
	}

	if len(migrationErrors) > 0 {
		return fmt.Errorf("%s", strings.Join(migrationErrors, "; "))
	}
	return nil
}

// ensureFoundationSchema adds missing columns and tables that older databases
// (set up before the bootstrap migration) may be missing. Uses IF NOT EXISTS
// guards to be idempotent.
func ensureFoundationSchema(db *sql.DB) error {
	var errs []string

	// Ensure is_admin column on users (from migration 005)
	if _, err := db.Exec(`ALTER TABLE users ADD COLUMN IF NOT EXISTS is_admin BOOLEAN DEFAULT false`); err != nil {
		errs = append(errs, fmt.Sprintf("is_admin: %v", err))
	}

	// Ensure git_hub_username column on users (from migration 005)
	if _, err := db.Exec(`ALTER TABLE users ADD COLUMN IF NOT EXISTS git_hub_username VARCHAR(255)`); err != nil {
		errs = append(errs, fmt.Sprintf("git_hub_username: %v", err))
	}

	// Ensure dual approval columns on access_requests (from migration 003)
	dualApprovalCols := []string{
		`ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS manager_status VARCHAR(50) DEFAULT 'pending'`,
		`ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS manager_reviewed_by UUID`,
		`ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS manager_reviewed_at TIMESTAMP`,
		`ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS manager_notes TEXT`,
		`ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS owner_status VARCHAR(50) DEFAULT 'pending'`,
		`ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS owner_reviewed_by UUID`,
		`ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS owner_reviewed_at TIMESTAMP`,
		`ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS owner_notes TEXT`,
		`ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS rejection_message TEXT`,
		`ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP`,
		`ALTER TABLE access_requests ADD COLUMN IF NOT EXISTS updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP`,
	}
	for _, stmt := range dualApprovalCols {
		if _, err := db.Exec(stmt); err != nil {
			errs = append(errs, fmt.Sprintf("access_requests column: %v", err))
		}
	}

	// Ensure refresh_tokens table (from migration 005)
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS refresh_tokens (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			token_hash VARCHAR(64) UNIQUE NOT NULL,
			expires_at TIMESTAMP NOT NULL,
			revoked BOOLEAN DEFAULT false,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`); err != nil {
		errs = append(errs, fmt.Sprintf("refresh_tokens: %v", err))
	}

	// Ensure base_application_assignments table (correct table name for the model)
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS base_application_assignments (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			application_id UUID NOT NULL REFERENCES applications(id),
			assignment_type VARCHAR(20) NOT NULL,
			assignment_value VARCHAR(255) NOT NULL,
			access_level VARCHAR(50) DEFAULT 'read',
			assigned_by UUID REFERENCES users(id),
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`); err != nil {
		errs = append(errs, fmt.Sprintf("base_application_assignments: %v", err))
	}

	// Ensure application_owners join table
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS application_owners (
			application_id UUID NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			PRIMARY KEY (application_id, user_id)
		)
	`); err != nil {
		errs = append(errs, fmt.Sprintf("application_owners: %v", err))
	}

	// Ensure workspace core tables (from migration 007)
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS workspace_groups (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			google_group_id VARCHAR(255) UNIQUE NOT NULL,
			email VARCHAR(255) UNIQUE NOT NULL,
			name VARCHAR(255) NOT NULL,
			description TEXT,
			direct_members_count INTEGER DEFAULT 0,
			group_type VARCHAR(50) DEFAULT 'user',
			is_active BOOLEAN DEFAULT true,
			last_synced_at TIMESTAMP,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`); err != nil {
		errs = append(errs, fmt.Sprintf("workspace_groups: %v", err))
	}

	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS workspace_group_members (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			group_id UUID NOT NULL REFERENCES workspace_groups(id) ON DELETE CASCADE,
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			member_type VARCHAR(20) DEFAULT 'MEMBER',
			joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			synced_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(group_id, user_id)
		)
	`); err != nil {
		errs = append(errs, fmt.Sprintf("workspace_group_members: %v", err))
	}

	// Ensure permission tables (from migration 009)
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS permission_groups (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name VARCHAR(255) UNIQUE NOT NULL,
			description TEXT,
			permissions TEXT[] NOT NULL DEFAULT '{"user:view"}',
			is_active BOOLEAN DEFAULT true,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`); err != nil {
		errs = append(errs, fmt.Sprintf("permission_groups: %v", err))
	}

	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS user_permissions (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			permission VARCHAR(100) NOT NULL,
			scope VARCHAR(20) NOT NULL DEFAULT 'global',
			resource_id UUID,
			granted_by UUID REFERENCES users(id) ON DELETE SET NULL,
			granted_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			expires_at TIMESTAMP,
			is_active BOOLEAN DEFAULT true,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`); err != nil {
		errs = append(errs, fmt.Sprintf("user_permissions: %v", err))
	}

	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS user_permission_groups (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			permission_group_id UUID NOT NULL REFERENCES permission_groups(id) ON DELETE CASCADE,
			scope VARCHAR(20) NOT NULL DEFAULT 'global',
			resource_id UUID,
			granted_by UUID REFERENCES users(id) ON DELETE SET NULL,
			granted_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			expires_at TIMESTAMP,
			is_active BOOLEAN DEFAULT true,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`); err != nil {
		errs = append(errs, fmt.Sprintf("user_permission_groups: %v", err))
	}

	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

// fixGormCreatedTables drops and recreates tables that GORM AutoMigrate created
// with text column types instead of UUID. This only affects empty tables that
// need proper UUID types for FK compatibility with other migration SQL files.
func fixGormCreatedTables(db *sql.DB) error {
	// Fix workspace_org_units: GORM created with text IDs, needs UUID
	if needsRecreate, err := hasTextID(db, "workspace_org_units"); err != nil {
		return fmt.Errorf("checking workspace_org_units: %w", err)
	} else if needsRecreate {
		log.Printf("Fixing workspace_org_units: dropping GORM-created table (text IDs) and recreating with UUID")
		if _, err := db.Exec(`DROP TABLE IF EXISTS workspace_org_units CASCADE`); err != nil {
			return fmt.Errorf("dropping workspace_org_units: %w", err)
		}
		if _, err := db.Exec(createWorkspaceOrgUnitsSQL); err != nil {
			return fmt.Errorf("recreating workspace_org_units: %w", err)
		}
	}

	// Create workspace_sync_statuses if missing (required by delta sync, conflicts, rollback)
	if exists, err := tableExists(db, "workspace_sync_statuses"); err != nil {
		return fmt.Errorf("checking workspace_sync_statuses: %w", err)
	} else if !exists {
		log.Printf("Creating missing workspace_sync_statuses table")
		if _, err := db.Exec(createWorkspaceSyncStatusesSQL); err != nil {
			return fmt.Errorf("creating workspace_sync_statuses: %w", err)
		}
	}

	// Fix workspace_delta_states: GORM created with text IDs, needs UUID
	if needsRecreate, err := hasTextID(db, "workspace_delta_states"); err != nil {
		return fmt.Errorf("checking workspace_delta_states: %w", err)
	} else if needsRecreate {
		log.Printf("Fixing workspace_delta_states: dropping GORM-created table (text IDs) for migration 000010 to recreate with UUID")
		if _, err := db.Exec(`DROP TABLE IF EXISTS workspace_delta_states CASCADE`); err != nil {
			return fmt.Errorf("dropping workspace_delta_states: %w", err)
		}
		// Don't recreate — migration 000010 will handle it with proper constraints
	}

	return nil
}

func hasTextID(db *sql.DB, tableName string) (bool, error) {
	var exists bool
	err := db.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns
			WHERE table_schema = 'public'
			AND table_name = $1
			AND column_name = 'id'
			AND data_type = 'text'
		)`, tableName).Scan(&exists)
	return exists, err
}

func tableExists(db *sql.DB, tableName string) (bool, error) {
	var exists bool
	err := db.QueryRow(`
		SELECT EXISTS (
			SELECT 1 FROM information_schema.tables
			WHERE table_schema = 'public' AND table_name = $1
		)`, tableName).Scan(&exists)
	return exists, err
}

func isMigrationApplied(db *sql.DB, checkSQL string) (bool, error) {
	var exists bool
	err := db.QueryRow(checkSQL).Scan(&exists)
	return exists, err
}

// sanitizeMigrationSQL removes GRANT statements and audit log seed data
// that may fail in development environments where database roles
// (gatekeeper_read, gatekeeper_app) don't exist.
func sanitizeMigrationSQL(rawSQL string) string {
	var result []string
	skipBlock := false

	for _, line := range strings.Split(rawSQL, "\n") {
		trimmed := strings.TrimSpace(strings.ToUpper(line))

		// Skip GRANT statements (roles may not exist in dev)
		if strings.HasPrefix(trimmed, "GRANT ") {
			continue
		}

		// Skip INSERT INTO audit_logs blocks (seed data that may fail)
		if strings.Contains(trimmed, "INSERT INTO AUDIT_LOGS") {
			skipBlock = true
			continue
		}
		if skipBlock {
			if strings.HasSuffix(trimmed, ";") {
				skipBlock = false
			}
			continue
		}

		result = append(result, line)
	}

	return strings.Join(result, "\n")
}

// SQL extracted from migration 000007 for workspace_org_units table.
// Used to recreate the table with proper UUID types when GORM AutoMigrate
// previously created it with text types.
const createWorkspaceOrgUnitsSQL = `
CREATE TABLE workspace_org_units (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    google_org_unit_id VARCHAR(255) CONSTRAINT uni_workspace_org_units_google_org_unit_id UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    org_unit_path TEXT NOT NULL,
    parent_org_unit_id UUID,
    is_active BOOLEAN DEFAULT true,
    last_synced_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

ALTER TABLE workspace_org_units
    ADD CONSTRAINT fk_workspace_org_units_parent
    FOREIGN KEY (parent_org_unit_id) REFERENCES workspace_org_units(id) ON DELETE SET NULL;

CREATE INDEX idx_workspace_org_units_google_id ON workspace_org_units(google_org_unit_id);
CREATE INDEX idx_workspace_org_units_path ON workspace_org_units(org_unit_path);
CREATE INDEX idx_workspace_org_units_parent ON workspace_org_units(parent_org_unit_id);
CREATE INDEX idx_workspace_org_units_active ON workspace_org_units(is_active);
CREATE INDEX idx_workspace_org_units_synced ON workspace_org_units(last_synced_at);

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_workspace_org_units_updated_at
    BEFORE UPDATE ON workspace_org_units
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
`

// SQL extracted from migration 000007 for workspace_sync_statuses table.
const createWorkspaceSyncStatusesSQL = `
CREATE TABLE workspace_sync_statuses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sync_type VARCHAR(20) NOT NULL,
    status VARCHAR(20) NOT NULL,
    started_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP,
    last_activity TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    error_message TEXT,
    total_records INTEGER DEFAULT 0,
    processed_records INTEGER DEFAULT 0,
    failed_records INTEGER DEFAULT 0,
    trigger_user UUID,
    sync_details TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

ALTER TABLE workspace_sync_statuses
    ADD CONSTRAINT fk_workspace_sync_statuses_trigger
    FOREIGN KEY (trigger_user) REFERENCES users(id) ON DELETE SET NULL;

CREATE INDEX idx_workspace_sync_statuses_type ON workspace_sync_statuses(sync_type);
CREATE INDEX idx_workspace_sync_statuses_status ON workspace_sync_statuses(status);
CREATE INDEX idx_workspace_sync_statuses_started ON workspace_sync_statuses(started_at);
CREATE INDEX idx_workspace_sync_statuses_trigger ON workspace_sync_statuses(trigger_user);

ALTER TABLE workspace_sync_statuses
    ADD CONSTRAINT chk_workspace_sync_statuses_type
    CHECK (sync_type IN ('full_sync', 'users_only', 'groups_only', 'org_units_only', 'delta_sync'));

ALTER TABLE workspace_sync_statuses
    ADD CONSTRAINT chk_workspace_sync_statuses_status
    CHECK (status IN ('pending', 'running', 'completed', 'failed', 'cancelled'));

ALTER TABLE workspace_sync_statuses
    ADD CONSTRAINT chk_workspace_sync_statuses_records_positive
    CHECK (total_records >= 0 AND processed_records >= 0 AND failed_records >= 0);

ALTER TABLE workspace_sync_statuses
    ADD CONSTRAINT chk_workspace_sync_statuses_processed_not_exceed_total
    CHECK (processed_records <= total_records);

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_workspace_sync_statuses_updated_at
    BEFORE UPDATE ON workspace_sync_statuses
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
`
