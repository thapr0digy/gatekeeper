package services

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// mockMonitorAuditLogRepo implements repositories.AuditLogRepository for testing.
type mockMonitorAuditLogRepo struct {
	logs []*models.AuditLog
}

func (m *mockMonitorAuditLogRepo) Create(_ context.Context, log *models.AuditLog) error {
	m.logs = append(m.logs, log)
	return nil
}

func (m *mockMonitorAuditLogRepo) GetByID(_ context.Context, id string) (*models.AuditLog, error) {
	for _, l := range m.logs {
		if l.ID == id {
			return l, nil
		}
	}
	return nil, nil
}

func (m *mockMonitorAuditLogRepo) List(_ context.Context, filter *repositories.AuditLogFilter, limit, offset int) ([]*models.AuditLog, int64, error) {
	var filtered []*models.AuditLog
	for _, l := range m.logs {
		if filter != nil {
			if filter.Action != "" && l.Action != filter.Action {
				continue
			}
			if filter.StartDate != nil && l.CreatedAt.Before(*filter.StartDate) {
				continue
			}
			if filter.EndDate != nil && l.CreatedAt.After(*filter.EndDate) {
				continue
			}
		}
		filtered = append(filtered, l)
	}

	total := int64(len(filtered))

	if offset >= len(filtered) {
		return nil, total, nil
	}
	filtered = filtered[offset:]
	if limit > 0 && limit < len(filtered) {
		filtered = filtered[:limit]
	}

	return filtered, total, nil
}

func (m *mockMonitorAuditLogRepo) GetByUser(_ context.Context, _ string, _ int) ([]*models.AuditLog, error) {
	return nil, nil
}

func (m *mockMonitorAuditLogRepo) GetByResource(_ context.Context, _ models.ResourceType, _ string) ([]*models.AuditLog, error) {
	return nil, nil
}

func (m *mockMonitorAuditLogRepo) CountByActions(_ context.Context, actions []models.AuditAction, since *time.Time) (map[models.AuditAction]int64, error) {
	counts := make(map[models.AuditAction]int64)
	for _, l := range m.logs {
		for _, a := range actions {
			if l.Action != a {
				continue
			}
			if since != nil && l.CreatedAt.Before(*since) {
				continue
			}
			counts[a]++
		}
	}
	return counts, nil
}

func newTestLog(id string, action models.AuditAction, metadata map[string]any, createdAt time.Time) *models.AuditLog {
	data, _ := json.Marshal(metadata)
	return &models.AuditLog{
		ID:        id,
		Action:    action,
		Metadata:  data,
		CreatedAt: createdAt,
	}
}

func TestGetSummary(t *testing.T) {
	now := time.Now()
	old := now.Add(-48 * time.Hour)

	repo := &mockMonitorAuditLogRepo{
		logs: []*models.AuditLog{
			newTestLog("1", models.AuditActionRevocationQueued, map[string]any{"application_id": "app-1"}, now),
			newTestLog("2", models.AuditActionRevocationQueued, map[string]any{"application_id": "app-2"}, old),
			newTestLog("3", models.AuditActionRevocationCompleted, map[string]any{"user_email": "a@example.com"}, now),
			newTestLog("4", models.AuditActionRevocationFailed, map[string]any{"error": "timeout"}, now),
			newTestLog("5", models.AuditActionRevocationFailed, map[string]any{"error": "timeout"}, old),
			newTestLog("6", models.AuditActionRevocationSkipped, map[string]any{"reason": "other roles"}, old),
		},
	}

	svc := NewRevocationMonitorService(repo, nil, nil)
	summary, err := svc.GetSummary(context.Background())
	require.NoError(t, err)

	assert.Equal(t, 2, summary.TotalQueued)
	assert.Equal(t, 1, summary.TotalCompleted)
	assert.Equal(t, 2, summary.TotalFailed)
	assert.Equal(t, 1, summary.TotalSkipped)
	assert.Equal(t, 1, summary.FailedLast24h)
	assert.Equal(t, 1, summary.CompletedLast24h)
	assert.False(t, summary.NatsConnected)
}

func TestGetSummary_EmptyLogs(t *testing.T) {
	repo := &mockMonitorAuditLogRepo{}
	svc := NewRevocationMonitorService(repo, nil, nil)
	summary, err := svc.GetSummary(context.Background())
	require.NoError(t, err)

	assert.Equal(t, 0, summary.TotalQueued)
	assert.Equal(t, 0, summary.TotalCompleted)
	assert.Equal(t, 0, summary.TotalFailed)
	assert.Equal(t, 0, summary.TotalSkipped)
	assert.False(t, summary.NatsConnected)
}

func TestGetEvents_FilterByStatus(t *testing.T) {
	now := time.Now()

	repo := &mockMonitorAuditLogRepo{
		logs: []*models.AuditLog{
			newTestLog("1", models.AuditActionRevocationQueued, map[string]any{
				"application_id":   "app-1",
				"application_name": "Slack",
				"role_id":          "role-1",
			}, now),
			newTestLog("2", models.AuditActionRevocationCompleted, map[string]any{
				"application_id":     "app-2",
				"user_email":         "user@example.com",
				"google_group_email": "group@example.com",
				"role_id":            "role-2",
			}, now),
		},
	}

	svc := NewRevocationMonitorService(repo, nil, nil)

	t.Run("filter queued", func(t *testing.T) {
		result, err := svc.GetEvents(context.Background(), RevocationEventFilter{Status: "queued"}, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, 1, result.Total)
		assert.Len(t, result.Events, 1)
		assert.Equal(t, "revocation.queued", result.Events[0].Action)
		assert.Equal(t, "Slack", result.Events[0].ApplicationName)
	})

	t.Run("filter completed", func(t *testing.T) {
		result, err := svc.GetEvents(context.Background(), RevocationEventFilter{Status: "completed"}, 10, 0)
		require.NoError(t, err)
		assert.Equal(t, 1, result.Total)
		assert.Equal(t, "user@example.com", result.Events[0].UserEmail)
		assert.Equal(t, "group@example.com", result.Events[0].GoogleGroupEmail)
	})
}

func TestGetEvents_FilterByUserEmail(t *testing.T) {
	now := time.Now()

	repo := &mockMonitorAuditLogRepo{
		logs: []*models.AuditLog{
			newTestLog("1", models.AuditActionRevocationCompleted, map[string]any{
				"user_email": "alice@example.com",
			}, now),
			newTestLog("2", models.AuditActionRevocationCompleted, map[string]any{
				"user_email": "bob@example.com",
			}, now),
		},
	}

	svc := NewRevocationMonitorService(repo, nil, nil)

	result, err := svc.GetEvents(context.Background(), RevocationEventFilter{
		Status:    "completed",
		UserEmail: "alice@example.com",
	}, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Total)
	assert.Equal(t, "alice@example.com", result.Events[0].UserEmail)
}

func TestGetEvents_FilterByDateRange(t *testing.T) {
	now := time.Now()
	yesterday := now.Add(-24 * time.Hour)
	twoDaysAgo := now.Add(-48 * time.Hour)

	repo := &mockMonitorAuditLogRepo{
		logs: []*models.AuditLog{
			newTestLog("1", models.AuditActionRevocationFailed, map[string]any{"error": "new"}, now),
			newTestLog("2", models.AuditActionRevocationFailed, map[string]any{"error": "old"}, twoDaysAgo),
		},
	}

	svc := NewRevocationMonitorService(repo, nil, nil)

	result, err := svc.GetEvents(context.Background(), RevocationEventFilter{
		Status:    "failed",
		StartDate: &yesterday,
	}, 10, 0)
	require.NoError(t, err)
	assert.Equal(t, 1, result.Total)
	assert.Equal(t, "1", result.Events[0].ID)
}

func TestGetEvents_Pagination(t *testing.T) {
	now := time.Now()
	var logs []*models.AuditLog
	for i := 0; i < 5; i++ {
		logs = append(logs, newTestLog(
			string(rune('A'+i)),
			models.AuditActionRevocationQueued,
			map[string]any{"application_id": "app-1"},
			now,
		))
	}

	repo := &mockMonitorAuditLogRepo{logs: logs}
	svc := NewRevocationMonitorService(repo, nil, nil)

	result, err := svc.GetEvents(context.Background(), RevocationEventFilter{Status: "queued"}, 2, 0)
	require.NoError(t, err)
	assert.Equal(t, 5, result.Total)
	assert.Len(t, result.Events, 2)
}

func TestGetEvents_NoFilter(t *testing.T) {
	now := time.Now()
	repo := &mockMonitorAuditLogRepo{
		logs: []*models.AuditLog{
			newTestLog("1", models.AuditActionRevocationQueued, nil, now),
			newTestLog("2", models.AuditActionRevocationCompleted, nil, now),
			newTestLog("3", models.AuditActionRevocationFailed, nil, now),
			newTestLog("4", models.AuditActionRevocationSkipped, nil, now),
			newTestLog("5", models.AuditActionLogin, nil, now), // non-revocation
		},
	}

	svc := NewRevocationMonitorService(repo, nil, nil)
	result, err := svc.GetEvents(context.Background(), RevocationEventFilter{}, 10, 0)
	require.NoError(t, err)
	// Without status filter, service queries all 4 revocation actions
	assert.Equal(t, 4, result.Total)
}

func TestGetEventByID(t *testing.T) {
	now := time.Now()
	repo := &mockMonitorAuditLogRepo{
		logs: []*models.AuditLog{
			newTestLog("evt-1", models.AuditActionRevocationFailed, map[string]any{
				"application_id": "app-1",
				"role_id":        "role-1",
				"user_email":     "user@example.com",
				"error":          "group API timeout",
				"attempts":       float64(3),
			}, now),
		},
	}

	svc := NewRevocationMonitorService(repo, nil, nil)

	t.Run("found", func(t *testing.T) {
		entry, err := svc.GetEventByID(context.Background(), "evt-1")
		require.NoError(t, err)
		require.NotNil(t, entry)
		assert.Equal(t, "evt-1", entry.ID)
		assert.Equal(t, "revocation.failed", entry.Action)
		assert.Equal(t, "user@example.com", entry.UserEmail)
		assert.Equal(t, "group API timeout", entry.Error)
		assert.Equal(t, 3, entry.Attempts)
	})

	t.Run("not found", func(t *testing.T) {
		entry, err := svc.GetEventByID(context.Background(), "nonexistent")
		require.NoError(t, err)
		assert.Nil(t, entry)
	})
}

func TestParseRevocationMetadata(t *testing.T) {
	tests := []struct {
		name     string
		metadata map[string]any
		expected RevocationEventEntry
	}{
		{
			name: "queued metadata",
			metadata: map[string]any{
				"application_id":   "app-1",
				"application_name": "Slack",
				"role_id":          "role-1",
			},
			expected: RevocationEventEntry{
				ApplicationID:   "app-1",
				ApplicationName: "Slack",
				RoleID:          "role-1",
			},
		},
		{
			name: "completed metadata",
			metadata: map[string]any{
				"application_id":     "app-2",
				"role_id":            "role-2",
				"user_email":         "user@example.com",
				"google_group_email": "group@example.com",
			},
			expected: RevocationEventEntry{
				ApplicationID:    "app-2",
				RoleID:           "role-2",
				UserEmail:        "user@example.com",
				GoogleGroupEmail: "group@example.com",
			},
		},
		{
			name: "failed metadata",
			metadata: map[string]any{
				"application_id": "app-3",
				"role_id":        "role-3",
				"user_email":     "user@example.com",
				"error":          "rate limited",
				"attempts":       float64(5),
			},
			expected: RevocationEventEntry{
				ApplicationID: "app-3",
				RoleID:        "role-3",
				UserEmail:     "user@example.com",
				Error:         "rate limited",
				Attempts:      5,
			},
		},
		{
			name: "skipped metadata",
			metadata: map[string]any{
				"application_id":   "app-4",
				"application_name": "GitHub",
				"reason":           "user has other active roles in application",
			},
			expected: RevocationEventEntry{
				ApplicationID:   "app-4",
				ApplicationName: "GitHub",
				Reason:          "user has other active roles in application",
			},
		},
		{
			name:     "nil metadata",
			metadata: nil,
			expected: RevocationEventEntry{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var raw json.RawMessage
			if tc.metadata != nil {
				raw, _ = json.Marshal(tc.metadata)
			}

			var entry RevocationEventEntry
			parseRevocationMetadata(raw, &entry)

			assert.Equal(t, tc.expected.ApplicationID, entry.ApplicationID)
			assert.Equal(t, tc.expected.ApplicationName, entry.ApplicationName)
			assert.Equal(t, tc.expected.RoleID, entry.RoleID)
			assert.Equal(t, tc.expected.UserEmail, entry.UserEmail)
			assert.Equal(t, tc.expected.GoogleGroupEmail, entry.GoogleGroupEmail)
			assert.Equal(t, tc.expected.Error, entry.Error)
			assert.Equal(t, tc.expected.Reason, entry.Reason)
			assert.Equal(t, tc.expected.Attempts, entry.Attempts)
		})
	}
}

// mockPublisher implements RevocationPublisher for testing.
type mockPublisher struct {
	published []models.RevocationEvent
	err       error
}

func (m *mockPublisher) PublishRevocation(_ context.Context, event models.RevocationEvent) error {
	if m.err != nil {
		return m.err
	}
	m.published = append(m.published, event)
	return nil
}

func TestRetryEvent_Success(t *testing.T) {
	now := time.Now()
	userID := "user-1"
	repo := &mockMonitorAuditLogRepo{
		logs: []*models.AuditLog{
			{
				ID:     "evt-fail",
				UserID: &userID,
				Action: models.AuditActionRevocationFailed,
				Metadata: mustMarshal(map[string]any{
					"user_email":       "alice@example.com",
					"application_id":   "app-1",
					"application_name": "Slack",
					"role_id":          "role-1",
					"error":            "timeout",
					"attempts":         float64(3),
				}),
				CreatedAt: now,
			},
		},
	}

	pub := &mockPublisher{}
	svc := NewRevocationMonitorService(repo, nil, pub)

	err := svc.RetryEvent(context.Background(), "evt-fail")
	require.NoError(t, err)

	require.Len(t, pub.published, 1)
	assert.Equal(t, "user-1", pub.published[0].UserID)
	assert.Equal(t, "app-1", pub.published[0].ApplicationID)
	assert.Equal(t, "role-1", pub.published[0].RoleID)

	// Should have created a queued audit log (last entry in repo)
	lastLog := repo.logs[len(repo.logs)-1]
	assert.Equal(t, models.AuditActionRevocationQueued, lastLog.Action)
}

func TestRetryEvent_NotFound(t *testing.T) {
	repo := &mockMonitorAuditLogRepo{}
	pub := &mockPublisher{}
	svc := NewRevocationMonitorService(repo, nil, pub)

	err := svc.RetryEvent(context.Background(), "nonexistent")
	assert.ErrorIs(t, err, ErrEventNotFound)
}

func TestRetryEvent_WrongAction(t *testing.T) {
	now := time.Now()
	repo := &mockMonitorAuditLogRepo{
		logs: []*models.AuditLog{
			newTestLog("evt-ok", models.AuditActionRevocationCompleted, map[string]any{"user_email": "a@b.com"}, now),
		},
	}
	pub := &mockPublisher{}
	svc := NewRevocationMonitorService(repo, nil, pub)

	err := svc.RetryEvent(context.Background(), "evt-ok")
	assert.ErrorIs(t, err, ErrEventNotFailed)
}

func TestRetryEvent_NoPublisher(t *testing.T) {
	now := time.Now()
	repo := &mockMonitorAuditLogRepo{
		logs: []*models.AuditLog{
			newTestLog("evt-fail", models.AuditActionRevocationFailed, map[string]any{"error": "timeout"}, now),
		},
	}
	svc := NewRevocationMonitorService(repo, nil, nil)

	err := svc.RetryEvent(context.Background(), "evt-fail")
	assert.ErrorIs(t, err, ErrPublisherNotAvailable)
}

func TestResolveEvent_Success(t *testing.T) {
	now := time.Now()
	userID := "user-1"
	repo := &mockMonitorAuditLogRepo{
		logs: []*models.AuditLog{
			{
				ID:     "evt-fail",
				UserID: &userID,
				Action: models.AuditActionRevocationFailed,
				Metadata: mustMarshal(map[string]any{
					"user_email":       "alice@example.com",
					"application_id":   "app-1",
					"application_name": "Slack",
					"role_id":          "role-1",
					"error":            "timeout",
				}),
				CreatedAt: now,
			},
		},
	}

	svc := NewRevocationMonitorService(repo, nil, nil)

	err := svc.ResolveEvent(context.Background(), "evt-fail")
	require.NoError(t, err)

	// Should have created a resolved audit log
	var resolvedLog *models.AuditLog
	for _, l := range repo.logs {
		if l.Action == models.AuditActionRevocationResolved {
			resolvedLog = l
		}
	}
	require.NotNil(t, resolvedLog)
}

func TestResolveEvent_NotFound(t *testing.T) {
	repo := &mockMonitorAuditLogRepo{}
	svc := NewRevocationMonitorService(repo, nil, nil)

	err := svc.ResolveEvent(context.Background(), "nonexistent")
	assert.ErrorIs(t, err, ErrEventNotFound)
}

func TestResolveEvent_WrongAction(t *testing.T) {
	now := time.Now()
	repo := &mockMonitorAuditLogRepo{
		logs: []*models.AuditLog{
			newTestLog("evt-ok", models.AuditActionRevocationCompleted, map[string]any{"user_email": "a@b.com"}, now),
		},
	}
	svc := NewRevocationMonitorService(repo, nil, nil)

	err := svc.ResolveEvent(context.Background(), "evt-ok")
	assert.ErrorIs(t, err, ErrEventNotFailed)
}

func mustMarshal(v any) models.JSONText {
	data, _ := json.Marshal(v)
	return data
}
