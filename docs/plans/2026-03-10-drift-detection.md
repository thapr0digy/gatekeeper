# GitHub Drift Detection Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Detect membership drift between GitHub teams and their mapped Google Workspace groups, surfaced on an admin dashboard with remediation actions.

**Architecture:** Background scan (every 30 min) iterates ApplicationGroupMappings for GitHub apps, compares Google group members (local DB) against GitHub team members (API), persists drift events for admin review. Admin dashboard at `/admin/drift` with summary cards, event table, and remediation actions (remove from GitHub, add to Google group, ignore).

**Tech Stack:** Go backend (GORM, GitHub API client), Next.js frontend (TypeScript, Tailwind, shadcn/ui)

**Design Doc:** `docs/plans/2026-03-10-drift-detection-design.md`

---

### Task 1: Database Migration — drift_events Table

**Files:**
- Create: `backend/migrations/000016_drift_events.up.sql`
- Create: `backend/migrations/000016_drift_events.down.sql`
- Modify: `backend/migrations/000000_bootstrap.up.sql` (append drift_events table)

**Step 1: Create the up migration**

```sql
-- backend/migrations/000016_drift_events.up.sql
CREATE TABLE IF NOT EXISTS drift_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider VARCHAR(50) NOT NULL DEFAULT 'github',
    drift_type VARCHAR(50) NOT NULL,
    external_user VARCHAR(255) NOT NULL,
    external_resource VARCHAR(255) NOT NULL,
    google_group_email VARCHAR(255),
    role_id UUID REFERENCES roles(id) ON DELETE SET NULL,
    application_id UUID REFERENCES applications(id) ON DELETE SET NULL,
    detected_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    remediation_status VARCHAR(50) NOT NULL DEFAULT 'pending',
    remediation_action VARCHAR(50),
    remediated_at TIMESTAMP,
    remediated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    notes TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_drift_events_status ON drift_events(remediation_status);
CREATE INDEX idx_drift_events_detected_at ON drift_events(detected_at);
CREATE INDEX idx_drift_events_dedup ON drift_events(external_user, external_resource, remediation_status);
```

**Step 2: Create the down migration**

```sql
-- backend/migrations/000016_drift_events.down.sql
DROP TABLE IF EXISTS drift_events;
```

**Step 3: Append the drift_events table to the bootstrap migration**

Add the same CREATE TABLE and indexes from step 1 to the end of `000000_bootstrap.up.sql` (before any final comments). This ensures fresh installs get the table too.

**Step 4: Verify migration runs**

```bash
cd backend && go build ./cmd/server
```

The embed.FS auto-includes new SQL files. Server startup will run the migration.

**Step 5: Commit**

```bash
git add backend/migrations/000016_drift_events.up.sql backend/migrations/000016_drift_events.down.sql backend/migrations/000000_bootstrap.up.sql
git commit -m "feat: add drift_events table for GitHub drift detection"
```

---

### Task 2: DriftEvent Model

**Files:**
- Create: `backend/internal/models/drift_event.go`

**Step 1: Create the model**

```go
// backend/internal/models/drift_event.go
package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DriftType string

const (
	DriftTypeUnauthorizedAccess DriftType = "unauthorized_access" // In GitHub but not in Google group
	DriftTypeMissingAccess      DriftType = "missing_access"      // In Google group but not in GitHub
)

type DriftRemediationStatus string

const (
	DriftStatusPending  DriftRemediationStatus = "pending"
	DriftStatusRemoved  DriftRemediationStatus = "removed"
	DriftStatusApproved DriftRemediationStatus = "approved"
	DriftStatusIgnored  DriftRemediationStatus = "ignored"
)

type DriftEvent struct {
	ID                 string                 `json:"id" gorm:"type:uuid;primaryKey"`
	Provider           string                 `json:"provider" gorm:"size:50;not null;default:'github'"`
	DriftType          DriftType              `json:"drift_type" gorm:"size:50;not null"`
	ExternalUser       string                 `json:"external_user" gorm:"size:255;not null"`
	ExternalResource   string                 `json:"external_resource" gorm:"size:255;not null"`
	GoogleGroupEmail   string                 `json:"google_group_email" gorm:"size:255"`
	RoleID             *string                `json:"role_id" gorm:"type:uuid"`
	ApplicationID      *string                `json:"application_id" gorm:"type:uuid"`
	DetectedAt         time.Time              `json:"detected_at" gorm:"not null;default:CURRENT_TIMESTAMP"`
	RemediationStatus  DriftRemediationStatus `json:"remediation_status" gorm:"size:50;not null;default:'pending'"`
	RemediationAction  string                 `json:"remediation_action" gorm:"size:50"`
	RemediatedAt       *time.Time             `json:"remediated_at"`
	RemediatedBy       *string                `json:"remediated_by" gorm:"type:uuid"`
	Notes              string                 `json:"notes" gorm:"type:text"`
	CreatedAt          time.Time              `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt          time.Time              `json:"updated_at" gorm:"autoUpdateTime"`

	Role        *Role        `json:"role,omitempty" gorm:"foreignKey:RoleID"`
	Application *Application `json:"application,omitempty" gorm:"foreignKey:ApplicationID"`
}

func (DriftEvent) TableName() string {
	return "drift_events"
}

func (d *DriftEvent) BeforeCreate(tx *gorm.DB) error {
	if d.ID == "" {
		d.ID = uuid.New().String()
	}
	return nil
}

// DriftEventFilter holds filter criteria for querying drift events.
type DriftEventFilter struct {
	Status    string
	Provider  string
	StartDate *time.Time
	EndDate   *time.Time
}

// DriftSummary holds aggregate counts for the dashboard.
type DriftSummary struct {
	TotalPending       int64     `json:"total_pending"`
	TotalRemoved       int64     `json:"total_removed"`
	TotalApproved      int64     `json:"total_approved"`
	TotalIgnored       int64     `json:"total_ignored"`
	PendingLast24h     int64     `json:"pending_last_24h"`
	LastScanAt         *time.Time `json:"last_scan_at"`
}
```

**Step 2: Add audit actions to `backend/internal/models/audit_log.go`**

Add these constants alongside the existing `AuditAction*` constants:

```go
AuditActionDriftDetected   AuditAction = "drift.detected"
AuditActionDriftRemediated AuditAction = "drift.remediated"
AuditActionDriftScanRun    AuditAction = "drift.scan_run"
```

**Step 3: Verify compilation**

```bash
cd backend && go build ./cmd/server
```

**Step 4: Commit**

```bash
git add backend/internal/models/drift_event.go backend/internal/models/audit_log.go
git commit -m "feat: add DriftEvent model and drift audit actions"
```

---

### Task 3: DriftEvent Repository

**Files:**
- Create: `backend/internal/repositories/drift_event_repository.go`

**Step 1: Create the repository**

```go
// backend/internal/repositories/drift_event_repository.go
package repositories

import (
	"context"
	"time"

	"gatekeeper/internal/models"

	"gorm.io/gorm"
)

type DriftEventRepository interface {
	Create(ctx context.Context, event *models.DriftEvent) error
	GetByID(ctx context.Context, id string) (*models.DriftEvent, error)
	Update(ctx context.Context, event *models.DriftEvent) error
	List(ctx context.Context, filter *models.DriftEventFilter, limit, offset int) ([]*models.DriftEvent, int64, error)
	CountByStatus(ctx context.Context) (map[string]int64, error)
	HasOpenEvent(ctx context.Context, externalUser, externalResource string) (bool, error)
	GetLastScanTime(ctx context.Context) (*time.Time, error)
}

type driftEventRepository struct {
	db *gorm.DB
}

func NewDriftEventRepository(db *gorm.DB) DriftEventRepository {
	return &driftEventRepository{db: db}
}

func (r *driftEventRepository) Create(ctx context.Context, event *models.DriftEvent) error {
	return r.db.WithContext(ctx).Create(event).Error
}

func (r *driftEventRepository) GetByID(ctx context.Context, id string) (*models.DriftEvent, error) {
	var event models.DriftEvent
	err := r.db.WithContext(ctx).
		Preload("Role").
		Preload("Application").
		First(&event, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &event, nil
}

func (r *driftEventRepository) Update(ctx context.Context, event *models.DriftEvent) error {
	return r.db.WithContext(ctx).Save(event).Error
}

func (r *driftEventRepository) List(ctx context.Context, filter *models.DriftEventFilter, limit, offset int) ([]*models.DriftEvent, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.DriftEvent{})

	if filter != nil {
		if filter.Status != "" {
			query = query.Where("remediation_status = ?", filter.Status)
		}
		if filter.Provider != "" {
			query = query.Where("provider = ?", filter.Provider)
		}
		if filter.StartDate != nil {
			query = query.Where("detected_at >= ?", *filter.StartDate)
		}
		if filter.EndDate != nil {
			query = query.Where("detected_at <= ?", *filter.EndDate)
		}
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var events []*models.DriftEvent
	err := query.
		Preload("Role").
		Preload("Application").
		Order("detected_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&events).Error
	return events, total, err
}

func (r *driftEventRepository) CountByStatus(ctx context.Context) (map[string]int64, error) {
	type result struct {
		Status string
		Count  int64
	}
	var results []result
	err := r.db.WithContext(ctx).
		Model(&models.DriftEvent{}).
		Select("remediation_status as status, count(*) as count").
		Group("remediation_status").
		Find(&results).Error
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, r := range results {
		counts[r.Status] = r.Count
	}
	return counts, nil
}

func (r *driftEventRepository) HasOpenEvent(ctx context.Context, externalUser, externalResource string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.DriftEvent{}).
		Where("external_user = ? AND external_resource = ? AND remediation_status = ?",
			externalUser, externalResource, models.DriftStatusPending).
		Count(&count).Error
	return count > 0, err
}

func (r *driftEventRepository) GetLastScanTime(ctx context.Context) (*time.Time, error) {
	var event models.DriftEvent
	err := r.db.WithContext(ctx).
		Order("detected_at DESC").
		First(&event).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &event.DetectedAt, nil
}
```

**Step 2: Verify compilation**

```bash
cd backend && go build ./cmd/server
```

**Step 3: Commit**

```bash
git add backend/internal/repositories/drift_event_repository.go
git commit -m "feat: add DriftEvent repository with filtering and dedup"
```

---

### Task 4: DriftDetectionService — Core Scan Logic

**Files:**
- Create: `backend/internal/services/drift_detection_service.go`

**Step 1: Create the service**

The service needs to:
1. Get all ApplicationGroupMappings for GitHub apps
2. For each mapping, get Google group members (local DB) and GitHub team members (API)
3. Compare: GitHub usernames from Google group members' `User.GitHubUsername` vs GitHub API team members
4. Create drift events for mismatches

Key data flow:
- `ApplicationGroupMapping` → has `GoogleGroupEmail` and `RoleID`
- `Role` → has `Name` which IS the GitHub team slug (e.g., `"dev-team"`)
- `WorkspaceGroup.GetByEmail(googleGroupEmail)` → get group → `ListByGroup(groupID)` → members with `.User.GitHubUsername`
- `GitHubClient.ListTeamMembers(org, teamSlug)` → `[]*github.User` with `.GetLogin()`

```go
// backend/internal/services/drift_detection_service.go
package services

import (
	"context"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	gh "github.com/google/go-github/v57/github"

	ghclient "gatekeeper/internal/integrations/github"
	"gatekeeper/internal/models"
	"gatekeeper/internal/repositories"
)

type DriftDetectionConfig struct {
	ScanInterval time.Duration
	GitHubOrg    string
}

type DriftDetectionService struct {
	config        *DriftDetectionConfig
	driftRepo     repositories.DriftEventRepository
	appRepo       repositories.ApplicationRepository
	mappingRepo   repositories.AutoProvisioningRepository
	groupRepo     repositories.WorkspaceGroupRepository
	memberRepo    repositories.WorkspaceGroupMemberRepository
	roleRepo      repositories.RoleRepository
	auditLogRepo  repositories.AuditLogRepository
	githubClient  *ghclient.Client

	stopCh  chan struct{}
	wg      sync.WaitGroup
	running bool
	mu      sync.Mutex
}

func NewDriftDetectionService(
	config *DriftDetectionConfig,
	driftRepo repositories.DriftEventRepository,
	appRepo repositories.ApplicationRepository,
	mappingRepo repositories.AutoProvisioningRepository,
	groupRepo repositories.WorkspaceGroupRepository,
	memberRepo repositories.WorkspaceGroupMemberRepository,
	roleRepo repositories.RoleRepository,
	auditLogRepo repositories.AuditLogRepository,
	githubClient *ghclient.Client,
) *DriftDetectionService {
	return &DriftDetectionService{
		config:       config,
		driftRepo:    driftRepo,
		appRepo:      appRepo,
		mappingRepo:  mappingRepo,
		groupRepo:    groupRepo,
		memberRepo:   memberRepo,
		roleRepo:     roleRepo,
		auditLogRepo: auditLogRepo,
		githubClient: githubClient,
		stopCh:       make(chan struct{}),
	}
}

func (s *DriftDetectionService) Start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return
	}
	s.running = true
	s.wg.Add(1)
	go s.run()
	log.Printf("Drift detection service started (interval: %s)", s.config.ScanInterval)
}

func (s *DriftDetectionService) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running {
		return
	}
	close(s.stopCh)
	s.wg.Wait()
	s.running = false
	log.Println("Drift detection service stopped")
}

func (s *DriftDetectionService) run() {
	defer s.wg.Done()

	// Run initial scan after a short delay to let other services start
	time.Sleep(10 * time.Second)
	s.RunScan(context.Background())

	ticker := time.NewTicker(s.config.ScanInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.RunScan(context.Background())
		case <-s.stopCh:
			return
		}
	}
}

// RunScan performs a full drift detection scan. Exported for manual trigger via API.
func (s *DriftDetectionService) RunScan(ctx context.Context) *ScanResult {
	startTime := time.Now()
	result := &ScanResult{}

	// Get all GitHub application group mappings
	mappings, err := s.getGitHubMappings(ctx)
	if err != nil {
		log.Printf("Drift scan error: failed to get mappings: %v", err)
		result.Error = err.Error()
		return result
	}

	for _, mapping := range mappings {
		detected, err := s.scanMapping(ctx, mapping)
		if err != nil {
			log.Printf("Drift scan error for mapping %s: %v", mapping.ID, err)
			result.Errors++
			continue
		}
		result.MappingsScanned++
		result.DriftEventsCreated += detected
	}

	result.Duration = time.Since(startTime)
	log.Printf("Drift scan complete: %d mappings scanned, %d drift events created, %d errors (took %s)",
		result.MappingsScanned, result.DriftEventsCreated, result.Errors, result.Duration)

	// Log audit event
	auditLog := models.NewAuditLog(nil, models.AuditActionDriftScanRun, "drift_scan", nil).
		WithMetadata(map[string]interface{}{
			"mappings_scanned":    result.MappingsScanned,
			"drift_events_created": result.DriftEventsCreated,
			"errors":              result.Errors,
			"duration_ms":         result.Duration.Milliseconds(),
		})
	_ = s.auditLogRepo.Create(ctx, auditLog)

	return result
}

type ScanResult struct {
	MappingsScanned   int           `json:"mappings_scanned"`
	DriftEventsCreated int          `json:"drift_events_created"`
	Errors            int           `json:"errors"`
	Duration          time.Duration `json:"duration"`
	Error             string        `json:"error,omitempty"`
}

func (s *DriftDetectionService) getGitHubMappings(ctx context.Context) ([]*models.ApplicationGroupMapping, error) {
	// Get all active mappings, then filter to GitHub apps
	allMappings, err := s.mappingRepo.GetActiveMappings(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get active mappings: %w", err)
	}

	// Note: GetActiveMappings returns GroupApplicationMapping, but we need ApplicationGroupMapping.
	// These are different models. ApplicationGroupMapping links role → google group.
	// We need to query ApplicationGroupMappings for GitHub application roles.
	var githubMappings []*models.ApplicationGroupMapping
	// Query directly: get all ApplicationGroupMappings where the application is GitHub type
	apps, err := s.appRepo.List(ctx, &repositories.ApplicationFilter{})
	if err != nil {
		return nil, fmt.Errorf("failed to list applications: %w", err)
	}

	_ = allMappings // Not used — different model type

	for _, app := range apps {
		if app.AppType != models.AppTypeGitHub {
			continue
		}
		// Get all roles for this app and check for group mappings
		roles, err := s.roleRepo.List(ctx, app.ID)
		if err != nil {
			continue
		}
		for _, role := range roles {
			if role.ApplicationGroupMapping != nil {
				mapping := role.ApplicationGroupMapping
				mapping.Application = app
				mapping.Role = role
				githubMappings = append(githubMappings, mapping)
			}
		}
	}

	return githubMappings, nil
}

func (s *DriftDetectionService) scanMapping(ctx context.Context, mapping *models.ApplicationGroupMapping) (int, error) {
	if mapping.Role == nil || mapping.Application == nil {
		return 0, fmt.Errorf("mapping %s missing role or application", mapping.ID)
	}

	teamSlug := mapping.Role.Name // Role name IS the GitHub team slug

	// 1. Get Google group members from local DB
	group, err := s.groupRepo.GetByEmail(ctx, mapping.GoogleGroupEmail)
	if err != nil {
		return 0, fmt.Errorf("failed to get group %s: %w", mapping.GoogleGroupEmail, err)
	}

	members, err := s.memberRepo.ListByGroup(ctx, group.ID)
	if err != nil {
		return 0, fmt.Errorf("failed to list group members: %w", err)
	}

	// Build set of expected GitHub usernames from Google group members
	expectedUsers := make(map[string]bool)
	for _, member := range members {
		if member.User.GitHubUsername != nil && *member.User.GitHubUsername != "" {
			expectedUsers[strings.ToLower(*member.User.GitHubUsername)] = true
		}
	}

	// 2. Get actual GitHub team members
	githubMembers, err := s.githubClient.ListTeamMembers(ctx, s.config.GitHubOrg, teamSlug)
	if err != nil {
		return 0, fmt.Errorf("failed to list GitHub team %s members: %w", teamSlug, err)
	}

	actualUsers := make(map[string]*gh.User)
	for _, m := range githubMembers {
		actualUsers[strings.ToLower(m.GetLogin())] = m
	}

	// 3. Diff
	created := 0

	// Unauthorized: in GitHub but NOT in Google group
	for username := range actualUsers {
		if !expectedUsers[username] {
			n, err := s.createDriftEvent(ctx, mapping, username, models.DriftTypeUnauthorizedAccess)
			if err != nil {
				log.Printf("Failed to create drift event: %v", err)
			}
			created += n
		}
	}

	// Missing: in Google group but NOT in GitHub
	for username := range expectedUsers {
		if _, exists := actualUsers[username]; !exists {
			n, err := s.createDriftEvent(ctx, mapping, username, models.DriftTypeMissingAccess)
			if err != nil {
				log.Printf("Failed to create drift event: %v", err)
			}
			created += n
		}
	}

	return created, nil
}

func (s *DriftDetectionService) createDriftEvent(ctx context.Context, mapping *models.ApplicationGroupMapping, username string, driftType models.DriftType) (int, error) {
	// Deduplicate: skip if there's already a pending event for this user+team
	hasOpen, err := s.driftRepo.HasOpenEvent(ctx, username, mapping.Role.Name)
	if err != nil {
		return 0, err
	}
	if hasOpen {
		return 0, nil
	}

	event := &models.DriftEvent{
		Provider:          "github",
		DriftType:         driftType,
		ExternalUser:      username,
		ExternalResource:  mapping.Role.Name,
		GoogleGroupEmail:  mapping.GoogleGroupEmail,
		RoleID:            &mapping.RoleID,
		ApplicationID:     &mapping.ApplicationID,
		DetectedAt:        time.Now(),
		RemediationStatus: models.DriftStatusPending,
	}

	if err := s.driftRepo.Create(ctx, event); err != nil {
		return 0, err
	}

	// Audit log
	auditLog := models.NewAuditLog(nil, models.AuditActionDriftDetected, "drift_event", &event.ID).
		WithMetadata(map[string]interface{}{
			"drift_type":        string(driftType),
			"external_user":     username,
			"github_team":       mapping.Role.Name,
			"google_group":      mapping.GoogleGroupEmail,
			"application_id":    mapping.ApplicationID,
		})
	_ = s.auditLogRepo.Create(ctx, auditLog)

	return 1, nil
}

// GetSummary returns aggregate drift event counts for the dashboard.
func (s *DriftDetectionService) GetSummary(ctx context.Context) (*models.DriftSummary, error) {
	counts, err := s.driftRepo.CountByStatus(ctx)
	if err != nil {
		return nil, err
	}

	lastScan, err := s.driftRepo.GetLastScanTime(ctx)
	if err != nil {
		return nil, err
	}

	// Count pending in last 24h
	last24h := time.Now().Add(-24 * time.Hour)
	filter := &models.DriftEventFilter{
		Status:    "pending",
		StartDate: &last24h,
	}
	_, pendingLast24h, err := s.driftRepo.List(ctx, filter, 0, 0)
	if err != nil {
		return nil, err
	}

	return &models.DriftSummary{
		TotalPending:   counts[string(models.DriftStatusPending)],
		TotalRemoved:   counts[string(models.DriftStatusRemoved)],
		TotalApproved:  counts[string(models.DriftStatusApproved)],
		TotalIgnored:   counts[string(models.DriftStatusIgnored)],
		PendingLast24h: pendingLast24h,
		LastScanAt:     lastScan,
	}, nil
}
```

**Step 2: Verify compilation**

```bash
cd backend && go build ./cmd/server
```

Note: This may fail if the `Role` model doesn't have an `ApplicationGroupMapping` association loaded via Preload, or if `roleRepo.List` signature differs. Check `roleRepo.List(ctx, applicationID)` signature and the Role model for the `ApplicationGroupMapping` field. Adapt `getGitHubMappings()` accordingly — you may need to query `ApplicationGroupMapping` directly via the DB or add a repository method.

**Step 3: Commit**

```bash
git add backend/internal/services/drift_detection_service.go
git commit -m "feat: add DriftDetectionService with scheduled GitHub scan"
```

---

### Task 5: Drift Handler — API Endpoints

**Files:**
- Create: `backend/internal/handlers/drift_handler.go`

**Step 1: Create the handler**

Follows the same pattern as `revocation_handler.go`:

```go
// backend/internal/handlers/drift_handler.go
package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"gatekeeper/internal/models"
	"gatekeeper/internal/repositories"
	"gatekeeper/internal/services"
	"gatekeeper/pkg/response"

	"github.com/go-chi/chi/v5"

	ghclient "gatekeeper/internal/integrations/github"
)

type DriftHandler struct {
	driftService *services.DriftDetectionService
	driftRepo    repositories.DriftEventRepository
	auditLogRepo repositories.AuditLogRepository
	githubClient *ghclient.Client
	groupRepo    repositories.WorkspaceGroupRepository
	githubOrg    string
}

func NewDriftHandler(
	driftService *services.DriftDetectionService,
	driftRepo repositories.DriftEventRepository,
	auditLogRepo repositories.AuditLogRepository,
	githubClient *ghclient.Client,
	groupRepo repositories.WorkspaceGroupRepository,
	githubOrg string,
) *DriftHandler {
	return &DriftHandler{
		driftService: driftService,
		driftRepo:    driftRepo,
		auditLogRepo: auditLogRepo,
		githubClient: githubClient,
		groupRepo:    groupRepo,
		githubOrg:    githubOrg,
	}
}

func (h *DriftHandler) GetSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.driftService.GetSummary(r.Context())
	if err != nil {
		response.InternalServerError(w, "Failed to get drift summary")
		return
	}
	response.JSON(w, http.StatusOK, summary)
}

func (h *DriftHandler) GetEvents(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(q.Get("per_page"))
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	filter := &models.DriftEventFilter{
		Status:   q.Get("status"),
		Provider: q.Get("provider"),
	}
	if sd := q.Get("start_date"); sd != "" {
		if t, err := time.Parse("2006-01-02", sd); err == nil {
			filter.StartDate = &t
		}
	}
	if ed := q.Get("end_date"); ed != "" {
		if t, err := time.Parse("2006-01-02", ed); err == nil {
			end := t.Add(24*time.Hour - time.Second)
			filter.EndDate = &end
		}
	}

	offset := (page - 1) * perPage
	events, total, err := h.driftRepo.List(r.Context(), filter, perPage, offset)
	if err != nil {
		response.InternalServerError(w, "Failed to list drift events")
		return
	}

	totalPages := int(total) / perPage
	if int(total)%perPage > 0 {
		totalPages++
	}

	response.JSONWithMeta(w, http.StatusOK, events, map[string]interface{}{
		"page":        page,
		"per_page":    perPage,
		"total":       total,
		"total_pages": totalPages,
	})
}

func (h *DriftHandler) Remediate(w http.ResponseWriter, r *http.Request) {
	eventID := chi.URLParam(r, "id")
	userID := r.Context().Value("user_id").(string)

	var req struct {
		Action string `json:"action"` // "remove_from_github", "add_to_google_group", "ignore"
		Notes  string `json:"notes"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	event, err := h.driftRepo.GetByID(r.Context(), eventID)
	if err != nil {
		response.NotFound(w, "Drift event not found")
		return
	}
	if event.RemediationStatus != models.DriftStatusPending {
		response.BadRequest(w, "Drift event already remediated")
		return
	}

	now := time.Now()
	ctx := r.Context()

	switch req.Action {
	case "remove_from_github":
		if err := h.githubClient.RemoveTeamMember(ctx, h.githubOrg, event.ExternalResource, event.ExternalUser); err != nil {
			response.InternalServerError(w, "Failed to remove user from GitHub team")
			return
		}
		event.RemediationStatus = models.DriftStatusRemoved

	case "add_to_google_group":
		// Adding to Google group is handled by workspace sync — just mark as approved
		// The admin should add the user via Google Workspace directly
		event.RemediationStatus = models.DriftStatusApproved

	case "ignore":
		if req.Notes == "" {
			response.BadRequest(w, "Notes required when ignoring drift")
			return
		}
		event.RemediationStatus = models.DriftStatusIgnored

	default:
		response.BadRequest(w, "Invalid action: must be remove_from_github, add_to_google_group, or ignore")
		return
	}

	event.RemediationAction = req.Action
	event.RemediatedAt = &now
	event.RemediatedBy = &userID
	event.Notes = req.Notes

	if err := h.driftRepo.Update(ctx, event); err != nil {
		response.InternalServerError(w, "Failed to update drift event")
		return
	}

	// Audit log
	auditLog := models.NewAuditLog(&userID, models.AuditActionDriftRemediated, "drift_event", &eventID).
		WithMetadata(map[string]interface{}{
			"action":          req.Action,
			"external_user":   event.ExternalUser,
			"github_team":     event.ExternalResource,
			"notes":           req.Notes,
		})
	_ = h.auditLogRepo.Create(ctx, auditLog)

	response.JSON(w, http.StatusOK, event)
}

func (h *DriftHandler) TriggerScan(w http.ResponseWriter, r *http.Request) {
	result := h.driftService.RunScan(r.Context())
	response.JSON(w, http.StatusOK, result)
}
```

**Step 2: Verify compilation**

```bash
cd backend && go build ./cmd/server
```

Note: Adapt `response.JSON`, `response.JSONWithMeta`, etc. to match the actual `pkg/response` helper signatures. Check `backend/pkg/response/` for exact function names. Also check how `user_id` is stored in context — it may use a typed key rather than a bare string.

**Step 3: Commit**

```bash
git add backend/internal/handlers/drift_handler.go
git commit -m "feat: add drift detection API endpoints"
```

---

### Task 6: Wire Backend — Config, Main.go, Routes

**Files:**
- Modify: `backend/pkg/config/config.go` (add drift config fields)
- Modify: `backend/cmd/server/main.go` (wire service, handler, routes)

**Step 1: Add config fields**

Add to the Config struct in `backend/pkg/config/config.go`:

```go
DriftScanInterval time.Duration `env:"DRIFT_SCAN_INTERVAL"`  // default: 30 * time.Minute
DriftScanEnabled  bool          `env:"DRIFT_SCAN_ENABLED"`   // default: false (opt-in)
```

Set defaults in `NewConfig()` or wherever defaults are assigned:
```go
DriftScanInterval: 30 * time.Minute,
DriftScanEnabled:  false,
```

**Step 2: Wire in main.go**

After the existing service initialization (near where ExpirationService is created), add:

```go
// Drift detection
driftEventRepo := repositories.NewDriftEventRepository(db)

if cfg.DriftScanEnabled && githubClient != nil {
    driftConfig := &services.DriftDetectionConfig{
        ScanInterval: cfg.DriftScanInterval,
        GitHubOrg:    cfg.GitHubOrg,
    }
    driftService := services.NewDriftDetectionService(
        driftConfig, driftEventRepo, appRepo, autoProvisioningRepo,
        workspaceGroupRepo, workspaceGroupMemberRepo, roleRepo,
        auditLogRepo, githubClient,
    )
    driftService.Start()
    defer driftService.Stop()

    driftHandler := handlers.NewDriftHandler(
        driftService, driftEventRepo, auditLogRepo,
        githubClient, workspaceGroupRepo, cfg.GitHubOrg,
    )

    // Drift detection routes (admin only)
    r.Route("/api/v1/admin/drift", func(r chi.Router) {
        r.Use(adminOnly)
        r.Get("/summary", driftHandler.GetSummary)
        r.Get("/events", driftHandler.GetEvents)
        r.Post("/scan", driftHandler.TriggerScan)
        r.Post("/events/{id}/remediate", driftHandler.Remediate)
    })
}
```

Adapt variable names to match what's actually in `main.go` (e.g., `githubClient` may be named differently, `adminOnly` middleware name, router variable, etc.).

**Step 3: Verify compilation and restart**

```bash
cd backend && go build ./cmd/server
```

**Step 4: Commit**

```bash
git add backend/pkg/config/config.go backend/cmd/server/main.go
git commit -m "feat: wire drift detection service and routes in main.go"
```

---

### Task 7: Frontend — API Client and Types

**Files:**
- Modify: `frontend/src/lib/types.ts` (add drift types)
- Modify: `frontend/src/lib/api.ts` (add drift API functions)

**Step 1: Add types to `frontend/src/lib/types.ts`**

```typescript
// Drift Detection
export interface DriftSummary {
  total_pending: number;
  total_removed: number;
  total_approved: number;
  total_ignored: number;
  pending_last_24h: number;
  last_scan_at: string | null;
}

export interface DriftEvent {
  id: string;
  provider: string;
  drift_type: "unauthorized_access" | "missing_access";
  external_user: string;
  external_resource: string;
  google_group_email: string;
  role_id: string | null;
  application_id: string | null;
  detected_at: string;
  remediation_status: "pending" | "removed" | "approved" | "ignored";
  remediation_action: string;
  remediated_at: string | null;
  remediated_by: string | null;
  notes: string;
  role?: { id: string; name: string };
  application?: { id: string; name: string };
}

export interface DriftScanResult {
  mappings_scanned: number;
  drift_events_created: number;
  errors: number;
  duration: number;
  error?: string;
}
```

**Step 2: Add API functions to `frontend/src/lib/api.ts`**

```typescript
export async function getDriftSummary(): Promise<ApiResponse<DriftSummary>> {
  return fetchApi<DriftSummary>("/v1/admin/drift/summary");
}

export async function getDriftEvents(params: {
  page?: number;
  per_page?: number;
  status?: string;
  start_date?: string;
  end_date?: string;
}): Promise<ApiResponse<DriftEvent[]>> {
  const searchParams = new URLSearchParams();
  if (params.page) searchParams.set("page", String(params.page));
  if (params.per_page) searchParams.set("per_page", String(params.per_page));
  if (params.status) searchParams.set("status", params.status);
  if (params.start_date) searchParams.set("start_date", params.start_date);
  if (params.end_date) searchParams.set("end_date", params.end_date);
  return fetchApi<DriftEvent[]>(`/v1/admin/drift/events?${searchParams}`);
}

export async function remediateDriftEvent(
  id: string,
  action: string,
  notes: string
): Promise<ApiResponse<DriftEvent>> {
  return fetchApi<DriftEvent>(`/v1/admin/drift/events/${id}/remediate`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ action, notes }),
  });
}

export async function triggerDriftScan(): Promise<ApiResponse<DriftScanResult>> {
  return fetchApi<DriftScanResult>("/v1/admin/drift/scan", { method: "POST" });
}
```

**Step 3: Commit**

```bash
cd frontend && git add src/lib/types.ts src/lib/api.ts
git commit -m "feat: add drift detection frontend types and API client"
```

---

### Task 8: Frontend — Drift Dashboard Page

**Files:**
- Create: `frontend/src/app/admin/drift/page.tsx`
- Modify: `frontend/src/components/sidebar.tsx` (add nav item)

**Step 1: Create the drift dashboard page**

Follow the exact pattern of `frontend/src/app/admin/revocations/page.tsx`:
- Summary cards: Pending, Removed, Approved, Ignored (with 24h pending count)
- Last scan time display + "Scan Now" button
- Filter bar: status dropdown, start/end date
- Event table: columns — Type (badge), GitHub User, GitHub Team, Google Group, Detected, Status, Actions
- Action buttons per pending row: "Remove from GitHub", "Approve", "Ignore" (with confirmation dialog and notes input for ignore)
- Pagination with Page X of Y
- 30-second auto-refresh

The drift type badges:
- `unauthorized_access` → red badge "Unauthorized"
- `missing_access` → yellow badge "Missing"

Status badges:
- `pending` → orange
- `removed` → red
- `approved` → green
- `ignored` → gray

**Step 2: Add sidebar navigation**

In `frontend/src/components/sidebar.tsx`, add to the `adminNavItems` array:

```typescript
{ label: "Drift Detection", href: "/admin/drift", icon: AlertTriangle },
```

Import `AlertTriangle` from `lucide-react`. Place it after the "Revocations" entry.

**Step 3: Verify frontend builds**

```bash
cd frontend && bun run build
```

**Step 4: Commit**

```bash
git add frontend/src/app/admin/drift/page.tsx frontend/src/components/sidebar.tsx
git commit -m "feat: add drift detection admin dashboard page"
```

---

### Task 9: Update Documentation

**Files:**
- Modify: `CLAUDE.md` (add drift detection to implementation status)
- Modify: `docs/api-endpoints.md` (add drift API endpoints)

**Step 1: Update CLAUDE.md**

Add to the "Completed & Active" section:

```markdown
26. **GitHub Drift Detection**: Scheduled scan (every 30 min) comparing GitHub team memberships against mapped Google Workspace groups; admin dashboard at `/admin/drift` with remediation actions (remove from GitHub, approve, ignore); deduplication of pending events
```

**Step 2: Update API docs**

Add drift endpoints to `docs/api-endpoints.md`:

```markdown
### Drift Detection (Admin)

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/admin/drift/summary` | Drift event summary counts |
| GET | `/api/v1/admin/drift/events` | List drift events (filterable) |
| POST | `/api/v1/admin/drift/scan` | Trigger manual drift scan |
| POST | `/api/v1/admin/drift/events/{id}/remediate` | Remediate a drift event |
```

**Step 3: Commit**

```bash
git add CLAUDE.md docs/api-endpoints.md
git commit -m "docs: add drift detection to implementation status and API reference"
```

---

## Verification

1. Start backend with `DRIFT_SCAN_ENABLED=true`
2. Verify scan runs and logs output
3. `GET /api/v1/admin/drift/summary` returns counts
4. `GET /api/v1/admin/drift/events` returns events (if any drift exists)
5. `POST /api/v1/admin/drift/scan` triggers manual scan
6. Frontend `/admin/drift` page renders with summary cards and event table
7. Remediation actions work: remove from GitHub, approve, ignore
8. Duplicate pending events are not created for same user+team
9. Audit logs capture drift.detected, drift.remediated, drift.scan_run
