package repositories

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// newAuditLogTestDB mirrors the production audit_logs schema, where metadata is a TEXT column.
func newAuditLogTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec(`CREATE TABLE users (id TEXT PRIMARY KEY, email TEXT)`).Error)
	require.NoError(t, db.Exec(`CREATE TABLE audit_logs (
		id TEXT PRIMARY KEY,
		user_id TEXT,
		action TEXT NOT NULL,
		resource_type TEXT,
		resource_id TEXT,
		metadata TEXT,
		ip_address TEXT,
		user_agent TEXT,
		created_at DATETIME
	)`).Error)
	return db
}

func TestAuditLogRepository_ListReturnsMetadataRows(t *testing.T) {
	ctx := context.Background()
	repo := NewAuditLogRepository(newAuditLogTestDB(t))

	withMetadata := models.NewAuditLog(nil, models.AuditActionAccessRequestCreate, models.ResourceTypeAccessRequest, nil).
		WithMetadata(map[string]any{"role": "admin", "duration_days": 30})
	require.NoError(t, repo.Create(ctx, withMetadata))
	withoutMetadata := models.NewAuditLog(nil, models.AuditActionLogin, models.ResourceTypeUser, nil)
	require.NoError(t, repo.Create(ctx, withoutMetadata))

	logs, total, err := repo.List(ctx, nil, 50, 0)
	require.NoError(t, err)
	assert.EqualValues(t, 2, total)

	byID := map[string]*models.AuditLog{}
	for _, l := range logs {
		byID[l.ID] = l
	}
	require.Contains(t, byID, withMetadata.ID)
	assert.JSONEq(t, `{"role":"admin","duration_days":30}`, string(byID[withMetadata.ID].Metadata))
	require.Contains(t, byID, withoutMetadata.ID)
	assert.Empty(t, byID[withoutMetadata.ID].Metadata)
}

func TestAuditLogRepository_ListReadsRawTextMetadata(t *testing.T) {
	ctx := context.Background()
	db := newAuditLogTestDB(t)
	// Rows written by SQL migrations (json_build_object) land as plain text.
	require.NoError(t, db.Exec(
		`INSERT INTO audit_logs (id, action, metadata, created_at) VALUES ('legacy-1', 'workspace.snapshot_cleanup_auto', '{"snapshots_deleted":3}', CURRENT_TIMESTAMP)`,
	).Error)

	logs, _, err := NewAuditLogRepository(db).List(ctx, nil, 50, 0)
	require.NoError(t, err)
	require.Len(t, logs, 1)
	assert.JSONEq(t, `{"snapshots_deleted":3}`, string(logs[0].Metadata))
}
