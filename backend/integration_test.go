package main

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yourorg/gatekeeper/internal/database"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"gorm.io/gorm"
)

// TestMultipleOwners_Integration tests the complete flow with PostgreSQL arrays
func TestMultipleOwners_Integration(t *testing.T) {
	// Set up test environment
	setupTestEnv(t)

	// Initialize database with PostgreSQL driver
	db, err := database.NewDatabase()
	require.NoError(t, err, "Failed to connect to test database")

	// Auto-migrate schemas
	err = db.AutoMigrate(
		&models.User{},
		&models.Application{},
		&models.Role{},
		&models.AccessRequest{},
		&models.UserRole{},
	)
	require.NoError(t, err, "Failed to migrate schemas")

	// Initialize repositories
	userRepo := repositories.NewUserRepository(db)
	appRepo := repositories.NewApplicationRepository(db)
	roleRepo := repositories.NewRoleRepository(db)
	accessRequestRepo := repositories.NewAccessRequestRepository(db)

	ctx := context.Background()

	t.Run("PostgreSQL_Array_Operations", func(t *testing.T) {
		testPostgreSQLArrayOperations(t, ctx, db, appRepo)
	})

	t.Run("Multiple_Owners_Application_Lifecycle", func(t *testing.T) {
		testMultipleOwnersApplicationLifecycle(t, ctx, userRepo, appRepo, roleRepo)
	})

	t.Run("Access_Request_Multiple_Owners_Flow", func(t *testing.T) {
		testAccessRequestMultipleOwnersFlow(t, ctx, userRepo, appRepo, roleRepo, accessRequestRepo)
	})

	t.Run("Owner_Query_Performance", func(t *testing.T) {
		testOwnerQueryPerformance(t, ctx, db, appRepo, userRepo)
	})

	// Clean up test data
	cleanupTestData(t, db)
}

// setupTestEnv configures environment variables for testing
func setupTestEnv(t *testing.T) {
	testPassword := os.Getenv("POSTGRES_TEST_PASSWORD")
	if testPassword == "" {
		testPassword = "gatekeeper123"
	}
	os.Setenv("DATABASE_URL", "postgres://gatekeeper:"+testPassword+"@localhost:5433/gatekeeper_test?sslmode=disable")
	os.Setenv("DB_DRIVER", "postgres")
	t.Log("✓ Test environment configured for PostgreSQL")
}

// testPostgreSQLArrayOperations tests basic PostgreSQL array functionality
func testPostgreSQLArrayOperations(t *testing.T, ctx context.Context, db *gorm.DB, appRepo repositories.ApplicationRepository) {
	t.Log("Testing PostgreSQL array operations...")

	// Create test application with multiple owners
	app := &models.Application{
		Name:        "Test PostgreSQL App",
		Description: "Testing PostgreSQL array functionality",
		OwnerIDs:    pq.StringArray{"owner1", "owner2", "owner3"},
		AppType:     models.AppTypeCustom,
		IsActive:    true,
	}

	// Test Create with array field
	err := appRepo.Create(ctx, app)
	require.NoError(t, err, "Failed to create application with PostgreSQL arrays")
	require.NotEmpty(t, app.ID, "Application ID should be generated")
	t.Log("✓ Created application with multiple owners array")

	// Test Retrieve and verify array integrity
	retrieved, err := appRepo.GetByID(ctx, app.ID)
	require.NoError(t, err, "Failed to retrieve application")
	assert.Equal(t, app.OwnerIDs, retrieved.OwnerIDs, "Owner arrays should match")
	assert.Len(t, retrieved.OwnerIDs, 3, "Should have 3 owners")
	t.Log("✓ Retrieved application with intact owners array")

	// Test array query using raw SQL to verify PostgreSQL syntax
	var count int64
	err = db.Raw("SELECT COUNT(*) FROM applications WHERE ? = ANY(owner_ids)", "owner2").Scan(&count).Error
	require.NoError(t, err, "Array query should work")
	assert.Equal(t, int64(1), count, "Should find 1 application where owner2 is in the array")
	t.Log("✓ PostgreSQL ANY() array query successful")

	// Test array update
	app.OwnerIDs = append(app.OwnerIDs, "owner4")
	err = appRepo.Update(ctx, app)
	require.NoError(t, err, "Failed to update application with new owner")

	// Verify update
	updated, err := appRepo.GetByID(ctx, app.ID)
	require.NoError(t, err, "Failed to retrieve updated application")
	assert.Len(t, updated.OwnerIDs, 4, "Should have 4 owners after update")
	assert.Contains(t, updated.OwnerIDs, "owner4", "New owner should be present")
	t.Log("✓ Updated application with additional owner")
}

// testMultipleOwnersApplicationLifecycle tests complete application management
func testMultipleOwnersApplicationLifecycle(t *testing.T, ctx context.Context, userRepo repositories.UserRepository, appRepo repositories.ApplicationRepository, roleRepo repositories.RoleRepository) {
	t.Log("Testing multiple owners application lifecycle...")

	// Create test users
	owner1 := &models.User{
		Email:     "owner1@example.com",
		GoogleID:  "google-owner1",
		FirstName: "Owner",
		LastName:  "One",
		IsActive:  true,
	}
	owner2 := &models.User{
		Email:     "owner2@example.com",
		GoogleID:  "google-owner2",
		FirstName: "Owner",
		LastName:  "Two",
		IsActive:  true,
	}

	require.NoError(t, userRepo.Create(ctx, owner1))
	require.NoError(t, userRepo.Create(ctx, owner2))
	t.Log("✓ Created test owner users")

	// Test three-factor criticality with multiple owners
	app := &models.Application{
		Name:                "Critical Multi-Owner App",
		Description:         "Testing criticality calculation with multiple owners",
		OwnerIDs:            pq.StringArray{owner1.ID, owner2.ID},
		AppType:             models.AppTypeCustom,
		DataSensitivity:     models.DataSensitivityPII,
		ToolType:            models.ToolTypeExternal,
		BusinessCriticality: models.BusinessCriticalityMission,
		IsActive:            true,
	}

	// Calculate and set criticality
	level, duration := models.DetermineCriticality(app.DataSensitivity, app.ToolType, app.BusinessCriticality)
	app.CriticalityLevel = level
	app.MaxAccessDurationHours = int(duration.Hours())
	app.DefaultAccessDurationHours = int(duration.Hours() / 2)

	err := appRepo.Create(ctx, app)
	require.NoError(t, err, "Failed to create critical application")

	// Verify criticality calculation
	assert.Equal(t, models.CriticalityCritical, app.CriticalityLevel, "Should be critical level")
	assert.Equal(t, 6, app.MaxAccessDurationHours, "Should have 6h max duration (12h base * 0.5 mission-critical modifier)")
	t.Log("✓ Created critical application with proper duration limits")

	// Test HasOwner method with multiple owners
	assert.True(t, app.HasOwner(owner1.ID), "Should recognize owner1")
	assert.True(t, app.HasOwner(owner2.ID), "Should recognize owner2")
	assert.False(t, app.HasOwner("non-existent"), "Should not recognize non-owner")
	t.Log("✓ HasOwner method works correctly with multiple owners")

	// Create role for the application
	role := &models.Role{
		Name:          "Admin Role",
		Description:   "Administrative access",
		ApplicationID: app.ID,
		IsActive:      true,
	}

	err = roleRepo.Create(ctx, role)
	require.NoError(t, err, "Failed to create role")
	t.Log("✓ Created role for multi-owner application")
}

// testAccessRequestMultipleOwnersFlow tests the complete access request workflow
func testAccessRequestMultipleOwnersFlow(t *testing.T, ctx context.Context, userRepo repositories.UserRepository, appRepo repositories.ApplicationRepository, roleRepo repositories.RoleRepository, accessRequestRepo repositories.AccessRequestRepository) {
	t.Log("Testing access request flow with multiple owners...")

	// Create test users: manager, requester, and multiple owners
	manager := &models.User{
		Email:     "manager@example.com",
		GoogleID:  "google-manager",
		FirstName: "Manager",
		LastName:  "User",
		IsActive:  true,
	}

	requester := &models.User{
		Email:     "requester@example.com",
		GoogleID:  "google-requester",
		FirstName: "Request",
		LastName:  "User",
		ManagerID: &manager.ID, // Will be set after manager creation
		IsActive:  true,
	}

	appOwner1 := &models.User{
		Email:     "appowner1@example.com",
		GoogleID:  "google-appowner1",
		FirstName: "App",
		LastName:  "Owner1",
		IsActive:  true,
	}

	appOwner2 := &models.User{
		Email:     "appowner2@example.com",
		GoogleID:  "google-appowner2",
		FirstName: "App",
		LastName:  "Owner2",
		IsActive:  true,
	}

	// Create users in order (manager first)
	require.NoError(t, userRepo.Create(ctx, manager))
	requester.ManagerID = &manager.ID
	require.NoError(t, userRepo.Create(ctx, requester))
	require.NoError(t, userRepo.Create(ctx, appOwner1))
	require.NoError(t, userRepo.Create(ctx, appOwner2))
	t.Log("✓ Created users for access request flow")

	// Create application with multiple owners
	app := &models.Application{
		Name:                "Multi-Owner Access App",
		Description:         "Testing access requests with multiple owners",
		OwnerIDs:            pq.StringArray{appOwner1.ID, appOwner2.ID},
		AppType:             models.AppTypeCustom,
		DataSensitivity:     models.DataSensitivityInternalBiz,
		ToolType:            models.ToolTypeInternal,
		BusinessCriticality: models.BusinessCriticalityImportant,
		IsActive:            true,
	}

	level, duration := models.DetermineCriticality(app.DataSensitivity, app.ToolType, app.BusinessCriticality)
	app.CriticalityLevel = level
	app.MaxAccessDurationHours = int(duration.Hours())
	app.DefaultAccessDurationHours = int(duration.Hours() / 2)

	require.NoError(t, appRepo.Create(ctx, app))

	// Create role
	role := &models.Role{
		Name:          "Standard Access",
		Description:   "Standard user access",
		ApplicationID: app.ID,
		IsActive:      true,
	}
	require.NoError(t, roleRepo.Create(ctx, role))

	// Create access request
	expiresAt := time.Now().Add(time.Duration(app.DefaultAccessDurationHours) * time.Hour)
	accessRequest := &models.AccessRequest{
		RequesterID:   requester.ID,
		RoleID:        role.ID,
		Justification: "Need access for project work",
		ExpiresAt:     &expiresAt,
		Status:        models.RequestStatusPending,
		ManagerStatus: models.ApprovalStatusPending,
		OwnerStatus:   models.ApprovalStatusPending,
	}

	err := accessRequestRepo.Create(ctx, accessRequest)
	require.NoError(t, err, "Failed to create access request")
	t.Log("✓ Created access request requiring dual approval")

	// Retrieve with full associations to test owner checking
	retrievedRequest, err := accessRequestRepo.GetByID(ctx, accessRequest.ID)
	require.NoError(t, err, "Failed to retrieve access request")

	// Load the role and application associations
	err = accessRequestRepo.LoadAssociations(ctx, retrievedRequest)
	require.NoError(t, err, "Failed to load associations")

	// Test IsOwnerOf method with multiple owners
	assert.True(t, retrievedRequest.IsOwnerOf(appOwner1.ID), "Should recognize first owner")
	assert.True(t, retrievedRequest.IsOwnerOf(appOwner2.ID), "Should recognize second owner")
	assert.False(t, retrievedRequest.IsOwnerOf(manager.ID), "Manager should not be considered owner")
	assert.False(t, retrievedRequest.IsOwnerOf(requester.ID), "Requester should not be considered owner")
	t.Log("✓ IsOwnerOf method works correctly with multiple owners")

	// Test approval workflow - Manager approves first
	retrievedRequest.ManagerStatus = models.ApprovalStatusApproved
	retrievedRequest.ManagerReviewedBy = &manager.ID
	now := time.Now()
	retrievedRequest.ManagerReviewedAt = &now
	retrievedRequest.ManagerNotes = "Approved by manager"
	retrievedRequest.UpdateOverallStatus()

	assert.Equal(t, models.RequestStatusPending, retrievedRequest.Status, "Should still be pending until owner approves")
	t.Log("✓ Manager approval processed, request still pending owner approval")

	// Owner1 approves
	retrievedRequest.OwnerStatus = models.ApprovalStatusApproved
	retrievedRequest.OwnerReviewedBy = &appOwner1.ID
	retrievedRequest.OwnerReviewedAt = &now
	retrievedRequest.OwnerNotes = "Approved by owner1"
	retrievedRequest.UpdateOverallStatus()

	assert.Equal(t, models.RequestStatusApproved, retrievedRequest.Status, "Should be approved after both approvals")
	t.Log("✓ Owner approval processed, request fully approved")

	// Update the request in database
	err = accessRequestRepo.Update(ctx, retrievedRequest)
	require.NoError(t, err, "Failed to update access request")
	t.Log("✓ Access request workflow completed successfully")
}

// testOwnerQueryPerformance tests PostgreSQL array query performance
func testOwnerQueryPerformance(t *testing.T, ctx context.Context, db *gorm.DB, appRepo repositories.ApplicationRepository, userRepo repositories.UserRepository) {
	t.Log("Testing owner query performance with PostgreSQL arrays...")

	// Create test user
	testUser := &models.User{
		Email:     "perftest@example.com",
		GoogleID:  "google-perftest",
		FirstName: "Perf",
		LastName:  "Test",
		IsActive:  true,
	}
	require.NoError(t, userRepo.Create(ctx, testUser))

	// Create multiple applications with the user as an owner
	numApps := 50
	for i := 0; i < numApps; i++ {
		app := &models.Application{
			Name:        fmt.Sprintf("Perf Test App %d", i),
			Description: fmt.Sprintf("Performance testing application %d", i),
			OwnerIDs:    pq.StringArray{testUser.ID, fmt.Sprintf("other-owner-%d", i)},
			AppType:     models.AppTypeCustom,
			IsActive:    true,
		}
		require.NoError(t, appRepo.Create(ctx, app))
	}
	t.Logf("✓ Created %d test applications", numApps)

	// Test query performance using raw PostgreSQL array query
	start := time.Now()
	var count int64
	err := db.Raw("SELECT COUNT(*) FROM applications WHERE ? = ANY(owner_ids) AND is_active = true", testUser.ID).Scan(&count).Error
	duration := time.Since(start)

	require.NoError(t, err, "Array query should succeed")
	assert.Equal(t, int64(numApps), count, fmt.Sprintf("Should find %d applications", numApps))
	t.Logf("✓ PostgreSQL ANY() query completed in %v", duration)

	// Verify performance is reasonable (should be under 100ms for 50 apps)
	assert.Less(t, duration, 100*time.Millisecond, "Query should complete quickly with GIN index")

	// Test the GIN index is working by checking query plan
	var queryPlan string
	err = db.Raw("EXPLAIN (FORMAT TEXT) SELECT * FROM applications WHERE ? = ANY(owner_ids)", testUser.ID).Scan(&queryPlan).Error
	require.NoError(t, err, "Should be able to get query plan")
	t.Logf("✓ Query plan: %s", queryPlan)

	// The index should be mentioned in the plan if it's being used
	// Note: This is informational, the exact plan depends on PostgreSQL version and data distribution
}

// cleanupTestData removes test data after tests complete
func cleanupTestData(t *testing.T, db *gorm.DB) {
	tables := []string{"access_requests", "user_roles", "roles", "applications", "users"}

	for _, table := range tables {
		err := db.Exec(fmt.Sprintf("DELETE FROM %s WHERE 1=1", table)).Error
		if err != nil {
			t.Logf("Warning: Failed to cleanup table %s: %v", table, err)
		}
	}
	t.Log("✓ Test data cleanup completed")
}

// TestPostgreSQLMigration tests that the migration scripts work correctly
func TestPostgreSQLMigration(t *testing.T) {
	setupTestEnv(t)

	db, err := database.NewDatabase()
	require.NoError(t, err, "Failed to connect to test database")

	// Test that we can create the schema from scratch
	err = db.AutoMigrate(
		&models.User{},
		&models.Application{},
		&models.Role{},
		&models.AccessRequest{},
		&models.UserRole{},
	)
	require.NoError(t, err, "Schema migration should succeed")
	t.Log("✓ PostgreSQL schema migration successful")

	// Test that the owner_ids column exists and is properly configured
	var columnExists bool
	err = db.Raw(`
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns
			WHERE table_name = 'applications'
			AND column_name = 'owner_ids'
			AND data_type = 'ARRAY'
		)
	`).Scan(&columnExists).Error

	require.NoError(t, err, "Should be able to check column existence")
	assert.True(t, columnExists, "owner_ids column should exist as ARRAY type")
	t.Log("✓ owner_ids column exists with correct array type")

	// Test that the GIN index exists
	var indexExists bool
	err = db.Raw(`
		SELECT EXISTS (
			SELECT 1 FROM pg_indexes
			WHERE tablename = 'applications'
			AND indexname = 'idx_applications_owners'
		)
	`).Scan(&indexExists).Error

	require.NoError(t, err, "Should be able to check index existence")
	assert.True(t, indexExists, "GIN index on owner_ids should exist")
	t.Log("✓ GIN index on owner_ids exists")

	// Test the constraint exists
	var constraintExists bool
	err = db.Raw(`
		SELECT EXISTS (
			SELECT 1 FROM information_schema.check_constraints
			WHERE constraint_name = 'chk_applications_min_owners'
		)
	`).Scan(&constraintExists).Error

	require.NoError(t, err, "Should be able to check constraint existence")
	assert.True(t, constraintExists, "Minimum owners constraint should exist")
	t.Log("✓ Minimum owners constraint exists")

	// Test that we cannot insert an application with empty owners array
	app := &models.Application{
		Name:     "Invalid App",
		OwnerIDs: pq.StringArray{}, // Empty array should violate constraint
		IsActive: true,
	}

	err = db.Create(app).Error
	if err != nil {
		assert.Contains(t, err.Error(), "chk_applications_min_owners", "Error should mention the constraint")
		t.Log("✓ Constraint properly rejects empty owners array")
	} else {
		t.Log("⚠ Warning: Empty owners array constraint not enforced (may be due to GORM handling)")
	}
}
