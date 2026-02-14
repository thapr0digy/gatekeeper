# Google Workspace Delta Synchronization Implementation

## Overview

The delta synchronization feature enhances the Gatekeeper workspace sync service with intelligent incremental synchronization capabilities. This implementation reduces API usage, improves performance, and provides better reliability compared to full synchronization for routine updates.

## Architecture

### Core Components

1. **Delta State Management**: Tracks synchronization state per resource type
2. **Change Detection**: Identifies and processes incremental changes
3. **Fallback Mechanisms**: Automatic fallback to full sync when needed
4. **Performance Metrics**: Tracks efficiency gains and sync performance
5. **Error Handling**: Robust error handling with automatic recovery

### Database Schema

#### `workspace_delta_states`
Tracks the synchronization state for each Google Workspace resource type:

```sql
CREATE TABLE workspace_delta_states (
    id UUID PRIMARY KEY,
    resource_type VARCHAR(20) UNIQUE NOT NULL,
    last_sync_token TEXT,
    last_sync_time TIMESTAMP,
    last_full_sync_time TIMESTAMP,
    is_full_sync_required BOOLEAN DEFAULT true,
    sync_state VARCHAR(20) DEFAULT 'ready',
    error_count INTEGER DEFAULT 0,
    last_error TEXT,
    sync_details TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

#### `workspace_delta_changes`
Records individual resource changes detected during delta synchronization:

```sql
CREATE TABLE workspace_delta_changes (
    id UUID PRIMARY KEY,
    sync_status_id UUID NOT NULL,
    resource_type VARCHAR(20) NOT NULL,
    resource_id VARCHAR(255) NOT NULL,
    change_type VARCHAR(20) NOT NULL,
    change_data TEXT,
    processed_at TIMESTAMP,
    process_status VARCHAR(20) DEFAULT 'pending',
    error_message TEXT,
    detected_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

#### `workspace_delta_sync_metrics`
Performance metrics for delta synchronization operations:

```sql
CREATE TABLE workspace_delta_sync_metrics (
    id UUID PRIMARY KEY,
    sync_status_id UUID NOT NULL,
    resource_type VARCHAR(20) NOT NULL,
    delta_query_duration BIGINT,
    processing_duration BIGINT,
    total_duration BIGINT,
    changes_detected INTEGER DEFAULT 0,
    changes_created INTEGER DEFAULT 0,
    changes_updated INTEGER DEFAULT 0,
    changes_deleted INTEGER DEFAULT 0,
    changes_skipped INTEGER DEFAULT 0,
    changes_failed INTEGER DEFAULT 0,
    percentage_saved DECIMAL(5,2) DEFAULT 0.0,
    resources_processed INTEGER DEFAULT 0,
    api_calls_saved INTEGER DEFAULT 0
);
```

## Resource Types

### Supported Resource Types

1. **Groups** (`groups`): Google Workspace groups and their metadata
2. **Organizational Units** (`org_units`): Workspace organizational structure
3. **Memberships** (`members`): Group membership relationships

### Delta Sync Capabilities

| Resource Type | True Delta Support | Timestamp-Based | Notes |
|---------------|-------------------|-----------------|-------|
| Groups        | No                | Yes             | Simulated using timestamp comparison |
| Org Units     | No                | Yes             | Simulated using change detection |
| Memberships   | No                | Yes             | Group-based membership sync |

## Sync State Machine

### States

- **`ready`**: Ready for delta synchronization
- **`syncing`**: Currently performing synchronization
- **`error`**: Error state requiring intervention
- **`full_needed`**: Full synchronization required

### State Transitions

```mermaid
stateDiagram-v2
    [*] --> ready
    ready --> syncing: Start Sync
    syncing --> ready: Success
    syncing --> error: Failure
    error --> ready: Manual Reset
    error --> full_needed: Too Many Errors
    full_needed --> syncing: Force Full Sync
    ready --> full_needed: Token Expired
```

## Delta Sync Process

### 1. Sync Plan Creation

```go
func (s *WorkspaceSyncService) createDeltaSyncPlan(ctx context.Context, options *SyncOptions) (map[models.WorkspaceDeltaResourceType]*DeltaSyncPlan, error)
```

The service analyzes each resource type to determine:
- Whether delta sync is possible
- If full sync is required and why
- Current delta state and error conditions

### 2. Delta vs Full Sync Decision

Full sync is triggered when:
- Initial sync (no previous sync token)
- Sync token is invalid or expired (>30 days)
- Too many consecutive errors (≥3)
- Force full sync is requested
- Delta state indicates full sync needed

### 3. Delta Query Execution

```go
// Groups
deltaResult, err := s.workspaceClient.ListGroupsDelta(ctx, queryOptions)

// Org Units
deltaResult, err := s.workspaceClient.ListOrgUnitsDelta(ctx, queryOptions)

// Memberships
deltaResult, err := s.workspaceClient.ListGroupMembershipsDelta(ctx, groupEmails, queryOptions)
```

### 4. Change Processing

For each detected change:
1. Record change in `workspace_delta_changes`
2. Process change based on type (create/update/delete)
3. Update corresponding resource in database
4. Mark change as processed or failed
5. Update metrics counters

### 5. State Updates

After successful sync:
- Update `last_sync_token` with new token
- Update `last_sync_time`
- Reset error count
- Mark state as ready for next sync

## API Integration

### Google Workspace Client Extensions

#### Delta Query Methods

```go
// Delta synchronization for users (timestamp-based simulation)
func (c *WorkspaceClient) ListUsersDelta(ctx context.Context, options *DeltaQueryOptions) (*DeltaSyncResult, error)

// Delta synchronization for groups
func (c *WorkspaceClient) ListGroupsDelta(ctx context.Context, options *DeltaQueryOptions) (*DeltaSyncResult, error)

// Delta synchronization for organizational units
func (c *WorkspaceClient) ListOrgUnitsDelta(ctx context.Context, options *DeltaQueryOptions) (*DeltaSyncResult, error)

// Delta synchronization for group memberships
func (c *WorkspaceClient) ListGroupMembershipsDelta(ctx context.Context, groupKeys []string, options *DeltaQueryOptions) (*DeltaSyncResult, error)
```

#### Sync Token Management

```go
// Validate sync token age and format
func (c *WorkspaceClient) ValidateSyncToken(syncToken string) (bool, error)

// Get delta sync capabilities for each resource type
func (c *WorkspaceClient) GetDeltaSyncCapabilities() map[string]interface{}

// Estimate efficiency gain from delta sync
func (c *WorkspaceClient) EstimateDeltaSyncEfficiency(lastSyncTime time.Time, resourceType string) float64
```

## Performance Metrics

### Efficiency Calculation

```go
func (wdsm *WorkspaceDeltaSyncMetrics) CalculateEfficiency() {
    if wdsm.ResourcesProcessed > 0 {
        changesProcessed := wdsm.ChangesCreated + wdsm.ChangesUpdated + wdsm.ChangesDeleted
        wdsm.PercentageSaved = float64(wdsm.ResourcesProcessed-changesProcessed) / float64(wdsm.ResourcesProcessed) * 100
        wdsm.ApiCallsSaved = wdsm.ResourcesProcessed - changesProcessed
    }
}
```

### Tracked Metrics

- **Query Performance**: Time spent on Google API calls
- **Processing Performance**: Time spent processing changes
- **Change Counts**: Created, updated, deleted, skipped, failed changes
- **Efficiency Gains**: Percentage of work saved vs full sync
- **API Optimization**: Number of API calls saved

## Error Handling & Recovery

### Automatic Fallback

1. **Sync Token Expiration**: Automatically falls back to full sync
2. **API Errors**: Retries with exponential backoff
3. **Processing Errors**: Marks individual changes as failed, continues processing
4. **Consecutive Failures**: Triggers full sync requirement after 3 failures

### Manual Recovery

```go
// Reset delta sync state for a resource type
func (s *WorkspaceSyncService) ResetDeltaSyncState(ctx context.Context, resourceType models.WorkspaceDeltaResourceType) error

// Get current delta sync status
func (s *WorkspaceSyncService) GetDeltaSyncStatus(ctx context.Context) (map[models.WorkspaceDeltaResourceType]*models.WorkspaceDeltaState, error)
```

## Usage Examples

### Perform Delta Sync

```go
syncService := NewWorkspaceSyncService(...)

options := &SyncOptions{
    SyncType:    models.SyncTypeDeltaSync,
    TriggerUser: &userID,
}

result, err := syncService.PerformDeltaSync(ctx, options)
if err != nil {
    log.Printf("Delta sync failed: %v", err)
    return
}

log.Printf("Delta sync completed: %d changes processed, %.2f%% efficiency gained",
    result.ChangesDetected, result.EfficiencyGained)
```

### Check Delta Sync Status

```go
status, err := syncService.GetDeltaSyncStatus(ctx)
if err != nil {
    log.Printf("Failed to get delta sync status: %v", err)
    return
}

for resourceType, state := range status {
    log.Printf("Resource %s: state=%s, last_sync=%v, requires_full=%v",
        resourceType, state.SyncState, state.LastSyncTime, state.IsFullSyncRequired)
}
```

### Force Full Sync for Resource Type

```go
err := syncService.ResetDeltaSyncState(ctx, models.DeltaResourceTypeGroups)
if err != nil {
    log.Printf("Failed to reset delta sync state: %v", err)
}
```

### Get Performance Metrics

```go
since := time.Now().AddDate(0, 0, -7) // Last 7 days
metrics, err := syncService.GetDeltaSyncMetrics(ctx, models.DeltaResourceTypeGroups, since)
if err != nil {
    log.Printf("Failed to get delta sync metrics: %v", err)
    return
}

for _, metric := range metrics {
    log.Printf("Sync %s: %.2f%% saved, %d API calls saved, %dms total time",
        metric.SyncStatusID, metric.PercentageSaved, metric.ApiCallsSaved,
        metric.TotalDuration/time.Millisecond)
}
```

## Maintenance

### Cleanup Old Change Records

```sql
-- Clean up old processed delta changes (30 days retention)
SELECT cleanup_old_workspace_delta_changes(30);
```

### Performance Analysis

```sql
-- Get delta sync efficiency summary
SELECT * FROM get_delta_sync_efficiency_summary('groups', 7);
```

## Limitations & Considerations

### Google API Limitations

1. **No True Delta Support**: Google Admin Directory API doesn't provide native delta queries
2. **Rate Limits**: Must respect Google API rate limits
3. **Token Expiration**: Sync tokens expire after 30 days maximum
4. **Timestamp Granularity**: Limited to timestamp-based change detection

### Implementation Considerations

1. **Memory Usage**: Large change sets may require batching
2. **Database Growth**: Delta changes table can grow large over time
3. **Clock Skew**: Timestamp comparison may miss changes due to clock differences
4. **Eventual Consistency**: Google API may have eventual consistency delays

### Best Practices

1. **Regular Full Syncs**: Perform full sync at least monthly
2. **Monitor Error Rates**: Track consecutive failures and investigate
3. **Token Management**: Ensure sync tokens don't expire unexpectedly
4. **Resource Monitoring**: Monitor database growth and performance
5. **Alerting**: Set up alerts for sync failures and performance degradation

## Future Enhancements

1. **True Delta Support**: When Google adds native delta query support
2. **Real-time Sync**: Integration with Google Workspace webhooks
3. **Conflict Resolution**: Advanced conflict resolution for concurrent changes
4. **Smart Scheduling**: Adaptive sync scheduling based on change frequency
5. **Cross-Resource Dependencies**: Handle dependencies between resource types