package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/yourorg/gatekeeper/internal/integrations/google"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"github.com/yourorg/gatekeeper/internal/services"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// This example demonstrates how to use the enhanced workspace sync service with delta synchronization.
// It shows the basic setup and usage patterns for the delta sync functionality.
func main() {
	// Example database connection (replace with your actual connection details)
	dsn := "host=localhost user=gatekeeper password=password dbname=gatekeeper port=5432 sslmode=disable"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Initialize Google Workspace client
	workspaceClient, err := google.NewWorkspaceClient(
		"path/to/service-account.json",
		"admin@company.com",
		"company.com",
	)
	if err != nil {
		log.Fatal("Failed to create workspace client:", err)
	}

	// Initialize repositories
	groupRepo := repositories.NewWorkspaceGroupRepository(db)
	groupMemberRepo := repositories.NewWorkspaceGroupMemberRepository(db)
	orgUnitRepo := repositories.NewWorkspaceOrgUnitRepository(db)
	syncStatusRepo := repositories.NewWorkspaceSyncStatusRepository(db)
	userRepo := repositories.NewUserRepository(db)

	// Initialize delta sync repositories
	deltaStateRepo := repositories.NewWorkspaceDeltaStateRepository(db)
	deltaChangeRepo := repositories.NewWorkspaceDeltaChangeRepository(db)
	deltaMetricsRepo := repositories.NewWorkspaceDeltaSyncMetricsRepository(db)

	// Create the enhanced workspace sync service
	syncService := services.NewWorkspaceSyncService(
		workspaceClient,
		groupRepo,
		groupMemberRepo,
		orgUnitRepo,
		syncStatusRepo,
		userRepo,
		deltaStateRepo,
		deltaChangeRepo,
		deltaMetricsRepo,
	)

	ctx := context.Background()

	// Example 1: Perform intelligent delta sync
	fmt.Println("=== Example 1: Intelligent Delta Sync ===")
	performDeltaSyncExample(ctx, syncService)

	// Example 2: Check delta sync status
	fmt.Println("\n=== Example 2: Delta Sync Status ===")
	checkDeltaSyncStatusExample(ctx, syncService)

	// Example 3: View performance metrics
	fmt.Println("\n=== Example 3: Performance Metrics ===")
	viewPerformanceMetricsExample(ctx, syncService)

	// Example 4: Reset delta sync state
	fmt.Println("\n=== Example 4: Reset Delta Sync State ===")
	resetDeltaSyncStateExample(ctx, syncService)

	// Example 5: Force full sync
	fmt.Println("\n=== Example 5: Force Full Sync ===")
	forceFullSyncExample(ctx, syncService)
}

// performDeltaSyncExample demonstrates performing an intelligent delta sync.
func performDeltaSyncExample(ctx context.Context, syncService *services.WorkspaceSyncService) {
	userID := "admin-user-id"

	options := &services.SyncOptions{
		SyncType:     models.SyncTypeDeltaSync,
		TriggerUser:  &userID,
		ForceRefresh: false,
		ForceFull:    false, // Let the service decide delta vs full
	}

	fmt.Println("Starting intelligent delta sync...")
	start := time.Now()

	result, err := syncService.PerformDeltaSync(ctx, options)
	if err != nil {
		log.Printf("Delta sync failed: %v", err)
		return
	}

	duration := time.Since(start)

	fmt.Printf("Delta sync completed in %v\n", duration)
	fmt.Printf("Sync Status ID: %s\n", result.SyncStatus.ID)
	fmt.Printf("Is Delta Sync: %v\n", result.IsDeltaSync)
	fmt.Printf("Changes Detected: %d\n", result.ChangesDetected)
	fmt.Printf("Efficiency Gained: %.2f%%\n", result.EfficiencyGained)
	fmt.Printf("Groups Processed: %d\n", result.GroupsProcessed)
	fmt.Printf("Org Units Processed: %d\n", result.OrgUnitsProcessed)
	fmt.Printf("Users Processed: %d\n", result.UsersProcessed)

	if result.FallbackReason != "" {
		fmt.Printf("Fallback Reason: %s\n", result.FallbackReason)
	}

	if len(result.ErrorsEncountered) > 0 {
		fmt.Printf("Errors Encountered: %d\n", len(result.ErrorsEncountered))
		for i, err := range result.ErrorsEncountered {
			fmt.Printf("  %d. %s\n", i+1, err)
		}
	}

	// Display delta metrics
	if len(result.DeltaMetrics) > 0 {
		fmt.Println("Delta Sync Metrics:")
		for _, metrics := range result.DeltaMetrics {
			fmt.Printf("  Resource Type: %s\n", metrics.ResourceType)
			fmt.Printf("  Changes Detected: %d\n", metrics.ChangesDetected)
			fmt.Printf("  Percentage Saved: %.2f%%\n", metrics.PercentageSaved)
			fmt.Printf("  API Calls Saved: %d\n", metrics.ApiCallsSaved)
			fmt.Printf("  Query Duration: %v\n", time.Duration(metrics.DeltaQueryDuration))
			fmt.Printf("  Processing Duration: %v\n", time.Duration(metrics.ProcessingDuration))
			fmt.Printf("  Total Duration: %v\n", time.Duration(metrics.TotalDuration))
			fmt.Println()
		}
	}
}

// checkDeltaSyncStatusExample demonstrates checking the current delta sync status.
func checkDeltaSyncStatusExample(ctx context.Context, syncService *services.WorkspaceSyncService) {
	fmt.Println("Checking delta sync status for all resource types...")

	status, err := syncService.GetDeltaSyncStatus(ctx)
	if err != nil {
		log.Printf("Failed to get delta sync status: %v", err)
		return
	}

	for resourceType, state := range status {
		fmt.Printf("\nResource Type: %s\n", resourceType)
		fmt.Printf("  Sync State: %s\n", state.SyncState)
		fmt.Printf("  Full Sync Required: %v\n", state.IsFullSyncRequired)
		fmt.Printf("  Error Count: %d\n", state.ErrorCount)

		if state.LastSyncTime != nil {
			fmt.Printf("  Last Sync: %v\n", state.LastSyncTime.Format(time.RFC3339))
		} else {
			fmt.Printf("  Last Sync: Never\n")
		}

		if state.LastFullSyncTime != nil {
			fmt.Printf("  Last Full Sync: %v\n", state.LastFullSyncTime.Format(time.RFC3339))
		} else {
			fmt.Printf("  Last Full Sync: Never\n")
		}

		if state.LastError != "" {
			fmt.Printf("  Last Error: %s\n", state.LastError)
		}

		// Check if ready for delta sync
		if state.IsReady() {
			fmt.Printf("  Status: Ready for delta sync ✓\n")
		} else if state.RequiresFullSync() {
			fmt.Printf("  Status: Requires full sync ⚠️\n")
		} else {
			fmt.Printf("  Status: %s\n", state.SyncState)
		}
	}
}

// viewPerformanceMetricsExample demonstrates viewing delta sync performance metrics.
func viewPerformanceMetricsExample(ctx context.Context, syncService *services.WorkspaceSyncService) {
	fmt.Println("Viewing delta sync performance metrics (last 7 days)...")

	since := time.Now().AddDate(0, 0, -7) // Last 7 days
	resourceTypes := []models.WorkspaceDeltaResourceType{
		models.DeltaResourceTypeGroups,
		models.DeltaResourceTypeOrgUnits,
		models.DeltaResourceTypeMembers,
	}

	for _, resourceType := range resourceTypes {
		fmt.Printf("\nMetrics for %s:\n", resourceType)

		metrics, err := syncService.GetDeltaSyncMetrics(ctx, resourceType, since)
		if err != nil {
			log.Printf("Failed to get metrics for %s: %v", resourceType, err)
			continue
		}

		if len(metrics) == 0 {
			fmt.Println("  No metrics available")
			continue
		}

		totalSyncs := len(metrics)
		totalEfficiency := 0.0
		totalAPISaved := 0
		totalTimeMs := int64(0)

		fmt.Printf("  Total Syncs: %d\n", totalSyncs)

		for i, metric := range metrics {
			totalEfficiency += metric.PercentageSaved
			totalAPISaved += metric.ApiCallsSaved
			totalTimeMs += metric.TotalDuration / int64(time.Millisecond)

			if i < 3 { // Show details for last 3 syncs
				fmt.Printf("  Sync %d:\n", i+1)
				fmt.Printf("    Percentage Saved: %.2f%%\n", metric.PercentageSaved)
				fmt.Printf("    API Calls Saved: %d\n", metric.ApiCallsSaved)
				fmt.Printf("    Duration: %dms\n", metric.TotalDuration/int64(time.Millisecond))
				fmt.Printf("    Changes: %d detected, %d processed\n", metric.ChangesDetected, metric.ChangesCreated+metric.ChangesUpdated+metric.ChangesDeleted)
			}
		}

		// Calculate averages
		avgEfficiency := totalEfficiency / float64(totalSyncs)
		avgTimeMs := totalTimeMs / int64(totalSyncs)

		fmt.Printf("  Average Efficiency: %.2f%%\n", avgEfficiency)
		fmt.Printf("  Total API Calls Saved: %d\n", totalAPISaved)
		fmt.Printf("  Average Duration: %dms\n", avgTimeMs)
	}
}

// resetDeltaSyncStateExample demonstrates resetting delta sync state for a resource type.
func resetDeltaSyncStateExample(ctx context.Context, syncService *services.WorkspaceSyncService) {
	resourceType := models.DeltaResourceTypeGroups
	fmt.Printf("Resetting delta sync state for %s...\n", resourceType)

	err := syncService.ResetDeltaSyncState(ctx, resourceType)
	if err != nil {
		log.Printf("Failed to reset delta sync state: %v", err)
		return
	}

	fmt.Printf("Delta sync state reset successfully for %s\n", resourceType)
	fmt.Println("Next sync will be a full sync to re-establish delta sync baseline")
}

// forceFullSyncExample demonstrates forcing a full sync instead of delta sync.
func forceFullSyncExample(ctx context.Context, syncService *services.WorkspaceSyncService) {
	userID := "admin-user-id"

	options := &services.SyncOptions{
		SyncType:     models.SyncTypeFullSync, // Use full sync type
		TriggerUser:  &userID,
		ForceRefresh: true,
		ForceFull:    true, // Force full sync
	}

	fmt.Println("Starting forced full sync...")
	start := time.Now()

	result, err := syncService.PerformFullSync(ctx, options)
	if err != nil {
		log.Printf("Full sync failed: %v", err)
		return
	}

	duration := time.Since(start)

	fmt.Printf("Full sync completed in %v\n", duration)
	fmt.Printf("Sync Status ID: %s\n", result.SyncStatus.ID)
	fmt.Printf("Groups Processed: %d\n", result.GroupsProcessed)
	fmt.Printf("Org Units Processed: %d\n", result.OrgUnitsProcessed)
	fmt.Printf("Users Processed: %d\n", result.UsersProcessed)

	if len(result.ErrorsEncountered) > 0 {
		fmt.Printf("Errors Encountered: %d\n", len(result.ErrorsEncountered))
	}

	fmt.Println("Full sync establishes new baseline for delta sync")
}

// Example of Google Workspace client delta sync capabilities
func demonstrateGoogleClientCapabilities(workspaceClient *google.WorkspaceClient) {
	fmt.Println("=== Google Workspace Client Delta Sync Capabilities ===")

	// Get delta sync capabilities
	capabilities := workspaceClient.GetDeltaSyncCapabilities()
	fmt.Println("Delta Sync Capabilities:")
	for resourceType, caps := range capabilities {
		fmt.Printf("  %s: %+v\n", resourceType, caps)
	}

	// Estimate efficiency for different scenarios
	fmt.Println("\nEfficiency Estimates:")
	resourceTypes := []string{"users", "groups", "org_units", "memberships"}
	timeScenarios := []struct {
		name     string
		duration time.Duration
	}{
		{"1 hour ago", time.Hour},
		{"1 day ago", 24 * time.Hour},
		{"1 week ago", 7 * 24 * time.Hour},
		{"1 month ago", 30 * 24 * time.Hour},
	}

	for _, resourceType := range resourceTypes {
		fmt.Printf("\n%s:\n", resourceType)
		for _, scenario := range timeScenarios {
			lastSync := time.Now().Add(-scenario.duration)
			efficiency := workspaceClient.EstimateDeltaSyncEfficiency(lastSync, resourceType)
			fmt.Printf("  %s: %.1f%% efficiency\n", scenario.name, efficiency)
		}
	}
}

// Example of sync token validation
func demonstrateSyncTokenValidation(workspaceClient *google.WorkspaceClient) {
	fmt.Println("=== Sync Token Validation ===")

	// Test various sync token scenarios
	tokens := map[string]string{
		"Valid recent token":  time.Now().Add(-time.Hour).Format(time.RFC3339),
		"Valid old token":     time.Now().Add(-7 * 24 * time.Hour).Format(time.RFC3339),
		"Expired token":       time.Now().Add(-31 * 24 * time.Hour).Format(time.RFC3339),
		"Invalid format":      "invalid-token-format",
		"Empty token":         "",
	}

	for description, token := range tokens {
		valid, err := workspaceClient.ValidateSyncToken(token)
		fmt.Printf("%s: valid=%v, error=%v\n", description, valid, err)
	}
}