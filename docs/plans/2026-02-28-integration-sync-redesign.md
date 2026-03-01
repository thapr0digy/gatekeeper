# Integration Sync Redesign Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Replace the hardcoded Settings > Integrations page with a Terraform-driven sync health dashboard at `/admin/integrations/sync`, add a CI webhook for receiving terraform outputs, and surface sync status on the admin dashboard.

**Architecture:** The sync service gets a new `SyncFromOutputs` method that accepts pre-parsed terraform outputs directly (decoupling from the terraform binary). A webhook endpoint authenticates via shared secret and calls this method. The frontend moves from `/admin/workspace/sync` to `/admin/integrations/sync` with expanded multi-provider views. The Settings page integrations section is removed.

**Tech Stack:** Go (backend handlers/services), Next.js/TypeScript (frontend), existing PostgreSQL tables (`terraform_resources`, `terraform_sync_operations`)

---

### Task 1: Extract SyncFromOutputs from SyncFromTerraform

**Files:**
- Modify: `backend/internal/services/terraform_sync_service.go:79-148`
- Test: `backend/internal/services/terraform_sync_service_test.go`

**Step 1: Write the failing test**

Create `backend/internal/services/terraform_sync_service_test.go`:

```go
package services

import (
	"context"
	"testing"

	"github.com/yourorg/gatekeeper/internal/models"
)

// mockTerraformResourceRepo implements repositories.TerraformResourceRepository for testing.
type mockTerraformResourceRepo struct {
	resources []*models.TerraformResource
}

func (m *mockTerraformResourceRepo) Create(ctx context.Context, r *models.TerraformResource) error {
	m.resources = append(m.resources, r)
	return nil
}
func (m *mockTerraformResourceRepo) Update(ctx context.Context, r *models.TerraformResource) error {
	return nil
}
func (m *mockTerraformResourceRepo) GetAll(ctx context.Context) ([]*models.TerraformResource, error) {
	return m.resources, nil
}
func (m *mockTerraformResourceRepo) GetByProvider(ctx context.Context, provider string) ([]*models.TerraformResource, error) {
	var result []*models.TerraformResource
	for _, r := range m.resources {
		if r.Provider == provider {
			result = append(result, r)
		}
	}
	return result, nil
}
func (m *mockTerraformResourceRepo) GetByResourceType(ctx context.Context, provider, rt string) ([]*models.TerraformResource, error) {
	return nil, nil
}
func (m *mockTerraformResourceRepo) GetExistingResourcesByProvider(ctx context.Context, provider string) (map[string]*models.TerraformResource, error) {
	result := make(map[string]*models.TerraformResource)
	for _, r := range m.resources {
		if r.Provider == provider {
			result[r.TerraformKey] = r
		}
	}
	return result, nil
}
func (m *mockTerraformResourceRepo) Delete(ctx context.Context, id string) error { return nil }
func (m *mockTerraformResourceRepo) GetByTerraformKey(ctx context.Context, provider, key string) (*models.TerraformResource, error) {
	return nil, nil
}

// mockSyncOperationRepo implements repositories.TerraformSyncOperationRepository.
type mockSyncOperationRepo struct {
	operations []*models.TerraformSyncOperation
}

func (m *mockSyncOperationRepo) Create(ctx context.Context, op *models.TerraformSyncOperation) error {
	op.ID = "test-op-id"
	m.operations = append(m.operations, op)
	return nil
}
func (m *mockSyncOperationRepo) Update(ctx context.Context, op *models.TerraformSyncOperation) error {
	return nil
}
func (m *mockSyncOperationRepo) GetByID(ctx context.Context, id string) (*models.TerraformSyncOperation, error) {
	for _, op := range m.operations {
		if op.ID == id {
			return op, nil
		}
	}
	return nil, nil
}
func (m *mockSyncOperationRepo) List(ctx context.Context, limit int) ([]*models.TerraformSyncOperation, error) {
	return m.operations, nil
}
func (m *mockSyncOperationRepo) GetLatestByProvider(ctx context.Context, provider string) (*models.TerraformSyncOperation, error) {
	return nil, nil
}

func TestSyncFromOutputs_GitHubTeams(t *testing.T) {
	svc := NewTerraformSyncService(
		&mockTerraformResourceRepo{},
		&mockSyncOperationRepo{},
		nil, // roleRepo - not needed for this test
		nil, // applicationRepo
		nil, // auditRepo
		nil, // appGroupMappingRepo
		&TerraformSyncConfig{AutoCreateApps: false},
		nil,
	)

	outputs := map[string]any{
		"github_teams": map[string]any{
			"value": map[string]any{
				"dev-team": map[string]any{
					"id":            "12345",
					"name":          "dev-team",
					"description":   "Development Team",
					"external_id":   "12345",
					"terraform_key": "dev-team",
				},
			},
		},
	}

	result, err := svc.SyncFromOutputs(context.Background(), outputs, "webhook")
	if err != nil {
		t.Fatalf("SyncFromOutputs failed: %v", err)
	}

	if result == nil {
		t.Fatal("expected non-nil result")
	}

	if result.Operation == nil {
		t.Fatal("expected non-nil operation")
	}
}

func TestSyncFromOutputs_EmptyOutputs(t *testing.T) {
	svc := NewTerraformSyncService(
		&mockTerraformResourceRepo{},
		&mockSyncOperationRepo{},
		nil, nil, nil, nil,
		&TerraformSyncConfig{},
		nil,
	)

	result, err := svc.SyncFromOutputs(context.Background(), map[string]any{}, "webhook")
	if err != nil {
		t.Fatalf("SyncFromOutputs with empty outputs should not fail: %v", err)
	}

	if result.ResourcesCreated != 0 {
		t.Errorf("expected 0 resources created, got %d", result.ResourcesCreated)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `cd backend && go test ./internal/services/ -run TestSyncFromOutputs -v`
Expected: FAIL — `SyncFromOutputs` method does not exist

**Step 3: Implement SyncFromOutputs**

In `backend/internal/services/terraform_sync_service.go`, refactor `SyncFromTerraform` to delegate to a new `SyncFromOutputs` method:

```go
// SyncFromOutputs reconciles the given pre-parsed terraform outputs against the database.
// triggeredBy indicates the source: "manual", "scheduled", "webhook".
func (s *TerraformSyncService) SyncFromOutputs(ctx context.Context, outputs map[string]any, triggeredBy string) (*SyncResult, error) {
	s.logger.Info("Starting sync from outputs", "triggered_by", triggeredBy)

	result := &SyncResult{
		StartTime: time.Now(),
		Provider:  "all",
	}

	operation := &models.TerraformSyncOperation{
		OperationType: "sync_all",
		StartedAt:     result.StartTime,
		TriggeredBy:   triggeredBy,
	}

	if err := s.syncOperationRepo.Create(ctx, operation); err != nil {
		return nil, fmt.Errorf("failed to create sync operation: %w", err)
	}
	result.Operation = operation

	// Sync each provider
	if err := s.syncGitHub(ctx, outputs, result); err != nil {
		s.logger.Error("GitHub sync failed", "error", err)
		result.Errors = append(result.Errors, fmt.Sprintf("GitHub: %v", err))
	}

	if err := s.syncGoogleWorkspace(ctx, outputs, result); err != nil {
		s.logger.Error("Google Workspace sync failed", "error", err)
		result.Errors = append(result.Errors, fmt.Sprintf("Google Workspace: %v", err))
	}

	// Complete the operation
	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)

	operation.ResourcesCreated = result.ResourcesCreated
	operation.ResourcesUpdated = result.ResourcesUpdated
	operation.ResourcesDeleted = result.ResourcesDeleted
	operation.RolesCreated = result.RolesCreated
	operation.RolesUpdated = result.RolesUpdated

	if len(result.Errors) > 0 {
		operation.Fail(fmt.Errorf("sync completed with errors: %s", strings.Join(result.Errors, "; ")))
	} else {
		operation.Complete()
	}

	if err := s.syncOperationRepo.Update(ctx, operation); err != nil {
		s.logger.Error("Failed to update sync operation", "error", err)
	}

	s.logger.Info("Sync from outputs completed",
		"triggered_by", triggeredBy,
		"duration", result.Duration,
		"resources_created", result.ResourcesCreated,
		"resources_updated", result.ResourcesUpdated,
		"resources_deleted", result.ResourcesDeleted,
		"errors", len(result.Errors))

	return result, nil
}
```

Then update `SyncFromTerraform` to delegate:

```go
func (s *TerraformSyncService) SyncFromTerraform(ctx context.Context) (*SyncResult, error) {
	s.logger.Info("Starting terraform sync", "terraform_dir", s.config.TerraformDir)

	outputs, err := s.getTerraformOutputs(ctx)
	if err != nil {
		// Create a failed operation record
		operation := &models.TerraformSyncOperation{
			OperationType: "sync_all",
			StartedAt:     time.Now(),
			TriggeredBy:   "manual",
		}
		s.syncOperationRepo.Create(ctx, operation)
		operation.Fail(fmt.Errorf("failed to get terraform outputs: %w", err))
		s.syncOperationRepo.Update(ctx, operation)
		return nil, err
	}

	return s.SyncFromOutputs(ctx, outputs, "manual")
}
```

**Step 4: Run test to verify it passes**

Run: `cd backend && go test ./internal/services/ -run TestSyncFromOutputs -v`
Expected: PASS

**Step 5: Commit**

```bash
git add backend/internal/services/terraform_sync_service.go backend/internal/services/terraform_sync_service_test.go
git commit -m "refactor: extract SyncFromOutputs from SyncFromTerraform

Decouples output reconciliation from terraform binary execution so
the webhook can call SyncFromOutputs directly with pre-parsed outputs."
```

---

### Task 2: Add Webhook Secret to Config

**Files:**
- Modify: `backend/pkg/config/config.go:70-76`

**Step 1: Add the field and loading logic**

In `backend/pkg/config/config.go`, add to the Config struct after the Terraform fields:

```go
// Terraform Webhook
TerraformWebhookSecret string
```

In the `Load()` function, add the env var loading (find the section where other terraform vars are loaded):

```go
TerraformWebhookSecret: getEnv("TERRAFORM_WEBHOOK_SECRET", ""),
```

**Step 2: Verify compilation**

Run: `cd backend && go build ./cmd/server`
Expected: BUILD SUCCESS

**Step 3: Commit**

```bash
git add backend/pkg/config/config.go
git commit -m "feat: add TERRAFORM_WEBHOOK_SECRET config field"
```

---

### Task 3: Add Webhook Handler and Integration Status Endpoint

**Files:**
- Modify: `backend/internal/handlers/terraform_sync.go`
- Test: `backend/internal/handlers/terraform_sync_webhook_test.go`

**Step 1: Write failing tests**

Create `backend/internal/handlers/terraform_sync_webhook_test.go`:

```go
package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWebhookSync_MissingSecret(t *testing.T) {
	handler := &TerraformSyncHandler{
		webhookSecret: "test-secret-123",
	}

	body, _ := json.Marshal(map[string]any{"github_teams": map[string]any{}})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/integrations/sync/webhook", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	handler.WebhookSync(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}

func TestWebhookSync_WrongSecret(t *testing.T) {
	handler := &TerraformSyncHandler{
		webhookSecret: "test-secret-123",
	}

	body, _ := json.Marshal(map[string]any{"github_teams": map[string]any{}})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/integrations/sync/webhook", bytes.NewReader(body))
	req.Header.Set("X-Webhook-Secret", "wrong-secret")
	rec := httptest.NewRecorder()

	handler.WebhookSync(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", rec.Code)
	}
}

func TestWebhookSync_EmptySecretConfig(t *testing.T) {
	handler := &TerraformSyncHandler{
		webhookSecret: "",
	}

	body, _ := json.Marshal(map[string]any{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/integrations/sync/webhook", bytes.NewReader(body))
	req.Header.Set("X-Webhook-Secret", "anything")
	rec := httptest.NewRecorder()

	handler.WebhookSync(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("expected 403 when webhook secret not configured, got %d", rec.Code)
	}
}
```

**Step 2: Run tests to verify they fail**

Run: `cd backend && go test ./internal/handlers/ -run TestWebhookSync -v`
Expected: FAIL — `WebhookSync` method and `webhookSecret` field don't exist

**Step 3: Add webhookSecret field and WebhookSync handler**

In `backend/internal/handlers/terraform_sync.go`, add `webhookSecret` to the struct and update the constructor:

```go
type TerraformSyncHandler struct {
	syncService           *services.TerraformSyncService
	syncWorker            *services.TerraformSyncWorker
	syncOperationRepo     repositories.TerraformSyncOperationRepository
	terraformResourceRepo repositories.TerraformResourceRepository
	webhookSecret         string
	logger                *slog.Logger
}

func NewTerraformSyncHandler(
	syncService *services.TerraformSyncService,
	syncWorker *services.TerraformSyncWorker,
	syncOperationRepo repositories.TerraformSyncOperationRepository,
	terraformResourceRepo repositories.TerraformResourceRepository,
	webhookSecret string,
	logger *slog.Logger,
) *TerraformSyncHandler {
	if logger == nil {
		logger = slog.Default()
	}
	return &TerraformSyncHandler{
		syncService:           syncService,
		syncWorker:            syncWorker,
		syncOperationRepo:     syncOperationRepo,
		terraformResourceRepo: terraformResourceRepo,
		webhookSecret:         webhookSecret,
		logger:                logger,
	}
}
```

Add the webhook handler method:

```go
// WebhookSync receives terraform outputs from a CI pipeline and triggers sync.
// POST /api/v1/admin/integrations/sync/webhook
// Authenticated via X-Webhook-Secret header (not JWT).
func (h *TerraformSyncHandler) WebhookSync(w http.ResponseWriter, r *http.Request) {
	// Reject if webhook secret is not configured
	if h.webhookSecret == "" {
		response.Error(w, http.StatusForbidden, "Webhook not configured")
		return
	}

	// Validate webhook secret
	providedSecret := r.Header.Get("X-Webhook-Secret")
	if subtle.ConstantTimeCompare([]byte(providedSecret), []byte(h.webhookSecret)) != 1 {
		response.Error(w, http.StatusUnauthorized, "Invalid webhook secret")
		return
	}

	// Parse terraform outputs from request body
	var outputs map[string]any
	if err := json.NewDecoder(r.Body).Decode(&outputs); err != nil {
		response.BadRequest(w, fmt.Sprintf("Invalid JSON body: %v", err))
		return
	}

	h.logger.Info("Webhook terraform sync triggered",
		"remote_addr", r.RemoteAddr,
		"output_keys", getOutputKeys(outputs))

	result, err := h.syncService.SyncFromOutputs(r.Context(), outputs, "webhook")
	if err != nil {
		h.logger.Error("Webhook terraform sync failed", "error", err)
		response.InternalServerError(w, fmt.Sprintf("Sync failed: %v", err))
		return
	}

	responseData := map[string]any{
		"status":            "completed",
		"operation_id":      result.Operation.ID,
		"duration":          result.Duration.String(),
		"resources_created": result.ResourcesCreated,
		"resources_updated": result.ResourcesUpdated,
		"resources_deleted": result.ResourcesDeleted,
		"roles_created":     result.RolesCreated,
		"roles_updated":     result.RolesUpdated,
		"errors":            result.Errors,
	}

	response.JSON(w, http.StatusOK, responseData)
}

func getOutputKeys(outputs map[string]any) []string {
	keys := make([]string, 0, len(outputs))
	for k := range outputs {
		keys = append(keys, k)
	}
	return keys
}
```

Add `"crypto/subtle"` and `"encoding/json"` to the imports.

Add the integration status endpoint:

```go
// GetIntegrationStatus returns aggregated health status across all providers.
// GET /api/v1/admin/integrations/status
func (h *TerraformSyncHandler) GetIntegrationStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	resources, err := h.terraformResourceRepo.GetAll(ctx)
	if err != nil {
		h.logger.Error("Failed to get terraform resources", "error", err)
		response.InternalServerError(w, "Failed to get integration status")
		return
	}

	// Count resources per provider
	providerCounts := make(map[string]int)
	for _, r := range resources {
		providerCounts[r.Provider]++
	}

	// Get latest operation per provider
	integrations := make([]map[string]any, 0)

	providerLabels := map[string]string{
		"github":           "GitHub",
		"google_workspace": "Google Workspace",
	}

	for provider, count := range providerCounts {
		label := providerLabels[provider]
		if label == "" {
			label = provider
		}

		latestOp, _ := h.syncOperationRepo.GetLatestByProvider(ctx, provider)

		integration := map[string]any{
			"provider":       provider,
			"label":          label,
			"resource_count": count,
			"status":         "in_sync",
		}

		if latestOp != nil {
			integration["last_sync_at"] = latestOp.StartedAt.Format("2006-01-02T15:04:05Z07:00")
			if latestOp.Status == "failed" {
				integration["status"] = "error"
			}
		}

		integrations = append(integrations, integration)
	}

	// If no providers have resources, check if there are any operations at all
	if len(integrations) == 0 {
		integrations = []map[string]any{}
	}

	// Get latest overall operation
	operations, _ := h.syncOperationRepo.List(ctx, 1)
	var lastOperation map[string]any
	if len(operations) > 0 {
		op := operations[0]
		lastOperation = map[string]any{
			"id":          op.ID,
			"status":      op.Status,
			"started_at":  op.StartedAt.Format("2006-01-02T15:04:05Z07:00"),
			"triggered_by": op.TriggeredBy,
		}
	}

	response.JSON(w, http.StatusOK, map[string]any{
		"integrations":   integrations,
		"last_operation": lastOperation,
		"worker_running": h.syncWorker != nil && h.syncWorker.IsRunning(),
	})
}
```

**Step 4: Run tests to verify they pass**

Run: `cd backend && go test ./internal/handlers/ -run TestWebhookSync -v`
Expected: PASS

**Step 5: Verify full compilation**

Run: `cd backend && go build ./cmd/server`

Note: This will fail because `NewTerraformSyncHandler` signature changed (added `webhookSecret` param). Fix in next task.

**Step 6: Commit**

```bash
git add backend/internal/handlers/terraform_sync.go backend/internal/handlers/terraform_sync_webhook_test.go
git commit -m "feat: add webhook sync endpoint and integration status API

Webhook authenticates via X-Webhook-Secret header with constant-time
comparison. Integration status aggregates per-provider health from
existing terraform_resources table."
```

---

### Task 4: Add GetLatestByProvider to Sync Operation Repository

**Files:**
- Modify: `backend/internal/repositories/terraform_sync_operation.go` (or wherever this repo interface + impl lives)

**Step 1: Find and check the repository interface**

Run: `rg "TerraformSyncOperationRepository" backend/internal/repositories/ --files-with-matches` to find the file.

Check if `GetLatestByProvider` already exists. If not, add it to the interface and implementation:

```go
// In the interface:
GetLatestByProvider(ctx context.Context, provider string) (*models.TerraformSyncOperation, error)

// In the implementation:
func (r *terraformSyncOperationRepository) GetLatestByProvider(ctx context.Context, provider string) (*models.TerraformSyncOperation, error) {
	var op models.TerraformSyncOperation
	result := r.db.WithContext(ctx).
		Where("provider = ?", provider).
		Order("started_at DESC").
		First(&op)
	if result.Error != nil {
		return nil, result.Error
	}
	return &op, nil
}
```

Also check the `TerraformSyncOperation` model — if it lacks a `Provider` field, the `SyncFromOutputs` method needs to set it. Check `backend/internal/models/terraform_sync_operation.go`.

**Step 2: Verify compilation**

Run: `cd backend && go build ./cmd/server`

**Step 3: Commit**

```bash
git add backend/internal/repositories/
git commit -m "feat: add GetLatestByProvider to sync operation repository"
```

---

### Task 5: Wire Webhook Route and Update Handler Constructor in main.go

**Files:**
- Modify: `backend/cmd/server/main.go:323,450-455`

**Step 1: Update handler construction**

Change line 323 to pass the webhook secret:

```go
terraformSyncHandler := handlers.NewTerraformSyncHandler(
	terraformSyncService, terraformSyncWorker,
	terraformSyncOperationRepo, terraformResourceRepo,
	cfg.TerraformWebhookSecret, nil,
)
```

**Step 2: Add new routes and migrate old ones**

Replace the terraform sync routes block (lines 450-455) with:

```go
// Integration sync routes (admin only) - replaces /admin/terraform/*
mux.Handle("POST /api/v1/admin/integrations/sync", authMiddleware.ThenFunc(requireAdmin(terraformSyncHandler.TriggerSync)))
mux.Handle("GET /api/v1/admin/integrations/sync/status", authMiddleware.ThenFunc(requireAdmin(terraformSyncHandler.GetSyncStatus)))
mux.Handle("GET /api/v1/admin/integrations/resources", authMiddleware.ThenFunc(requireAdmin(terraformSyncHandler.ListResources)))
mux.Handle("GET /api/v1/admin/integrations/operations", authMiddleware.ThenFunc(requireAdmin(terraformSyncHandler.ListOperations)))
mux.Handle("GET /api/v1/admin/integrations/operations/{id}", authMiddleware.ThenFunc(requireAdmin(terraformSyncHandler.GetOperation)))
mux.Handle("GET /api/v1/admin/integrations/status", authMiddleware.ThenFunc(requireAdmin(terraformSyncHandler.GetIntegrationStatus)))

// Webhook endpoint — authenticated via shared secret, not JWT
mux.Handle("POST /api/v1/admin/integrations/sync/webhook", baseMiddleware.ThenFunc(terraformSyncHandler.WebhookSync))
```

Note: The webhook uses `baseMiddleware` (not `authMiddleware`) because it authenticates via the `X-Webhook-Secret` header, not JWT.

**Step 3: Verify compilation**

Run: `cd backend && go build ./cmd/server`
Expected: BUILD SUCCESS

**Step 4: Commit**

```bash
git add backend/cmd/server/main.go
git commit -m "feat: wire webhook route and migrate to /admin/integrations/ path

Webhook endpoint uses base middleware (shared secret auth, not JWT).
Old /admin/terraform/* routes replaced with /admin/integrations/*."
```

---

### Task 6: Frontend — Create Integration Sync Page

**Files:**
- Create: `frontend/src/app/admin/integrations/sync/page.tsx`
- Modify: `frontend/src/lib/api.ts` (add new API functions)
- Modify: `frontend/src/lib/types.ts` (add integration status types)

**Step 1: Add types**

In `frontend/src/lib/types.ts`, add:

```typescript
// Integration sync types
export interface IntegrationProvider {
  provider: string;
  label: string;
  status: "in_sync" | "drift" | "error" | "no_data";
  resource_count: number;
  last_sync_at?: string;
  drift_count?: number;
}

export interface IntegrationStatusResponse {
  integrations: IntegrationProvider[];
  last_operation?: {
    id: string;
    status: string;
    started_at: string;
    triggered_by: string;
  };
  worker_running: boolean;
}

export interface TerraformSyncOperation {
  id: string;
  operation_type: string;
  provider: string;
  status: string;
  started_at: string;
  completed_at?: string;
  duration?: string;
  resources_created: number;
  resources_updated: number;
  resources_deleted: number;
  roles_created: number;
  roles_updated: number;
  error_message?: string;
  triggered_by: string;
}
```

**Step 2: Add API functions**

In `frontend/src/lib/api.ts`, add:

```typescript
export async function getIntegrationStatus(): Promise<ApiResponse<IntegrationStatusResponse>> {
  return fetchApi<IntegrationStatusResponse>("/api/v1/admin/integrations/status");
}

export async function triggerIntegrationSync(): Promise<ApiResponse<Record<string, unknown>>> {
  return fetchApi<Record<string, unknown>>("/api/v1/admin/integrations/sync", {
    method: "POST",
  });
}

export async function getIntegrationOperations(limit = 20): Promise<ApiResponse<{ operations: TerraformSyncOperation[]; count: number }>> {
  return fetchApi<{ operations: TerraformSyncOperation[]; count: number }>(
    `/api/v1/admin/integrations/operations?limit=${limit}`
  );
}
```

**Step 3: Create the integration sync page**

Create `frontend/src/app/admin/integrations/sync/page.tsx`. This page should combine:

1. **Integration Health Cards** — from `getIntegrationStatus()`, one card per provider showing status badge, resource count, last sync time
2. **Workspace Sync Controls** — existing trigger buttons (Full Sync, Groups Only, Org Units Only) from the old sync page, using `triggerWorkspaceSync()`
3. **Terraform Sync Control** — trigger button using `triggerIntegrationSync()`
4. **Unified Sync History** — table showing both workspace sync history (`getWorkspaceSyncStatus`) and terraform operations (`getIntegrationOperations`) merged chronologically

The page should follow the existing patterns in `frontend/src/app/admin/workspace/sync/page.tsx` — use the same Card, Badge, Table, Dialog components. Include the `SyncStatusIndicator` component at the top.

Guard the page with admin check (redirect non-admins to `/dashboard`).

**Step 4: Verify the page compiles**

Run: `cd frontend && bun run build`
Expected: BUILD SUCCESS

**Step 5: Commit**

```bash
git add frontend/src/app/admin/integrations/sync/page.tsx frontend/src/lib/api.ts frontend/src/lib/types.ts
git commit -m "feat: add integration sync page at /admin/integrations/sync

Combined view of workspace sync and terraform sync with per-provider
health cards and unified operation history."
```

---

### Task 7: Frontend — Dashboard Widget for Integration Sync

**Files:**
- Modify: `frontend/src/app/dashboard/page.tsx`

**Step 1: Add admin integration sync card**

After the existing stat cards section, add an admin-only card that:

1. Calls `getIntegrationStatus()` on mount (only if `user.is_admin`)
2. Shows: integration count, overall status (all in sync / N with drift), last sync time
3. Links to `/admin/integrations/sync`

Add to the dashboard page (inside the component, after stat cards, conditionally rendered):

```tsx
{user?.is_admin && (
  <Card>
    <CardHeader className="pb-3">
      <div className="flex items-center justify-between">
        <CardTitle className="text-base">Integration Sync</CardTitle>
        <Link href="/admin/integrations/sync">
          <Button variant="ghost" size="sm">View</Button>
        </Link>
      </div>
    </CardHeader>
    <CardContent>
      {/* integrationStatus loaded from getIntegrationStatus() */}
      <p className="text-sm text-slate-500">
        {integrationStatus?.integrations.length ?? 0} integrations · {statusSummary}
      </p>
      {integrationStatus?.last_operation && (
        <p className="text-xs text-slate-400 mt-1">
          Last sync: {formatDistanceToNow(new Date(integrationStatus.last_operation.started_at), { addSuffix: true })}
        </p>
      )}
    </CardContent>
  </Card>
)}
```

**Step 2: Verify compilation**

Run: `cd frontend && bun run build`
Expected: BUILD SUCCESS

**Step 3: Commit**

```bash
git add frontend/src/app/dashboard/page.tsx
git commit -m "feat: add integration sync widget to admin dashboard

Shows integration count, sync status, and last sync time with
link to the full integration sync page."
```

---

### Task 8: Frontend — Remove Settings Integrations Section

**Files:**
- Modify: `frontend/src/app/admin/settings/page.tsx:126-163`

**Step 1: Remove the integrations section**

Remove lines 126-163 (the `<Separator />` and entire Integrations `<div>` containing Google Workspace Sync, GitHub Integration, and Rippling HRIS cards).

After removal, the page should only have: Authentication section → Separator → Platform section.

Also remove unused imports: `Globe`, `GitBranch`, `Users` from lucide-react (keep `RefreshCw`, `KeyRound`, `Shield`, `Settings`).

**Step 2: Verify compilation**

Run: `cd frontend && bun run build`
Expected: BUILD SUCCESS

**Step 3: Commit**

```bash
git add frontend/src/app/admin/settings/page.tsx
git commit -m "feat: remove integrations section from settings page

Integration status is now shown on /admin/integrations/sync instead
of hardcoded cards on the settings page."
```

---

### Task 9: Frontend — Update Sidebar Navigation

**Files:**
- Modify: `frontend/src/components/sidebar.tsx:57-62`

**Step 1: Update admin nav items**

Change the "Sync Status" entry:

```typescript
const adminNavItems: NavItem[] = [
  { label: "Workspace Groups", href: "/admin/workspace/groups", icon: Users },
  { label: "Org Structure", href: "/admin/workspace/org-units", icon: Network },
  { label: "Integration Sync", href: "/admin/integrations/sync", icon: RefreshCw },
  { label: "Group Scripts", href: "/admin/group-scripts", icon: Terminal },
  { label: "Settings", href: "/admin/settings", icon: Settings },
];
```

**Step 2: Verify compilation**

Run: `cd frontend && bun run build`
Expected: BUILD SUCCESS

**Step 3: Commit**

```bash
git add frontend/src/components/sidebar.tsx
git commit -m "feat: update sidebar nav to point to /admin/integrations/sync"
```

---

### Task 10: Delete Old Workspace Sync Page

**Files:**
- Delete: `frontend/src/app/admin/workspace/sync/page.tsx`

**Step 1: Verify nothing else imports from this path**

Run: `rg "admin/workspace/sync" frontend/src/ --files-with-matches` — should only show the file itself and possibly the sidebar (already updated in Task 9).

**Step 2: Delete the file**

```bash
rm frontend/src/app/admin/workspace/sync/page.tsx
```

**Step 3: Verify compilation**

Run: `cd frontend && bun run build`
Expected: BUILD SUCCESS

**Step 4: Commit**

```bash
git add -A frontend/src/app/admin/workspace/sync/
git commit -m "chore: delete old workspace sync page

Replaced by /admin/integrations/sync which covers all providers."
```

---

### Task 11: Update Documentation

**Files:**
- Modify: `CLAUDE.md` (route references, implementation status)
- Modify: `docs/api-endpoints.md` (new routes)

**Step 1: Update CLAUDE.md**

- Update the route references from `/admin/terraform/*` to `/admin/integrations/*`
- Add webhook endpoint to the list
- Update Implementation Status to mention the integration sync page
- Remove references to Settings > Integrations page

**Step 2: Update API endpoints doc**

Add the new routes:
- `POST /api/v1/admin/integrations/sync/webhook` — CI webhook (shared secret auth)
- `GET /api/v1/admin/integrations/status` — Integration health status

Update moved routes from `/admin/terraform/*` to `/admin/integrations/*`.

**Step 3: Commit**

```bash
git add CLAUDE.md docs/api-endpoints.md
git commit -m "docs: update API routes and status for integration sync redesign"
```

---

### Task 12: Final Verification

**Step 1: Run all backend tests**

Run: `cd backend && go test ./...`
Expected: ALL PASS

**Step 2: Run frontend build**

Run: `cd frontend && bun run build`
Expected: BUILD SUCCESS

**Step 3: Run frontend lint**

Run: `cd frontend && bun run lint`
Expected: PASS

**Step 4: Manual smoke test**

1. Start services: `docker compose up -d && cd backend && go run ./cmd/server` and `cd frontend && bun run dev`
2. Navigate to `/admin/integrations/sync` — should show integration health cards and sync history
3. Navigate to `/dashboard` as admin — should see integration sync widget
4. Navigate to `/admin/settings` — should NOT show integrations section
5. Check sidebar — should show "Integration Sync" linking to `/admin/integrations/sync`
6. Test webhook: `curl -X POST http://localhost:8080/api/v1/admin/integrations/sync/webhook -H "X-Webhook-Secret: <your-secret>" -H "Content-Type: application/json" -d '{}'`

**Step 5: Final commit if any fixes needed**

---

Plan complete and saved to `docs/plans/2026-02-28-integration-sync-redesign.md`. Two execution options:

**1. Subagent-Driven (this session)** — I dispatch a fresh subagent per task, review between tasks, fast iteration

**2. Parallel Session (separate)** — Open new session with executing-plans, batch execution with checkpoints

Which approach?
