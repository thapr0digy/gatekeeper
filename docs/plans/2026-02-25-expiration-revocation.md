# Expiration → Revocation Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Wire the expiration service to automatically revoke Google Group membership when time-bound access expires, using an event-driven revocation worker with retry logic.

**Architecture:** Expiration service detects expired roles and enqueues revocation tasks. A separate revocation worker processes the queue every 30s, calling Google Admin SDK to remove group membership with exponential backoff retries (3 attempts). Two expiration behaviors: new-app access removes group membership; role-change within same app just deactivates the expired role.

**Tech Stack:** Go, GORM, PostgreSQL, Google Admin SDK (`google.golang.org/api/admin/directory/v1`), testify

---

### Task 1: Database Migration — `revocation_tasks` Table

**Files:**
- Create: `backend/migrations/000015_revocation_tasks.up.sql`
- Create: `backend/migrations/000015_revocation_tasks.down.sql`
- Modify: `backend/migrations/000000_bootstrap.up.sql` (append new table)

**Step 1: Write the up migration**

```sql
-- backend/migrations/000015_revocation_tasks.up.sql
CREATE TABLE revocation_tasks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    application_id UUID NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
    action VARCHAR(20) NOT NULL,
    google_group_email VARCHAR(255),
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    attempts INT NOT NULL DEFAULT 0,
    max_attempts INT NOT NULL DEFAULT 3,
    last_error TEXT,
    next_retry_at TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    completed_at TIMESTAMP
);

CREATE INDEX idx_revocation_tasks_status ON revocation_tasks(status);
CREATE INDEX idx_revocation_tasks_next_retry ON revocation_tasks(next_retry_at);
CREATE INDEX idx_revocation_tasks_user ON revocation_tasks(user_id);
CREATE INDEX idx_revocation_tasks_application ON revocation_tasks(application_id);

-- Add partial index on user_roles for efficient expired role queries
CREATE INDEX idx_user_roles_expires_at ON user_roles(expires_at) WHERE is_active = true AND expires_at IS NOT NULL;
```

**Step 2: Write the down migration**

```sql
-- backend/migrations/000015_revocation_tasks.down.sql
DROP INDEX IF EXISTS idx_user_roles_expires_at;
DROP TABLE IF EXISTS revocation_tasks;
```

**Step 3: Append to bootstrap migration**

Add the `revocation_tasks` table and index to the end of `backend/migrations/000000_bootstrap.up.sql`, before any trailing comments. Use the same SQL as the up migration.

**Step 4: Verify migration runs**

Run: `cd backend && go build ./cmd/server`
Expected: Compiles successfully (embed.FS picks up new SQL files automatically)

**Step 5: Commit**

```bash
git add backend/migrations/
git commit -m "feat: add revocation_tasks table and expires_at index migration"
```

---

### Task 2: RevocationTask Model & Audit Actions

**Files:**
- Create: `backend/internal/models/revocation_task.go`
- Modify: `backend/internal/models/audit_log.go` (add new audit actions)

**Step 1: Create the RevocationTask model**

```go
// backend/internal/models/revocation_task.go
package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RevocationTaskStatus string

const (
	RevocationTaskStatusPending    RevocationTaskStatus = "pending"
	RevocationTaskStatusProcessing RevocationTaskStatus = "processing"
	RevocationTaskStatusCompleted  RevocationTaskStatus = "completed"
	RevocationTaskStatusFailed     RevocationTaskStatus = "failed"
)

type RevocationTaskAction string

const (
	RevocationTaskActionRemoveGroup RevocationTaskAction = "remove_group"
)

type RevocationTask struct {
	ID               string               `json:"id" gorm:"type:uuid;primaryKey"`
	UserID           string               `json:"user_id" gorm:"type:uuid;not null"`
	RoleID           string               `json:"role_id" gorm:"type:uuid;not null"`
	ApplicationID    string               `json:"application_id" gorm:"type:uuid;not null"`
	Action           RevocationTaskAction `json:"action" gorm:"size:20;not null"`
	GoogleGroupEmail *string              `json:"google_group_email" gorm:"size:255"`
	Status           RevocationTaskStatus `json:"status" gorm:"size:20;not null;default:'pending'"`
	Attempts         int                  `json:"attempts" gorm:"not null;default:0"`
	MaxAttempts      int                  `json:"max_attempts" gorm:"not null;default:3"`
	LastError        *string              `json:"last_error"`
	NextRetryAt      *time.Time           `json:"next_retry_at"`
	CreatedAt        time.Time            `json:"created_at" gorm:"autoCreateTime"`
	CompletedAt      *time.Time           `json:"completed_at"`

	User        User        `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Role        Role        `json:"role,omitempty" gorm:"foreignKey:RoleID"`
	Application Application `json:"application,omitempty" gorm:"foreignKey:ApplicationID"`
}

func (t *RevocationTask) BeforeCreate(tx *gorm.DB) error {
	if t.ID == "" {
		t.ID = uuid.New().String()
	}
	return nil
}

func (t *RevocationTask) IsRetryable() bool {
	return t.Status == RevocationTaskStatusFailed && t.Attempts < t.MaxAttempts
}
```

**Step 2: Add new audit actions to `backend/internal/models/audit_log.go`**

Add these constants to the existing `AuditAction` const block, grouped under a `// Revocation actions` comment:

```go
	// Revocation actions
	AuditActionRevocationQueued    AuditAction = "revocation.queued"
	AuditActionRevocationCompleted AuditAction = "revocation.completed"
	AuditActionRevocationFailed    AuditAction = "revocation.failed"
	AuditActionRevocationSkipped   AuditAction = "revocation.skipped"
```

Add a new resource type:

```go
	ResourceTypeRevocationTask ResourceType = "revocation_task"
```

**Step 3: Verify compilation**

Run: `cd backend && go build ./cmd/server`
Expected: Compiles successfully

**Step 4: Commit**

```bash
git add backend/internal/models/
git commit -m "feat: add RevocationTask model and revocation audit actions"
```

---

### Task 3: RevocationTask Repository

**Files:**
- Create: `backend/internal/repositories/revocation_task_repository.go`
- Create: `backend/internal/repositories/revocation_task_repository_test.go`

**Step 1: Write the failing test**

```go
// backend/internal/repositories/revocation_task_repository_test.go
package repositories

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupRevocationTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Skip("Cannot create test database")
	}
	db.AutoMigrate(&models.RevocationTask{})
	return db
}

func TestRevocationTaskRepository_Create(t *testing.T) {
	db := setupRevocationTestDB(t)
	repo := NewRevocationTaskRepository(db)
	ctx := context.Background()

	task := &models.RevocationTask{
		UserID:        "user-1",
		RoleID:        "role-1",
		ApplicationID: "app-1",
		Action:        models.RevocationTaskActionRemoveGroup,
	}

	err := repo.Create(ctx, task)
	assert.NoError(t, err)
	assert.NotEmpty(t, task.ID)
}

func TestRevocationTaskRepository_GetPending(t *testing.T) {
	db := setupRevocationTestDB(t)
	repo := NewRevocationTaskRepository(db)
	ctx := context.Background()

	// Create a pending task
	task := &models.RevocationTask{
		UserID:        "user-1",
		RoleID:        "role-1",
		ApplicationID: "app-1",
		Action:        models.RevocationTaskActionRemoveGroup,
		Status:        models.RevocationTaskStatusPending,
	}
	repo.Create(ctx, task)

	// Create a completed task (should not be returned)
	completed := &models.RevocationTask{
		UserID:        "user-2",
		RoleID:        "role-2",
		ApplicationID: "app-2",
		Action:        models.RevocationTaskActionRemoveGroup,
		Status:        models.RevocationTaskStatusCompleted,
	}
	repo.Create(ctx, completed)

	tasks, err := repo.GetActionable(ctx)
	assert.NoError(t, err)
	assert.Len(t, tasks, 1)
	assert.Equal(t, "user-1", tasks[0].UserID)
}
```

**Step 2: Run test to verify it fails**

Run: `cd backend && go test ./internal/repositories/ -run TestRevocationTaskRepository -v`
Expected: FAIL — `NewRevocationTaskRepository` undefined

**Step 3: Write the repository implementation**

```go
// backend/internal/repositories/revocation_task_repository.go
package repositories

import (
	"context"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RevocationTaskRepository interface {
	Create(ctx context.Context, task *models.RevocationTask) error
	GetActionable(ctx context.Context) ([]*models.RevocationTask, error)
	UpdateStatus(ctx context.Context, id string, status models.RevocationTaskStatus, lastError *string) error
	MarkCompleted(ctx context.Context, id string) error
	MarkFailed(ctx context.Context, id string, err string, nextRetry *time.Time) error
}

type revocationTaskRepository struct {
	db *gorm.DB
}

func NewRevocationTaskRepository(db *gorm.DB) RevocationTaskRepository {
	return &revocationTaskRepository{db: db}
}

func (r *revocationTaskRepository) Create(ctx context.Context, task *models.RevocationTask) error {
	return r.db.WithContext(ctx).Create(task).Error
}

// GetActionable returns tasks that are pending or failed-but-retryable, locking them for processing.
func (r *revocationTaskRepository) GetActionable(ctx context.Context) ([]*models.RevocationTask, error) {
	var tasks []*models.RevocationTask
	now := time.Now()
	err := r.db.WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
		Where(
			"(status = ?) OR (status = ? AND attempts < max_attempts AND (next_retry_at IS NULL OR next_retry_at <= ?))",
			models.RevocationTaskStatusPending,
			models.RevocationTaskStatusFailed,
			now,
		).
		Preload("User").
		Preload("Role").
		Preload("Application").
		Find(&tasks).Error
	return tasks, err
}

func (r *revocationTaskRepository) UpdateStatus(ctx context.Context, id string, status models.RevocationTaskStatus, lastError *string) error {
	updates := map[string]any{"status": status}
	if lastError != nil {
		updates["last_error"] = *lastError
	}
	return r.db.WithContext(ctx).Model(&models.RevocationTask{}).Where("id = ?", id).Updates(updates).Error
}

func (r *revocationTaskRepository) MarkCompleted(ctx context.Context, id string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&models.RevocationTask{}).Where("id = ?", id).Updates(map[string]any{
		"status":       models.RevocationTaskStatusCompleted,
		"completed_at": now,
	}).Error
}

func (r *revocationTaskRepository) MarkFailed(ctx context.Context, id string, errMsg string, nextRetry *time.Time) error {
	return r.db.WithContext(ctx).Model(&models.RevocationTask{}).Where("id = ?", id).Updates(map[string]any{
		"status":        models.RevocationTaskStatusFailed,
		"last_error":    errMsg,
		"attempts":      gorm.Expr("attempts + 1"),
		"next_retry_at": nextRetry,
	}).Error
}
```

**Step 4: Run tests to verify they pass**

Run: `cd backend && go test ./internal/repositories/ -run TestRevocationTaskRepository -v`
Expected: PASS (note: `SKIP LOCKED` won't work in SQLite but `GetActionable` test works because SQLite ignores the clause)

**Step 5: Commit**

```bash
git add backend/internal/repositories/revocation_task_repository.go backend/internal/repositories/revocation_task_repository_test.go
git commit -m "feat: add RevocationTask repository with queue semantics"
```

---

### Task 4: Google Admin Group Service (Real API)

**Files:**
- Create: `backend/internal/services/google_group_service.go`
- Create: `backend/internal/services/google_group_service_test.go`

**Step 1: Write the failing test**

```go
// backend/internal/services/google_group_service_test.go
package services

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestClassifyGoogleAPIError_Retryable(t *testing.T) {
	err := &GoogleAPIError{StatusCode: 429, Message: "rate limit"}
	assert.True(t, err.IsRetryable())

	err = &GoogleAPIError{StatusCode: 503, Message: "service unavailable"}
	assert.True(t, err.IsRetryable())
}

func TestClassifyGoogleAPIError_Permanent(t *testing.T) {
	err := &GoogleAPIError{StatusCode: 404, Message: "not found"}
	assert.False(t, err.IsRetryable())
	assert.True(t, err.IsNotFound())

	err = &GoogleAPIError{StatusCode: 403, Message: "forbidden"}
	assert.False(t, err.IsRetryable())
}

func TestClassifyGoogleAPIError_GenericError(t *testing.T) {
	result := classifyError(errors.New("connection refused"))
	assert.True(t, result.IsRetryable())
}
```

**Step 2: Run test to verify it fails**

Run: `cd backend && go test ./internal/services/ -run TestClassifyGoogleAPIError -v`
Expected: FAIL — types not defined

**Step 3: Write the implementation**

```go
// backend/internal/services/google_group_service.go
package services

import (
	"context"
	"fmt"
	"log"
	"net/http"

	admin "google.golang.org/api/admin/directory/v1"
	"google.golang.org/api/googleapi"
)

// GoogleAPIError wraps Google API errors with classification.
type GoogleAPIError struct {
	StatusCode int
	Message    string
	Err        error
}

func (e *GoogleAPIError) Error() string {
	return fmt.Sprintf("google api error (status %d): %s", e.StatusCode, e.Message)
}

func (e *GoogleAPIError) Unwrap() error {
	return e.Err
}

func (e *GoogleAPIError) IsRetryable() bool {
	switch e.StatusCode {
	case http.StatusTooManyRequests, http.StatusInternalServerError,
		http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	case 0:
		return true // Network errors (no status code)
	}
	return false
}

func (e *GoogleAPIError) IsNotFound() bool {
	return e.StatusCode == http.StatusNotFound
}

func classifyError(err error) *GoogleAPIError {
	if err == nil {
		return nil
	}
	var gErr *googleapi.Error
	if ok := errorAs(err, &gErr); ok {
		return &GoogleAPIError{StatusCode: gErr.Code, Message: gErr.Message, Err: err}
	}
	// Network/unknown errors are retryable
	return &GoogleAPIError{StatusCode: 0, Message: err.Error(), Err: err}
}

// errorAs is a wrapper to allow testing without importing errors in this file's tests.
func errorAs(err error, target any) bool {
	switch t := target.(type) {
	case **googleapi.Error:
		var gErr *googleapi.Error
		if ok := isGoogleAPIError(err, &gErr); ok {
			*t = gErr
			return true
		}
	}
	return false
}

func isGoogleAPIError(err error, target **googleapi.Error) bool {
	for e := err; e != nil; {
		if gErr, ok := e.(*googleapi.Error); ok {
			*target = gErr
			return true
		}
		if unwrapper, ok := e.(interface{ Unwrap() error }); ok {
			e = unwrapper.Unwrap()
		} else {
			break
		}
	}
	return false
}

// googleAdminGroupService implements TerraformGroupService using the real Google Admin SDK.
type googleAdminGroupService struct {
	adminService *admin.Service
	auditRepo    interface {
		Create(ctx context.Context, log interface{}) error
	}
}

// NewGoogleAdminGroupService creates a TerraformGroupService backed by real Google API calls.
func NewGoogleAdminGroupService(adminService *admin.Service) TerraformGroupService {
	return &googleAdminGroupService{adminService: adminService}
}

func (s *googleAdminGroupService) AddUserToGroup(ctx context.Context, userEmail, groupEmail string) error {
	member := &admin.Member{
		Email: userEmail,
		Role:  "MEMBER",
	}
	_, err := s.adminService.Members.Insert(groupEmail, member).Context(ctx).Do()
	if err != nil {
		apiErr := classifyError(err)
		if apiErr.StatusCode == http.StatusConflict {
			log.Printf("User %s already in group %s, treating as success", userEmail, groupEmail)
			return nil
		}
		return apiErr
	}
	log.Printf("Added %s to group %s", userEmail, groupEmail)
	return nil
}

func (s *googleAdminGroupService) RemoveUserFromGroup(ctx context.Context, userEmail, groupEmail string) error {
	err := s.adminService.Members.Delete(groupEmail, userEmail).Context(ctx).Do()
	if err != nil {
		apiErr := classifyError(err)
		if apiErr.IsNotFound() {
			log.Printf("User %s not in group %s, treating as success", userEmail, groupEmail)
			return nil
		}
		return apiErr
	}
	log.Printf("Removed %s from group %s", userEmail, groupEmail)
	return nil
}
```

**Step 4: Run tests to verify they pass**

Run: `cd backend && go test ./internal/services/ -run TestClassifyGoogleAPIError -v`
Expected: PASS

**Step 5: Commit**

```bash
git add backend/internal/services/google_group_service.go backend/internal/services/google_group_service_test.go
git commit -m "feat: add Google Admin SDK group service with error classification"
```

---

### Task 5: Fix `GetExpired()` and Update Expiration Service

**Files:**
- Modify: `backend/internal/repositories/user_role_repository.go` (fix `GetExpired`)
- Modify: `backend/internal/repositories/user_role_repository.go` (add `GetActiveCountByUserAndApp`)
- Modify: `backend/internal/services/expiration_service.go` (add revocation task enqueueing)
- Create: `backend/internal/services/expiration_service_test.go`

**Step 1: Write the failing test for expiration with revocation enqueueing**

```go
// backend/internal/services/expiration_service_test.go
package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/yourorg/gatekeeper/internal/models"
)

type mockUserRoleRepo struct{ mock.Mock }

func (m *mockUserRoleRepo) Create(ctx context.Context, ur *models.UserRole) error {
	return m.Called(ctx, ur).Error(0)
}
func (m *mockUserRoleRepo) GetByID(ctx context.Context, id string) (*models.UserRole, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.UserRole), args.Error(1)
}
func (m *mockUserRoleRepo) Update(ctx context.Context, ur *models.UserRole) error {
	return m.Called(ctx, ur).Error(0)
}
func (m *mockUserRoleRepo) GetByUserAndRole(ctx context.Context, userID, roleID string) (*models.UserRole, error) {
	args := m.Called(ctx, userID, roleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.UserRole), args.Error(1)
}
func (m *mockUserRoleRepo) GetActiveByUser(ctx context.Context, userID string) ([]*models.UserRole, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]*models.UserRole), args.Error(1)
}
func (m *mockUserRoleRepo) GetActiveByRole(ctx context.Context, roleID string) ([]*models.UserRole, error) {
	args := m.Called(ctx, roleID)
	return args.Get(0).([]*models.UserRole), args.Error(1)
}
func (m *mockUserRoleRepo) GetExpired(ctx context.Context) ([]*models.UserRole, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.UserRole), args.Error(1)
}
func (m *mockUserRoleRepo) GetByBaseAssignment(ctx context.Context, id string) ([]*models.UserRole, error) {
	args := m.Called(ctx, id)
	return args.Get(0).([]*models.UserRole), args.Error(1)
}
func (m *mockUserRoleRepo) DeactivateExpired(ctx context.Context, id string) error {
	return m.Called(ctx, id).Error(0)
}
func (m *mockUserRoleRepo) UpdateProvisioningStatus(ctx context.Context, userID, roleID, status string) error {
	return m.Called(ctx, userID, roleID, status).Error(0)
}
func (m *mockUserRoleRepo) GetActiveCountByUserAndApp(ctx context.Context, userID, appID, excludeRoleID string) (int64, error) {
	args := m.Called(ctx, userID, appID, excludeRoleID)
	return args.Get(0).(int64), args.Error(1)
}

type mockAuditLogRepo struct{ mock.Mock }

func (m *mockAuditLogRepo) Create(ctx context.Context, log *models.AuditLog) error {
	return m.Called(ctx, log).Error(0)
}
func (m *mockAuditLogRepo) GetByID(ctx context.Context, id string) (*models.AuditLog, error) {
	return nil, nil
}
func (m *mockAuditLogRepo) List(ctx context.Context, f models.AuditLogFilter) ([]*models.AuditLog, int64, error) {
	return nil, 0, nil
}
func (m *mockAuditLogRepo) GetByResourceID(ctx context.Context, id string) ([]*models.AuditLog, error) {
	return nil, nil
}
func (m *mockAuditLogRepo) GetByUserID(ctx context.Context, id string, limit, offset int) ([]*models.AuditLog, int64, error) {
	return nil, 0, nil
}

type mockAccessEventSvc struct{ mock.Mock }

func (m *mockAccessEventSvc) PublishGranted(ctx context.Context, userID, roleID, appID string) error {
	return m.Called(ctx, userID, roleID, appID).Error(0)
}
func (m *mockAccessEventSvc) PublishRevoked(ctx context.Context, userID, roleID, appID string) error {
	return m.Called(ctx, userID, roleID, appID).Error(0)
}
func (m *mockAccessEventSvc) PublishExpired(ctx context.Context, userID, roleID, appID string) error {
	return m.Called(ctx, userID, roleID, appID).Error(0)
}

type mockRevocationTaskRepo struct{ mock.Mock }

func (m *mockRevocationTaskRepo) Create(ctx context.Context, task *models.RevocationTask) error {
	return m.Called(ctx, task).Error(0)
}
func (m *mockRevocationTaskRepo) GetActionable(ctx context.Context) ([]*models.RevocationTask, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*models.RevocationTask), args.Error(1)
}
func (m *mockRevocationTaskRepo) UpdateStatus(ctx context.Context, id string, status models.RevocationTaskStatus, lastError *string) error {
	return m.Called(ctx, id, status, lastError).Error(0)
}
func (m *mockRevocationTaskRepo) MarkCompleted(ctx context.Context, id string) error {
	return m.Called(ctx, id).Error(0)
}
func (m *mockRevocationTaskRepo) MarkFailed(ctx context.Context, id string, errMsg string, nextRetry *time.Time) error {
	return m.Called(ctx, id, errMsg, nextRetry).Error(0)
}

func TestProcessExpiredRole_NewAppAccess_EnqueuesRevocation(t *testing.T) {
	userRoleRepo := &mockUserRoleRepo{}
	auditRepo := &mockAuditLogRepo{}
	accessEventSvc := &mockAccessEventSvc{}
	revocationRepo := &mockRevocationTaskRepo{}

	svc := NewExpirationService(userRoleRepo, auditRepo, accessEventSvc)
	svc.SetRevocationTaskRepo(revocationRepo)

	now := time.Now()
	app := &models.Application{ID: "app-1", Name: "TestApp"}
	role := models.Role{ID: "role-1", Name: "Admin", ApplicationID: "app-1", Application: app}
	expiredRole := &models.UserRole{
		ID:        "ur-1",
		UserID:    "user-1",
		RoleID:    "role-1",
		ExpiresAt: &now,
		IsActive:  true,
		Role:      role,
	}

	userRoleRepo.On("DeactivateExpired", mock.Anything, "ur-1").Return(nil)
	auditRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	// No other active roles in this app — new app access scenario
	userRoleRepo.On("GetActiveCountByUserAndApp", mock.Anything, "user-1", "app-1", "role-1").Return(int64(0), nil)
	revocationRepo.On("Create", mock.Anything, mock.MatchedBy(func(task *models.RevocationTask) bool {
		return task.UserID == "user-1" && task.ApplicationID == "app-1" && task.Action == models.RevocationTaskActionRemoveGroup
	})).Return(nil)

	err := svc.processExpiredRole(context.Background(), expiredRole)
	assert.NoError(t, err)
	revocationRepo.AssertCalled(t, "Create", mock.Anything, mock.Anything)
}

func TestProcessExpiredRole_RoleChange_SkipsRevocation(t *testing.T) {
	userRoleRepo := &mockUserRoleRepo{}
	auditRepo := &mockAuditLogRepo{}
	accessEventSvc := &mockAccessEventSvc{}
	revocationRepo := &mockRevocationTaskRepo{}

	svc := NewExpirationService(userRoleRepo, auditRepo, accessEventSvc)
	svc.SetRevocationTaskRepo(revocationRepo)

	now := time.Now()
	app := &models.Application{ID: "app-1", Name: "TestApp"}
	role := models.Role{ID: "role-1", Name: "Admin", ApplicationID: "app-1", Application: app}
	expiredRole := &models.UserRole{
		ID:        "ur-1",
		UserID:    "user-1",
		RoleID:    "role-1",
		ExpiresAt: &now,
		IsActive:  true,
		Role:      role,
	}

	userRoleRepo.On("DeactivateExpired", mock.Anything, "ur-1").Return(nil)
	auditRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	// User has 1 other active role in this app — role change scenario
	userRoleRepo.On("GetActiveCountByUserAndApp", mock.Anything, "user-1", "app-1", "role-1").Return(int64(1), nil)

	err := svc.processExpiredRole(context.Background(), expiredRole)
	assert.NoError(t, err)
	revocationRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything)
}
```

**Step 2: Run test to verify it fails**

Run: `cd backend && go test ./internal/services/ -run TestProcessExpiredRole -v`
Expected: FAIL — `SetRevocationTaskRepo` and `GetActiveCountByUserAndApp` not defined

**Step 3: Add `GetActiveCountByUserAndApp` to UserRoleRepository**

In `backend/internal/repositories/user_role_repository.go`:

Add to the interface:
```go
GetActiveCountByUserAndApp(ctx context.Context, userID, appID, excludeRoleID string) (int64, error)
```

Add the implementation:
```go
func (r *userRoleRepository) GetActiveCountByUserAndApp(ctx context.Context, userID, appID, excludeRoleID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.UserRole{}).
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ? AND roles.application_id = ? AND user_roles.is_active = ? AND user_roles.role_id != ?",
			userID, appID, true, excludeRoleID).
		Count(&count).Error
	return count, err
}
```

**Step 4: Fix `GetExpired` in the same file**

Replace the stub implementation:
```go
func (r *userRoleRepository) GetExpired(ctx context.Context) ([]*models.UserRole, error) {
	var userRoles []*models.UserRole
	err := r.db.WithContext(ctx).
		Where("is_active = ? AND expires_at IS NOT NULL AND expires_at <= ?", true, time.Now()).
		Preload("User").
		Preload("Role").
		Preload("Role.Application").
		Find(&userRoles).Error
	return userRoles, err
}
```

Add `"time"` to the imports if not already present.

**Step 5: Update ExpirationService to enqueue revocation tasks**

In `backend/internal/services/expiration_service.go`:

Add `revocationTaskRepo` field to the struct:
```go
type ExpirationService struct {
	userRoleRepo       repositories.UserRoleRepository
	auditLogRepo       repositories.AuditLogRepository
	accessEventSvc     AccessEventService
	revocationTaskRepo repositories.RevocationTaskRepository

	interval time.Duration
	stopCh   chan struct{}
	wg       sync.WaitGroup
	running  bool
	mu       sync.Mutex
}
```

Add setter method:
```go
func (s *ExpirationService) SetRevocationTaskRepo(repo repositories.RevocationTaskRepository) {
	s.revocationTaskRepo = repo
}
```

Replace `triggerRevocation` and update `processExpiredRole` to use the new branching logic:
```go
func (s *ExpirationService) processExpiredRole(ctx context.Context, userRole *models.UserRole) error {
	// Mark as inactive
	if err := s.userRoleRepo.DeactivateExpired(ctx, userRole.ID); err != nil {
		return err
	}

	// Create audit log
	metadata := map[string]interface{}{
		"user_id":       userRole.UserID,
		"role_id":       userRole.RoleID,
		"expired_at":    userRole.ExpiresAt,
		"access_source": userRole.AccessSource,
	}

	if userRole.Role.Application != nil {
		metadata["application_id"] = userRole.Role.ApplicationID
		metadata["application_name"] = userRole.Role.Application.Name
	}

	auditLog := models.NewAuditLog(
		&userRole.UserID,
		models.AuditActionRoleExpired,
		models.ResourceTypeRole,
		&userRole.RoleID,
	).WithMetadata(metadata)

	if err := s.auditLogRepo.Create(ctx, auditLog); err != nil {
		log.Printf("Failed to create audit log for expired role %s: %v", userRole.ID, err)
	}

	// Determine revocation behavior
	if userRole.Role.Application != nil {
		s.enqueueRevocationIfNeeded(ctx, userRole)
	}

	log.Printf("Expired access: user=%s role=%s app=%s",
		userRole.UserID,
		userRole.Role.Name,
		userRole.Role.ApplicationID,
	)

	return nil
}

func (s *ExpirationService) enqueueRevocationIfNeeded(ctx context.Context, userRole *models.UserRole) {
	if s.revocationTaskRepo == nil {
		// Fallback to old behavior if revocation repo not configured
		s.triggerRevocation(ctx, userRole)
		return
	}

	app := userRole.Role.Application
	if app == nil {
		return
	}

	// Check if user has other active roles in this application
	otherRoleCount, err := s.userRoleRepo.GetActiveCountByUserAndApp(ctx, userRole.UserID, app.ID, userRole.RoleID)
	if err != nil {
		log.Printf("Failed to check other roles for user=%s app=%s: %v", userRole.UserID, app.ID, err)
		return
	}

	if otherRoleCount > 0 {
		// Role change scenario — user reverts to previous role, no group removal needed
		log.Printf("Skipping revocation: user=%s has %d other active roles in app=%s", userRole.UserID, otherRoleCount, app.Name)
		skipAudit := models.NewAuditLog(
			&userRole.UserID,
			models.AuditActionRevocationSkipped,
			models.ResourceTypeRevocationTask,
			&userRole.RoleID,
		).WithMetadata(map[string]any{
			"application_id":   app.ID,
			"application_name": app.Name,
			"reason":           "user has other active roles in application",
			"other_role_count": otherRoleCount,
		})
		if err := s.auditLogRepo.Create(ctx, skipAudit); err != nil {
			log.Printf("Failed to create skip audit log: %v", err)
		}
		return
	}

	// New app access scenario — enqueue group removal
	task := &models.RevocationTask{
		UserID:        userRole.UserID,
		RoleID:        userRole.RoleID,
		ApplicationID: app.ID,
		Action:        models.RevocationTaskActionRemoveGroup,
		Status:        models.RevocationTaskStatusPending,
	}

	if err := s.revocationTaskRepo.Create(ctx, task); err != nil {
		log.Printf("Failed to enqueue revocation task for user=%s app=%s: %v", userRole.UserID, app.ID, err)
		return
	}

	queueAudit := models.NewAuditLog(
		&userRole.UserID,
		models.AuditActionRevocationQueued,
		models.ResourceTypeRevocationTask,
		&task.ID,
	).WithMetadata(map[string]any{
		"application_id":   app.ID,
		"application_name": app.Name,
		"role_id":          userRole.RoleID,
	})
	if err := s.auditLogRepo.Create(ctx, queueAudit); err != nil {
		log.Printf("Failed to create queue audit log: %v", err)
	}

	log.Printf("Enqueued revocation task: user=%s app=%s", userRole.UserID, app.Name)
}
```

**Step 6: Run tests to verify they pass**

Run: `cd backend && go test ./internal/services/ -run TestProcessExpiredRole -v`
Expected: PASS

**Step 7: Verify full compilation**

Run: `cd backend && go build ./cmd/server`
Expected: Compiles (may need to update main.go later for wiring)

**Step 8: Commit**

```bash
git add backend/internal/repositories/user_role_repository.go backend/internal/services/expiration_service.go backend/internal/services/expiration_service_test.go
git commit -m "feat: wire expiration service to enqueue revocation tasks"
```

---

### Task 6: Revocation Worker

**Files:**
- Create: `backend/internal/services/revocation_worker.go`
- Create: `backend/internal/services/revocation_worker_test.go`

**Step 1: Write the failing test**

```go
// backend/internal/services/revocation_worker_test.go
package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/yourorg/gatekeeper/internal/models"
)

type mockGroupService struct{ mock.Mock }

func (m *mockGroupService) AddUserToGroup(ctx context.Context, userEmail, groupEmail string) error {
	return m.Called(ctx, userEmail, groupEmail).Error(0)
}
func (m *mockGroupService) RemoveUserFromGroup(ctx context.Context, userEmail, groupEmail string) error {
	return m.Called(ctx, userEmail, groupEmail).Error(0)
}

func TestRevocationWorker_ProcessTask_Success(t *testing.T) {
	revocationRepo := &mockRevocationTaskRepo{}
	mappingRepo := &mockAppGroupMappingRepo{}
	userRepo := &mockUserRepoForWorker{}
	groupSvc := &mockGroupService{}
	auditRepo := &mockAuditLogRepo{}
	userRoleRepo := &mockUserRoleRepo{}

	worker := NewRevocationWorker(revocationRepo, mappingRepo, userRepo, groupSvc, auditRepo, userRoleRepo)

	task := &models.RevocationTask{
		ID:            "task-1",
		UserID:        "user-1",
		RoleID:        "role-1",
		ApplicationID: "app-1",
		Action:        models.RevocationTaskActionRemoveGroup,
		Status:        models.RevocationTaskStatusPending,
	}

	revocationRepo.On("UpdateStatus", mock.Anything, "task-1", models.RevocationTaskStatusProcessing, (*string)(nil)).Return(nil)
	mappingRepo.On("GetByApplicationRole", mock.Anything, "app-1", "role-1").Return(&models.ApplicationGroupMapping{GoogleGroupEmail: "group@example.com"}, nil)
	userRepo.On("GetByID", mock.Anything, "user-1").Return(&models.User{Email: "user@example.com"}, nil)
	groupSvc.On("RemoveUserFromGroup", mock.Anything, "user@example.com", "group@example.com").Return(nil)
	revocationRepo.On("MarkCompleted", mock.Anything, "task-1").Return(nil)
	userRoleRepo.On("UpdateProvisioningStatus", mock.Anything, "user-1", "role-1", "revoked").Return(nil)
	auditRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

	err := worker.processTask(context.Background(), task)
	assert.NoError(t, err)
	revocationRepo.AssertCalled(t, "MarkCompleted", mock.Anything, "task-1")
	groupSvc.AssertCalled(t, "RemoveUserFromGroup", mock.Anything, "user@example.com", "group@example.com")
}

func TestRevocationWorker_ProcessTask_RetryableError(t *testing.T) {
	revocationRepo := &mockRevocationTaskRepo{}
	mappingRepo := &mockAppGroupMappingRepo{}
	userRepo := &mockUserRepoForWorker{}
	groupSvc := &mockGroupService{}
	auditRepo := &mockAuditLogRepo{}
	userRoleRepo := &mockUserRoleRepo{}

	worker := NewRevocationWorker(revocationRepo, mappingRepo, userRepo, groupSvc, auditRepo, userRoleRepo)

	task := &models.RevocationTask{
		ID:            "task-1",
		UserID:        "user-1",
		RoleID:        "role-1",
		ApplicationID: "app-1",
		Action:        models.RevocationTaskActionRemoveGroup,
		Status:        models.RevocationTaskStatusPending,
		Attempts:      0,
		MaxAttempts:   3,
	}

	retryableErr := &GoogleAPIError{StatusCode: 429, Message: "rate limited"}

	revocationRepo.On("UpdateStatus", mock.Anything, "task-1", models.RevocationTaskStatusProcessing, (*string)(nil)).Return(nil)
	mappingRepo.On("GetByApplicationRole", mock.Anything, "app-1", "role-1").Return(&models.ApplicationGroupMapping{GoogleGroupEmail: "group@example.com"}, nil)
	userRepo.On("GetByID", mock.Anything, "user-1").Return(&models.User{Email: "user@example.com"}, nil)
	groupSvc.On("RemoveUserFromGroup", mock.Anything, "user@example.com", "group@example.com").Return(retryableErr)
	revocationRepo.On("MarkFailed", mock.Anything, "task-1", mock.Anything, mock.Anything).Return(nil)
	auditRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

	err := worker.processTask(context.Background(), task)
	assert.Error(t, err)
	revocationRepo.AssertCalled(t, "MarkFailed", mock.Anything, "task-1", mock.Anything, mock.Anything)
	revocationRepo.AssertNotCalled(t, "MarkCompleted", mock.Anything, mock.Anything)
}

// Minimal mock for ApplicationGroupMappingRepository (only method used by worker)
type mockAppGroupMappingRepo struct{ mock.Mock }

func (m *mockAppGroupMappingRepo) GetByApplicationRole(ctx context.Context, appID, roleID string) (*models.ApplicationGroupMapping, error) {
	args := m.Called(ctx, appID, roleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ApplicationGroupMapping), args.Error(1)
}

// Minimal mock for UserRepository (only method used by worker)
type mockUserRepoForWorker struct{ mock.Mock }

func (m *mockUserRepoForWorker) GetByID(ctx context.Context, id string) (*models.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}
```

**Step 2: Run test to verify it fails**

Run: `cd backend && go test ./internal/services/ -run TestRevocationWorker -v`
Expected: FAIL — `NewRevocationWorker` not defined

**Step 3: Write the RevocationWorker**

```go
// backend/internal/services/revocation_worker.go
package services

import (
	"context"
	"fmt"
	"log"
	"math"
	"sync"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// RevocationWorkerMappingRepo is the subset of ApplicationGroupMappingRepository needed by the worker.
type RevocationWorkerMappingRepo interface {
	GetByApplicationRole(ctx context.Context, applicationID, roleID string) (*models.ApplicationGroupMapping, error)
}

// RevocationWorkerUserRepo is the subset of UserRepository needed by the worker.
type RevocationWorkerUserRepo interface {
	GetByID(ctx context.Context, id string) (*models.User, error)
}

// RevocationWorker processes revocation tasks from the queue.
type RevocationWorker struct {
	revocationRepo repositories.RevocationTaskRepository
	mappingRepo    RevocationWorkerMappingRepo
	userRepo       RevocationWorkerUserRepo
	groupSvc       TerraformGroupService
	auditRepo      repositories.AuditLogRepository
	userRoleRepo   repositories.UserRoleRepository

	interval time.Duration
	stopCh   chan struct{}
	wg       sync.WaitGroup
	running  bool
	mu       sync.Mutex
}

func NewRevocationWorker(
	revocationRepo repositories.RevocationTaskRepository,
	mappingRepo RevocationWorkerMappingRepo,
	userRepo RevocationWorkerUserRepo,
	groupSvc TerraformGroupService,
	auditRepo repositories.AuditLogRepository,
	userRoleRepo repositories.UserRoleRepository,
) *RevocationWorker {
	return &RevocationWorker{
		revocationRepo: revocationRepo,
		mappingRepo:    mappingRepo,
		userRepo:       userRepo,
		groupSvc:       groupSvc,
		auditRepo:      auditRepo,
		userRoleRepo:   userRoleRepo,
		interval:       30 * time.Second,
		stopCh:         make(chan struct{}),
	}
}

func (w *RevocationWorker) Start() {
	w.mu.Lock()
	if w.running {
		w.mu.Unlock()
		return
	}
	w.running = true
	w.mu.Unlock()

	w.wg.Add(1)
	go w.run()
	log.Printf("Revocation worker started (interval: %v)", w.interval)
}

func (w *RevocationWorker) Stop() {
	w.mu.Lock()
	if !w.running {
		w.mu.Unlock()
		return
	}
	w.running = false
	w.mu.Unlock()

	close(w.stopCh)
	w.wg.Wait()
	log.Println("Revocation worker stopped")
}

func (w *RevocationWorker) run() {
	defer w.wg.Done()

	w.processPendingTasks()

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.processPendingTasks()
		case <-w.stopCh:
			return
		}
	}
}

func (w *RevocationWorker) processPendingTasks() {
	ctx := context.Background()

	tasks, err := w.revocationRepo.GetActionable(ctx)
	if err != nil {
		log.Printf("Error fetching revocation tasks: %v", err)
		return
	}

	if len(tasks) == 0 {
		return
	}

	log.Printf("Processing %d revocation tasks", len(tasks))

	for _, task := range tasks {
		if err := w.processTask(ctx, task); err != nil {
			log.Printf("Error processing revocation task %s: %v", task.ID, err)
		}
	}
}

func (w *RevocationWorker) processTask(ctx context.Context, task *models.RevocationTask) error {
	// Mark as processing
	if err := w.revocationRepo.UpdateStatus(ctx, task.ID, models.RevocationTaskStatusProcessing, nil); err != nil {
		return fmt.Errorf("failed to mark task as processing: %w", err)
	}

	// Look up group mapping
	mapping, err := w.mappingRepo.GetByApplicationRole(ctx, task.ApplicationID, task.RoleID)
	if err != nil {
		errMsg := fmt.Sprintf("no group mapping found: %v", err)
		w.revocationRepo.MarkFailed(ctx, task.ID, errMsg, nil)
		return fmt.Errorf("group mapping lookup failed: %w", err)
	}

	// Look up user
	user, err := w.userRepo.GetByID(ctx, task.UserID)
	if err != nil {
		errMsg := fmt.Sprintf("user not found: %v", err)
		w.revocationRepo.MarkFailed(ctx, task.ID, errMsg, nil)
		return fmt.Errorf("user lookup failed: %w", err)
	}

	// Execute group removal
	if err := w.groupSvc.RemoveUserFromGroup(ctx, user.Email, mapping.GoogleGroupEmail); err != nil {
		return w.handleTaskError(ctx, task, err)
	}

	// Success
	if err := w.revocationRepo.MarkCompleted(ctx, task.ID); err != nil {
		log.Printf("Failed to mark revocation task %s as completed: %v", task.ID, err)
	}

	// Update provisioning status
	if err := w.userRoleRepo.UpdateProvisioningStatus(ctx, task.UserID, task.RoleID, "revoked"); err != nil {
		log.Printf("Failed to update provisioning status for user=%s role=%s: %v", task.UserID, task.RoleID, err)
	}

	// Audit
	completedAudit := models.NewAuditLog(
		&task.UserID,
		models.AuditActionRevocationCompleted,
		models.ResourceTypeRevocationTask,
		&task.ID,
	).WithMetadata(map[string]any{
		"application_id":     task.ApplicationID,
		"role_id":            task.RoleID,
		"user_email":         user.Email,
		"google_group_email": mapping.GoogleGroupEmail,
	})
	if err := w.auditRepo.Create(ctx, completedAudit); err != nil {
		log.Printf("Failed to create completion audit log: %v", err)
	}

	log.Printf("Revocation completed: user=%s group=%s", user.Email, mapping.GoogleGroupEmail)
	return nil
}

func (w *RevocationWorker) handleTaskError(ctx context.Context, task *models.RevocationTask, err error) error {
	apiErr, ok := err.(*GoogleAPIError)

	nextAttempt := task.Attempts + 1
	if ok && !apiErr.IsRetryable() {
		// Permanent failure
		errMsg := fmt.Sprintf("permanent error: %v", err)
		w.revocationRepo.MarkFailed(ctx, task.ID, errMsg, nil)
		w.createFailedAudit(ctx, task, errMsg, nextAttempt)
		return fmt.Errorf("permanent revocation failure: %w", err)
	}

	// Retryable failure — exponential backoff: 1min, 5min, 25min
	backoff := time.Duration(math.Pow(5, float64(task.Attempts))) * time.Minute
	nextRetry := time.Now().Add(backoff)
	errMsg := fmt.Sprintf("retryable error (attempt %d/%d): %v", nextAttempt, task.MaxAttempts, err)

	w.revocationRepo.MarkFailed(ctx, task.ID, errMsg, &nextRetry)

	if nextAttempt >= task.MaxAttempts {
		w.createFailedAudit(ctx, task, errMsg, nextAttempt)
	}

	return fmt.Errorf("revocation failed, will retry: %w", err)
}

func (w *RevocationWorker) createFailedAudit(ctx context.Context, task *models.RevocationTask, errMsg string, attempts int) {
	failedAudit := models.NewAuditLog(
		&task.UserID,
		models.AuditActionRevocationFailed,
		models.ResourceTypeRevocationTask,
		&task.ID,
	).WithMetadata(map[string]any{
		"application_id": task.ApplicationID,
		"role_id":        task.RoleID,
		"error":          errMsg,
		"attempts":       attempts,
	})
	if err := w.auditRepo.Create(ctx, failedAudit); err != nil {
		log.Printf("Failed to create failure audit log: %v", err)
	}
}

func (w *RevocationWorker) SetInterval(d time.Duration) {
	w.interval = d
}
```

**Step 4: Run tests to verify they pass**

Run: `cd backend && go test ./internal/services/ -run TestRevocationWorker -v`
Expected: PASS

**Step 5: Commit**

```bash
git add backend/internal/services/revocation_worker.go backend/internal/services/revocation_worker_test.go
git commit -m "feat: add revocation worker with retry and exponential backoff"
```

---

### Task 7: Configuration & Main Wiring

**Files:**
- Modify: `backend/pkg/config/config.go` (add `GOOGLE_GROUP_AUTO_REVOKE`)
- Modify: `backend/cmd/server/main.go` (wire revocation worker + real group service)

**Step 1: Add config field**

In `backend/pkg/config/config.go`, add to Config struct:
```go
	GoogleGroupAutoRevoke bool
```

In the `Load()` function, add:
```go
	GoogleGroupAutoRevoke: getEnv("GOOGLE_GROUP_AUTO_REVOKE", "false") == "true",
```

**Step 2: Wire services in main.go**

Add revocation repository initialization alongside other repos:
```go
revocationTaskRepo := repositories.NewRevocationTaskRepository(db)
```

Set revocation task repo on expiration service:
```go
expirationService.SetRevocationTaskRepo(revocationTaskRepo)
```

Create the revocation worker with the appropriate group service:
```go
// Choose group service based on config
var revocationGroupSvc services.TerraformGroupService
if cfg.GoogleGroupAutoRevoke && workspaceClient != nil {
	revocationGroupSvc = services.NewGoogleAdminGroupService(workspaceClient.GetAdminService())
	log.Println("Revocation worker using real Google Admin SDK for group removal")
} else {
	revocationGroupSvc = logOnlyGroupSvc
	log.Println("Revocation worker using log-only group service")
}

revocationWorker := services.NewRevocationWorker(
	revocationTaskRepo,
	appGroupMappingRepo,
	userRepo,
	revocationGroupSvc,
	auditLogRepo,
	userRoleRepo,
)
```

Start/stop the worker alongside other background services:
```go
revocationWorker.Start()
defer revocationWorker.Stop()
```

**Step 3: Expose Admin SDK service from workspace client**

Check if `WorkspaceClient` already exposes the admin service. If not, add a getter method to `backend/internal/integrations/google/workspace.go`:
```go
func (c *WorkspaceClient) GetAdminService() *admin.Service {
	return c.service
}
```

**Step 4: Verify compilation**

Run: `cd backend && go build ./cmd/server`
Expected: Compiles successfully

**Step 5: Commit**

```bash
git add backend/pkg/config/config.go backend/cmd/server/main.go backend/internal/integrations/google/workspace.go
git commit -m "feat: wire revocation worker and Google group service into main"
```

---

### Task 8: Update Documentation

**Files:**
- Modify: `CLAUDE.md` (update implementation status)
- Modify: `docs/api-endpoints.md` (if any new endpoints)

**Step 1: Update CLAUDE.md implementation status**

In the "Completed & Active" section, update item 11 (Expiration Service):
```
11. **Expiration & Revocation Service**: Automated access expiration (every 5 min) with event-driven revocation worker (every 30s); new-app access expires with Google Group removal via Admin SDK; role-change access reverts to previous role; retry with exponential backoff (3 attempts)
```

Remove "Expiration → Revocation" from the "Next Steps" section since it's now implemented.

**Step 2: Commit**

```bash
git add CLAUDE.md
git commit -m "docs: update implementation status for expiration and revocation"
```

---

### Task 9: Integration Verification

**Step 1: Start the database**

Run: `docker compose up -d`

**Step 2: Run all tests**

Run: `cd backend && go test ./internal/... -v`
Expected: All tests pass

**Step 3: Start the server and verify migration runs**

Run: `cd backend && go run ./cmd/server`
Expected: Server starts, logs show:
- "Access expiration service started"
- "Revocation worker started"
- Migration 000015 runs successfully (revocation_tasks table created)

**Step 4: Verify table exists**

Run: `docker exec $(docker ps -q --filter "ancestor=postgres:15" --filter "publish=5432") psql -U gatekeeper -d gatekeeper -c "\d revocation_tasks"`
Expected: Table schema displayed with all columns

**Step 5: Commit any final fixes**

If any fixes were needed, commit them with an appropriate message.
