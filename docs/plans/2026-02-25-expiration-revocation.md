# Expiration → Revocation Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Wire the expiration service to automatically revoke Google Group membership when time-bound access expires, using NATS JetStream for event-driven revocation with durable retry logic.

**Architecture:** Expiration service detects expired roles and publishes revocation events to a NATS JetStream stream. A revocation consumer subscribes to the stream and calls Google Admin SDK to remove group membership. JetStream handles durability, at-least-once delivery, and retry via NAK with delay. Two expiration behaviors: new-app access removes group membership; role-change within same app just deactivates the expired role.

**Tech Stack:** Go, GORM, PostgreSQL, NATS JetStream (`github.com/nats-io/nats.go`), Google Admin SDK (`google.golang.org/api/admin/directory/v1`), testify

---

### Task 1: NATS Infrastructure Setup

**Files:**
- Modify: `docker-compose.yml` (add NATS service)
- Modify: `backend/pkg/config/config.go` (add NATS + revocation config)
- Modify: `backend/go.mod` (add nats.go dependency)

**Step 1: Add NATS to Docker Compose**

Add to `docker-compose.yml` services section:

```yaml
  nats:
    image: nats:2.10-alpine
    command: ["--jetstream", "--store_dir", "/data"]
    ports:
      - "4222:4222"
      - "8222:8222"
    volumes:
      - nats_data:/data
    healthcheck:
      test: ["CMD", "nats-server", "--signal", "ldm"]
      interval: 30s
      timeout: 10s
      retries: 3
```

Add `nats_data:` to the volumes section.

**Step 2: Add NATS dependency**

Run: `cd backend && go get github.com/nats-io/nats.go@latest`

**Step 3: Add config fields**

In `backend/pkg/config/config.go`, add to Config struct:

```go
	// NATS
	NatsURL string

	// Revocation
	GoogleGroupAutoRevoke bool
```

In the `Load()` function, add:

```go
	NatsURL:               getEnv("NATS_URL", "nats://localhost:4222"),
	GoogleGroupAutoRevoke: getEnv("GOOGLE_GROUP_AUTO_REVOKE", "false") == "true",
```

**Step 4: Verify compilation**

Run: `cd backend && go build ./cmd/server`
Expected: Compiles successfully

**Step 5: Commit**

```bash
git add docker-compose.yml backend/go.mod backend/go.sum backend/pkg/config/config.go
git commit -m "feat: add NATS JetStream infrastructure and config"
```

---

### Task 2: Database Migration — expires_at Index

**Files:**
- Create: `backend/migrations/000015_user_roles_expires_at_index.up.sql`
- Create: `backend/migrations/000015_user_roles_expires_at_index.down.sql`
- Modify: `backend/migrations/000000_bootstrap.up.sql` (append index)

**Step 1: Write the up migration**

```sql
-- backend/migrations/000015_user_roles_expires_at_index.up.sql
CREATE INDEX idx_user_roles_expires_at ON user_roles(expires_at) WHERE is_active = true AND expires_at IS NOT NULL;
```

**Step 2: Write the down migration**

```sql
-- backend/migrations/000015_user_roles_expires_at_index.down.sql
DROP INDEX IF EXISTS idx_user_roles_expires_at;
```

**Step 3: Append to bootstrap migration**

Add the index to the end of `backend/migrations/000000_bootstrap.up.sql`, after the existing `user_roles` indexes:

```sql
CREATE INDEX idx_user_roles_expires_at ON user_roles(expires_at) WHERE is_active = true AND expires_at IS NOT NULL;
```

**Step 4: Verify compilation**

Run: `cd backend && go build ./cmd/server`
Expected: Compiles (embed.FS picks up new SQL files automatically)

**Step 5: Commit**

```bash
git add backend/migrations/
git commit -m "feat: add partial index on user_roles.expires_at for expiration queries"
```

---

### Task 3: Audit Actions + RevocationEvent Model

**Files:**
- Modify: `backend/internal/models/audit_log.go` (add new audit actions + resource type)
- Create: `backend/internal/models/revocation_event.go` (NATS message payload)

**Step 1: Add new audit actions to `backend/internal/models/audit_log.go`**

Add to the existing `AuditAction` const block:

```go
	// Revocation actions
	AuditActionRevocationQueued    AuditAction = "revocation.queued"
	AuditActionRevocationCompleted AuditAction = "revocation.completed"
	AuditActionRevocationFailed    AuditAction = "revocation.failed"
	AuditActionRevocationSkipped   AuditAction = "revocation.skipped"
```

Add to the `ResourceType` const block:

```go
	ResourceTypeRevocationTask ResourceType = "revocation_task"
```

**Step 2: Create the NATS message payload model**

```go
// backend/internal/models/revocation_event.go
package models

import "time"

// RevocationEvent is the payload published to NATS JetStream for revocation processing.
type RevocationEvent struct {
	UserID        string    `json:"user_id"`
	RoleID        string    `json:"role_id"`
	ApplicationID string    `json:"application_id"`
	UserEmail     string    `json:"user_email"`
	Action        string    `json:"action"`
	PublishedAt   time.Time `json:"published_at"`
}
```

**Step 3: Verify compilation**

Run: `cd backend && go build ./cmd/server`
Expected: Compiles successfully

**Step 4: Commit**

```bash
git add backend/internal/models/
git commit -m "feat: add revocation audit actions and NATS event model"
```

---

### Task 4: NATS Connection & JetStream Stream Setup

**Files:**
- Create: `backend/internal/natsconn/natsconn.go`
- Create: `backend/internal/natsconn/natsconn_test.go`

**Step 1: Write the failing test**

```go
// backend/internal/natsconn/natsconn_test.go
package natsconn

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStreamConfig(t *testing.T) {
	cfg := RevocationStreamConfig()
	assert.Equal(t, "REVOCATION", cfg.Name)
	assert.Contains(t, cfg.Subjects, "revocation.>")
}
```

**Step 2: Run test to verify it fails**

Run: `cd backend && go test ./internal/natsconn/ -run TestStreamConfig -v`
Expected: FAIL — package/function not defined

**Step 3: Write the implementation**

```go
// backend/internal/natsconn/natsconn.go
package natsconn

import (
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

const (
	StreamName          = "REVOCATION"
	SubjectRemoveGroup  = "revocation.remove_group"
	ConsumerName        = "revocation-worker"
	MaxDeliverAttempts  = 3
)

func Connect(natsURL string) (*nats.Conn, error) {
	nc, err := nats.Connect(natsURL,
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(-1),
		nats.ReconnectWait(2*time.Second),
		nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
			log.Printf("NATS disconnected: %v", err)
		}),
		nats.ReconnectHandler(func(_ *nats.Conn) {
			log.Println("NATS reconnected")
		}),
	)
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}
	log.Printf("Connected to NATS at %s", natsURL)
	return nc, nil
}

func RevocationStreamConfig() jetstream.StreamConfig {
	return jetstream.StreamConfig{
		Name:      StreamName,
		Subjects:  []string{"revocation.>"},
		Retention: jetstream.WorkQueuePolicy,
		MaxAge:    24 * time.Hour,
		Storage:   jetstream.FileStorage,
	}
}

func RevocationConsumerConfig() jetstream.ConsumerConfig {
	return jetstream.ConsumerConfig{
		Name:          ConsumerName,
		Durable:       ConsumerName,
		AckWait:       30 * time.Second,
		MaxDeliver:    MaxDeliverAttempts,
		BackOff:       []time.Duration{1 * time.Minute, 5 * time.Minute, 25 * time.Minute},
		FilterSubject: SubjectRemoveGroup,
	}
}
```

**Step 4: Run tests to verify they pass**

Run: `cd backend && go test ./internal/natsconn/ -run TestStreamConfig -v`
Expected: PASS

**Step 5: Commit**

```bash
git add backend/internal/natsconn/
git commit -m "feat: add NATS connection and JetStream stream configuration"
```

---

### Task 5: Google Admin Group Service (Real API)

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

func TestGoogleAPIError_Retryable(t *testing.T) {
	err := &GoogleAPIError{StatusCode: 429, Message: "rate limit"}
	assert.True(t, err.IsRetryable())

	err = &GoogleAPIError{StatusCode: 503, Message: "service unavailable"}
	assert.True(t, err.IsRetryable())
}

func TestGoogleAPIError_Permanent(t *testing.T) {
	err := &GoogleAPIError{StatusCode: 404, Message: "not found"}
	assert.False(t, err.IsRetryable())
	assert.True(t, err.IsNotFound())

	err = &GoogleAPIError{StatusCode: 403, Message: "forbidden"}
	assert.False(t, err.IsRetryable())
}

func TestClassifyError_GenericError(t *testing.T) {
	result := classifyError(errors.New("connection refused"))
	assert.True(t, result.IsRetryable())
}
```

**Step 2: Run test to verify it fails**

Run: `cd backend && go test ./internal/services/ -run TestGoogleAPIError -v`
Expected: FAIL — types not defined

**Step 3: Write the implementation**

```go
// backend/internal/services/google_group_service.go
package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"

	admin "google.golang.org/api/admin/directory/v1"
	"google.golang.org/api/googleapi"
)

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
		return true // Network errors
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
	if errors.As(err, &gErr) {
		return &GoogleAPIError{StatusCode: gErr.Code, Message: gErr.Message, Err: err}
	}
	return &GoogleAPIError{StatusCode: 0, Message: err.Error(), Err: err}
}

type googleAdminGroupService struct {
	adminService *admin.Service
}

func NewGoogleAdminGroupService(adminService *admin.Service) TerraformGroupService {
	return &googleAdminGroupService{adminService: adminService}
}

func (s *googleAdminGroupService) AddUserToGroup(ctx context.Context, userEmail, groupEmail string) error {
	member := &admin.Member{Email: userEmail, Role: "MEMBER"}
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

Run: `cd backend && go test ./internal/services/ -run "TestGoogleAPIError|TestClassifyError" -v`
Expected: PASS

**Step 5: Commit**

```bash
git add backend/internal/services/google_group_service.go backend/internal/services/google_group_service_test.go
git commit -m "feat: add Google Admin SDK group service with error classification"
```

---

### Task 6: Fix `GetExpired()` and Update Expiration Service

**Files:**
- Modify: `backend/internal/repositories/user_role_repository.go` (fix `GetExpired`, add `GetActiveCountByUserAndApp`)
- Modify: `backend/internal/services/expiration_service.go` (add NATS publishing + branching logic)
- Create: `backend/internal/services/expiration_service_test.go`

**Step 1: Write the failing test**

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

// --- Mocks ---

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

type mockRevocationPublisher struct{ mock.Mock }

func (m *mockRevocationPublisher) PublishRevocation(ctx context.Context, event models.RevocationEvent) error {
	return m.Called(ctx, event).Error(0)
}

// --- Tests ---

func TestProcessExpiredRole_NewAppAccess_PublishesRevocation(t *testing.T) {
	userRoleRepo := &mockUserRoleRepo{}
	auditRepo := &mockAuditLogRepo{}
	accessEventSvc := &mockAccessEventSvc{}
	publisher := &mockRevocationPublisher{}

	svc := NewExpirationService(userRoleRepo, auditRepo, accessEventSvc)
	svc.SetRevocationPublisher(publisher)

	now := time.Now()
	app := &models.Application{ID: "app-1", Name: "TestApp"}
	role := models.Role{ID: "role-1", Name: "Admin", ApplicationID: "app-1", Application: app}
	userRole := &models.UserRole{
		ID:        "ur-1",
		UserID:    "user-1",
		RoleID:    "role-1",
		ExpiresAt: &now,
		IsActive:  true,
		Role:      role,
		User:      models.User{ID: "user-1", Email: "user@example.com"},
	}

	userRoleRepo.On("DeactivateExpired", mock.Anything, "ur-1").Return(nil)
	auditRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	userRoleRepo.On("GetActiveCountByUserAndApp", mock.Anything, "user-1", "app-1", "role-1").Return(int64(0), nil)
	publisher.On("PublishRevocation", mock.Anything, mock.MatchedBy(func(event models.RevocationEvent) bool {
		return event.UserID == "user-1" && event.ApplicationID == "app-1" && event.Action == "remove_group"
	})).Return(nil)

	err := svc.processExpiredRole(context.Background(), userRole)
	assert.NoError(t, err)
	publisher.AssertCalled(t, "PublishRevocation", mock.Anything, mock.Anything)
}

func TestProcessExpiredRole_RoleChange_SkipsRevocation(t *testing.T) {
	userRoleRepo := &mockUserRoleRepo{}
	auditRepo := &mockAuditLogRepo{}
	accessEventSvc := &mockAccessEventSvc{}
	publisher := &mockRevocationPublisher{}

	svc := NewExpirationService(userRoleRepo, auditRepo, accessEventSvc)
	svc.SetRevocationPublisher(publisher)

	now := time.Now()
	app := &models.Application{ID: "app-1", Name: "TestApp"}
	role := models.Role{ID: "role-1", Name: "Admin", ApplicationID: "app-1", Application: app}
	userRole := &models.UserRole{
		ID:        "ur-1",
		UserID:    "user-1",
		RoleID:    "role-1",
		ExpiresAt: &now,
		IsActive:  true,
		Role:      role,
		User:      models.User{ID: "user-1", Email: "user@example.com"},
	}

	userRoleRepo.On("DeactivateExpired", mock.Anything, "ur-1").Return(nil)
	auditRepo.On("Create", mock.Anything, mock.Anything).Return(nil)
	// User has 1 other active role — role change scenario
	userRoleRepo.On("GetActiveCountByUserAndApp", mock.Anything, "user-1", "app-1", "role-1").Return(int64(1), nil)

	err := svc.processExpiredRole(context.Background(), userRole)
	assert.NoError(t, err)
	publisher.AssertNotCalled(t, "PublishRevocation", mock.Anything, mock.Anything)
}
```

**Step 2: Run test to verify it fails**

Run: `cd backend && go test ./internal/services/ -run TestProcessExpiredRole -v`
Expected: FAIL — `SetRevocationPublisher`, `GetActiveCountByUserAndApp` not defined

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

Add `"time"` to imports if missing.

**Step 4: Fix `GetExpired` in the same file**

Replace the stub:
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

**Step 5: Define RevocationPublisher interface and update ExpirationService**

In `backend/internal/services/expiration_service.go`:

Add the publisher interface:
```go
// RevocationPublisher publishes revocation events to the message queue.
type RevocationPublisher interface {
	PublishRevocation(ctx context.Context, event models.RevocationEvent) error
}
```

Add `revocationPublisher` field to the struct:
```go
type ExpirationService struct {
	userRoleRepo         repositories.UserRoleRepository
	auditLogRepo         repositories.AuditLogRepository
	accessEventSvc       AccessEventService
	revocationPublisher  RevocationPublisher

	interval time.Duration
	stopCh   chan struct{}
	wg       sync.WaitGroup
	running  bool
	mu       sync.Mutex
}
```

Add setter:
```go
func (s *ExpirationService) SetRevocationPublisher(pub RevocationPublisher) {
	s.revocationPublisher = pub
}
```

Replace `processExpiredRole` and `triggerRevocation` with:
```go
func (s *ExpirationService) processExpiredRole(ctx context.Context, userRole *models.UserRole) error {
	if err := s.userRoleRepo.DeactivateExpired(ctx, userRole.ID); err != nil {
		return err
	}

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

	if userRole.Role.Application != nil {
		s.enqueueRevocationIfNeeded(ctx, userRole)
	}

	log.Printf("Expired access: user=%s role=%s app=%s",
		userRole.UserID, userRole.Role.Name, userRole.Role.ApplicationID)
	return nil
}

func (s *ExpirationService) enqueueRevocationIfNeeded(ctx context.Context, userRole *models.UserRole) {
	app := userRole.Role.Application
	if app == nil {
		return
	}

	if s.revocationPublisher == nil {
		s.triggerRevocation(ctx, userRole)
		return
	}

	otherRoleCount, err := s.userRoleRepo.GetActiveCountByUserAndApp(ctx, userRole.UserID, app.ID, userRole.RoleID)
	if err != nil {
		log.Printf("Failed to check other roles for user=%s app=%s: %v", userRole.UserID, app.ID, err)
		return
	}

	if otherRoleCount > 0 {
		log.Printf("Skipping revocation: user=%s has %d other active roles in app=%s",
			userRole.UserID, otherRoleCount, app.Name)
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

	event := models.RevocationEvent{
		UserID:        userRole.UserID,
		RoleID:        userRole.RoleID,
		ApplicationID: app.ID,
		UserEmail:     userRole.User.Email,
		Action:        "remove_group",
		PublishedAt:   time.Now(),
	}

	if err := s.revocationPublisher.PublishRevocation(ctx, event); err != nil {
		log.Printf("Failed to publish revocation event for user=%s app=%s: %v",
			userRole.UserID, app.ID, err)
		return
	}

	queueAudit := models.NewAuditLog(
		&userRole.UserID,
		models.AuditActionRevocationQueued,
		models.ResourceTypeRevocationTask,
		&userRole.RoleID,
	).WithMetadata(map[string]any{
		"application_id":   app.ID,
		"application_name": app.Name,
		"role_id":          userRole.RoleID,
	})
	if err := s.auditLogRepo.Create(ctx, queueAudit); err != nil {
		log.Printf("Failed to create queue audit log: %v", err)
	}

	log.Printf("Published revocation event: user=%s app=%s", userRole.UserID, app.Name)
}
```

**Step 6: Run tests to verify they pass**

Run: `cd backend && go test ./internal/services/ -run TestProcessExpiredRole -v`
Expected: PASS

**Step 7: Verify full compilation**

Run: `cd backend && go build ./cmd/server`
Expected: Compiles

**Step 8: Commit**

```bash
git add backend/internal/repositories/user_role_repository.go backend/internal/services/expiration_service.go backend/internal/services/expiration_service_test.go
git commit -m "feat: wire expiration service to publish revocation events via NATS"
```

---

### Task 7: NATS Revocation Publisher

**Files:**
- Create: `backend/internal/services/revocation_publisher.go`
- Create: `backend/internal/services/revocation_publisher_test.go`

**Step 1: Write the failing test**

```go
// backend/internal/services/revocation_publisher_test.go
package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/natsconn"
)

func TestNatsRevocationPublisher_MarshalEvent(t *testing.T) {
	event := models.RevocationEvent{
		UserID:        "user-1",
		RoleID:        "role-1",
		ApplicationID: "app-1",
		UserEmail:     "user@example.com",
		Action:        "remove_group",
		PublishedAt:   time.Now(),
	}

	subject := natsconn.SubjectRemoveGroup
	assert.Equal(t, "revocation.remove_group", subject)
	assert.Equal(t, "remove_group", event.Action)
}
```

**Step 2: Run test to verify it passes** (this is a structural sanity test)

Run: `cd backend && go test ./internal/services/ -run TestNatsRevocationPublisher -v`
Expected: PASS

**Step 3: Write the NATS publisher implementation**

```go
// backend/internal/services/revocation_publisher.go
package services

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/natsconn"
)

type natsRevocationPublisher struct {
	js jetstream.JetStream
}

func NewNatsRevocationPublisher(js jetstream.JetStream) RevocationPublisher {
	return &natsRevocationPublisher{js: js}
}

func (p *natsRevocationPublisher) PublishRevocation(ctx context.Context, event models.RevocationEvent) error {
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal revocation event: %w", err)
	}

	_, err = p.js.Publish(ctx, natsconn.SubjectRemoveGroup, data)
	if err != nil {
		return fmt.Errorf("publish revocation event: %w", err)
	}

	return nil
}
```

**Step 4: Verify compilation**

Run: `cd backend && go build ./cmd/server`
Expected: Compiles

**Step 5: Commit**

```bash
git add backend/internal/services/revocation_publisher.go backend/internal/services/revocation_publisher_test.go
git commit -m "feat: add NATS JetStream revocation publisher"
```

---

### Task 8: Revocation Consumer (Worker)

**Files:**
- Create: `backend/internal/services/revocation_consumer.go`
- Create: `backend/internal/services/revocation_consumer_test.go`

**Step 1: Write the failing test**

```go
// backend/internal/services/revocation_consumer_test.go
package services

import (
	"context"
	"testing"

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

type mockAppGroupMappingRepo struct{ mock.Mock }

func (m *mockAppGroupMappingRepo) GetByApplicationRole(ctx context.Context, appID, roleID string) (*models.ApplicationGroupMapping, error) {
	args := m.Called(ctx, appID, roleID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.ApplicationGroupMapping), args.Error(1)
}

func TestRevocationConsumer_HandleEvent_Success(t *testing.T) {
	groupSvc := &mockGroupService{}
	mappingRepo := &mockAppGroupMappingRepo{}
	auditRepo := &mockAuditLogRepo{}
	userRoleRepo := &mockUserRoleRepo{}

	consumer := NewRevocationConsumer(groupSvc, mappingRepo, auditRepo, userRoleRepo)

	event := models.RevocationEvent{
		UserID:        "user-1",
		RoleID:        "role-1",
		ApplicationID: "app-1",
		UserEmail:     "user@example.com",
		Action:        "remove_group",
	}

	mappingRepo.On("GetByApplicationRole", mock.Anything, "app-1", "role-1").
		Return(&models.ApplicationGroupMapping{GoogleGroupEmail: "group@example.com"}, nil)
	groupSvc.On("RemoveUserFromGroup", mock.Anything, "user@example.com", "group@example.com").Return(nil)
	userRoleRepo.On("UpdateProvisioningStatus", mock.Anything, "user-1", "role-1", "revoked").Return(nil)
	auditRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

	err := consumer.handleEvent(context.Background(), event)
	assert.NoError(t, err)
	groupSvc.AssertCalled(t, "RemoveUserFromGroup", mock.Anything, "user@example.com", "group@example.com")
	userRoleRepo.AssertCalled(t, "UpdateProvisioningStatus", mock.Anything, "user-1", "role-1", "revoked")
}

func TestRevocationConsumer_HandleEvent_RetryableError(t *testing.T) {
	groupSvc := &mockGroupService{}
	mappingRepo := &mockAppGroupMappingRepo{}
	auditRepo := &mockAuditLogRepo{}
	userRoleRepo := &mockUserRoleRepo{}

	consumer := NewRevocationConsumer(groupSvc, mappingRepo, auditRepo, userRoleRepo)

	event := models.RevocationEvent{
		UserID:        "user-1",
		RoleID:        "role-1",
		ApplicationID: "app-1",
		UserEmail:     "user@example.com",
		Action:        "remove_group",
	}

	mappingRepo.On("GetByApplicationRole", mock.Anything, "app-1", "role-1").
		Return(&models.ApplicationGroupMapping{GoogleGroupEmail: "group@example.com"}, nil)
	groupSvc.On("RemoveUserFromGroup", mock.Anything, "user@example.com", "group@example.com").
		Return(&GoogleAPIError{StatusCode: 429, Message: "rate limited"})

	err := consumer.handleEvent(context.Background(), event)
	assert.Error(t, err)
	// Should be a retryable error — NATS will NAK and redeliver
	var apiErr *GoogleAPIError
	assert.ErrorAs(t, err, &apiErr)
	assert.True(t, apiErr.IsRetryable())
}
```

**Step 2: Run test to verify it fails**

Run: `cd backend && go test ./internal/services/ -run TestRevocationConsumer -v`
Expected: FAIL — `NewRevocationConsumer` not defined

**Step 3: Write the consumer implementation**

```go
// backend/internal/services/revocation_consumer.go
package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/natsconn"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// RevocationConsumerMappingRepo is the subset of ApplicationGroupMappingRepository needed by the consumer.
type RevocationConsumerMappingRepo interface {
	GetByApplicationRole(ctx context.Context, applicationID, roleID string) (*models.ApplicationGroupMapping, error)
}

// RevocationConsumer processes revocation events from NATS JetStream.
type RevocationConsumer struct {
	groupSvc     TerraformGroupService
	mappingRepo  RevocationConsumerMappingRepo
	auditRepo    repositories.AuditLogRepository
	userRoleRepo repositories.UserRoleRepository

	consumerCtx jetstream.ConsumeContext
	stopOnce    sync.Once
}

func NewRevocationConsumer(
	groupSvc TerraformGroupService,
	mappingRepo RevocationConsumerMappingRepo,
	auditRepo repositories.AuditLogRepository,
	userRoleRepo repositories.UserRoleRepository,
) *RevocationConsumer {
	return &RevocationConsumer{
		groupSvc:     groupSvc,
		mappingRepo:  mappingRepo,
		auditRepo:    auditRepo,
		userRoleRepo: userRoleRepo,
	}
}

func (c *RevocationConsumer) Start(js jetstream.JetStream) error {
	ctx := context.Background()

	stream, err := js.CreateOrUpdateStream(ctx, natsconn.RevocationStreamConfig())
	if err != nil {
		return fmt.Errorf("create revocation stream: %w", err)
	}

	consumer, err := stream.CreateOrUpdateConsumer(ctx, natsconn.RevocationConsumerConfig())
	if err != nil {
		return fmt.Errorf("create revocation consumer: %w", err)
	}

	cctx, err := consumer.Consume(c.messageHandler)
	if err != nil {
		return fmt.Errorf("start consuming: %w", err)
	}

	c.consumerCtx = cctx
	log.Println("Revocation consumer started")
	return nil
}

func (c *RevocationConsumer) Stop() {
	c.stopOnce.Do(func() {
		if c.consumerCtx != nil {
			c.consumerCtx.Stop()
		}
		log.Println("Revocation consumer stopped")
	})
}

func (c *RevocationConsumer) messageHandler(msg jetstream.Msg) {
	ctx := context.Background()

	var event models.RevocationEvent
	if err := json.Unmarshal(msg.Data(), &event); err != nil {
		log.Printf("Failed to unmarshal revocation event: %v", err)
		msg.Term() // Don't retry malformed messages
		return
	}

	log.Printf("Processing revocation: user=%s app=%s action=%s",
		event.UserEmail, event.ApplicationID, event.Action)

	if err := c.handleEvent(ctx, event); err != nil {
		log.Printf("Revocation failed for user=%s: %v", event.UserEmail, err)

		metadata := msg.Metadata()
		if metadata != nil && int(metadata.NumDelivered) >= natsconn.MaxDeliverAttempts {
			c.createFailedAudit(ctx, event, err.Error(), int(metadata.NumDelivered))
			msg.Term()
			return
		}

		msg.Nak() // JetStream will redeliver with backoff
		return
	}

	msg.Ack()
}

func (c *RevocationConsumer) handleEvent(ctx context.Context, event models.RevocationEvent) error {
	mapping, err := c.mappingRepo.GetByApplicationRole(ctx, event.ApplicationID, event.RoleID)
	if err != nil {
		return fmt.Errorf("no group mapping for app=%s role=%s: %w", event.ApplicationID, event.RoleID, err)
	}

	if err := c.groupSvc.RemoveUserFromGroup(ctx, event.UserEmail, mapping.GoogleGroupEmail); err != nil {
		return err
	}

	if err := c.userRoleRepo.UpdateProvisioningStatus(ctx, event.UserID, event.RoleID, "revoked"); err != nil {
		log.Printf("Failed to update provisioning status: %v", err)
	}

	completedAudit := models.NewAuditLog(
		&event.UserID,
		models.AuditActionRevocationCompleted,
		models.ResourceTypeRevocationTask,
		&event.RoleID,
	).WithMetadata(map[string]any{
		"application_id":     event.ApplicationID,
		"role_id":            event.RoleID,
		"user_email":         event.UserEmail,
		"google_group_email": mapping.GoogleGroupEmail,
	})
	if err := c.auditRepo.Create(ctx, completedAudit); err != nil {
		log.Printf("Failed to create completion audit log: %v", err)
	}

	log.Printf("Revocation completed: user=%s group=%s", event.UserEmail, mapping.GoogleGroupEmail)
	return nil
}

func (c *RevocationConsumer) createFailedAudit(ctx context.Context, event models.RevocationEvent, errMsg string, attempts int) {
	failedAudit := models.NewAuditLog(
		&event.UserID,
		models.AuditActionRevocationFailed,
		models.ResourceTypeRevocationTask,
		&event.RoleID,
	).WithMetadata(map[string]any{
		"application_id": event.ApplicationID,
		"role_id":        event.RoleID,
		"user_email":     event.UserEmail,
		"error":          errMsg,
		"attempts":       attempts,
	})
	if err := c.auditRepo.Create(ctx, failedAudit); err != nil {
		log.Printf("Failed to create failure audit log: %v", err)
	}
}
```

**Step 4: Run tests to verify they pass**

Run: `cd backend && go test ./internal/services/ -run TestRevocationConsumer -v`
Expected: PASS

**Step 5: Commit**

```bash
git add backend/internal/services/revocation_consumer.go backend/internal/services/revocation_consumer_test.go
git commit -m "feat: add NATS JetStream revocation consumer with retry handling"
```

---

### Task 9: Main Wiring — Connect Everything

**Files:**
- Modify: `backend/cmd/server/main.go` (NATS connection, publisher, consumer, Google group service)
- Modify: `backend/internal/integrations/google/workspace.go` (expose Admin SDK service)

**Step 1: Expose Admin SDK service from workspace client**

In `backend/internal/integrations/google/workspace.go`, add a getter method:

```go
func (c *WorkspaceClient) GetAdminService() *admin.Service {
	return c.service
}
```

**Step 2: Wire NATS and revocation in main.go**

Add the following after existing service initialization, before the HTTP server starts:

```go
// NATS connection
nc, err := natsconn.Connect(cfg.NatsURL)
if err != nil {
	log.Printf("NATS connection failed (revocation disabled): %v", err)
} else {
	defer nc.Close()

	js, err := jetstream.New(nc)
	if err != nil {
		log.Printf("JetStream init failed: %v", err)
	} else {
		// Publisher — wire into expiration service
		revocationPublisher := services.NewNatsRevocationPublisher(js)
		expirationService.SetRevocationPublisher(revocationPublisher)

		// Consumer — choose group service based on config
		var revocationGroupSvc services.TerraformGroupService
		if cfg.GoogleGroupAutoRevoke && workspaceClient != nil {
			revocationGroupSvc = services.NewGoogleAdminGroupService(workspaceClient.GetAdminService())
			log.Println("Revocation consumer using real Google Admin SDK")
		} else {
			revocationGroupSvc = logOnlyGroupSvc
			log.Println("Revocation consumer using log-only group service")
		}

		revocationConsumer := services.NewRevocationConsumer(
			revocationGroupSvc,
			appGroupMappingRepo,
			auditLogRepo,
			userRoleRepo,
		)
		if err := revocationConsumer.Start(js); err != nil {
			log.Printf("Failed to start revocation consumer: %v", err)
		} else {
			defer revocationConsumer.Stop()
		}
	}
}
```

Add required imports:
```go
"github.com/nats-io/nats.go/jetstream"
"github.com/yourorg/gatekeeper/internal/natsconn"
```

**Step 3: Verify compilation**

Run: `cd backend && go build ./cmd/server`
Expected: Compiles successfully

**Step 4: Commit**

```bash
git add backend/cmd/server/main.go backend/internal/integrations/google/workspace.go
git commit -m "feat: wire NATS revocation publisher and consumer into main"
```

---

### Task 10: Update Documentation

**Files:**
- Modify: `CLAUDE.md` (update implementation status, tech stack, quick start)
- Modify: `docs/plans/2026-02-25-expiration-revocation-design.md` (note NATS change)

**Step 1: Update CLAUDE.md**

In Tech Stack section, add NATS:
```
**Messaging:** NATS JetStream for event-driven revocation
```

Update Quick Start to include NATS in docker compose step.

In "Completed & Active" section, update item 11:
```
11. **Expiration & Revocation**: Automated expiration (every 5 min) with NATS JetStream event-driven revocation; new-app access expires with Google Group removal via Admin SDK; role-change access reverts to previous role; JetStream handles retry with exponential backoff (3 attempts)
```

Remove "Expiration → Revocation" from "Next Steps".

Add `NATS_URL` and `GOOGLE_GROUP_AUTO_REVOKE` to Configuration Requirements.

**Step 2: Commit**

```bash
git add CLAUDE.md docs/plans/2026-02-25-expiration-revocation-design.md
git commit -m "docs: update documentation for NATS-based revocation system"
```

---

### Task 11: Integration Verification

**Step 1: Start all services**

Run: `docker compose up -d`
Expected: PostgreSQL, NATS all start. Verify NATS is running:
Run: `curl http://localhost:8222/healthz`
Expected: `{"status":"ok"}`

**Step 2: Run all tests**

Run: `cd backend && go test ./internal/... -v`
Expected: All tests pass

**Step 3: Start the server**

Run: `cd backend && go run ./cmd/server`
Expected: Server starts with logs:
- "Connected to NATS at nats://localhost:4222"
- "Access expiration service started"
- "Revocation consumer started"
- Migration 000015 runs (expires_at index created)

**Step 4: Verify NATS stream was created**

Run: `docker exec $(docker ps -q --filter "ancestor=nats:2.10-alpine") nats stream info REVOCATION --server nats://localhost:4222` (requires nats CLI in container, alternatively check via HTTP monitoring endpoint)

Alternative: `curl http://localhost:8222/jsz` and look for REVOCATION stream.

**Step 5: Commit any final fixes**

If any fixes were needed, commit them with an appropriate message.
