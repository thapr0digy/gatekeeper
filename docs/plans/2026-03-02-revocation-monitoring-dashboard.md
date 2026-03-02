# Revocation Monitoring Dashboard Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Build a view-only admin dashboard at `/admin/revocations` showing revocation pipeline health and event history.

**Architecture:** Query existing `audit_logs` table filtered by `revocation.*` actions. A new service layer parses the JSON `metadata` field into structured responses. A NATS health check provides pipeline connectivity status. Frontend follows existing admin page patterns (summary cards + filterable table).

**Tech Stack:** Go (handler + service), PostgreSQL via GORM, NATS JetStream health check, Next.js + TypeScript + Tailwind + Shadcn/ui, Bun runtime.

---

### Task 1: Revocation Monitor Service (Backend)

**Files:**
- Create: `backend/internal/services/revocation_monitor_service.go`
- Reference: `backend/internal/repositories/audit_log_repository.go` (AuditLogRepository interface)
- Reference: `backend/internal/models/audit_log.go:64-68` (revocation action constants)
- Reference: `backend/internal/services/revocation_consumer.go:155-171` (failed metadata shape)
- Reference: `backend/internal/services/expiration_service.go:186-230` (queued/skipped metadata shapes)

**Step 1: Write the failing test**

Create `backend/internal/services/revocation_monitor_service_test.go`:

```go
package services

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// mockAuditLogRepo implements repositories.AuditLogRepository for testing.
type mockAuditLogRepo struct {
	logs []*models.AuditLog
}

func (m *mockAuditLogRepo) Create(_ context.Context, log *models.AuditLog) error {
	m.logs = append(m.logs, log)
	return nil
}

func (m *mockAuditLogRepo) GetByID(_ context.Context, id string) (*models.AuditLog, error) {
	for _, l := range m.logs {
		if l.ID == id {
			return l, nil
		}
	}
	return nil, nil
}

func (m *mockAuditLogRepo) List(_ context.Context, filter *repositories.AuditLogFilter, limit, offset int) ([]*models.AuditLog, int64, error) {
	var filtered []*models.AuditLog
	for _, l := range m.logs {
		if filter != nil && filter.Action != "" && l.Action != filter.Action {
			continue
		}
		if filter != nil && filter.ResourceType != "" && l.ResourceType != filter.ResourceType {
			continue
		}
		if filter != nil && filter.StartDate != nil && l.CreatedAt.Before(*filter.StartDate) {
			continue
		}
		if filter != nil && filter.EndDate != nil && l.CreatedAt.After(*filter.EndDate) {
			continue
		}
		filtered = append(filtered, l)
	}
	total := int64(len(filtered))
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	if offset > len(filtered) {
		return nil, total, nil
	}
	return filtered[offset:end], total, nil
}

func (m *mockAuditLogRepo) GetByUser(_ context.Context, _ string, _ int) ([]*models.AuditLog, error) {
	return nil, nil
}

func (m *mockAuditLogRepo) GetByResource(_ context.Context, _ models.ResourceType, _ string) ([]*models.AuditLog, error) {
	return nil, nil
}

func makeAuditLog(id string, action models.AuditAction, metadata map[string]any, createdAt time.Time) *models.AuditLog {
	data, _ := json.Marshal(metadata)
	return &models.AuditLog{
		ID:           id,
		Action:       action,
		ResourceType: models.ResourceTypeRevocationTask,
		Metadata:     data,
		CreatedAt:    createdAt,
	}
}

func TestGetSummary(t *testing.T) {
	now := time.Now()
	repo := &mockAuditLogRepo{
		logs: []*models.AuditLog{
			makeAuditLog("1", models.AuditActionRevocationCompleted, map[string]any{"user_email": "a@test.com"}, now),
			makeAuditLog("2", models.AuditActionRevocationCompleted, map[string]any{"user_email": "b@test.com"}, now.Add(-25*time.Hour)),
			makeAuditLog("3", models.AuditActionRevocationFailed, map[string]any{"user_email": "c@test.com", "error": "timeout"}, now),
			makeAuditLog("4", models.AuditActionRevocationQueued, map[string]any{"user_email": "d@test.com"}, now),
			makeAuditLog("5", models.AuditActionRevocationSkipped, map[string]any{"reason": "other roles"}, now.Add(-25*time.Hour)),
		},
	}

	svc := NewRevocationMonitorService(repo, nil)
	summary, err := svc.GetSummary(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if summary.TotalCompleted != 2 {
		t.Errorf("expected TotalCompleted=2, got %d", summary.TotalCompleted)
	}
	if summary.TotalFailed != 1 {
		t.Errorf("expected TotalFailed=1, got %d", summary.TotalFailed)
	}
	if summary.TotalQueued != 1 {
		t.Errorf("expected TotalQueued=1, got %d", summary.TotalQueued)
	}
	if summary.TotalSkipped != 1 {
		t.Errorf("expected TotalSkipped=1, got %d", summary.TotalSkipped)
	}
	if summary.CompletedLast24h != 1 {
		t.Errorf("expected CompletedLast24h=1, got %d", summary.CompletedLast24h)
	}
	if summary.FailedLast24h != 1 {
		t.Errorf("expected FailedLast24h=1, got %d", summary.FailedLast24h)
	}
}

func TestGetEvents_ParsesMetadata(t *testing.T) {
	now := time.Now()
	repo := &mockAuditLogRepo{
		logs: []*models.AuditLog{
			makeAuditLog("1", models.AuditActionRevocationFailed, map[string]any{
				"user_email":      "a@test.com",
				"application_id":  "app-1",
				"role_id":         "role-1",
				"error":           "Google API 503",
				"attempts":        3,
			}, now),
		},
	}

	svc := NewRevocationMonitorService(repo, nil)
	result, err := svc.GetEvents(context.Background(), &RevocationEventFilter{Status: "failed"}, 20, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Total != 1 {
		t.Fatalf("expected 1 event, got %d", result.Total)
	}

	event := result.Events[0]
	if event.UserEmail != "a@test.com" {
		t.Errorf("expected user_email=a@test.com, got %s", event.UserEmail)
	}
	if event.ApplicationID != "app-1" {
		t.Errorf("expected application_id=app-1, got %s", event.ApplicationID)
	}
	if event.Error != "Google API 503" {
		t.Errorf("expected error='Google API 503', got %s", event.Error)
	}
	if event.Attempts != 3 {
		t.Errorf("expected attempts=3, got %d", event.Attempts)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `cd backend && go test ./internal/services/ -run "TestGetSummary|TestGetEvents_ParsesMetadata" -v`
Expected: FAIL — `NewRevocationMonitorService` undefined

**Step 3: Write the service implementation**

Create `backend/internal/services/revocation_monitor_service.go`:

```go
package services

import (
	"context"
	"encoding/json"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

type RevocationSummary struct {
	TotalQueued      int  `json:"total_queued"`
	TotalCompleted   int  `json:"total_completed"`
	TotalFailed      int  `json:"total_failed"`
	TotalSkipped     int  `json:"total_skipped"`
	FailedLast24h    int  `json:"failed_last_24h"`
	CompletedLast24h int  `json:"completed_last_24h"`
	NatsConnected    bool `json:"nats_connected"`
}

type RevocationEventEntry struct {
	ID               string    `json:"id"`
	Action           string    `json:"action"`
	UserEmail        string    `json:"user_email,omitempty"`
	ApplicationID    string    `json:"application_id,omitempty"`
	ApplicationName  string    `json:"application_name,omitempty"`
	RoleID           string    `json:"role_id,omitempty"`
	GoogleGroupEmail string    `json:"google_group_email,omitempty"`
	Error            string    `json:"error,omitempty"`
	Reason           string    `json:"reason,omitempty"`
	Attempts         int       `json:"attempts,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

type RevocationEventResult struct {
	Events []RevocationEventEntry `json:"events"`
	Total  int                    `json:"total"`
}

type RevocationEventFilter struct {
	Status    string
	UserEmail string
	StartDate *time.Time
	EndDate   *time.Time
}

type RevocationMonitorService struct {
	auditLogRepo repositories.AuditLogRepository
	js           jetstream.JetStream
}

func NewRevocationMonitorService(auditLogRepo repositories.AuditLogRepository, js jetstream.JetStream) *RevocationMonitorService {
	return &RevocationMonitorService{
		auditLogRepo: auditLogRepo,
		js:           js,
	}
}

func (s *RevocationMonitorService) GetSummary(ctx context.Context) (*RevocationSummary, error) {
	actions := []models.AuditAction{
		models.AuditActionRevocationQueued,
		models.AuditActionRevocationCompleted,
		models.AuditActionRevocationFailed,
		models.AuditActionRevocationSkipped,
	}

	summary := &RevocationSummary{}
	now := time.Now()
	dayAgo := now.Add(-24 * time.Hour)

	for _, action := range actions {
		filter := &repositories.AuditLogFilter{
			Action:       action,
			ResourceType: models.ResourceTypeRevocationTask,
		}
		_, total, err := s.auditLogRepo.List(ctx, filter, 0, 0)
		if err != nil {
			return nil, err
		}

		filter24h := &repositories.AuditLogFilter{
			Action:       action,
			ResourceType: models.ResourceTypeRevocationTask,
			StartDate:    &dayAgo,
		}
		_, total24h, err := s.auditLogRepo.List(ctx, filter24h, 0, 0)
		if err != nil {
			return nil, err
		}

		switch action {
		case models.AuditActionRevocationQueued:
			summary.TotalQueued = int(total)
		case models.AuditActionRevocationCompleted:
			summary.TotalCompleted = int(total)
			summary.CompletedLast24h = int(total24h)
		case models.AuditActionRevocationFailed:
			summary.TotalFailed = int(total)
			summary.FailedLast24h = int(total24h)
		case models.AuditActionRevocationSkipped:
			summary.TotalSkipped = int(total)
		}
	}

	if s.js != nil {
		_, err := s.js.AccountInfo(ctx)
		summary.NatsConnected = err == nil
	}

	return summary, nil
}

func (s *RevocationMonitorService) GetEvents(ctx context.Context, eventFilter *RevocationEventFilter, limit, offset int) (*RevocationEventResult, error) {
	filter := &repositories.AuditLogFilter{
		ResourceType: models.ResourceTypeRevocationTask,
	}

	if eventFilter != nil {
		if eventFilter.Status != "" {
			filter.Action = models.AuditAction("revocation." + eventFilter.Status)
		}
		if eventFilter.StartDate != nil {
			filter.StartDate = eventFilter.StartDate
		}
		if eventFilter.EndDate != nil {
			filter.EndDate = eventFilter.EndDate
		}
	}

	logs, total, err := s.auditLogRepo.List(ctx, filter, limit, offset)
	if err != nil {
		return nil, err
	}

	events := make([]RevocationEventEntry, 0, len(logs))
	for _, l := range logs {
		entry := RevocationEventEntry{
			ID:        l.ID,
			Action:    string(l.Action),
			CreatedAt: l.CreatedAt,
		}
		parseRevocationMetadata(l.Metadata, &entry)

		// Filter by user_email in-memory if specified (audit_logs has no user_email column)
		if eventFilter != nil && eventFilter.UserEmail != "" && entry.UserEmail != eventFilter.UserEmail {
			continue
		}

		events = append(events, entry)
	}

	return &RevocationEventResult{
		Events: events,
		Total:  int(total),
	}, nil
}

func (s *RevocationMonitorService) GetEventByID(ctx context.Context, id string) (*RevocationEventEntry, error) {
	log, err := s.auditLogRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if log == nil {
		return nil, nil
	}

	entry := &RevocationEventEntry{
		ID:        log.ID,
		Action:    string(log.Action),
		CreatedAt: log.CreatedAt,
	}
	parseRevocationMetadata(log.Metadata, entry)
	return entry, nil
}

func parseRevocationMetadata(raw json.RawMessage, entry *RevocationEventEntry) {
	if raw == nil {
		return
	}
	var meta map[string]any
	if err := json.Unmarshal(raw, &meta); err != nil {
		return
	}
	if v, ok := meta["user_email"].(string); ok {
		entry.UserEmail = v
	}
	if v, ok := meta["application_id"].(string); ok {
		entry.ApplicationID = v
	}
	if v, ok := meta["application_name"].(string); ok {
		entry.ApplicationName = v
	}
	if v, ok := meta["role_id"].(string); ok {
		entry.RoleID = v
	}
	if v, ok := meta["google_group_email"].(string); ok {
		entry.GoogleGroupEmail = v
	}
	if v, ok := meta["error"].(string); ok {
		entry.Error = v
	}
	if v, ok := meta["reason"].(string); ok {
		entry.Reason = v
	}
	if v, ok := meta["attempts"].(float64); ok {
		entry.Attempts = int(v)
	}
}
```

**Step 4: Run tests to verify they pass**

Run: `cd backend && go test ./internal/services/ -run "TestGetSummary|TestGetEvents_ParsesMetadata" -v`
Expected: PASS

**Step 5: Commit**

```bash
git add backend/internal/services/revocation_monitor_service.go backend/internal/services/revocation_monitor_service_test.go
git commit -m "feat: add revocation monitor service with metadata parsing"
```

---

### Task 2: Revocation Handler (Backend)

**Files:**
- Create: `backend/internal/handlers/revocation_handler.go`
- Create: `backend/internal/handlers/revocation_handler_test.go`
- Reference: `backend/internal/handlers/audit_logs.go` (pattern for parsing query params, pagination)
- Reference: `backend/pkg/response/response.go` (response helpers)
- Reference: `backend/internal/middleware/auth.go:111` (RequireAdminWithWorkspace)

**Step 1: Write the failing test**

Create `backend/internal/handlers/revocation_handler_test.go`:

```go
package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yourorg/gatekeeper/internal/services"
	"github.com/yourorg/gatekeeper/pkg/response"
)

type stubRevocationMonitor struct {
	summary *services.RevocationSummary
	events  *services.RevocationEventResult
	event   *services.RevocationEventEntry
}

func (s *stubRevocationMonitor) GetSummary(_ context.Context) (*services.RevocationSummary, error) {
	return s.summary, nil
}

func (s *stubRevocationMonitor) GetEvents(_ context.Context, _ *services.RevocationEventFilter, _, _ int) (*services.RevocationEventResult, error) {
	return s.events, nil
}

func (s *stubRevocationMonitor) GetEventByID(_ context.Context, _ string) (*services.RevocationEventEntry, error) {
	return s.event, nil
}

func TestRevocationHandler_GetSummary(t *testing.T) {
	stub := &stubRevocationMonitor{
		summary: &services.RevocationSummary{
			TotalCompleted:   10,
			TotalFailed:      2,
			TotalQueued:      5,
			TotalSkipped:     3,
			FailedLast24h:    1,
			CompletedLast24h: 4,
			NatsConnected:    true,
		},
	}
	handler := NewRevocationHandler(stub)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/revocations/summary", nil)
	rr := httptest.NewRecorder()

	handler.GetSummary(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	var resp response.APIResponse
	json.NewDecoder(rr.Body).Decode(&resp)
	if !resp.Success {
		t.Fatal("expected success=true")
	}
}

func TestRevocationHandler_GetEvents(t *testing.T) {
	stub := &stubRevocationMonitor{
		events: &services.RevocationEventResult{
			Events: []services.RevocationEventEntry{
				{ID: "1", Action: "revocation.failed", UserEmail: "a@test.com", CreatedAt: time.Now()},
			},
			Total: 1,
		},
	}
	handler := NewRevocationHandler(stub)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/admin/revocations/events?status=failed&page=1&per_page=20", nil)
	rr := httptest.NewRecorder()

	handler.GetEvents(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
}
```

**Step 2: Run test to verify it fails**

Run: `cd backend && go test ./internal/handlers/ -run "TestRevocationHandler" -v`
Expected: FAIL — `NewRevocationHandler` undefined

**Step 3: Write the handler implementation**

Create `backend/internal/handlers/revocation_handler.go`:

```go
package handlers

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/yourorg/gatekeeper/internal/services"
	"github.com/yourorg/gatekeeper/pkg/response"
)

type RevocationMonitor interface {
	GetSummary(ctx context.Context) (*services.RevocationSummary, error)
	GetEvents(ctx context.Context, filter *services.RevocationEventFilter, limit, offset int) (*services.RevocationEventResult, error)
	GetEventByID(ctx context.Context, id string) (*services.RevocationEventEntry, error)
}

type RevocationHandler struct {
	monitor RevocationMonitor
}

func NewRevocationHandler(monitor RevocationMonitor) *RevocationHandler {
	return &RevocationHandler{monitor: monitor}
}

func (h *RevocationHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.monitor.GetSummary(r.Context())
	if err != nil {
		response.InternalServerError(w, "failed to get revocation summary")
		return
	}
	response.Success(w, summary)
}

func (h *RevocationHandler) GetEvents(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	page, _ := strconv.Atoi(query.Get("page"))
	perPage, _ := strconv.Atoi(query.Get("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}
	offset := (page - 1) * perPage

	filter := &services.RevocationEventFilter{
		Status:    query.Get("status"),
		UserEmail: query.Get("user_email"),
	}
	if v := query.Get("start_date"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filter.StartDate = &t
		}
	}
	if v := query.Get("end_date"); v != "" {
		if t, err := time.Parse(time.RFC3339, v); err == nil {
			filter.EndDate = &t
		}
	}

	result, err := h.monitor.GetEvents(r.Context(), filter, perPage, offset)
	if err != nil {
		response.InternalServerError(w, "failed to get revocation events")
		return
	}

	totalPages := (result.Total + perPage - 1) / perPage
	response.SuccessWithMeta(w, result.Events, &response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      result.Total,
		TotalPages: totalPages,
	})
}

func (h *RevocationHandler) GetEvent(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "missing event id")
		return
	}

	event, err := h.monitor.GetEventByID(r.Context(), id)
	if err != nil {
		response.InternalServerError(w, "failed to get revocation event")
		return
	}
	if event == nil {
		response.NotFound(w, "revocation event not found")
		return
	}
	response.Success(w, event)
}
```

**Step 4: Run tests to verify they pass**

Run: `cd backend && go test ./internal/handlers/ -run "TestRevocationHandler" -v`
Expected: PASS

**Step 5: Commit**

```bash
git add backend/internal/handlers/revocation_handler.go backend/internal/handlers/revocation_handler_test.go
git commit -m "feat: add revocation monitoring handler with summary and events endpoints"
```

---

### Task 3: Wire Routes in main.go (Backend)

**Files:**
- Modify: `backend/cmd/server/main.go:178-220` (NATS section — capture `js` variable)
- Modify: `backend/cmd/server/main.go:322-324` (handler initialization section)
- Modify: `backend/cmd/server/main.go:450-456` (integration routes section — add revocation routes after)

**Step 1: Capture the JetStream variable at wider scope**

In `main.go`, declare `var js jetstream.JetStream` before the NATS block (around line 178) so it's available later when creating the monitor service. The existing `js` is currently scoped inside the `if cfg.NatsURL != ""` block.

Add before line 178:
```go
var jsConn jetstream.JetStream
```

Inside the NATS block (line 185), after `js, err := jetstream.New(nc)`, add:
```go
jsConn = js
```

**Step 2: Initialize handler and register routes**

After the existing handler initialization section (around line 324), add:

```go
// Revocation monitoring handler
revocationMonitorSvc := services.NewRevocationMonitorService(auditLogRepo, jsConn)
revocationHandler := handlers.NewRevocationHandler(revocationMonitorSvc)
```

After the integration sync routes section (around line 459), add:

```go
// Revocation monitoring routes (admin only)
mux.Handle("GET /api/v1/admin/revocations/summary", authMiddleware.ThenFunc(requireAdmin(revocationHandler.GetSummary)))
mux.Handle("GET /api/v1/admin/revocations/events", authMiddleware.ThenFunc(requireAdmin(revocationHandler.GetEvents)))
mux.Handle("GET /api/v1/admin/revocations/events/{id}", authMiddleware.ThenFunc(requireAdmin(revocationHandler.GetEvent)))
```

**Step 3: Verify compilation**

Run: `cd backend && go build ./cmd/server`
Expected: Build succeeds with no errors

**Step 4: Commit**

```bash
git add backend/cmd/server/main.go
git commit -m "feat: wire revocation monitoring routes in main.go"
```

---

### Task 4: Frontend Types and API Client

**Files:**
- Modify: `frontend/src/lib/types.ts:400` (append new types at end of file)
- Modify: `frontend/src/lib/api.ts:459` (append new API functions at end of file)

**Step 1: Add TypeScript types**

Append to `frontend/src/lib/types.ts`:

```typescript
// Revocation monitoring types
export interface RevocationSummary {
  total_queued: number;
  total_completed: number;
  total_failed: number;
  total_skipped: number;
  failed_last_24h: number;
  completed_last_24h: number;
  nats_connected: boolean;
}

export interface RevocationEventEntry {
  id: string;
  action: string;
  user_email?: string;
  application_id?: string;
  application_name?: string;
  role_id?: string;
  google_group_email?: string;
  error?: string;
  reason?: string;
  attempts?: number;
  created_at: string;
}
```

**Step 2: Add API functions**

Append to `frontend/src/lib/api.ts`:

```typescript
// Revocation monitoring
export async function getRevocationSummary(): Promise<ApiResponse<RevocationSummary>> {
  return fetchApi<RevocationSummary>("/v1/admin/revocations/summary");
}

export async function getRevocationEvents(params?: {
  status?: string;
  user_email?: string;
  start_date?: string;
  end_date?: string;
  page?: number;
  per_page?: number;
}): Promise<ApiResponse<RevocationEventEntry[]>> {
  const searchParams = new URLSearchParams();
  if (params?.status) searchParams.set("status", params.status);
  if (params?.user_email) searchParams.set("user_email", params.user_email);
  if (params?.start_date) searchParams.set("start_date", params.start_date);
  if (params?.end_date) searchParams.set("end_date", params.end_date);
  if (params?.page) searchParams.set("page", String(params.page));
  if (params?.per_page) searchParams.set("per_page", String(params.per_page));
  const qs = searchParams.toString();
  return fetchApi<RevocationEventEntry[]>(`/v1/admin/revocations/events${qs ? `?${qs}` : ""}`);
}
```

Add the import for the new types in `api.ts` where other types are imported from `./types`.

**Step 3: Verify build**

Run: `cd frontend && bun run build`
Expected: Build succeeds (types are used only by the page created in next task)

**Step 4: Commit**

```bash
git add frontend/src/lib/types.ts frontend/src/lib/api.ts
git commit -m "feat: add revocation monitoring types and API client functions"
```

---

### Task 5: Sidebar Navigation Entry

**Files:**
- Modify: `frontend/src/components/sidebar.tsx:5-20` (imports — add `ShieldAlert`)
- Modify: `frontend/src/components/sidebar.tsx:57-63` (adminNavItems — add entry)

**Step 1: Add import**

Add `ShieldAlert` to the lucide-react import list (line 5-20).

**Step 2: Add nav item**

Insert the Revocations entry into `adminNavItems` between "Integration Sync" and "Group Scripts" (line 61):

```typescript
const adminNavItems: NavItem[] = [
  { label: "Workspace Groups", href: "/admin/workspace/groups", icon: Users },
  { label: "Org Structure", href: "/admin/workspace/org-units", icon: Network },
  { label: "Integration Sync", href: "/admin/integrations/sync", icon: RefreshCw },
  { label: "Revocations", href: "/admin/revocations", icon: ShieldAlert },
  { label: "Group Scripts", href: "/admin/group-scripts", icon: Terminal },
  { label: "Settings", href: "/admin/settings", icon: Settings },
];
```

**Step 3: Verify build**

Run: `cd frontend && bun run build`
Expected: Build succeeds

**Step 4: Commit**

```bash
git add frontend/src/components/sidebar.tsx
git commit -m "feat: add revocations entry to admin sidebar navigation"
```

---

### Task 6: Revocation Monitoring Dashboard Page (Frontend)

**Files:**
- Create: `frontend/src/app/admin/revocations/page.tsx`
- Reference: `frontend/src/app/admin/integrations/sync/page.tsx` (admin page pattern, badges, skeleton, auto-refresh)
- Reference: `frontend/src/app/audit/page.tsx` (filter bar pattern, action badges)

**Step 1: Create the dashboard page**

Create `frontend/src/app/admin/revocations/page.tsx`:

```tsx
"use client";

import { useState, useEffect, useCallback } from "react";
import { useRouter } from "next/navigation";
import {
  CheckCircle2,
  XCircle,
  Clock,
  SkipForward,
  Loader2,
  RefreshCw,
} from "lucide-react";
import { formatDistanceToNow } from "date-fns";
import { ProtectedLayout } from "@/components/protected-layout";
import { useAuth } from "@/lib/auth-context";
import { getRevocationSummary, getRevocationEvents } from "@/lib/api";
import type { RevocationSummary, RevocationEventEntry } from "@/lib/types";
import {
  Card,
  CardContent,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Table,
  TableHeader,
  TableBody,
  TableRow,
  TableHead,
  TableCell,
} from "@/components/ui/table";

const STATUS_OPTIONS = [
  { value: "all", label: "All Statuses" },
  { value: "completed", label: "Completed" },
  { value: "failed", label: "Failed" },
  { value: "queued", label: "Queued" },
  { value: "skipped", label: "Skipped" },
];

function statusBadgeClass(action: string): string {
  if (action.includes("completed"))
    return "bg-green-100 text-green-800 border-transparent hover:bg-green-100";
  if (action.includes("failed"))
    return "bg-red-100 text-red-800 border-transparent hover:bg-red-100";
  if (action.includes("queued"))
    return "bg-blue-100 text-blue-800 border-transparent hover:bg-blue-100";
  if (action.includes("skipped"))
    return "bg-slate-100 text-slate-800 border-transparent hover:bg-slate-100";
  return "";
}

function statusLabel(action: string): string {
  return action.replace("revocation.", "");
}

function formatTime(dateStr?: string): string {
  if (!dateStr) return "—";
  try {
    return formatDistanceToNow(new Date(dateStr), { addSuffix: true });
  } catch {
    return dateStr;
  }
}

function SummarySkeleton() {
  return (
    <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
      {[...Array(4)].map((_, i) => (
        <Card key={i}>
          <CardContent className="pt-6">
            <Skeleton className="h-8 w-16 mb-2" />
            <Skeleton className="h-4 w-24" />
          </CardContent>
        </Card>
      ))}
    </div>
  );
}

function TableSkeleton() {
  return (
    <div className="space-y-3">
      {[...Array(5)].map((_, i) => (
        <Skeleton key={i} className="h-12 w-full" />
      ))}
    </div>
  );
}

export default function RevocationMonitoringPage() {
  const { user } = useAuth();
  const router = useRouter();

  const [summary, setSummary] = useState<RevocationSummary | null>(null);
  const [events, setEvents] = useState<RevocationEventEntry[]>([]);
  const [totalEvents, setTotalEvents] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Filters
  const [statusFilter, setStatusFilter] = useState("all");
  const [userEmailFilter, setUserEmailFilter] = useState("");
  const [startDate, setStartDate] = useState("");
  const [endDate, setEndDate] = useState("");
  const [page, setPage] = useState(1);
  const perPage = 20;

  // Applied filters (only update on Apply click)
  const [appliedFilters, setAppliedFilters] = useState<{
    status: string;
    user_email: string;
    start_date: string;
    end_date: string;
  }>({ status: "all", user_email: "", start_date: "", end_date: "" });

  const fetchData = useCallback(async () => {
    const [summaryRes, eventsRes] = await Promise.all([
      getRevocationSummary(),
      getRevocationEvents({
        status: appliedFilters.status === "all" ? undefined : appliedFilters.status,
        user_email: appliedFilters.user_email || undefined,
        start_date: appliedFilters.start_date
          ? new Date(appliedFilters.start_date).toISOString()
          : undefined,
        end_date: appliedFilters.end_date
          ? new Date(appliedFilters.end_date + "T23:59:59").toISOString()
          : undefined,
        page,
        per_page: perPage,
      }),
    ]);

    if (summaryRes.data) setSummary(summaryRes.data);
    if (eventsRes.data) setEvents(eventsRes.data);
    if (eventsRes.error) setError(eventsRes.error);
    else setError(null);

    setLoading(false);
  }, [appliedFilters, page]);

  useEffect(() => {
    if (user && !user.is_admin) {
      router.push("/dashboard");
    }
  }, [user, router]);

  useEffect(() => {
    if (!user?.is_admin) return;
    fetchData();
  }, [user, fetchData]);

  // Auto-refresh every 30 seconds
  useEffect(() => {
    if (!user?.is_admin) return;
    const interval = setInterval(fetchData, 30000);
    return () => clearInterval(interval);
  }, [user, fetchData]);

  const handleApplyFilters = () => {
    setPage(1);
    setAppliedFilters({
      status: statusFilter,
      user_email: userEmailFilter,
      start_date: startDate,
      end_date: endDate,
    });
  };

  const handleClearFilters = () => {
    setStatusFilter("all");
    setUserEmailFilter("");
    setStartDate("");
    setEndDate("");
    setPage(1);
    setAppliedFilters({ status: "all", user_email: "", start_date: "", end_date: "" });
  };

  if (!user?.is_admin) return null;

  const totalPages = Math.ceil(totalEvents / perPage);

  return (
    <ProtectedLayout>
      <div className="space-y-8">
        {/* Header */}
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-2xl font-semibold tracking-tight text-slate-900">
              Revocation Monitoring
            </h1>
            <p className="text-sm text-slate-500 mt-1">
              Monitor access revocation pipeline status and events
            </p>
          </div>
          <div className="flex items-center gap-3">
            {summary && (
              <div className="flex items-center gap-2 text-sm">
                <span
                  className={`h-2.5 w-2.5 rounded-full ${
                    summary.nats_connected ? "bg-green-500" : "bg-red-500"
                  }`}
                />
                <span className="text-slate-500">
                  NATS {summary.nats_connected ? "Connected" : "Disconnected"}
                </span>
              </div>
            )}
            <Button
              variant="outline"
              size="sm"
              onClick={fetchData}
              disabled={loading}
            >
              {loading ? (
                <Loader2 className="h-4 w-4 mr-2 animate-spin" />
              ) : (
                <RefreshCw className="h-4 w-4 mr-2" />
              )}
              Refresh
            </Button>
          </div>
        </div>

        {error && (
          <div className="bg-red-50 border border-red-200 rounded-lg p-4 text-sm text-red-700">
            {error}
          </div>
        )}

        {/* Summary Cards */}
        {loading && !summary ? (
          <SummarySkeleton />
        ) : summary ? (
          <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
            <Card>
              <CardContent className="pt-6">
                <div className="flex items-start justify-between">
                  <div>
                    <p className="text-3xl font-semibold text-green-700">
                      {summary.total_completed}
                    </p>
                    <p className="text-sm text-slate-500 mt-1">Completed</p>
                    <p className="text-xs text-slate-400 mt-1">
                      {summary.completed_last_24h} in last 24h
                    </p>
                  </div>
                  <CheckCircle2 className="h-8 w-8 text-green-300" />
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardContent className="pt-6">
                <div className="flex items-start justify-between">
                  <div>
                    <p className="text-3xl font-semibold text-red-700">
                      {summary.total_failed}
                    </p>
                    <p className="text-sm text-slate-500 mt-1">Failed</p>
                    <p className="text-xs text-slate-400 mt-1">
                      {summary.failed_last_24h} in last 24h
                    </p>
                  </div>
                  <XCircle className="h-8 w-8 text-red-300" />
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardContent className="pt-6">
                <div className="flex items-start justify-between">
                  <div>
                    <p className="text-3xl font-semibold text-blue-700">
                      {summary.total_queued}
                    </p>
                    <p className="text-sm text-slate-500 mt-1">Queued</p>
                  </div>
                  <Clock className="h-8 w-8 text-blue-300" />
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardContent className="pt-6">
                <div className="flex items-start justify-between">
                  <div>
                    <p className="text-3xl font-semibold text-slate-700">
                      {summary.total_skipped}
                    </p>
                    <p className="text-sm text-slate-500 mt-1">Skipped</p>
                  </div>
                  <SkipForward className="h-8 w-8 text-slate-300" />
                </div>
              </CardContent>
            </Card>
          </div>
        ) : null}

        {/* Filter Bar */}
        <Card>
          <CardContent className="p-4">
            <div className="flex flex-wrap items-end gap-4">
              <div className="w-40">
                <label className="text-xs font-medium text-slate-500 mb-1 block">
                  Status
                </label>
                <Select value={statusFilter} onValueChange={setStatusFilter}>
                  <SelectTrigger>
                    <SelectValue />
                  </SelectTrigger>
                  <SelectContent>
                    {STATUS_OPTIONS.map((opt) => (
                      <SelectItem key={opt.value} value={opt.value}>
                        {opt.label}
                      </SelectItem>
                    ))}
                  </SelectContent>
                </Select>
              </div>

              <div className="w-56">
                <label className="text-xs font-medium text-slate-500 mb-1 block">
                  User Email
                </label>
                <Input
                  placeholder="Filter by email..."
                  value={userEmailFilter}
                  onChange={(e) => setUserEmailFilter(e.target.value)}
                />
              </div>

              <div className="w-40">
                <label className="text-xs font-medium text-slate-500 mb-1 block">
                  Start Date
                </label>
                <Input
                  type="date"
                  value={startDate}
                  onChange={(e) => setStartDate(e.target.value)}
                />
              </div>

              <div className="w-40">
                <label className="text-xs font-medium text-slate-500 mb-1 block">
                  End Date
                </label>
                <Input
                  type="date"
                  value={endDate}
                  onChange={(e) => setEndDate(e.target.value)}
                />
              </div>

              <div className="flex gap-2 ml-auto">
                <Button size="sm" onClick={handleApplyFilters}>
                  Apply
                </Button>
                <Button
                  size="sm"
                  variant="outline"
                  onClick={handleClearFilters}
                >
                  Clear
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* Events Table */}
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Revocation Events</CardTitle>
          </CardHeader>
          <CardContent>
            {loading && events.length === 0 ? (
              <TableSkeleton />
            ) : events.length === 0 ? (
              <p className="text-sm text-slate-500 text-center py-8">
                No revocation events found.
              </p>
            ) : (
              <>
                <Table>
                  <TableHeader>
                    <TableRow>
                      <TableHead className="w-28">Status</TableHead>
                      <TableHead>User</TableHead>
                      <TableHead>Application</TableHead>
                      <TableHead>Details</TableHead>
                      <TableHead className="w-36">Time</TableHead>
                    </TableRow>
                  </TableHeader>
                  <TableBody>
                    {events.map((event) => (
                      <TableRow key={event.id}>
                        <TableCell>
                          <Badge
                            variant="outline"
                            className={statusBadgeClass(event.action)}
                          >
                            {statusLabel(event.action)}
                          </Badge>
                        </TableCell>
                        <TableCell className="text-sm">
                          {event.user_email || "—"}
                        </TableCell>
                        <TableCell className="text-sm">
                          {event.application_name || event.application_id || "—"}
                        </TableCell>
                        <TableCell className="text-sm text-slate-600">
                          {event.error ? (
                            <span className="text-red-600">
                              {event.error}
                              {event.attempts ? ` (${event.attempts} attempts)` : ""}
                            </span>
                          ) : event.reason ? (
                            <span className="text-slate-500">{event.reason}</span>
                          ) : event.google_group_email ? (
                            <span>Group: {event.google_group_email}</span>
                          ) : (
                            "—"
                          )}
                        </TableCell>
                        <TableCell className="text-sm text-slate-500">
                          {formatTime(event.created_at)}
                        </TableCell>
                      </TableRow>
                    ))}
                  </TableBody>
                </Table>

                {/* Pagination */}
                {totalPages > 1 && (
                  <div className="flex items-center justify-between mt-4">
                    <p className="text-sm text-slate-500">
                      Page {page} of {totalPages} ({totalEvents} total)
                    </p>
                    <div className="flex gap-2">
                      <Button
                        size="sm"
                        variant="outline"
                        disabled={page <= 1}
                        onClick={() => setPage((p) => p - 1)}
                      >
                        Previous
                      </Button>
                      <Button
                        size="sm"
                        variant="outline"
                        disabled={page >= totalPages}
                        onClick={() => setPage((p) => p + 1)}
                      >
                        Next
                      </Button>
                    </div>
                  </div>
                )}
              </>
            )}
          </CardContent>
        </Card>
      </div>
    </ProtectedLayout>
  );
}
```

**Step 2: Verify build**

Run: `cd frontend && bun run build`
Expected: Build succeeds

**Step 3: Verify lint**

Run: `cd frontend && bun run lint`
Expected: No errors

**Step 4: Commit**

```bash
git add frontend/src/app/admin/revocations/page.tsx
git commit -m "feat: add revocation monitoring dashboard page"
```

---

### Task 7: Update Documentation

**Files:**
- Modify: `CLAUDE.md` — update Implementation Status section
- Modify: `docs/api-endpoints.md` — add new revocation monitoring endpoints

**Step 1: Update CLAUDE.md**

In the Implementation Status "Completed & Active" section, add item 24:

```
24. **Revocation Monitoring Dashboard**: Admin-only view at `/admin/revocations` with pipeline health summary (completed/failed/queued/skipped counts, NATS connectivity), filterable event history table, and 30-second auto-refresh
```

Renumber the existing "Planned" items (24 → 25, 25 → 26).

**Step 2: Update docs/api-endpoints.md**

Add a new section for the revocation monitoring endpoints:

```markdown
### Revocation Monitoring (Admin Only)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/admin/revocations/summary` | Aggregated revocation counts and NATS health |
| GET | `/api/v1/admin/revocations/events` | Paginated revocation event list with filters |
| GET | `/api/v1/admin/revocations/events/:id` | Single revocation event detail |

**Query parameters for GET /events:**
- `status` — Filter by status: `completed`, `failed`, `queued`, `skipped`
- `user_email` — Filter by user email address
- `start_date` — Filter events after this date (RFC3339)
- `end_date` — Filter events before this date (RFC3339)
- `page` — Page number (default: 1)
- `per_page` — Results per page (default: 20, max: 100)
```

**Step 3: Commit**

```bash
git add CLAUDE.md docs/api-endpoints.md
git commit -m "docs: add revocation monitoring dashboard to implementation status and API reference"
```

---

### Task 8: End-to-End Verification

**Step 1: Run all backend tests**

Run: `cd backend && go test ./... -v`
Expected: All tests pass, including new revocation monitor tests

**Step 2: Verify frontend build**

Run: `cd frontend && bun run build`
Expected: Build succeeds with no errors

**Step 3: Verify lint**

Run: `cd frontend && bun run lint`
Expected: No lint errors

**Step 4: Manual smoke test (if servers are running)**

1. Start backend: `cd backend && go run ./cmd/server`
2. Start frontend: `cd frontend && bun run dev`
3. Navigate to `/admin/revocations` as an admin user
4. Verify summary cards render (may show zeros if no revocation events exist)
5. Verify filter bar and empty table state render correctly
6. Check sidebar shows "Revocations" link in admin section
