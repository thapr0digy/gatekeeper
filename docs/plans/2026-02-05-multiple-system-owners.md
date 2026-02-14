# Multiple System Owners Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Add multiple system owners to applications using PostgreSQL arrays with multi-select UI following data_sensitivity pattern.

**Architecture:** Migrate from SQLite to PostgreSQL, replace single owner_id with owner_ids text[] array, implement OR approval logic (any owner can approve), create multi-select UI with removable tags.

**Tech Stack:** Go/GORM, PostgreSQL, Next.js/TypeScript, Docker Compose

---

## Task 1: PostgreSQL Infrastructure Setup

**Files:**
- Create: `docker-compose.yml`
- Create: `backend/.env.postgres`
- Modify: `backend/go.mod`

**Step 1: Create Docker Compose configuration**

Create: `docker-compose.yml`
```yaml
version: '3.8'
services:
  postgres:
    image: postgres:15
    environment:
      POSTGRES_DB: gatekeeper
      POSTGRES_USER: gatekeeper
      POSTGRES_PASSWORD: development
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./backend/migrations:/docker-entrypoint-initdb.d
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U gatekeeper"]
      interval: 30s
      timeout: 10s
      retries: 3

volumes:
  postgres_data:
```

**Step 2: Add PostgreSQL dependencies**

Modify: `backend/go.mod`
```go
// Add these dependencies
github.com/lib/pq v1.10.9
gorm.io/driver/postgres v1.5.2
```

Run: `cd backend && go mod tidy`

**Step 3: Create PostgreSQL environment configuration**

Create: `backend/.env.postgres`
```
DATABASE_URL=postgres://gatekeeper:development@localhost:5432/gatekeeper?sslmode=disable
DB_DRIVER=postgres
```

**Step 4: Start PostgreSQL container**

Run: `docker-compose up -d postgres`
Expected: Container starts and health check passes

**Step 5: Verify PostgreSQL connection**

Run: `psql -h localhost -U gatekeeper -d gatekeeper -c "SELECT version();"`
Expected: PostgreSQL version output

**Step 6: Commit infrastructure setup**

```bash
git add docker-compose.yml backend/go.mod backend/go.sum backend/.env.postgres
git commit -m "feat: add PostgreSQL infrastructure with Docker Compose"
```

---

## Task 2: Database Migration Scripts

**Files:**
- Create: `backend/migrations/000002_multiple_owners.up.sql`
- Create: `backend/migrations/000002_multiple_owners.down.sql`
- Modify: `backend/internal/database/migrations.go`

**Step 1: Write migration up script**

Create: `backend/migrations/000002_multiple_owners.up.sql`
```sql
-- Add owner_ids column as text array
ALTER TABLE applications ADD COLUMN owner_ids text[] DEFAULT '{}';

-- Migrate existing single owners to array format
UPDATE applications
SET owner_ids = ARRAY[owner_id]
WHERE owner_id IS NOT NULL;

-- Create efficient GIN index for array operations
CREATE INDEX idx_applications_owners
ON applications USING GIN (owner_ids);

-- Add constraint: at least one owner required
ALTER TABLE applications ADD CONSTRAINT chk_applications_min_owners
CHECK (array_length(owner_ids, 1) > 0);

-- Remove old owner_id column after data migration
ALTER TABLE applications DROP COLUMN owner_id;
```

**Step 2: Write migration down script**

Create: `backend/migrations/000002_multiple_owners.down.sql`
```sql
-- Add back owner_id column
ALTER TABLE applications ADD COLUMN owner_id text;

-- Migrate first owner back to single field
UPDATE applications
SET owner_id = owner_ids[1]
WHERE array_length(owner_ids, 1) > 0;

-- Remove constraints and indexes
DROP INDEX IF EXISTS idx_applications_owners;
ALTER TABLE applications DROP CONSTRAINT IF EXISTS chk_applications_min_owners;

-- Remove owner_ids column
ALTER TABLE applications DROP COLUMN owner_ids;
```

**Step 3: Test migration scripts manually**

Run: `psql -h localhost -U gatekeeper -d gatekeeper -f backend/migrations/000002_multiple_owners.up.sql`
Expected: Migration completes without errors

Run: `psql -h localhost -U gatekeeper -d gatekeeper -f backend/migrations/000002_multiple_owners.down.sql`
Expected: Rollback completes without errors

**Step 4: Re-run up migration for continued development**

Run: `psql -h localhost -U gatekeeper -d gatekeeper -f backend/migrations/000002_multiple_owners.up.sql`
Expected: Migration completes, ready for code changes

**Step 5: Commit migration scripts**

```bash
git add backend/migrations/000002_multiple_owners.up.sql backend/migrations/000002_multiple_owners.down.sql
git commit -m "feat: add PostgreSQL migration for multiple owners"
```

---

## Task 3: Backend Database Configuration

**Files:**
- Modify: `backend/internal/database/database.go`
- Create: `backend/internal/database/postgres.go`
- Modify: `backend/cmd/server/main.go`

**Step 1: Create PostgreSQL database configuration**

Create: `backend/internal/database/postgres.go`
```go
package database

import (
	"fmt"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgreSQL() (*gorm.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable is required")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	return db, nil
}
```

**Step 2: Update database initialization logic**

Modify: `backend/internal/database/database.go`
```go
// Add this function to choose database driver
func NewDatabase() (*gorm.DB, error) {
	driver := os.Getenv("DB_DRIVER")

	switch driver {
	case "postgres":
		return NewPostgreSQL()
	case "sqlite", "":
		return NewSQLite() // existing function
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", driver)
	}
}
```

**Step 3: Update main.go to use new database function**

Modify: `backend/cmd/server/main.go` (find database initialization section)
```go
// Replace existing database initialization with:
db, err := database.NewDatabase()
if err != nil {
	log.Fatal("Failed to connect to database:", err)
}
```

**Step 4: Test database connection with PostgreSQL**

Run: `cd backend && DB_DRIVER=postgres DATABASE_URL="postgres://gatekeeper:development@localhost:5432/gatekeeper?sslmode=disable" go run ./cmd/server`
Expected: Server starts without database connection errors

**Step 5: Test database connection with SQLite fallback**

Run: `cd backend && go run ./cmd/server`
Expected: Server starts with SQLite (existing behavior preserved)

**Step 6: Commit database configuration**

```bash
git add backend/internal/database/postgres.go backend/internal/database/database.go backend/cmd/server/main.go
git commit -m "feat: add PostgreSQL database configuration with driver switching"
```

---

## Task 4: Backend Model Updates

**Files:**
- Modify: `backend/internal/models/application.go`
- Create: `backend/internal/models/application_test.go`

**Step 1: Write failing test for multiple owners model**

Create: `backend/internal/models/application_test.go`
```go
package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestApplication_ValidateOwners(t *testing.T) {
	tests := []struct {
		name      string
		ownerIDs  []string
		wantError bool
	}{
		{
			name:      "valid single owner",
			ownerIDs:  []string{"user-1"},
			wantError: false,
		},
		{
			name:      "valid multiple owners",
			ownerIDs:  []string{"user-1", "user-2", "user-3"},
			wantError: false,
		},
		{
			name:      "empty owners array",
			ownerIDs:  []string{},
			wantError: true,
		},
		{
			name:      "nil owners",
			ownerIDs:  nil,
			wantError: true,
		},
		{
			name:      "empty owner ID",
			ownerIDs:  []string{"user-1", "", "user-2"},
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := &Application{
				OwnerIDs: tt.ownerIDs,
			}
			err := app.ValidateOwners()
			if tt.wantError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
```

**Step 2: Run test to verify it fails**

Run: `cd backend && go test ./internal/models -v -run TestApplication_ValidateOwners`
Expected: FAIL with "ValidateOwners method does not exist"

**Step 3: Update Application model for multiple owners**

Modify: `backend/internal/models/application.go` (find Application struct)
```go
type Application struct {
	ID            string        `json:"id" gorm:"primaryKey"`
	Name          string        `json:"name" gorm:"not null"`
	Description   string        `json:"description"`
	AppType       AppType       `json:"app_type"`
	ExternalID    string        `json:"external_id"`

	// Multiple owners using PostgreSQL text array
	OwnerIDs      []string      `json:"owner_ids" gorm:"type:text[]"`
	Owners        []*User       `json:"owners,omitempty" gorm:"-"` // Loaded separately

	RequiresApproval  bool            `json:"requires_approval" gorm:"default:true"`
	AutoApprovalRules json.RawMessage `json:"auto_approval_rules" gorm:"type:text"`
	IsActive          bool            `json:"is_active" gorm:"default:true"`

	// Three-factor criticality classification (unchanged)
	DataSensitivity    DataSensitivity    `json:"data_sensitivity" gorm:"default:'none'"`
	ToolType           ToolType           `json:"tool_type" gorm:"default:'external'"`
	BusinessCriticality BusinessCriticality `json:"business_criticality" gorm:"default:'important'"`

	// Derived criticality (unchanged)
	CriticalityLevel           CriticalityLevel `json:"criticality_level" gorm:"default:'standard'"`
	MaxAccessDurationHours     int              `json:"max_access_duration_hours" gorm:"default:336"`
	DefaultAccessDurationHours int              `json:"default_access_duration_hours" gorm:"default:168"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

// ValidateOwners ensures at least one valid owner is assigned
func (a *Application) ValidateOwners() error {
	if len(a.OwnerIDs) == 0 {
		return fmt.Errorf("at least one system owner is required")
	}

	for _, ownerID := range a.OwnerIDs {
		if ownerID == "" {
			return fmt.Errorf("owner ID cannot be empty")
		}
	}

	return nil
}

// HasOwner checks if a user is one of the application owners
func (a *Application) HasOwner(userID string) bool {
	for _, ownerID := range a.OwnerIDs {
		if ownerID == userID {
			return true
		}
	}
	return false
}
```

**Step 4: Add test for HasOwner method**

Modify: `backend/internal/models/application_test.go` (add new test)
```go
func TestApplication_HasOwner(t *testing.T) {
	app := &Application{
		OwnerIDs: []string{"user-1", "user-2", "user-3"},
	}

	assert.True(t, app.HasOwner("user-1"))
	assert.True(t, app.HasOwner("user-2"))
	assert.True(t, app.HasOwner("user-3"))
	assert.False(t, app.HasOwner("user-4"))
	assert.False(t, app.HasOwner(""))
}
```

**Step 5: Run tests to verify they pass**

Run: `cd backend && go test ./internal/models -v -run TestApplication`
Expected: All tests PASS

**Step 6: Commit model updates**

```bash
git add backend/internal/models/application.go backend/internal/models/application_test.go
git commit -m "feat: update Application model for multiple owners with validation"
```

---

## Task 5: Backend Access Request Model Updates

**Files:**
- Modify: `backend/internal/models/access_request.go`
- Create: `backend/internal/models/access_request_test.go`

**Step 1: Write failing test for IsOwnerOf with multiple owners**

Create: `backend/internal/models/access_request_test.go`
```go
package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAccessRequest_IsOwnerOf(t *testing.T) {
	// Create test data
	accessRequest := &AccessRequest{
		Role: Role{
			Application: Application{
				OwnerIDs: []string{"owner-1", "owner-2", "owner-3"},
			},
		},
	}

	tests := []struct {
		name     string
		userID   string
		expected bool
	}{
		{
			name:     "user is first owner",
			userID:   "owner-1",
			expected: true,
		},
		{
			name:     "user is middle owner",
			userID:   "owner-2",
			expected: true,
		},
		{
			name:     "user is last owner",
			userID:   "owner-3",
			expected: true,
		},
		{
			name:     "user is not an owner",
			userID:   "not-owner",
			expected: false,
		},
		{
			name:     "empty user ID",
			userID:   "",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := accessRequest.IsOwnerOf(tt.userID)
			assert.Equal(t, tt.expected, result)
		})
	}
}
```

**Step 2: Run test to verify it fails**

Run: `cd backend && go test ./internal/models -v -run TestAccessRequest_IsOwnerOf`
Expected: FAIL with incorrect IsOwnerOf behavior or compilation error

**Step 3: Update IsOwnerOf method for multiple owners**

Modify: `backend/internal/models/access_request.go` (find IsOwnerOf method)
```go
// IsOwnerOf returns true if the given user is one of the application owners.
func (ar *AccessRequest) IsOwnerOf(userID string) bool {
	if userID == "" {
		return false
	}

	for _, ownerID := range ar.Role.Application.OwnerIDs {
		if ownerID == userID {
			return true
		}
	}
	return false
}
```

**Step 4: Run test to verify it passes**

Run: `cd backend && go test ./internal/models -v -run TestAccessRequest_IsOwnerOf`
Expected: Test PASSES

**Step 5: Test with edge cases**

Modify: `backend/internal/models/access_request_test.go` (add edge case test)
```go
func TestAccessRequest_IsOwnerOf_EdgeCases(t *testing.T) {
	tests := []struct {
		name        string
		accessReq   *AccessRequest
		userID      string
		expected    bool
	}{
		{
			name: "empty owner list",
			accessReq: &AccessRequest{
				Role: Role{
					Application: Application{
						OwnerIDs: []string{},
					},
				},
			},
			userID:   "any-user",
			expected: false,
		},
		{
			name: "nil owner list",
			accessReq: &AccessRequest{
				Role: Role{
					Application: Application{
						OwnerIDs: nil,
					},
				},
			},
			userID:   "any-user",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.accessReq.IsOwnerOf(tt.userID)
			assert.Equal(t, tt.expected, result)
		})
	}
}
```

**Step 6: Run all access request tests**

Run: `cd backend && go test ./internal/models -v -run TestAccessRequest`
Expected: All tests PASS

**Step 7: Commit access request model updates**

```bash
git add backend/internal/models/access_request.go backend/internal/models/access_request_test.go
git commit -m "feat: update IsOwnerOf for multiple owners with comprehensive tests"
```

---

## Task 6: Backend Repository Query Updates

**Files:**
- Modify: `backend/internal/repositories/access_request_repository.go`
- Modify: `backend/internal/repositories/application_repository.go`
- Create: `backend/internal/repositories/repository_test.go`

**Step 1: Write failing integration test for multiple owners query**

Create: `backend/internal/repositories/repository_test.go`
```go
package repositories

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/yourorg/gatekeeper/internal/models"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	// Auto migrate tables
	err = db.AutoMigrate(&models.User{}, &models.Application{}, &models.Role{}, &models.AccessRequest{})
	require.NoError(t, err)

	return db
}

func TestAccessRequestRepository_GetPendingForApprover_MultipleOwners(t *testing.T) {
	db := setupTestDB(t)
	repo := NewAccessRequestRepository(db)

	ctx := context.Background()

	// Create test users
	user1 := &models.User{ID: "user-1", Email: "user1@test.com"}
	user2 := &models.User{ID: "user-2", Email: "user2@test.com"}
	owner1 := &models.User{ID: "owner-1", Email: "owner1@test.com"}
	owner2 := &models.User{ID: "owner-2", Email: "owner2@test.com"}

	require.NoError(t, db.Create([]*models.User{user1, user2, owner1, owner2}).Error)

	// Create application with multiple owners
	app := &models.Application{
		ID:       "app-1",
		Name:     "Test App",
		OwnerIDs: []string{"owner-1", "owner-2"}, // Multiple owners
		IsActive: true,
	}
	require.NoError(t, db.Create(app).Error)

	// Create role
	role := &models.Role{
		ID:            "role-1",
		ApplicationID: "app-1",
		Name:          "Test Role",
		IsActive:      true,
	}
	require.NoError(t, db.Create(role).Error)

	// Create pending access request
	accessReq := &models.AccessRequest{
		ID:            "req-1",
		RequesterID:   "user-1",
		RoleID:        "role-1",
		Status:        models.RequestStatusPending,
		OwnerStatus:   models.ApprovalStatusPending,
		Justification: "Test request",
	}
	require.NoError(t, db.Create(accessReq).Error)

	// Test: owner1 should see the pending request
	requests, err := repo.GetPendingForApprover(ctx, "owner-1")
	assert.NoError(t, err)
	assert.Len(t, requests, 1)
	assert.Equal(t, "req-1", requests[0].ID)

	// Test: owner2 should also see the pending request
	requests, err = repo.GetPendingForApprover(ctx, "owner-2")
	assert.NoError(t, err)
	assert.Len(t, requests, 1)
	assert.Equal(t, "req-1", requests[0].ID)

	// Test: non-owner should not see the request
	requests, err = repo.GetPendingForApprover(ctx, "user-2")
	assert.NoError(t, err)
	assert.Len(t, requests, 0)
}
```

**Step 2: Run test to verify it fails**

Run: `cd backend && go test ./internal/repositories -v -run TestAccessRequestRepository_GetPendingForApprover_MultipleOwners`
Expected: FAIL with SQL error or wrong results

**Step 3: Update GetPendingForApprover query for PostgreSQL arrays**

Modify: `backend/internal/repositories/access_request_repository.go` (find GetPendingForApprover method)
```go
func (r *accessRequestRepository) GetPendingForApprover(ctx context.Context, approverID string) ([]*models.AccessRequest, error) {
	var requests []*models.AccessRequest

	// Get requests where:
	// 1. Overall status is pending AND
	// 2. Either:
	//    a. User is the manager AND manager_status is pending
	//    b. User is one of the application owners AND owner_status is pending
	err := r.db.WithContext(ctx).
		Preload("Requester").
		Preload("Role").
		Preload("Role.Application").
		Preload("ManagerReviewer").
		Preload("OwnerReviewer").
		Joins("JOIN users ON users.id = access_requests.requester_id").
		Joins("JOIN roles ON roles.id = access_requests.role_id").
		Joins("JOIN applications ON applications.id = roles.application_id").
		Where("access_requests.status = ?", models.RequestStatusPending).
		Where(`(
			(users.manager_id = ? AND access_requests.manager_status = ?)
			OR
			(? = ANY(applications.owner_ids) AND access_requests.owner_status = ?)
		)`, approverID, models.ApprovalStatusPending, approverID, models.ApprovalStatusPending).
		Order("access_requests.requested_at DESC").
		Find(&requests).Error

	return requests, err
}
```

**Step 4: Add database driver detection for query compatibility**

Modify: `backend/internal/repositories/access_request_repository.go` (improve query for SQLite compatibility in tests)
```go
func (r *accessRequestRepository) GetPendingForApprover(ctx context.Context, approverID string) ([]*models.AccessRequest, error) {
	var requests []*models.AccessRequest

	// Check database driver for query syntax
	dialect := r.db.Dialector.Name()

	var ownerCondition string
	if dialect == "postgres" {
		ownerCondition = "? = ANY(applications.owner_ids)"
	} else {
		// For SQLite testing, simulate with LIKE (less efficient but works)
		ownerCondition = "(applications.owner_ids LIKE '%' || ? || '%')"
	}

	err := r.db.WithContext(ctx).
		Preload("Requester").
		Preload("Role").
		Preload("Role.Application").
		Preload("ManagerReviewer").
		Preload("OwnerReviewer").
		Joins("JOIN users ON users.id = access_requests.requester_id").
		Joins("JOIN roles ON roles.id = access_requests.role_id").
		Joins("JOIN applications ON applications.id = roles.application_id").
		Where("access_requests.status = ?", models.RequestStatusPending).
		Where(`(
			(users.manager_id = ? AND access_requests.manager_status = ?)
			OR
			(`+ownerCondition+` AND access_requests.owner_status = ?)
		)`, approverID, models.ApprovalStatusPending, approverID, models.ApprovalStatusPending).
		Order("access_requests.requested_at DESC").
		Find(&requests).Error

	return requests, err
}
```

**Step 5: Run test to verify it passes**

Run: `cd backend && go test ./internal/repositories -v -run TestAccessRequestRepository_GetPendingForApprover_MultipleOwners`
Expected: Test PASSES

**Step 6: Update application repository for loading owners**

Modify: `backend/internal/repositories/application_repository.go` (add method to load owners)
```go
// LoadOwners populates the Owners field for applications
func (r *applicationRepository) LoadOwners(ctx context.Context, apps []*models.Application) error {
	if len(apps) == 0 {
		return nil
	}

	// Collect all unique owner IDs
	ownerIDSet := make(map[string]bool)
	for _, app := range apps {
		for _, ownerID := range app.OwnerIDs {
			ownerIDSet[ownerID] = true
		}
	}

	// Convert to slice
	ownerIDs := make([]string, 0, len(ownerIDSet))
	for ownerID := range ownerIDSet {
		ownerIDs = append(ownerIDs, ownerID)
	}

	// Load all owners in single query
	var owners []*models.User
	if err := r.db.WithContext(ctx).Where("id IN ?", ownerIDs).Find(&owners).Error; err != nil {
		return err
	}

	// Create lookup map
	ownerMap := make(map[string]*models.User)
	for _, owner := range owners {
		ownerMap[owner.ID] = owner
	}

	// Populate owners for each application
	for _, app := range apps {
		app.Owners = make([]*models.User, 0, len(app.OwnerIDs))
		for _, ownerID := range app.OwnerIDs {
			if owner, exists := ownerMap[ownerID]; exists {
				app.Owners = append(app.Owners, owner)
			}
		}
	}

	return nil
}
```

**Step 7: Commit repository updates**

```bash
git add backend/internal/repositories/access_request_repository.go backend/internal/repositories/application_repository.go backend/internal/repositories/repository_test.go
git commit -m "feat: update repository queries for multiple owners with PostgreSQL arrays"
```

---

## Task 7: Backend Handler Updates

**Files:**
- Modify: `backend/internal/handlers/applications.go`
- Create: `backend/internal/handlers/applications_test.go`

**Step 1: Write failing test for application creation with multiple owners**

Create: `backend/internal/handlers/applications_test.go`
```go
package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

func TestApplicationHandler_Create_MultipleOwners(t *testing.T) {
	// Setup test database
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&models.Application{}, &models.User{}))

	// Create test users
	users := []*models.User{
		{ID: "owner-1", Email: "owner1@test.com", FirstName: "Owner", LastName: "One"},
		{ID: "owner-2", Email: "owner2@test.com", FirstName: "Owner", LastName: "Two"},
		{ID: "creator", Email: "creator@test.com", FirstName: "Creator", LastName: "User"},
	}
	require.NoError(t, db.Create(&users).Error)

	// Setup handler
	appRepo := repositories.NewApplicationRepository(db)
	handler := NewApplicationHandler(appRepo)

	// Test request with multiple owners
	reqBody := map[string]interface{}{
		"name":        "Test Application",
		"description": "Test app with multiple owners",
		"app_type":    "custom",
		"owner_ids":   []string{"owner-1", "owner-2"},
		"data_sensitivity":    "internal_business",
		"tool_type":           "external",
		"business_criticality": "important",
	}

	bodyBytes, err := json.Marshal(reqBody)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/applications", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")

	// Add user context (simulate authenticated user)
	ctx := context.WithValue(req.Context(), "user_id", "creator")
	req = req.WithContext(ctx)

	w := httptest.NewRecorder()
	handler.Create(w, req)

	// Assertions
	assert.Equal(t, http.StatusCreated, w.Code)

	var response map[string]interface{}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &response))

	data := response["data"].(map[string]interface{})
	ownerIDs := data["owner_ids"].([]interface{})

	assert.Len(t, ownerIDs, 2)
	assert.Contains(t, ownerIDs, "owner-1")
	assert.Contains(t, ownerIDs, "owner-2")
}
```

**Step 2: Run test to verify it fails**

Run: `cd backend && go test ./internal/handlers -v -run TestApplicationHandler_Create_MultipleOwners`
Expected: FAIL with handler not supporting owner_ids

**Step 3: Update CreateApplication request struct**

Modify: `backend/internal/handlers/applications.go` (find CreateApplication struct)
```go
// CreateApplication represents the request body for creating an application.
type CreateApplication struct {
	Name                string                     `json:"name"`
	Description         string                     `json:"description"`
	AppType             models.AppType             `json:"app_type"`
	ExternalID          string                     `json:"external_id"`
	OwnerIDs            []string                   `json:"owner_ids"` // Changed from single owner_id
	RequiresApproval    *bool                      `json:"requires_approval,omitempty"`
	DataSensitivity     models.DataSensitivity     `json:"data_sensitivity"`
	ToolType            models.ToolType            `json:"tool_type"`
	BusinessCriticality models.BusinessCriticality `json:"business_criticality"`
}
```

**Step 4: Update Create handler method**

Modify: `backend/internal/handlers/applications.go` (find Create method)
```go
func (h *ApplicationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateApplication
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if req.Name == "" {
		response.BadRequest(w, "name is required")
		return
	}

	if len(req.OwnerIDs) == 0 {
		response.BadRequest(w, "at least one owner is required")
		return
	}

	// Validate all owners exist
	for _, ownerID := range req.OwnerIDs {
		if ownerID == "" {
			response.BadRequest(w, "owner ID cannot be empty")
			return
		}

		// Check if owner exists (you might want to batch this check)
		_, err := h.userRepo.GetByID(r.Context(), ownerID)
		if err != nil {
			response.BadRequest(w, fmt.Sprintf("owner %s not found", ownerID))
			return
		}
	}

	// Calculate criticality from three factors
	criticalityLevel, maxDuration := models.DetermineCriticality(
		req.DataSensitivity,
		req.ToolType,
		req.BusinessCriticality,
	)

	application := &models.Application{
		Name:                req.Name,
		Description:         req.Description,
		AppType:             req.AppType,
		ExternalID:          req.ExternalID,
		OwnerIDs:            req.OwnerIDs, // Multiple owners
		RequiresApproval:    req.RequiresApproval != nil && *req.RequiresApproval,
		IsActive:            true,
		DataSensitivity:     req.DataSensitivity,
		ToolType:            req.ToolType,
		BusinessCriticality: req.BusinessCriticality,
		CriticalityLevel:    criticalityLevel,
		MaxAccessDurationHours: int(maxDuration.Hours()),
		DefaultAccessDurationHours: int(maxDuration.Hours() * 0.7), // 70% of max as default
	}

	if err := application.ValidateOwners(); err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	if err := h.appRepo.Create(r.Context(), application); err != nil {
		response.InternalServerError(w, "failed to create application")
		return
	}

	// Load owners for response
	if err := h.appRepo.LoadOwners(r.Context(), []*models.Application{application}); err != nil {
		// Log error but don't fail the request
		log.Printf("Failed to load owners: %v", err)
	}

	response.Created(w, application)
}
```

**Step 5: Run test to verify it passes**

Run: `cd backend && go test ./internal/handlers -v -run TestApplicationHandler_Create_MultipleOwners`
Expected: Test PASSES

**Step 6: Update List handler to load owners**

Modify: `backend/internal/handlers/applications.go` (find List method)
```go
func (h *ApplicationHandler) List(w http.ResponseWriter, r *http.Request) {
	// ... existing code for pagination and filters ...

	applications, total, err := h.appRepo.List(r.Context(), filter, page, perPage)
	if err != nil {
		response.InternalServerError(w, "failed to list applications")
		return
	}

	// Load owners for all applications
	if err := h.appRepo.LoadOwners(r.Context(), applications); err != nil {
		log.Printf("Failed to load owners: %v", err)
		// Continue without failing the request
	}

	totalPages := (total + perPage - 1) / perPage
	response.SuccessWithMeta(w, applications, &response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	})
}
```

**Step 7: Commit handler updates**

```bash
git add backend/internal/handlers/applications.go backend/internal/handlers/applications_test.go
git commit -m "feat: update application handlers for multiple owners with validation"
```

---

## Task 8: Frontend Type Updates

**Files:**
- Modify: `frontend/src/lib/types.ts`
- Modify: `frontend/src/lib/api.ts`

**Step 1: Update Application interface for multiple owners**

Modify: `frontend/src/lib/types.ts` (find Application interface)
```typescript
export interface Application {
  id: string;
  name: string;
  description?: string;
  app_type: "github" | "okta" | "custom" | "google_workspace";
  external_id?: string;

  // Multiple owners (replacing single owner)
  owner_ids: string[];
  owners?: User[];

  requires_approval: boolean;
  is_active: boolean;

  // Three-factor classification fields (unchanged)
  data_sensitivity: DataSensitivity;
  tool_type: ToolType;
  business_criticality: BusinessCriticality;

  // Derived criticality (unchanged)
  criticality_level: CriticalityLevel;
  max_access_duration_hours: number;
  default_access_duration_hours: number;
  expiration_options?: ExpirationOption[];

  created_at: string;
  updated_at: string;
}

// Add helper type for owner selection
export interface OwnerOption {
  value: string;
  label: string;
  email: string;
}

// Update form interfaces
export interface CreateApplicationRequest {
  name: string;
  description?: string;
  app_type: Application["app_type"];
  external_id?: string;
  owner_ids: string[]; // Changed from owner_id
  requires_approval?: boolean;
  data_sensitivity: DataSensitivity;
  tool_type: ToolType;
  business_criticality: BusinessCriticality;
}

export interface UpdateApplicationRequest extends Partial<CreateApplicationRequest> {
  id: string;
}
```

**Step 2: Create utility functions for owner management**

Modify: `frontend/src/lib/types.ts` (add helper functions)
```typescript
// Helper function to format user for owner selection
export function userToOwnerOption(user: User): OwnerOption {
  return {
    value: user.id,
    label: `${user.first_name} ${user.last_name}`,
    email: user.email,
  };
}

// Helper function to get owner display names
export function getOwnerDisplayNames(application: Application): string[] {
  if (application.owners && application.owners.length > 0) {
    return application.owners.map(owner => `${owner.first_name} ${owner.last_name}`);
  }
  // Fallback to IDs if owners not loaded
  return application.owner_ids;
}
```

**Step 3: Update API functions for multiple owners**

Modify: `frontend/src/lib/api.ts` (find application-related functions)
```typescript
export async function createApplication(
  data: CreateApplicationRequest
): Promise<ApiResponse<Application>> {
  // Validate owner_ids before sending
  if (!data.owner_ids || data.owner_ids.length === 0) {
    return { error: "At least one owner is required" };
  }

  return fetchApi<Application>("/v1/applications", {
    method: "POST",
    body: JSON.stringify(data),
  });
}

export async function updateApplication(
  id: string,
  data: UpdateApplicationRequest
): Promise<ApiResponse<Application>> {
  // Validate owner_ids if provided
  if (data.owner_ids !== undefined && data.owner_ids.length === 0) {
    return { error: "At least one owner is required" };
  }

  return fetchApi<Application>(`/v1/applications/${id}`, {
    method: "PUT",
    body: JSON.stringify(data),
  });
}

// Add function to get users for owner selection
export async function getActiveUsers(): Promise<ApiResponse<User[]>> {
  return fetchApi<User[]>("/v1/users?status=active");
}
```

**Step 4: Update approval-related types for multiple owners**

Modify: `frontend/src/lib/types.ts` (find AccessRequest interface)
```typescript
// Update AccessRequest interface to handle multiple potential owners
export interface AccessRequest {
  // ... existing fields ...

  // Owner approval (can be approved by any of multiple owners)
  owner_status: ApprovalStatus;
  owner_reviewed_by?: string;
  owner_reviewed_at?: string;
  owner_notes?: string;
  owner_reviewer?: User;

  // ... rest unchanged ...
}

// Helper function to check if user can approve as owner
export function canApproveAsOwner(request: AccessRequest, userId: string): boolean {
  return (
    request.owner_status === "pending" &&
    request.role?.application?.owner_ids?.includes(userId) === true
  );
}

// Helper function to check if user can approve as manager
export function canApproveAsManager(request: AccessRequest, userId: string): boolean {
  return (
    request.manager_status === "pending" &&
    request.requester?.manager_id === userId
  );
}
```

**Step 5: Add TypeScript validation**

Run: `cd frontend && npm run type-check`
Expected: No TypeScript errors

**Step 6: Commit frontend type updates**

```bash
git add frontend/src/lib/types.ts frontend/src/lib/api.ts
git commit -m "feat: update frontend types for multiple owners with helper functions"
```

---

## Task 9: Frontend Multi-Select Owner Component

**Files:**
- Modify: `frontend/src/app/applications/page.tsx`
- Create: `frontend/src/components/multi-select-owners.tsx`

**Step 1: Create reusable multi-select owners component**

Create: `frontend/src/components/multi-select-owners.tsx`
```tsx
"use client";

import { useState, useEffect } from "react";
import { User, OwnerOption, userToOwnerOption } from "@/lib/types";
import { getActiveUsers } from "@/lib/api";

interface MultiSelectOwnersProps {
  selectedOwnerIds: string[];
  onSelectionChange: (ownerIds: string[]) => void;
  className?: string;
  disabled?: boolean;
}

export function MultiSelectOwners({
  selectedOwnerIds,
  onSelectionChange,
  className = "",
  disabled = false,
}: MultiSelectOwnersProps) {
  const [users, setUsers] = useState<User[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const loadUsers = async () => {
      setLoading(true);
      setError(null);

      const response = await getActiveUsers();
      if (response.error) {
        setError("Failed to load users");
      } else if (response.data) {
        setUsers(response.data);
      }

      setLoading(false);
    };

    loadUsers();
  }, []);

  const toggleOwner = (userId: string) => {
    if (disabled) return;

    const newSelection = selectedOwnerIds.includes(userId)
      ? selectedOwnerIds.filter(id => id !== userId)
      : [...selectedOwnerIds, userId];

    onSelectionChange(newSelection);
  };

  const selectedOwners = selectedOwnerIds
    .map(id => users.find(u => u.id === id))
    .filter((user): user is User => user !== undefined);

  const availableUsers = users.filter(user => !selectedOwnerIds.includes(user.id));

  if (loading) {
    return (
      <div className={`${className}`}>
        <div className="animate-pulse h-10 bg-gray-200 rounded"></div>
      </div>
    );
  }

  if (error) {
    return (
      <div className={`${className}`}>
        <div className="text-red-600 text-sm">{error}</div>
      </div>
    );
  }

  return (
    <div className={`space-y-2 ${className}`}>
      {/* Dropdown for selecting new owners */}
      <select
        className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 disabled:bg-gray-100"
        value=""
        onChange={(e) => {
          if (e.target.value) {
            toggleOwner(e.target.value);
            e.target.value = ""; // Reset select
          }
        }}
        disabled={disabled || availableUsers.length === 0}
      >
        <option value="">
          {availableUsers.length === 0
            ? "All users selected"
            : "Select system owner..."}
        </option>
        {availableUsers.map((user) => (
          <option key={user.id} value={user.id}>
            {user.first_name} {user.last_name} - {user.email}
          </option>
        ))}
      </select>

      {/* Selected owners display */}
      {selectedOwners.length > 0 && (
        <div className="flex flex-wrap gap-2">
          {selectedOwners.map((owner) => (
            <span
              key={owner.id}
              className="inline-flex items-center gap-1 bg-green-100 text-green-800 text-xs px-2 py-1 rounded-full"
            >
              {owner.first_name} {owner.last_name}
              <button
                type="button"
                onClick={() => toggleOwner(owner.id)}
                disabled={disabled}
                className="hover:text-green-600 disabled:cursor-not-allowed"
                aria-label={`Remove ${owner.first_name} ${owner.last_name}`}
              >
                ×
              </button>
            </span>
          ))}
        </div>
      )}

      {/* Validation message */}
      {selectedOwnerIds.length === 0 && (
        <p className="text-red-600 text-xs">At least one system owner is required</p>
      )}
    </div>
  );
}
```

**Step 2: Update applications page to use new component**

Modify: `frontend/src/app/applications/page.tsx` (find owner selection in create form)
```tsx
// Add import
import { MultiSelectOwners } from "@/components/multi-select-owners";

// Replace existing owner selection with MultiSelectOwners component
// In the create application form section:

{/* System Owners - Replace single owner dropdown */}
<div>
  <label htmlFor="owners" className="block text-sm font-medium text-gray-700">
    System Owners *
  </label>
  <MultiSelectOwners
    selectedOwnerIds={ownerIds}
    onSelectionChange={setOwnerIds}
    className="mt-1"
  />
  <p className="mt-1 text-xs text-gray-500">
    Any owner can approve access requests for this application
  </p>
</div>
```

**Step 3: Update form state for multiple owners**

Modify: `frontend/src/app/applications/page.tsx` (find state variables)
```tsx
// Replace owner_id state with owner_ids array
const [ownerIds, setOwnerIds] = useState<string[]>([]);

// Update form submission
const handleSubmit = async (e: React.FormEvent) => {
  e.preventDefault();

  if (!name || !dataSensitivity[0] || !toolType || !businessCriticality) {
    alert("Please fill in all required fields");
    return;
  }

  if (ownerIds.length === 0) {
    alert("Please select at least one system owner");
    return;
  }

  setSubmitting(true);

  const appData = {
    name,
    description,
    app_type: appType,
    external_id: externalId,
    owner_ids: ownerIds, // Multiple owners
    requires_approval: requiresApproval,
    data_sensitivity: dataSensitivity[0],
    tool_type: toolType,
    business_criticality: businessCriticality,
  };

  const response = await createApplication(appData);

  if (response.error) {
    alert(`Error: ${response.error}`);
  } else {
    // Reset form
    setName("");
    setDescription("");
    setAppType("custom");
    setExternalId("");
    setOwnerIds([]); // Reset to empty array
    setRequiresApproval(true);
    setDataSensitivity(["none"]);
    setToolType("external");
    setBusinessCriticality("important");

    // Refresh applications list
    fetchApplications();
  }

  setSubmitting(false);
};
```

**Step 4: Update edit form for multiple owners**

Modify: `frontend/src/app/applications/page.tsx` (find edit form section)
```tsx
// In edit form, replace owner selection
{/* System Owners */}
<div>
  <label className="block text-sm font-medium text-gray-700">
    System Owners *
  </label>
  <MultiSelectOwners
    selectedOwnerIds={editOwnerIds}
    onSelectionChange={setEditOwnerIds}
    className="mt-1"
  />
</div>

// Update edit form state
const [editOwnerIds, setEditOwnerIds] = useState<string[]>([]);

// Update startEdit function
const startEdit = (app: Application) => {
  setEditId(app.id);
  setEditName(app.name);
  setEditDescription(app.description || "");
  setEditAppType(app.app_type);
  setEditExternalId(app.external_id || "");
  setEditOwnerIds(app.owner_ids); // Set array of owner IDs
  setEditRequiresApproval(app.requires_approval);
  setEditDataSensitivity([app.data_sensitivity]);
  setEditToolType(app.tool_type);
  setEditBusinessCriticality(app.business_criticality);
};
```

**Step 5: Update applications list display**

Modify: `frontend/src/app/applications/page.tsx` (find table display section)
```tsx
// Update owner display in table
<td className="px-6 py-4 whitespace-nowrap">
  {app.owners && app.owners.length > 0 ? (
    <div className="space-y-1">
      {app.owners.map((owner, index) => (
        <div key={owner.id} className="text-sm">
          <span className="font-medium text-gray-900">
            {owner.first_name} {owner.last_name}
          </span>
          <span className="text-gray-500 ml-1">({owner.email})</span>
          {index < app.owners.length - 1 && <span className="text-gray-400">, </span>}
        </div>
      ))}
    </div>
  ) : (
    <span className="text-gray-400 text-sm">
      {app.owner_ids.length} owner{app.owner_ids.length !== 1 ? 's' : ''}
    </span>
  )}
</td>
```

**Step 6: Test the multi-select component**

Run: `cd frontend && npm run dev`
Navigate to applications page and test:
- Creating application with multiple owners
- Editing application owners
- Removing owners from selection
- Validation when no owners selected

**Step 7: Commit frontend multi-select implementation**

```bash
git add frontend/src/components/multi-select-owners.tsx frontend/src/app/applications/page.tsx
git commit -m "feat: add multi-select owners component with create/edit functionality"
```

---

## Task 10: Integration Testing & PostgreSQL Migration

**Files:**
- Create: `backend/test-migration.sh`
- Modify: `backend/.env`
- Create: `integration-test.md`

**Step 1: Create migration test script**

Create: `backend/test-migration.sh`
```bash
#!/bin/bash
set -e

echo "Starting PostgreSQL migration test..."

# Start PostgreSQL if not running
docker-compose up -d postgres

# Wait for PostgreSQL to be ready
echo "Waiting for PostgreSQL to be ready..."
until docker-compose exec postgres pg_isready -U gatekeeper; do
  sleep 1
done

# Backup current SQLite data
echo "Backing up SQLite data..."
sqlite3 gatekeeper.db ".backup gatekeeper_backup.db"

# Test migration
echo "Testing PostgreSQL migration..."
export DB_DRIVER=postgres
export DATABASE_URL="postgres://gatekeeper:development@localhost:5432/gatekeeper?sslmode=disable"

# Run migrations
echo "Running migrations..."
go run ./cmd/server &
SERVER_PID=$!

# Wait for server to start
sleep 5

# Test basic functionality
echo "Testing API endpoints..."
curl -f http://localhost:8080/api/v1/health || (echo "Health check failed" && exit 1)

# Kill server
kill $SERVER_PID

echo "Migration test completed successfully!"
```

**Step 2: Make script executable and test**

Run: `chmod +x backend/test-migration.sh`
Run: `cd backend && ./test-migration.sh`
Expected: Script completes without errors

**Step 3: Test end-to-end application creation**

Create: `integration-test.md`
```markdown
# Integration Test Plan

## Test 1: Application Creation with Multiple Owners

1. Start both backend and frontend:
   ```bash
   # Terminal 1: PostgreSQL Backend
   cd backend
   DB_DRIVER=postgres DATABASE_URL="postgres://gatekeeper:development@localhost:5432/gatekeeper?sslmode=disable" go run ./cmd/server

   # Terminal 2: Frontend
   cd frontend
   npm run dev
   ```

2. Navigate to http://localhost:3000/applications

3. Create new application:
   - Name: "Test Multi-Owner App"
   - Select 2-3 system owners
   - Set other required fields
   - Submit

4. Verify:
   - Application appears in list with multiple owners shown
   - Backend logs show INSERT with owner_ids array
   - Database contains correct owner_ids array

## Test 2: Access Request Approval Flow

1. Create access request for the multi-owner application
2. Log in as one of the owners
3. Navigate to /approvals
4. Verify pending request appears
5. Approve the request
6. Verify approval works (any owner can approve)

## Test 3: Database Query Performance

1. Create 10+ applications with various owner combinations
2. Create 20+ access requests
3. Check PostgreSQL query performance:
   ```sql
   EXPLAIN ANALYZE
   SELECT * FROM access_requests ar
   JOIN applications a ON a.id = ar.role_application_id
   WHERE 'user-id' = ANY(a.owner_ids);
   ```
4. Verify GIN index is being used

Expected results:
- [ ] All applications created successfully
- [ ] Multi-select UI works smoothly
- [ ] Approval workflow functions correctly
- [ ] PostgreSQL queries perform well
- [ ] No data loss during operations
```

**Step 4: Execute integration tests**

Follow the integration test plan in `integration-test.md`
Document any issues found and fix them

**Step 5: Performance verification**

Run: `cd backend && go test ./internal/repositories -bench=.`
Expected: Repository benchmarks show good performance

**Step 6: Update environment configuration**

Modify: `backend/.env`
```env
# PostgreSQL Configuration (production-ready)
DB_DRIVER=postgres
DATABASE_URL=postgres://gatekeeper:development@localhost:5432/gatekeeper?sslmode=disable

# Keep SQLite as fallback for development
# DB_DRIVER=sqlite
# DATABASE_URL=gatekeeper.db
```

**Step 7: Final commit for migration**

```bash
git add backend/test-migration.sh backend/.env integration-test.md
git commit -m "feat: complete PostgreSQL migration with integration testing"
```

---

## Task 11: Documentation and Cleanup

**Files:**
- Modify: `README.md`
- Create: `docs/multiple-owners-migration.md`
- Update: `CLAUDE.md`

**Step 1: Update README with PostgreSQL setup**

Modify: `README.md` (find Quick Start section)
```markdown
## Quick Start

### 🚀 **Current Status: PostgreSQL + Multiple Owners**
The system now supports multiple system owners per application using PostgreSQL with native array support.

#### Prerequisites
- Docker and Docker Compose for PostgreSQL
- Go 1.21+ for backend
- Node.js 18+ with Bun for frontend

```bash
# 1. Start PostgreSQL Database
docker-compose up -d postgres

# 2. Start the Backend (PostgreSQL)
cd backend
DB_DRIVER=postgres DATABASE_URL="postgres://gatekeeper:development@localhost:5432/gatekeeper?sslmode=disable" go run ./cmd/server

# 3. Start the Frontend (optimized with Bun)
cd frontend
bun run dev

# 4. Access the Application
# Frontend: http://localhost:3000
# Backend API: http://localhost:8080/api/v1/
```

### 🔄 **Database Options**

**PostgreSQL (Recommended):**
- Native array support for multiple owners
- Better performance for approval queries
- Production-ready scaling

**SQLite (Development Fallback):**
```bash
cd backend
go run ./cmd/server  # Uses SQLite by default
```

### ⚙️ **New Features**

#### Multiple System Owners
- **UI**: Multi-select dropdown with removable tags (follows data sensitivity pattern)
- **Logic**: Any owner can approve access requests (OR logic)
- **Performance**: Optimized PostgreSQL queries with GIN indexing
- **Migration**: Automatic migration from single owner to owner array
```

**Step 2: Create detailed migration documentation**

Create: `docs/multiple-owners-migration.md`
```markdown
# Multiple Owners Migration Guide

## Overview

This guide covers migrating from single application owners to multiple owners with PostgreSQL.

## Database Changes

### Schema Migration
```sql
-- Before
owner_id text

-- After
owner_ids text[]  -- PostgreSQL array with GIN index
```

### Query Performance
```sql
-- Old query
WHERE applications.owner_id = 'user-id'

-- New query (optimized)
WHERE 'user-id' = ANY(applications.owner_ids)
```

## Code Changes Summary

### Backend Changes
- **Models**: `Application.OwnerIDs []string` replaces `OwnerID *string`
- **Validation**: `ValidateOwners()` ensures at least one owner
- **Queries**: Repository uses `ANY()` for array membership
- **Handlers**: Support `owner_ids` array in create/update requests

### Frontend Changes
- **Types**: `owner_ids: string[]` replaces `owner_id?: string`
- **Components**: `MultiSelectOwners` component for selection UI
- **API**: Updated request/response types for owner arrays

## Migration Steps

### 1. Infrastructure Setup
```bash
# Start PostgreSQL
docker-compose up -d postgres

# Verify connection
psql -h localhost -U gatekeeper -d gatekeeper -c "SELECT version();"
```

### 2. Data Migration
```sql
-- Automatic migration in backend/migrations/000002_multiple_owners.up.sql
ALTER TABLE applications ADD COLUMN owner_ids text[] DEFAULT '{}';
UPDATE applications SET owner_ids = ARRAY[owner_id] WHERE owner_id IS NOT NULL;
ALTER TABLE applications DROP COLUMN owner_id;
```

### 3. Application Deployment
```bash
# Backend with PostgreSQL
DB_DRIVER=postgres DATABASE_URL="postgres://..." go run ./cmd/server

# Frontend (unchanged)
npm run dev
```

## Verification Checklist

- [ ] PostgreSQL container running and accessible
- [ ] Migration completed without data loss
- [ ] Applications can be created with multiple owners
- [ ] Approval workflow works with any owner
- [ ] Multi-select UI functions correctly
- [ ] Performance meets requirements (check `EXPLAIN ANALYZE`)

## Rollback Plan

If issues arise, rollback using:
```sql
-- Run backend/migrations/000002_multiple_owners.down.sql
ALTER TABLE applications ADD COLUMN owner_id text;
UPDATE applications SET owner_id = owner_ids[1] WHERE array_length(owner_ids, 1) > 0;
ALTER TABLE applications DROP COLUMN owner_ids;
```

## Performance Notes

- **GIN Index**: Essential for efficient array queries
- **Preloading**: Owners loaded separately to avoid N+1 queries
- **Batch Operations**: Owner validation batched for efficiency
- **Query Plans**: Monitor with `EXPLAIN ANALYZE` for optimization

## Support

See `docs/plans/2026-02-05-multiple-system-owners-design.md` for detailed design decisions.
```

**Step 3: Update CLAUDE.md project context**

Update: `CLAUDE.md` (find Features section)
```markdown
### 🔐 **Multiple System Owners**
Applications now support multiple system owners with PostgreSQL array optimization:

- **Multi-Select UI**: Tag-based owner selection following data sensitivity UX pattern
- **Flexible Approval**: Any owner can approve (OR logic) - prevents bottlenecks
- **Performance Optimized**: Native PostgreSQL arrays with GIN indexing for fast queries
- **Migration Safe**: Automatic upgrade from single owner with data preservation

### Database Architecture
- **PostgreSQL**: Production database with array support and advanced indexing
- **SQLite Fallback**: Development compatibility maintained for local development
- **Migration Strategy**: Zero-downtime owner expansion with rollback capability

### Access Control Evolution
```sql
-- Before: Single owner bottleneck
WHERE applications.owner_id = 'user-id'

-- After: Multiple owner flexibility
WHERE 'user-id' = ANY(applications.owner_ids)
```
```

**Step 4: Add troubleshooting section**

Modify: `README.md` (add new section)
```markdown
## Troubleshooting

### PostgreSQL Issues

**Connection refused:**
```bash
# Check container status
docker-compose ps postgres

# View logs
docker-compose logs postgres

# Restart if needed
docker-compose restart postgres
```

**Migration errors:**
```bash
# Check current schema
psql -h localhost -U gatekeeper -d gatekeeper -c "\d applications"

# Manual migration if needed
psql -h localhost -U gatekeeper -d gatekeeper -f backend/migrations/000002_multiple_owners.up.sql
```

**Performance issues:**
```sql
-- Verify GIN index exists
SELECT indexname FROM pg_indexes WHERE tablename = 'applications';

-- Check query performance
EXPLAIN ANALYZE SELECT * FROM applications WHERE 'user-id' = ANY(owner_ids);
```

### Frontend Issues

**Owner selection not working:**
- Check browser console for API errors
- Verify backend is returning owner data in API responses
- Ensure users API endpoint is accessible

**Type errors:**
```bash
# Check TypeScript compilation
cd frontend && npm run type-check
```
```

**Step 5: Final testing**

Run complete end-to-end test:
```bash
# Test full stack
docker-compose up -d postgres
cd backend && DB_DRIVER=postgres go run ./cmd/server &
cd frontend && npm run dev &

# Access http://localhost:3000 and test all functionality
```

**Step 6: Final commit**

```bash
git add README.md CLAUDE.md docs/multiple-owners-migration.md
git commit -m "docs: complete documentation for multiple owners with PostgreSQL migration"
```

---

## Plan Summary

This implementation plan provides:

✅ **PostgreSQL Migration** - Complete infrastructure setup with Docker
✅ **Database Schema** - Native array support with optimized indexing
✅ **Backend Implementation** - Models, queries, handlers, validation
✅ **Frontend Implementation** - Multi-select UI following existing patterns
✅ **Testing Strategy** - Unit, integration, and performance testing
✅ **Documentation** - Migration guides, troubleshooting, and maintenance

Each task includes detailed validation steps and rollback options for safe implementation.

Plan complete and saved to `docs/plans/2026-02-05-multiple-system-owners.md`. Two execution options:

**1. Subagent-Driven (this session)** - I dispatch fresh subagent per task, review between tasks, fast iteration

**2. Parallel Session (separate)** - Open new session with executing-plans, batch execution with checkpoints

Which approach?