package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Without Google Workspace credentials main.go passes a nil client. Every sync
// entry point must refuse cleanly before touching the client or the repositories
// (all nil here), instead of panicking the server at startup.
func TestWorkspaceSync_NotConfigured(t *testing.T) {
	svc := NewWorkspaceSyncService(nil, nil, nil, nil, nil, nil, nil, nil, nil)
	ctx := context.Background()

	assert.False(t, svc.IsConfigured())

	syncs := map[string]func(context.Context, *SyncOptions) (*WorkspaceSyncResult, error){
		"PerformFullSync":  svc.PerformFullSync,
		"SyncGroups":       svc.SyncGroups,
		"SyncOrgUnits":     svc.SyncOrgUnits,
		"PerformDeltaSync": svc.PerformDeltaSync,
	}
	for name, sync := range syncs {
		t.Run(name, func(t *testing.T) {
			result, err := sync(ctx, nil)
			assert.ErrorIs(t, err, ErrWorkspaceNotConfigured)
			assert.Nil(t, result)
		})
	}
}

func TestSeedService_GitHubOrg(t *testing.T) {
	assert.Equal(t, "example-org", NewSeedService(nil, nil, nil, nil, nil, "", "").githubOrg)
	assert.Equal(t, "acme", NewSeedService(nil, nil, nil, nil, nil, "", "acme").githubOrg)
}
