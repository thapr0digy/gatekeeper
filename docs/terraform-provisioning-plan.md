# Terraform Access Provisioning Implementation Plan

## Overview

Integrate Terraform-based access provisioning into Gatekeeper's approval workflow. When an access request receives both manager and system owner approval, Terraform is invoked to provision the user in the target system (GitHub, GCP, etc.). Users are NOT stored in tfstate or Terraform code - they're dynamically generated from the database into tfvars.

## Current State

**Approval Flow** (`backend/internal/handlers/access_requests.go:374-381`):
- Dual approval (manager + owner) already implemented
- On approval, creates `UserRole` database record via `roleRepo.AssignToUser()`
- **Gap**: No Terraform invocation - access is database-only

**Terraform Service** (`backend/internal/services/terraform_service.go`):
- `GenerateGitHubTfvars()` - builds user-role map from database
- `WriteTfvarsFile()` - writes terraform.tfvars.json
- `SyncGitHubRoles()` - full cycle: generate → write → init → plan → apply
- Users come from variables, not stored in tfstate

## Architecture Decision

**Asynchronous provisioning with background worker** because:
- Terraform operations take 30-60+ seconds (HTTP timeout risk)
- Enables retry logic for transient failures
- Matches existing `ExpirationService` pattern

## Implementation Plan

### Phase 1: Database Models

**1.1 New `ProvisioningJob` model** (`backend/internal/models/provisioning_job.go`)

```go
type ProvisioningJob struct {
    ID              string             `gorm:"primaryKey"`
    AccessRequestID *string            // Links to access request
    UserRoleID      *string            // Links to user role (for revocations)
    UserID          string             `gorm:"not null"`
    RoleID          string             `gorm:"not null"`
    Platform        string             `gorm:"not null"` // github, gcp, okta
    Action          string             `gorm:"not null"` // grant, revoke
    Status          string             `gorm:"default:'pending'"` // pending, running, completed, failed, retrying

    AttemptCount    int
    MaxAttempts     int        `gorm:"default:3"`
    LastAttemptAt   *time.Time
    NextAttemptAt   *time.Time
    CompletedAt     *time.Time

    TerraformOutput string `gorm:"type:text"`
    ErrorMessage    string `gorm:"type:text"`

    LockedAt        *time.Time  // For worker locking
    LockedBy        string      // Worker ID
}
```

**1.2 Extend `AccessRequest` model** (`backend/internal/models/access_request.go`)

Add new status constants:
```go
RequestStatusProvisioning = "provisioning"  // After approval, during TF execution
RequestStatusActive       = "active"        // After TF completes successfully
RequestStatusFailed       = "failed"        // If TF provisioning fails
```

Add fields:
```go
ProvisioningStartedAt   *time.Time
ProvisioningCompletedAt *time.Time
ProvisioningError       string
```

**1.3 New audit actions** (`backend/internal/models/audit_log.go`)
```go
AuditActionProvisioningStarted   = "provisioning.started"
AuditActionProvisioningCompleted = "provisioning.completed"
AuditActionProvisioningFailed    = "provisioning.failed"
```

### Phase 2: Repository Layer

**2.1 New `ProvisioningJobRepository`** (`backend/internal/repositories/provisioning_job_repository.go`)

Key methods:
- `Create(ctx, job)` - Create new provisioning job
- `GetByID(ctx, id)` - Get job by ID
- `Update(ctx, job)` - Update job status
- `GetByAccessRequest(ctx, requestID)` - Get all jobs for a request
- `AcquirePendingJobs(ctx, workerID, limit)` - Atomically lock and return pending jobs
- `ReleaseStaleLocks(ctx, timeout)` - Release locks from crashed workers

### Phase 3: Provisioning Service

**3.1 New `ProvisioningService`** (`backend/internal/services/provisioning_service.go`)

```go
type ProvisioningService struct {
    config           *ProvisioningConfig
    jobRepo          ProvisioningJobRepository
    accessRequestRepo AccessRequestRepository
    terraformService *TerraformService
    auditRepo        AuditLogRepository

    stopCh  chan struct{}
    running bool
}
```

Key methods:
- `CreateProvisioningJobs(ctx, accessRequest)` - Create jobs for all platforms the app uses
- `Start()` / `Stop()` - Background worker lifecycle
- `processPendingJobs()` - Poll for and execute pending jobs
- `executeJob(ctx, job)` - Run Terraform for a specific job
- `handleJobSuccess/Failure(ctx, job)` - Update status and check request completion

**3.2 Worker loop** (runs every 30 seconds):
1. Acquire pending/retrying jobs (with database lock)
2. For each job:
   - Set status to `running`
   - Generate tfvars from database
   - Run `terraform init → plan → apply`
   - Update status to `completed` or `failed`/`retrying`
3. If all jobs for a request complete → set request to `active`

**3.3 Retry logic**:
- Max 3 attempts with exponential backoff: 1m, 5m, 15m
- On final failure, set request status to `failed`

### Phase 4: Handler Integration

**4.1 Modify Review handler** (`backend/internal/handlers/access_requests.go`)

Change approval flow (lines 374-381):
```go
// If fully approved, initiate provisioning
if request.Status == models.RequestStatusApproved {
    // Create UserRole record (inactive until provisioned)
    userRole := &models.UserRole{
        UserID:    request.RequesterID,
        RoleID:    request.RoleID,
        GrantedBy: &reviewerID,
        ExpiresAt: request.ExpiresAt,
        IsActive:  false,  // NEW: not active until TF completes
    }
    h.userRoleRepo.Create(r.Context(), userRole)

    // Create provisioning jobs (async execution)
    h.provisioningService.CreateProvisioningJobs(r.Context(), request)
    // Request status changes to "provisioning"
}
```

**4.2 Extend ExpirationService** (`backend/internal/services/expiration_service.go`)

On role expiration, create revocation job:
```go
job := &ProvisioningJob{
    UserRoleID: &userRole.ID,
    UserID:     userRole.UserID,
    RoleID:     userRole.RoleID,
    Platform:   app.AppType,
    Action:     "revoke",
}
provisioningJobRepo.Create(ctx, job)
```

### Phase 5: Terraform Enhancements

**5.1 Add locking** (`backend/internal/services/terraform_lock.go`)

Prevent concurrent Terraform executions for same environment:
```go
type TerraformLock struct {
    db       *gorm.DB
    lockName string
}

func (l *TerraformLock) Acquire(ctx, timeout) (bool, error)
func (l *TerraformLock) Release(ctx) error
```

**5.2 Extend TerraformService for multi-platform**

Add methods for GCP and Okta (same pattern as GitHub):
- `GenerateGCPTfvars(ctx)` - Uses user email for group membership
- `SyncGCPRoles(ctx)` - Apply GCP terraform module

### Phase 6: API Endpoints

**6.1 New endpoints**:
```
GET  /api/v1/access-requests/{id}/provisioning  # Get provisioning status
POST /api/v1/admin/provisioning/{jobId}/retry   # Manually retry failed job
GET  /api/v1/admin/provisioning/jobs            # List all jobs (admin)
```

**6.2 Enhanced response**:
```json
{
  "id": "...",
  "status": "provisioning",
  "provisioning_status": {
    "overall": "running",
    "jobs": [
      {"platform": "github", "status": "completed"},
      {"platform": "gcp", "status": "running", "attempt": 1}
    ]
  }
}
```

### Phase 7: Wiring & Configuration

**7.1 Configuration** (`backend/pkg/config/config.go`):
```go
ProvisioningPollInterval  = 30 * time.Second
ProvisioningMaxConcurrent = 5
ProvisioningLockTimeout   = 10 * time.Minute
TerraformAutoApply        = true
```

**7.2 Main.go wiring**:
```go
provisioningService := services.NewProvisioningService(...)
provisioningService.Start()
defer provisioningService.Stop()
```

## File Changes Summary

| File | Action |
|------|--------|
| `backend/internal/models/provisioning_job.go` | Create |
| `backend/internal/models/access_request.go` | Modify (add status, fields) |
| `backend/internal/models/audit_log.go` | Modify (add actions) |
| `backend/internal/repositories/provisioning_job_repository.go` | Create |
| `backend/internal/services/provisioning_service.go` | Create |
| `backend/internal/services/terraform_lock.go` | Create |
| `backend/internal/services/terraform_service.go` | Modify (add locking, multi-platform) |
| `backend/internal/handlers/access_requests.go` | Modify (trigger provisioning) |
| `backend/internal/services/expiration_service.go` | Modify (create revoke jobs) |
| `backend/pkg/config/config.go` | Modify (add provisioning config) |
| `backend/cmd/server/main.go` | Modify (wire up service) |

## Data Flow

```
Access Request Created
        ↓
Manager Approval → OwnerStatus still pending
        ↓
Owner Approval → Status = "approved"
        ↓
CreateProvisioningJobs() → Status = "provisioning"
        ↓
Background Worker picks up job
        ↓
Generate tfvars from database (users NOT in state)
        ↓
terraform init → plan → apply
        ↓
Job completed → check all jobs for request
        ↓
All jobs done → Status = "active", UserRole.IsActive = true
```

## Verification

1. **Unit tests**: Mock Terraform execution, verify job state transitions
2. **Integration test**:
   - Create access request
   - Approve as manager
   - Approve as owner
   - Verify provisioning job created
   - Verify Terraform invoked with correct tfvars
   - Verify final status is "active"
3. **Manual test**:
   - Start backend with `TERRAFORM_AUTO_APPLY=false`
   - Create and approve request
   - Check `/api/v1/access-requests/{id}/provisioning` shows pending job
   - Enable auto-apply, wait for worker
   - Verify GitHub team membership updated

## Error Scenarios

| Scenario | Behavior |
|----------|----------|
| Terraform fails | Retry 3x with backoff, then mark request as "failed" |
| Partial platform failure | Successful platforms stay, failed ones retry independently |
| Worker crashes mid-job | Lock timeout releases job, another worker retries |
| Invalid GitHub username | Job fails, request fails, audit log captures error |
