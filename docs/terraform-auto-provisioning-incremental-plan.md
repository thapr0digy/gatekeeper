# Terraform Auto-Provisioning on Access Request Approval (Incremental Approach)

## Overview

Automatically trigger terraform resource creation when access requests receive both manager and system owner approval. This extends the existing dual-approval workflow to seamlessly provision access to external systems (GitHub, Google Workspace) via terraform.

## Current State Analysis

**Existing Approval Flow:**
- Access requests require dual approval (manager + system owner)
- Post-approval hook at `access_requests.go:374-381` assigns role in database
- `TerraformService` exists with GitHub/GCP/DigitalOcean providers
- Terraform currently triggered manually or on user deactivation
- Database is source of truth → tfvars.json → terraform resources

**Integration Point Identified:**
The post-approval hook in `AccessRequestHandler.Review()` is the perfect integration point where `request.Status == models.RequestStatusApproved`.

## Solution Architecture

### Incremental Terraform Approach

Instead of managing all users in a single terraform state, this uses **incremental terraform operations** - each user-role assignment triggers a focused terraform operation with minimal state.

### Core Components

1. **ProvisioningService** - Orchestrates incremental terraform operations per user
2. **Provider Strategy Pattern** - Different strategies for GitHub, Google Workspace
3. **TerraformOperation Model** - Tracks individual terraform operations with isolated state
4. **Incremental Terraform Templates** - Small terraform configs for single user operations
5. **Enhanced Post-Approval Hook** - Triggers focused provisioning per user-role
6. **DriftDetectionService** - Scheduled comparison of Gatekeeper DB vs external systems
7. **Webhook Handlers** - Real-time drift detection via GitHub webhooks

### Workflow

```
Access Request Approved → Role Assigned (database) → Generate User-Specific Terraform
                                                           ↓
                                                  Create Isolated Terraform Operation
                                                           ↓
                                                   Execute Small Terraform Apply
                                                           ↓
                                                     Track Operation Status
                                                     (fast, focused, isolated)
```

### Benefits of Incremental Approach

- **Fast Operations**: Small terraform state = quick execution (~30 seconds vs minutes)
- **Isolated Failures**: One user's terraform issues don't affect others
- **Easy Rollback**: Can easily revert individual user access
- **Parallel Processing**: Multiple user operations can run concurrently
- **Smaller State Files**: Manageable terraform state per operation

## Database Changes

### New Tables

```sql
-- Track terraform operations for audit and retry
CREATE TABLE terraform_operations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    operation_type VARCHAR(50) NOT NULL, -- 'provision', 'deprovision', 'sync'
    provider VARCHAR(50) NOT NULL,       -- 'github', 'google_workspace'
    trigger_type VARCHAR(50) NOT NULL,   -- 'access_request', 'deactivation', 'manual'
    trigger_id UUID,                     -- access_request.id reference
    status VARCHAR(50) DEFAULT 'pending', -- 'pending', 'running', 'completed', 'failed'
    started_at TIMESTAMP,
    completed_at TIMESTAMP,
    terraform_result JSONB,             -- Full terraform output
    terraform_outputs JSONB,            -- Provisioning metadata (managed_by, request_id, etc.)
    error_message TEXT,
    retry_count INTEGER DEFAULT 0,
    triggered_by UUID REFERENCES users(id),
    metadata JSONB,                     -- Provider-specific data
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Track specific items in terraform operations
CREATE TABLE terraform_operation_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    operation_id UUID REFERENCES terraform_operations(id) ON DELETE CASCADE,
    item_type VARCHAR(50) NOT NULL,     -- 'user_role_grant', 'user_role_revoke'
    user_id UUID REFERENCES users(id),
    role_id UUID REFERENCES roles(id),
    action VARCHAR(50) NOT NULL,        -- 'grant', 'revoke'
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Track drift events detected between Gatekeeper and external systems
CREATE TABLE drift_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider VARCHAR(50) NOT NULL,          -- 'github', 'google_workspace'
    drift_type VARCHAR(50) NOT NULL,        -- 'unauthorized_grant', 'unauthorized_revoke', 'missing_access'
    detection_source VARCHAR(50) NOT NULL,  -- 'scheduled_scan', 'webhook'
    external_user VARCHAR(255) NOT NULL,    -- username in external system
    external_resource VARCHAR(255),         -- team/group/role name
    external_resource_type VARCHAR(100),    -- 'team_membership', 'repo_collaborator', 'group_member'
    granted_by VARCHAR(255),                -- who made the external change (if known from webhook)
    detected_at TIMESTAMP NOT NULL,
    remediation_status VARCHAR(50) DEFAULT 'pending', -- 'pending', 'approved', 'revoked', 'ignored'
    remediated_at TIMESTAMP,
    remediated_by UUID REFERENCES users(id),
    notes TEXT,                             -- Admin notes on remediation decision
    webhook_payload JSONB,                  -- Raw webhook data for audit
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Index for efficient drift queries
CREATE INDEX idx_drift_events_status ON drift_events(remediation_status);
CREATE INDEX idx_drift_events_provider ON drift_events(provider);
CREATE INDEX idx_drift_events_detected_at ON drift_events(detected_at);
```

## Implementation Plan

### Phase 1: Database & Models

1. Create migration files for new tables
2. Create `TerraformOperation` model in `internal/models/terraform_operation.go`
3. Create `TerraformOperationRepository` in `internal/repositories/`
4. Add database connections to existing services

### Phase 2: Core Provisioning Service

1. Create `ProvisioningService` in `internal/services/provisioning_service.go`:
   - `ProvisionUserRole(userID, roleID, triggeredBy, accessRequestID)` method
   - Integration with existing `TerraformService`
   - Async operation wrapper for resilience

2. Create provider strategy interface:
   ```go
   type ProvisioningStrategy interface {
       ProvisionUserRole(user *models.User, role *models.Role, operation *models.TerraformOperation) error
       GetProviderType() string
       IsSupported(application *models.Application) bool
   }
   ```

3. Implement concrete strategies:
   - `GitHubProvisioningStrategy`
   - `GoogleWorkspaceProvisioningStrategy`

### Phase 3: Enhanced Access Request Handler

Update `internal/handlers/access_requests.go` post-approval hook:

```go
// Enhanced lines 374-381
if request.Status == models.RequestStatusApproved {
    // 1. Assign role in database (existing)
    if err := h.roleRepo.AssignToUser(r.Context(), request.RequesterID, request.RoleID, reviewerID); err != nil {
        _ = err // Log but don't fail
    }

    // 2. NEW: Trigger terraform provisioning asynchronously
    if h.provisioningService != nil {
        go func() {
            ctx := context.Background()
            _ = h.provisioningService.ProvisionUserRole(ctx, request.RequesterID, request.RoleID, &reviewerID, request.ID)
        }()
    }
}
```

### Phase 4: Incremental Terraform Service

Create new `IncrementalTerraformService` alongside existing `TerraformService`:

```go
type IncrementalTerraformService struct {
    workspaceDir   string // Base directory for terraform workspaces
    templateDir    string // Directory containing terraform templates
    config         *TerraformConfig
}

// Core Methods:
// - GenerateUserOperation(user, role, operation) - Create terraform files for single user
// - ExecuteUserOperation(operationID) - Run terraform apply for specific operation
// - CleanupOperation(operationID) - Remove workspace after completion
// - GetOperationStatus(operationID) - Check terraform operation status
```

**Incremental Operation Flow**:
1. Create workspace: `/tmp/terraform-ops/{operation-id}/`
2. Generate terraform files from templates with user-specific variables
3. Execute `terraform apply` in isolated workspace
4. Track results in `TerraformOperation` model
5. Cleanup workspace after completion (or keep for debugging)

### Phase 5: Application Type Mapping

Map application types to terraform providers:
```go
var ProviderStrategyMap = map[models.ApplicationType]string{
    "github":            "github",
    "google_workspace": "google_workspace",
    "custom":           "custom", // Generic provider
}
```

Use existing `Role.TerraformResource` field to specify exact terraform resource type.

### Phase 6: Incremental Terraform Templates

Create terraform templates for each provider that can be instantiated per user:

#### GitHub Template Structure
```
terraform/templates/github/
├── main.tf                    # User-specific GitHub resources
├── variables.tf               # Input variables for user/role data
├── providers.tf              # GitHub provider configuration
└── outputs.tf                # Operation results
```

**Example GitHub Template** (`main.tf`):
```hcl
# Add user to specific GitHub team
resource "github_team_membership" "user_membership" {
  team_id  = var.team_id
  username = var.github_username
  role     = var.team_role    # "member" or "maintainer"
}

# Grant repository access if specified
resource "github_repository_collaborator" "user_repo_access" {
  count      = length(var.repositories)
  repository = var.repositories[count.index]
  username   = var.github_username
  permission = var.repository_permission
}
```

**Template Variables** (`variables.tf`):
```hcl
variable "github_username" {
  description = "GitHub username"
  type        = string
}

variable "team_id" {
  description = "GitHub team ID"
  type        = string
}

variable "team_role" {
  description = "Role in team"
  type        = string
  default     = "member"
}

variable "repositories" {
  description = "Repositories to grant access to"
  type        = list(string)
  default     = []
}

variable "repository_permission" {
  description = "Repository permission level"
  type        = string
  default     = "read"
}
```

### Phase 7: Background Processing (Optional)

Create `TerraformWorker` for processing queued operations:
- Process pending operations in background
- Implement exponential backoff for retries
- Concurrent execution of multiple user operations (max 3-5 parallel)

### Phase 8: Provisioning Metadata (Gatekeeper Provenance)

Add metadata to all terraform operations to track that resources were provisioned by Gatekeeper. Since not all providers support tags (GitHub team memberships don't), use terraform outputs consistently across all providers.

#### Template Outputs (`outputs.tf` - all providers):
```hcl
variable "gatekeeper_request_id" {
  description = "Access request ID from Gatekeeper"
  type        = string
}

variable "gatekeeper_approved_by" {
  description = "User IDs who approved the request"
  type        = list(string)
  default     = []
}

output "provisioning_metadata" {
  value = {
    managed_by     = "gatekeeper"
    request_id     = var.gatekeeper_request_id
    approved_by    = var.gatekeeper_approved_by
    user_id        = var.user_id
    role_id        = var.role_id
    provider       = var.provider_type
    provisioned_at = timestamp()
  }
  description = "Metadata for Gatekeeper audit trail"
}
```

#### Store Outputs in Database:
After terraform apply completes, capture outputs in `TerraformOperation.terraform_outputs`:
```go
func (s *IncrementalTerraformService) CaptureOutputs(ctx context.Context, operationID string) error {
    outputs, err := s.runTerraformOutput(operationID)
    if err != nil {
        return err
    }
    return s.operationRepo.UpdateOutputs(ctx, operationID, outputs)
}
```

This enables querying "show me all access provisioned by Gatekeeper for user X" without relying on provider-specific tags.

### Phase 9: Scheduled Drift Detection

Detect configuration drift by comparing Gatekeeper's database state against actual external system state.

#### Drift Detection Service (`backend/internal/services/drift_detection_service.go`):

```go
type DriftDetectionService struct {
    githubClient    *GitHubClient
    googleClient    *GoogleWorkspaceClient
    userRoleRepo    UserRoleRepository
    driftEventRepo  DriftEventRepository
    alertService    *AlertService
}

type DriftReport struct {
    Provider           string
    UnauthorizedAccess []UnauthorizedEntry  // In external system, not in Gatekeeper
    MissingAccess      []MissingEntry       // In Gatekeeper, not in external system
    DetectedAt         time.Time
    ScanDuration       time.Duration
}

type UnauthorizedEntry struct {
    ExternalUser     string
    ResourceType     string    // "team_membership", "repo_collaborator"
    ResourceName     string    // team name, repo name
    DiscoveredAt     time.Time
}

// DetectGitHubDrift compares GitHub team memberships against Gatekeeper database
func (s *DriftDetectionService) DetectGitHubDrift(ctx context.Context) (*DriftReport, error) {
    startTime := time.Now()
    report := &DriftReport{
        Provider:   "github",
        DetectedAt: startTime,
    }

    // 1. Get all team memberships from GitHub
    actualMemberships, err := s.githubClient.ListAllTeamMemberships(ctx)
    if err != nil {
        return nil, fmt.Errorf("failed to fetch GitHub memberships: %w", err)
    }

    // 2. Get all active GitHub roles from Gatekeeper
    expectedRoles, err := s.userRoleRepo.GetActiveByProvider(ctx, "github")
    if err != nil {
        return nil, fmt.Errorf("failed to fetch expected roles: %w", err)
    }

    // 3. Build lookup map of expected memberships
    expectedMap := make(map[string]bool)
    for _, role := range expectedRoles {
        key := fmt.Sprintf("%s:%s", role.User.GitHubUsername, role.Role.ExternalResourceID)
        expectedMap[key] = true
    }

    // 4. Find unauthorized access (in GitHub but not in Gatekeeper)
    for _, actual := range actualMemberships {
        key := fmt.Sprintf("%s:%s", actual.Username, actual.TeamID)
        if !expectedMap[key] {
            report.UnauthorizedAccess = append(report.UnauthorizedAccess, UnauthorizedEntry{
                ExternalUser: actual.Username,
                ResourceType: "team_membership",
                ResourceName: actual.TeamName,
                DiscoveredAt: startTime,
            })
        }
    }

    report.ScanDuration = time.Since(startTime)
    return report, nil
}

// RecordDriftEvents persists detected drift to database and sends alerts
func (s *DriftDetectionService) RecordDriftEvents(ctx context.Context, report *DriftReport) error {
    for _, unauthorized := range report.UnauthorizedAccess {
        event := &models.DriftEvent{
            Provider:             report.Provider,
            DriftType:            "unauthorized_grant",
            DetectionSource:      "scheduled_scan",
            ExternalUser:         unauthorized.ExternalUser,
            ExternalResource:     unauthorized.ResourceName,
            ExternalResourceType: unauthorized.ResourceType,
            DetectedAt:           report.DetectedAt,
            RemediationStatus:    "pending",
        }
        if err := s.driftEventRepo.Create(ctx, event); err != nil {
            return err
        }

        // Send alert for each unauthorized access
        s.alertService.SendDriftAlert(ctx, event)
    }
    return nil
}
```

#### Scheduled Scan Configuration:
```go
// Run drift detection on schedule (configurable, default: hourly)
type DriftDetectionConfig struct {
    Enabled       bool          `env:"DRIFT_DETECTION_ENABLED" default:"true"`
    ScanInterval  time.Duration `env:"DRIFT_SCAN_INTERVAL" default:"1h"`
    Providers     []string      `env:"DRIFT_SCAN_PROVIDERS" default:"github,google_workspace"`
    AlertOnDrift  bool          `env:"DRIFT_ALERT_ENABLED" default:"true"`
}

func (s *DriftDetectionService) StartScheduledScans(ctx context.Context) {
    ticker := time.NewTicker(s.config.ScanInterval)
    defer ticker.Stop()

    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            for _, provider := range s.config.Providers {
                report, err := s.DetectDrift(ctx, provider)
                if err != nil {
                    log.Error("drift detection failed", "provider", provider, "error", err)
                    continue
                }
                if len(report.UnauthorizedAccess) > 0 {
                    s.RecordDriftEvents(ctx, report)
                }
            }
        }
    }
}
```

### Phase 10: Webhook-Based Real-Time Drift Detection

Detect unauthorized changes immediately when they happen via provider webhooks.

#### GitHub Webhook Handler (`backend/internal/handlers/webhooks_github.go`):

```go
type GitHubWebhookHandler struct {
    terraformOpRepo   TerraformOperationRepository
    driftEventRepo    DriftEventRepository
    alertService      *AlertService
    webhookSecret     string
    correlationWindow time.Duration  // How long to look back for matching Gatekeeper operation
}

func NewGitHubWebhookHandler(
    terraformOpRepo TerraformOperationRepository,
    driftEventRepo DriftEventRepository,
    alertService *AlertService,
    webhookSecret string,
) *GitHubWebhookHandler {
    return &GitHubWebhookHandler{
        terraformOpRepo:   terraformOpRepo,
        driftEventRepo:    driftEventRepo,
        alertService:      alertService,
        webhookSecret:     webhookSecret,
        correlationWindow: 5 * time.Minute,
    }
}

// HandleOrgMembershipEvent processes GitHub organization membership webhooks
func (h *GitHubWebhookHandler) HandleOrgMembershipEvent(w http.ResponseWriter, r *http.Request) {
    // 1. Verify webhook signature
    if !h.verifySignature(r) {
        http.Error(w, "invalid signature", http.StatusUnauthorized)
        return
    }

    // 2. Parse webhook payload
    var event GitHubMembershipEvent
    if err := json.NewDecoder(r.Body).Decode(&event); err != nil {
        http.Error(w, "invalid payload", http.StatusBadRequest)
        return
    }

    ctx := r.Context()

    // 3. Only process "member_added" events (grants)
    if event.Action != "member_added" {
        w.WriteHeader(http.StatusOK)
        return
    }

    // 4. Check if this was initiated by Gatekeeper (recent terraform operation)
    recentOp, err := h.terraformOpRepo.FindRecentByExternalUser(
        ctx,
        "github",
        event.Membership.User.Login,
        h.correlationWindow,
    )

    if err != nil && err != ErrNotFound {
        log.Error("failed to check recent operations", "error", err)
        http.Error(w, "internal error", http.StatusInternalServerError)
        return
    }

    // 5. If no recent Gatekeeper operation, this is DRIFT
    if recentOp == nil {
        driftEvent := &models.DriftEvent{
            Provider:             "github",
            DriftType:            "unauthorized_grant",
            DetectionSource:      "webhook",
            ExternalUser:         event.Membership.User.Login,
            ExternalResource:     event.Team.Name,
            ExternalResourceType: "team_membership",
            GrantedBy:            event.Sender.Login,
            DetectedAt:           time.Now(),
            RemediationStatus:    "pending",
            WebhookPayload:       event.Raw,
        }

        if err := h.driftEventRepo.Create(ctx, driftEvent); err != nil {
            log.Error("failed to record drift event", "error", err)
        }

        // Send real-time alert
        h.alertService.SendDriftAlert(ctx, &AlertPayload{
            Type:      "unauthorized_access_grant",
            Provider:  "github",
            User:      event.Membership.User.Login,
            Resource:  event.Team.Name,
            GrantedBy: event.Sender.Login,
            Message: fmt.Sprintf("GitHub access granted outside Gatekeeper: %s added to %s by %s",
                event.Membership.User.Login, event.Team.Name, event.Sender.Login),
        })

        log.Warn("drift detected via webhook",
            "user", event.Membership.User.Login,
            "team", event.Team.Name,
            "granted_by", event.Sender.Login,
        )
    }

    w.WriteHeader(http.StatusOK)
}

// HandleTeamMembershipEvent processes GitHub team membership webhooks
func (h *GitHubWebhookHandler) HandleTeamMembershipEvent(w http.ResponseWriter, r *http.Request) {
    // Similar implementation for team-specific events
    // GitHub sends both org-level and team-level membership events
}

type GitHubMembershipEvent struct {
    Action     string `json:"action"`      // "member_added", "member_removed"
    Membership struct {
        User struct {
            Login string `json:"login"`
            ID    int64  `json:"id"`
        } `json:"user"`
        Role  string `json:"role"`         // "member", "maintainer"
        State string `json:"state"`        // "active", "pending"
    } `json:"membership"`
    Team struct {
        ID   int64  `json:"id"`
        Name string `json:"name"`
        Slug string `json:"slug"`
    } `json:"team"`
    Organization struct {
        Login string `json:"login"`
    } `json:"organization"`
    Sender struct {
        Login string `json:"login"`        // Who made the change
    } `json:"sender"`
    Raw json.RawMessage `json:"-"`         // Store full payload for audit
}

func (h *GitHubWebhookHandler) verifySignature(r *http.Request) bool {
    signature := r.Header.Get("X-Hub-Signature-256")
    if signature == "" {
        return false
    }

    body, _ := io.ReadAll(r.Body)
    r.Body = io.NopCloser(bytes.NewBuffer(body))

    mac := hmac.New(sha256.New, []byte(h.webhookSecret))
    mac.Write(body)
    expectedSig := "sha256=" + hex.EncodeToString(mac.Sum(nil))

    return hmac.Equal([]byte(signature), []byte(expectedSig))
}
```

#### Webhook Routes (`backend/internal/handlers/routes.go`):
```go
// Webhook endpoints (no auth - verified by signature)
r.POST("/api/v1/webhooks/github", githubWebhookHandler.HandleOrgMembershipEvent)
r.POST("/api/v1/webhooks/github/team", githubWebhookHandler.HandleTeamMembershipEvent)
r.POST("/api/v1/webhooks/google", googleWebhookHandler.HandleEvent)
```

#### GitHub Webhook Configuration:
Configure in GitHub Organization Settings → Webhooks:
- **Payload URL**: `https://gatekeeper.yourcompany.com/api/v1/webhooks/github`
- **Content type**: `application/json`
- **Secret**: Store in `GITHUB_WEBHOOK_SECRET` env var
- **Events**: Select "Memberships" and "Teams"

### Phase 11: Drift Management API & UI

#### Admin API Endpoints:

```go
// GET /api/v1/admin/drift - List drift events with filtering
// GET /api/v1/admin/drift/:id - Get drift event details
// POST /api/v1/admin/drift/:id/remediate - Mark drift as remediated
// POST /api/v1/admin/drift/:id/ignore - Ignore drift event (with reason)
// POST /api/v1/admin/drift/:id/approve - Approve as legitimate (create retroactive access request)
// POST /api/v1/admin/drift/scan - Trigger manual drift scan

type RemediateDriftRequest struct {
    Action string `json:"action"` // "revoke", "ignore", "approve"
    Notes  string `json:"notes"`  // Required explanation
}

func (h *DriftHandler) RemediateDrift(w http.ResponseWriter, r *http.Request) {
    driftID := chi.URLParam(r, "id")
    adminID := r.Context().Value("user_id").(string)

    var req RemediateDriftRequest
    json.NewDecoder(r.Body).Decode(&req)

    event, _ := h.driftEventRepo.GetByID(r.Context(), driftID)

    switch req.Action {
    case "ignore":
        // Mark as ignored with reason
        event.RemediationStatus = "ignored"
        event.Notes = req.Notes
        event.RemediatedBy = &adminID
        event.RemediatedAt = timePtr(time.Now())

    case "approve":
        // Create retroactive access request for audit trail
        accessRequest := &models.AccessRequest{
            Type:        "retroactive",
            RequesterID: h.findUserByExternalUsername(event.ExternalUser),
            Status:      "approved",
            Notes:       fmt.Sprintf("Retroactive approval for drift event %s: %s", driftID, req.Notes),
        }
        h.accessRequestRepo.Create(r.Context(), accessRequest)
        event.RemediationStatus = "approved"

    case "revoke":
        // Admin must manually revoke in external system
        // This just marks the drift event as handled
        event.RemediationStatus = "revoked"
        event.Notes = req.Notes
    }

    h.driftEventRepo.Update(r.Context(), event)
    h.auditRepo.Create(r.Context(), &models.AuditLog{
        Action:  "drift.remediated",
        ActorID: adminID,
        Details: fmt.Sprintf("Drift %s marked as %s: %s", driftID, req.Action, req.Notes),
    })
}
```

#### Alert Service Integration:
```go
type AlertService struct {
    slackWebhook string
    emailClient  *EmailClient
}

type AlertPayload struct {
    Type      string
    Provider  string
    User      string
    Resource  string
    GrantedBy string
    Message   string
}

func (s *AlertService) SendDriftAlert(ctx context.Context, payload *AlertPayload) {
    // Slack notification
    if s.slackWebhook != "" {
        s.sendSlackAlert(payload)
    }

    // Email to security team
    s.emailClient.Send(ctx, &Email{
        To:      []string{"security@company.com"},
        Subject: fmt.Sprintf("[Gatekeeper Drift] Unauthorized %s access: %s", payload.Provider, payload.User),
        Body:    payload.Message,
    })
}
```

## Critical Files to Modify

| File | Action | Description |
|------|--------|-------------|
| `backend/internal/handlers/access_requests.go` | MODIFY | Add provisioning trigger to post-approval hook (lines 374-381) |
| `backend/internal/services/provisioning_service.go` | CREATE | New orchestration service for terraform operations |
| `backend/internal/services/incremental_terraform_service.go` | CREATE | New service for incremental terraform operations |
| `backend/internal/services/drift_detection_service.go` | CREATE | Scheduled drift detection comparing DB to external systems |
| `backend/internal/services/alert_service.go` | CREATE | Slack/email alerts for drift events |
| `backend/internal/handlers/webhooks_github.go` | CREATE | GitHub webhook handler for real-time drift detection |
| `backend/internal/handlers/drift.go` | CREATE | Admin endpoints for drift management |
| `backend/internal/models/terraform_operation.go` | CREATE | New model for operation tracking |
| `backend/internal/models/drift_event.go` | CREATE | New model for drift events |
| `backend/internal/repositories/terraform_operation_repository.go` | CREATE | Repository for terraform operations |
| `backend/internal/repositories/drift_event_repository.go` | CREATE | Repository for drift events |
| `backend/migrations/000003_terraform_operations.up.sql` | CREATE | Database migration for terraform and drift tables |
| `backend/cmd/server/main.go` | MODIFY | Wire up ProvisioningService, DriftDetectionService, webhooks |
| `backend/pkg/config/config.go` | MODIFY | Add drift detection and webhook configuration |
| `terraform/templates/github/main.tf` | CREATE | GitHub user provisioning template |
| `terraform/templates/github/variables.tf` | CREATE | GitHub template variables |
| `terraform/templates/github/outputs.tf` | CREATE | GitHub provisioning metadata outputs |
| `terraform/templates/google_workspace/main.tf` | CREATE | Google Workspace provisioning template |
| `terraform/templates/google_workspace/outputs.tf` | CREATE | Google Workspace provisioning metadata outputs |

## Error Handling Strategy

### Resilient Design Principles

1. **Database First**: Role assignment happens immediately, terraform is eventual consistency
2. **Non-Blocking**: Terraform failures don't break approval workflow
3. **Retry Logic**: Failed operations are retried with exponential backoff (max 3 attempts)
4. **Audit Trail**: All operations logged with detailed error information
5. **Manual Recovery**: Admin interface to view and retry failed operations

### Failure Scenarios

- **Terraform Binary Issues**: Log error, mark operation as failed, continue
- **Provider API Failures**: Retry with backoff, escalate after max attempts
- **Network/Connectivity**: Temporary failures are retried automatically
- **Configuration Errors**: Fail fast, require manual intervention

## Security Considerations

1. **Terraform State Security**: Use encrypted remote backend (S3/Terraform Cloud)
2. **Credential Management**: Environment variables with rotation support
3. **Audit Logging**: All terraform operations logged with full context
4. **Least Privilege**: Each provider gets minimal required permissions
5. **Operation Isolation**: Failed operations don't affect other provisioning
6. **Webhook Security**: HMAC signature verification on all incoming webhooks
7. **Webhook Secret Rotation**: Support for rotating `GITHUB_WEBHOOK_SECRET` without downtime
8. **Drift Alert Security**: Drift alerts don't expose sensitive data (no credentials, minimal PII)

## Performance Optimizations

1. **Asynchronous Processing**: All terraform operations run in background goroutines
2. **Batching Support**: Multiple role assignments can be batched into single terraform operation
3. **Concurrent Limits**: Max 2 concurrent terraform processes to prevent resource exhaustion
4. **Operation Deduplication**: Identical operations are merged when possible

## Monitoring & Observability

### Metrics to Track
- Terraform operation success rate (target: >95%)
- Average operation duration (target: <2 minutes)
- Retry frequency and success rate
- Provider-specific failure rates
- Drift events detected per day/week
- Drift detection latency (webhook vs scheduled)
- Drift remediation time (time from detection to resolution)

### Alerting
- Failed operations after 3 retries
- Long-running operations (>5 minutes)
- High error rates by provider type
- Drift detected (real-time via webhook)
- High drift rate (>N events per day indicates process problem)
- Unresolved drift events older than 24 hours

## Verification Plan

### Integration Testing
1. **End-to-End Incremental Flow**:
   - Create access request for GitHub application
   - Approve via manager and system owner
   - Verify isolated terraform operation created in `/tmp/terraform-ops/{operation-id}/`
   - Confirm terraform workspace executes successfully
   - Verify user granted access in GitHub
   - Confirm workspace cleanup after completion

2. **Provider-Specific Template Testing**:
   - GitHub: Test team membership and repository access templates
   - Google Workspace: Test group membership templates
   - Verify template variable substitution works correctly

3. **Incremental Operation Testing**:
   - Test concurrent user operations (3-5 simultaneous)
   - Verify isolated terraform state per operation
   - Test operation rollback and cleanup
   - Confirm failed operations don't affect others

4. **Error Handling Testing**:
   - Simulate terraform template errors
   - Test workspace creation failures
   - Verify retry logic and exponential backoff
   - Confirm approval workflow continues despite terraform failures
   - Test workspace cleanup on both success and failure

5. **Performance Testing**:
   - Measure individual operation duration (target: <30 seconds)
   - Test concurrent operation limits
   - Monitor workspace disk usage and cleanup
   - Verify operation isolation and parallel execution

6. **Drift Detection Testing**:
   - Manually add user to GitHub team outside Gatekeeper
   - Verify scheduled scan detects unauthorized access
   - Verify drift event created in database
   - Test drift management API (ignore, approve, revoke actions)
   - Confirm audit logs capture drift remediation

7. **Webhook-Based Drift Detection Testing**:
   - Configure GitHub webhook to point to test endpoint
   - Manually add user to GitHub team
   - Verify webhook received and processed within seconds
   - Verify drift event created with `detection_source: webhook`
   - Verify real-time alert sent (Slack/email)
   - Test webhook signature validation (reject invalid signatures)

8. **Drift Correlation Testing**:
   - Approve access request through Gatekeeper
   - Verify webhook received but NO drift event created (correlated with recent operation)
   - Confirm correlation window (5 minutes) works correctly

### Manual Verification
1. Submit test access requests for each supported provider
2. Monitor terraform operation logs and status
3. Verify external systems reflect approved access
4. Test manual retry of failed operations
5. Confirm audit logs capture all terraform activity
6. Test drift detection by adding user directly in GitHub
7. Verify drift alerts arrive in Slack/email
8. Test drift remediation workflow in admin UI

## Rollback Strategy

1. **Feature Flag**: `PROVISIONING_ENABLED=false` to disable provisioning instantly
2. **Drift Detection Flag**: `DRIFT_DETECTION_ENABLED=false` to disable scheduled scans
3. **Webhook Disable**: Remove webhook from GitHub org settings to stop real-time detection
4. **Database Rollback**: Drop terraform operations and drift_events tables if needed
5. **Service Degradation**: System functions normally without provisioning or drift detection
6. **Manual Cleanup**: Scripts to clean up any terraform state if required

## Configuration

### Environment Variables
```bash
# Provisioning
PROVISIONING_ENABLED=true
TERRAFORM_WORKSPACE_DIR=/tmp/terraform-ops
TERRAFORM_TEMPLATE_DIR=/app/terraform/templates
TERRAFORM_MAX_CONCURRENT=3

# Drift Detection - Scheduled
DRIFT_DETECTION_ENABLED=true
DRIFT_SCAN_INTERVAL=1h
DRIFT_SCAN_PROVIDERS=github,google_workspace
DRIFT_ALERT_ENABLED=true

# Drift Detection - Webhooks
GITHUB_WEBHOOK_SECRET=your-webhook-secret
DRIFT_CORRELATION_WINDOW=5m

# Alerting
SLACK_WEBHOOK_URL=https://hooks.slack.com/services/...
ALERT_EMAIL_TO=security@company.com
```

## Success Criteria

✅ **Functional**:
- Access approval automatically triggers terraform provisioning
- All supported providers (GitHub, Google Workspace) work correctly
- Terraform failures don't break approval workflow
- Complete audit trail of all provisioning operations
- Gatekeeper provenance tracked via terraform outputs

✅ **Performance**:
- <2 minute average terraform operation time
- >95% success rate for terraform operations
- No blocking of approval workflow

✅ **Reliability**:
- Automatic retry of failed operations
- Graceful degradation when terraform unavailable
- Admin interface for manual intervention

✅ **Drift Detection**:
- Scheduled scans detect unauthorized access within configured interval (default: 1 hour)
- Webhook-based detection alerts within seconds of unauthorized change
- All drift events logged with full context (who, what, when, granted_by)
- Admin interface to review and remediate drift events
- No false positives for Gatekeeper-initiated changes (correlation window works)

This implementation provides automatic terraform resource provisioning while maintaining system reliability, audit compliance, and operational flexibility.

## Comparison with Background Job Approach

### Incremental Approach (This Plan)
**Pros:**
- ✅ Fast execution (~30 seconds per user)
- ✅ Isolated failures don't cascade
- ✅ Easy individual rollbacks
- ✅ Parallel user operations
- ✅ Small, manageable state files
- ✅ Better for debugging individual operations

**Cons:**
- ❌ More complex terraform template management
- ❌ More disk space usage (multiple workspaces)
- ❌ Need workspace cleanup processes

### Background Job Approach (Existing Plan)
**Pros:**
- ✅ Single terraform state management
- ✅ Batch operations can be more efficient
- ✅ Centralized worker pattern
- ✅ Less template complexity

**Cons:**
- ❌ Slower execution (minutes for full state)
- ❌ Failures can affect multiple users
- ❌ Complex rollbacks
- ❌ Sequential processing bottlenecks
- ❌ Large state files become unwieldy

### Recommendation
The **incremental approach** is better suited for user provisioning because:
1. User access grants are independent operations
2. Speed matters for user experience (<2 minutes vs 5-10 minutes)
3. Isolated failures provide better reliability
4. Easier to troubleshoot individual user issues