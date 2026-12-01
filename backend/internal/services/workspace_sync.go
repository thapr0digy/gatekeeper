package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/yourorg/gatekeeper/internal/integrations/google"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	admin "google.golang.org/api/admin/directory/v1"
	"gorm.io/gorm"
)

// WorkspaceSyncService handles synchronization of Google Workspace data.
type WorkspaceSyncService struct {
	workspaceClient        *google.WorkspaceClient
	groupRepo              repositories.WorkspaceGroupRepository
	groupMemberRepo        repositories.WorkspaceGroupMemberRepository
	orgUnitRepo            repositories.WorkspaceOrgUnitRepository
	syncStatusRepo         repositories.WorkspaceSyncStatusRepository
	userRepo               repositories.UserRepository

	// Delta sync repositories
	deltaStateRepo         repositories.WorkspaceDeltaStateRepository
	deltaChangeRepo        repositories.WorkspaceDeltaChangeRepository
	deltaMetricsRepo       repositories.WorkspaceDeltaSyncMetricsRepository

	// Rollback service for automatic snapshot creation
	rollbackService        *WorkspaceRollbackService
}

// NewWorkspaceSyncService creates a new workspace sync service.
func NewWorkspaceSyncService(
	workspaceClient *google.WorkspaceClient,
	groupRepo repositories.WorkspaceGroupRepository,
	groupMemberRepo repositories.WorkspaceGroupMemberRepository,
	orgUnitRepo repositories.WorkspaceOrgUnitRepository,
	syncStatusRepo repositories.WorkspaceSyncStatusRepository,
	userRepo repositories.UserRepository,
	deltaStateRepo repositories.WorkspaceDeltaStateRepository,
	deltaChangeRepo repositories.WorkspaceDeltaChangeRepository,
	deltaMetricsRepo repositories.WorkspaceDeltaSyncMetricsRepository,
) *WorkspaceSyncService {
	return &WorkspaceSyncService{
		workspaceClient:  workspaceClient,
		groupRepo:        groupRepo,
		groupMemberRepo:  groupMemberRepo,
		orgUnitRepo:      orgUnitRepo,
		syncStatusRepo:   syncStatusRepo,
		userRepo:         userRepo,
		deltaStateRepo:   deltaStateRepo,
		deltaChangeRepo:  deltaChangeRepo,
		deltaMetricsRepo: deltaMetricsRepo,
		// rollbackService will be injected after creation to avoid circular dependency
	}
}

// SetRollbackService sets the rollback service (used to avoid circular dependencies).
func (s *WorkspaceSyncService) SetRollbackService(rollbackService *WorkspaceRollbackService) {
	s.rollbackService = rollbackService
}

// ErrWorkspaceNotConfigured is returned by sync operations when no Google
// Workspace client is configured (service account, admin email or domain unset).
var ErrWorkspaceNotConfigured = errors.New("google workspace integration is not configured")

// IsConfigured reports whether a Google Workspace client is available to sync from.
func (s *WorkspaceSyncService) IsConfigured() bool {
	return s.workspaceClient != nil
}

// SyncOptions contains options for workspace synchronization.
type SyncOptions struct {
	SyncType     models.WorkspaceSyncType
	TriggerUser  *string
	ForceRefresh bool // If true, re-sync even if recently synced
	ForceFull    bool // If true, force full sync instead of delta sync
}

// SyncChange records a single mutation that occurred during sync.
type SyncChange struct {
	Action   string `json:"action"`   // "added", "removed", "updated"
	Resource string `json:"resource"` // "group", "member", "org_unit"
	Group    string `json:"group,omitempty"`
	Name     string `json:"name"`
	Detail   string `json:"detail,omitempty"`
}

// WorkspaceSyncResult contains the results of a workspace synchronization operation.
type WorkspaceSyncResult struct {
	SyncStatus        *models.WorkspaceSyncStatus
	GroupsProcessed   int
	UsersProcessed    int
	OrgUnitsProcessed int
	ErrorsEncountered []string

	// Per-resource details for sync summary
	GroupNames        []string                               // names of groups synced
	MembersByGroup    map[string]int                         // group name → member count
	OrgUnitNames      []string                               // names of org units synced
	Changes           []SyncChange                           // individual mutations

	// Delta sync specific results
	IsDeltaSync       bool                                   `json:"is_delta_sync"`
	DeltaMetrics      []*models.WorkspaceDeltaSyncMetrics   `json:"delta_metrics,omitempty"`
	EfficiencyGained  float64                               `json:"efficiency_gained,omitempty"`
	ChangesDetected   int                                   `json:"changes_detected,omitempty"`
	FallbackReason    string                                `json:"fallback_reason,omitempty"` // Reason for fallback to full sync
}

// PerformFullSync performs a complete synchronization of all workspace data.
func (s *WorkspaceSyncService) PerformFullSync(ctx context.Context, options *SyncOptions) (*WorkspaceSyncResult, error) {
	if !s.IsConfigured() {
		return nil, ErrWorkspaceNotConfigured
	}
	if options == nil {
		options = &SyncOptions{SyncType: models.SyncTypeFullSync}
	}
	options.SyncType = models.SyncTypeFullSync

	// Create sync status record
	syncStatus := &models.WorkspaceSyncStatus{
		SyncType:    options.SyncType,
		Status:      models.SyncStatusRunning,
		TriggerUser: options.TriggerUser,
		SyncDetails: s.createSyncDetails(options),
	}

	if err := s.syncStatusRepo.Create(ctx, syncStatus); err != nil {
		return nil, fmt.Errorf("creating sync status: %w", err)
	}
	defer s.finalizeSyncOnExit(syncStatus)

	result := &WorkspaceSyncResult{
		SyncStatus:        syncStatus,
		ErrorsEncountered: make([]string, 0),
		MembersByGroup:    make(map[string]int),
	}

	// Create pre-sync snapshots for rollback capability
	// TODO: Implement createPreSyncSnapshots method or integrate with rollback service
	// s.createPreSyncSnapshots(ctx, syncStatus.ID)

	// Perform synchronization steps
	if err := s.syncOrgUnits(ctx, syncStatus, result); err != nil {
		s.markSyncFailed(ctx, syncStatus, fmt.Sprintf("org units sync failed: %v", err))
		return result, err
	}

	if err := s.syncGroups(ctx, syncStatus, result); err != nil {
		s.markSyncFailed(ctx, syncStatus, fmt.Sprintf("groups sync failed: %v", err))
		return result, err
	}

	if err := s.syncGroupMemberships(ctx, syncStatus, result); err != nil {
		s.markSyncFailed(ctx, syncStatus, fmt.Sprintf("group memberships sync failed: %v", err))
		return result, err
	}

	// Persist any per-record errors into sync_details before completing
	s.persistSyncResult(syncStatus, result)

	// Mark sync as completed
	syncStatus.MarkCompleted()
	if err := s.syncStatusRepo.Update(ctx, syncStatus); err != nil {
		log.Printf("Failed to update sync status: %v", err)
	}

	// Create post-sync snapshots for rollback capability
	s.createPostSyncSnapshots(ctx, syncStatus.ID, "")

	return result, nil
}

// SyncGroups performs synchronization of workspace groups only.
func (s *WorkspaceSyncService) SyncGroups(ctx context.Context, options *SyncOptions) (*WorkspaceSyncResult, error) {
	if !s.IsConfigured() {
		return nil, ErrWorkspaceNotConfigured
	}
	if options == nil {
		options = &SyncOptions{SyncType: models.SyncTypeGroupsOnly}
	}
	options.SyncType = models.SyncTypeGroupsOnly

	// Create sync status record
	syncStatus := &models.WorkspaceSyncStatus{
		SyncType:    options.SyncType,
		Status:      models.SyncStatusRunning,
		TriggerUser: options.TriggerUser,
		SyncDetails: s.createSyncDetails(options),
	}

	if err := s.syncStatusRepo.Create(ctx, syncStatus); err != nil {
		return nil, fmt.Errorf("creating sync status: %w", err)
	}
	defer s.finalizeSyncOnExit(syncStatus)

	result := &WorkspaceSyncResult{
		SyncStatus:        syncStatus,
		ErrorsEncountered: make([]string, 0),
		MembersByGroup:    make(map[string]int),
	}

	// Sync groups only
	if err := s.syncGroups(ctx, syncStatus, result); err != nil {
		s.markSyncFailed(ctx, syncStatus, fmt.Sprintf("groups sync failed: %v", err))
		return result, err
	}

	// Persist any per-record errors into sync_details before completing
	s.persistSyncResult(syncStatus, result)

	// Mark sync as completed
	syncStatus.MarkCompleted()
	if err := s.syncStatusRepo.Update(ctx, syncStatus); err != nil {
		log.Printf("Failed to update sync status: %v", err)
	}

	// Create post-sync snapshots for rollback capability
	s.createPostSyncSnapshots(ctx, syncStatus.ID, "")

	return result, nil
}

// SyncOrgUnits performs synchronization of organizational units only.
func (s *WorkspaceSyncService) SyncOrgUnits(ctx context.Context, options *SyncOptions) (*WorkspaceSyncResult, error) {
	if !s.IsConfigured() {
		return nil, ErrWorkspaceNotConfigured
	}
	if options == nil {
		options = &SyncOptions{SyncType: models.SyncTypeOrgUnitsOnly}
	}
	options.SyncType = models.SyncTypeOrgUnitsOnly

	// Create sync status record
	syncStatus := &models.WorkspaceSyncStatus{
		SyncType:    options.SyncType,
		Status:      models.SyncStatusRunning,
		TriggerUser: options.TriggerUser,
		SyncDetails: s.createSyncDetails(options),
	}

	if err := s.syncStatusRepo.Create(ctx, syncStatus); err != nil {
		return nil, fmt.Errorf("creating sync status: %w", err)
	}
	defer s.finalizeSyncOnExit(syncStatus)

	result := &WorkspaceSyncResult{
		SyncStatus:        syncStatus,
		ErrorsEncountered: make([]string, 0),
		MembersByGroup:    make(map[string]int),
	}

	// Sync org units only
	if err := s.syncOrgUnits(ctx, syncStatus, result); err != nil {
		s.markSyncFailed(ctx, syncStatus, fmt.Sprintf("org units sync failed: %v", err))
		return result, err
	}

	// Persist any per-record errors into sync_details before completing
	s.persistSyncResult(syncStatus, result)

	// Mark sync as completed
	syncStatus.MarkCompleted()
	if err := s.syncStatusRepo.Update(ctx, syncStatus); err != nil {
		log.Printf("Failed to update sync status: %v", err)
	}

	// Create post-sync snapshots for rollback capability
	s.createPostSyncSnapshots(ctx, syncStatus.ID, "")

	return result, nil
}

// GetActiveSyncs returns all currently active synchronization operations.
func (s *WorkspaceSyncService) GetActiveSyncs(ctx context.Context) ([]*models.WorkspaceSyncStatus, error) {
	return s.syncStatusRepo.GetActive(ctx)
}

// GetSyncHistory returns the history of synchronization operations.
func (s *WorkspaceSyncService) GetSyncHistory(ctx context.Context, page, perPage int) ([]*models.WorkspaceSyncStatus, int64, error) {
	return s.syncStatusRepo.List(ctx, page, perPage)
}

// GetLatestSyncByType returns the most recent sync of a specific type.
func (s *WorkspaceSyncService) GetLatestSyncByType(ctx context.Context, syncType models.WorkspaceSyncType) (*models.WorkspaceSyncStatus, error) {
	return s.syncStatusRepo.GetLatestByType(ctx, syncType)
}

// syncOrgUnits synchronizes organizational units from Google Workspace.
func (s *WorkspaceSyncService) syncOrgUnits(ctx context.Context, syncStatus *models.WorkspaceSyncStatus, result *WorkspaceSyncResult) error {
	log.Println("Starting organizational units synchronization...")

	// Fetch org units from Google Workspace
	adminOrgUnits, err := s.workspaceClient.ListOrgUnits(ctx)
	if err != nil {
		return fmt.Errorf("fetching org units from Google: %w", err)
	}

	syncStatus.TotalRecords += len(adminOrgUnits)
	if err := s.syncStatusRepo.Update(ctx, syncStatus); err != nil {
		log.Printf("Failed to update sync status: %v", err)
	}

	// Convert and store org units
	var orgUnits []*models.WorkspaceOrgUnit
	for _, adminOrgUnit := range adminOrgUnits {
		orgUnit := s.convertAdminOrgUnitToModel(adminOrgUnit)
		orgUnits = append(orgUnits, orgUnit)

		result.OrgUnitNames = append(result.OrgUnitNames, orgUnit.Name)
		syncStatus.ProcessedRecords++
		result.OrgUnitsProcessed++
	}

	// Upsert org units individually (create new, update existing)
	for _, orgUnit := range orgUnits {
		existing, err := s.orgUnitRepo.GetByGoogleOrgUnitID(ctx, orgUnit.GoogleOrgUnitID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				if err := s.orgUnitRepo.Create(ctx, orgUnit); err != nil {
					errMsg := fmt.Sprintf("creating org unit %s: %v", orgUnit.Name, err)
					result.ErrorsEncountered = append(result.ErrorsEncountered, errMsg)
					syncStatus.FailedRecords++
				} else {
					result.Changes = append(result.Changes, SyncChange{Action: "added", Resource: "org_unit", Name: orgUnit.Name})
				}
			} else {
				errMsg := fmt.Sprintf("checking existing org unit %s: %v", orgUnit.Name, err)
				result.ErrorsEncountered = append(result.ErrorsEncountered, errMsg)
				syncStatus.FailedRecords++
			}
		} else {
			existing.Name = orgUnit.Name
			existing.OrgUnitPath = orgUnit.OrgUnitPath
			existing.ParentOrgUnitID = orgUnit.ParentOrgUnitID
			existing.IsActive = orgUnit.IsActive
			existing.LastSyncedAt = orgUnit.LastSyncedAt

			if err := s.orgUnitRepo.Update(ctx, existing); err != nil {
				errMsg := fmt.Sprintf("updating org unit %s: %v", orgUnit.Name, err)
				result.ErrorsEncountered = append(result.ErrorsEncountered, errMsg)
				syncStatus.FailedRecords++
			}
		}
	}

	if err := s.syncStatusRepo.Update(ctx, syncStatus); err != nil {
		log.Printf("Failed to update sync status: %v", err)
	}

	log.Printf("Synchronized %d organizational units", result.OrgUnitsProcessed)
	return nil
}

// syncGroups synchronizes groups from Google Workspace.
func (s *WorkspaceSyncService) syncGroups(ctx context.Context, syncStatus *models.WorkspaceSyncStatus, result *WorkspaceSyncResult) error {
	log.Println("Starting groups synchronization...")

	// Fetch groups from Google Workspace
	adminGroups, err := s.workspaceClient.ListGroups(ctx)
	if err != nil {
		return fmt.Errorf("fetching groups from Google: %w", err)
	}

	syncStatus.TotalRecords += len(adminGroups)
	if err := s.syncStatusRepo.Update(ctx, syncStatus); err != nil {
		log.Printf("Failed to update sync status: %v", err)
	}

	// Convert and store groups
	var groups []*models.WorkspaceGroup
	for _, adminGroup := range adminGroups {
		group := s.convertAdminGroupToModel(adminGroup)
		groups = append(groups, group)

		result.GroupNames = append(result.GroupNames, group.Name)
		syncStatus.ProcessedRecords++
		result.GroupsProcessed++
	}

	// Upsert groups individually (create new, update existing)
	for _, group := range groups {
		existing, err := s.groupRepo.GetByGoogleGroupID(ctx, group.GoogleGroupID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				if err := s.groupRepo.Create(ctx, group); err != nil {
					errMsg := fmt.Sprintf("creating group %s: %v", group.Name, err)
					result.ErrorsEncountered = append(result.ErrorsEncountered, errMsg)
					syncStatus.FailedRecords++
				} else {
					result.Changes = append(result.Changes, SyncChange{Action: "added", Resource: "group", Name: group.Name})
				}
			} else {
				errMsg := fmt.Sprintf("checking existing group %s: %v", group.Name, err)
				result.ErrorsEncountered = append(result.ErrorsEncountered, errMsg)
				syncStatus.FailedRecords++
			}
		} else {
			existing.Name = group.Name
			existing.Description = group.Description
			existing.DirectMembersCount = group.DirectMembersCount
			existing.GroupType = group.GroupType
			existing.IsActive = group.IsActive
			existing.LastSyncedAt = group.LastSyncedAt

			if err := s.groupRepo.Update(ctx, existing); err != nil {
				errMsg := fmt.Sprintf("updating group %s: %v", group.Name, err)
				result.ErrorsEncountered = append(result.ErrorsEncountered, errMsg)
				syncStatus.FailedRecords++
			}
		}
	}

	if err := s.syncStatusRepo.Update(ctx, syncStatus); err != nil {
		log.Printf("Failed to update sync status: %v", err)
	}

	log.Printf("Synchronized %d groups", result.GroupsProcessed)
	return nil
}

// syncGroupMemberships synchronizes group memberships from Google Workspace.
// Uses a reconcile approach (add missing, remove stale, update changed) instead of
// delete-then-recreate to avoid a race window where admin access checks fail.
func (s *WorkspaceSyncService) syncGroupMemberships(ctx context.Context, syncStatus *models.WorkspaceSyncStatus, result *WorkspaceSyncResult) error {
	log.Println("Starting group memberships synchronization...")

	// Get all groups from our database
	groups, _, err := s.groupRepo.List(ctx, &repositories.WorkspaceGroupFilter{IsActive: workspaceBoolPtr(true)}, 0, 0)
	if err != nil {
		return fmt.Errorf("fetching groups from database: %w", err)
	}

	for _, group := range groups {
		// Fetch members from Google Workspace
		adminMembers, err := s.workspaceClient.ListGroupMembers(ctx, group.Email)
		if err != nil {
			errMsg := fmt.Sprintf("fetching members for group %s: %v", group.Name, err)
			result.ErrorsEncountered = append(result.ErrorsEncountered, errMsg)
			syncStatus.FailedRecords++
			continue
		}

		// Include member count in total so processed never exceeds total
		syncStatus.TotalRecords += len(adminMembers)

		// Fetch existing memberships from DB for this group
		existingMembers, err := s.groupMemberRepo.ListByGroup(ctx, group.ID)
		if err != nil {
			errMsg := fmt.Sprintf("fetching existing members for group %s: %v", group.Name, err)
			result.ErrorsEncountered = append(result.ErrorsEncountered, errMsg)
			syncStatus.FailedRecords++
			continue
		}

		// Build a map of existing DB memberships keyed by userID
		existingByUser := make(map[string]*models.WorkspaceGroupMember, len(existingMembers))
		for _, m := range existingMembers {
			existingByUser[m.UserID] = m
		}

		// Build desired membership set from Google
		desiredUserIDs := make(map[string]string) // userID → role
		var toCreate []*models.WorkspaceGroupMember
		for _, adminMember := range adminMembers {
			user, err := s.userRepo.GetByEmail(ctx, adminMember.Email)
			if err != nil {
				if err == gorm.ErrRecordNotFound {
					log.Printf("User %s not found in system, skipping group membership", adminMember.Email)
					continue
				}
				errMsg := fmt.Sprintf("finding user %s for group %s: %v", adminMember.Email, group.Name, err)
				result.ErrorsEncountered = append(result.ErrorsEncountered, errMsg)
				syncStatus.FailedRecords++
				continue
			}

			desiredUserIDs[user.ID] = adminMember.Role

			if existing, ok := existingByUser[user.ID]; ok {
				// Member exists — update role if changed
				if existing.MemberType != adminMember.Role {
					oldRole := existing.MemberType
					existing.MemberType = adminMember.Role
					existing.SyncedAt = time.Now()
					if err := s.groupMemberRepo.Update(ctx, existing); err != nil {
						errMsg := fmt.Sprintf("updating member %s in group %s: %v", adminMember.Email, group.Name, err)
						result.ErrorsEncountered = append(result.ErrorsEncountered, errMsg)
						syncStatus.FailedRecords++
					} else {
						result.Changes = append(result.Changes, SyncChange{
							Action: "updated", Resource: "member", Group: group.Name,
							Name: adminMember.Email, Detail: fmt.Sprintf("role %s → %s", oldRole, adminMember.Role),
						})
					}
				}
			} else {
				// New member — stage for creation
				toCreate = append(toCreate, &models.WorkspaceGroupMember{
					GroupID:    group.ID,
					UserID:     user.ID,
					MemberType: adminMember.Role,
					JoinedAt:   time.Now(),
				})
				result.Changes = append(result.Changes, SyncChange{
					Action: "added", Resource: "member", Group: group.Name,
					Name: adminMember.Email, Detail: adminMember.Role,
				})
			}
		}

		// Create new memberships
		if len(toCreate) > 0 {
			if err := s.groupMemberRepo.BulkCreate(ctx, toCreate); err != nil {
				errMsg := fmt.Sprintf("creating memberships for group %s: %v", group.Name, err)
				result.ErrorsEncountered = append(result.ErrorsEncountered, errMsg)
				syncStatus.FailedRecords++
			}
		}

		// Remove memberships that no longer exist in Google
		var staleIDs []string
		for _, m := range existingMembers {
			if _, ok := desiredUserIDs[m.UserID]; !ok {
				staleIDs = append(staleIDs, m.ID)
				email := m.UserID // fallback to ID
				if user, err := s.userRepo.GetByID(ctx, m.UserID); err == nil {
					email = user.Email
				}
				result.Changes = append(result.Changes, SyncChange{
					Action: "removed", Resource: "member", Group: group.Name, Name: email,
				})
			}
		}
		if len(staleIDs) > 0 {
			if err := s.groupMemberRepo.BulkDelete(ctx, staleIDs); err != nil {
				errMsg := fmt.Sprintf("removing stale memberships for group %s: %v", group.Name, err)
				result.ErrorsEncountered = append(result.ErrorsEncountered, errMsg)
				syncStatus.FailedRecords++
			}
		}

		// Update group member count
		finalCount := len(existingMembers) + len(toCreate) - len(staleIDs)
		group.DirectMembersCount = finalCount
		group.LastSyncedAt = workspaceTimePtr(time.Now())
		if err := s.groupRepo.Update(ctx, group); err != nil {
			log.Printf("Failed to update group member count for %s: %v", group.Name, err)
		}

		syncStatus.ProcessedRecords += finalCount
		result.UsersProcessed += finalCount
		if result.MembersByGroup != nil {
			result.MembersByGroup[group.Name] = finalCount
		}
	}

	if err := s.syncStatusRepo.Update(ctx, syncStatus); err != nil {
		log.Printf("Failed to update sync status: %v", err)
	}

	log.Printf("Synchronized memberships for %d groups", len(groups))
	return nil
}

// convertAdminGroupToModel converts a Google Admin API Group to our model.
func (s *WorkspaceSyncService) convertAdminGroupToModel(adminGroup *admin.Group) *models.WorkspaceGroup {
	now := time.Now()
	return &models.WorkspaceGroup{
		GoogleGroupID:      adminGroup.Id,
		Email:              adminGroup.Email,
		Name:               adminGroup.Name,
		Description:        adminGroup.Description,
		DirectMembersCount: int(adminGroup.DirectMembersCount),
		GroupType:          "user", // Default type, could be enhanced
		IsActive:           true,
		LastSyncedAt:       &now,
	}
}

// convertAdminOrgUnitToModel converts a Google Admin API OrgUnit to our model.
func (s *WorkspaceSyncService) convertAdminOrgUnitToModel(adminOrgUnit *admin.OrgUnit) *models.WorkspaceOrgUnit {
	now := time.Now()
	return &models.WorkspaceOrgUnit{
		GoogleOrgUnitID: adminOrgUnit.OrgUnitId,
		Name:            adminOrgUnit.Name,
		OrgUnitPath:     adminOrgUnit.OrgUnitPath,
		ParentOrgUnitID: s.getParentOrgUnitID(adminOrgUnit.ParentOrgUnitPath),
		IsActive:        true,
		LastSyncedAt:    &now,
	}
}

// getParentOrgUnitID determines the parent org unit ID from the parent path.
// This is a simplified implementation - in production you'd want more robust logic.
func (s *WorkspaceSyncService) getParentOrgUnitID(parentPath string) *string {
	if parentPath == "" || parentPath == "/" {
		return nil
	}
	// In a real implementation, you'd look up the parent by path
	// For now, return nil to indicate root-level org units
	return nil
}

// createSyncDetails creates JSON metadata for the sync operation.
func (s *WorkspaceSyncService) createSyncDetails(options *SyncOptions) string {
	details := map[string]interface{}{
		"sync_type":     options.SyncType,
		"force_refresh": options.ForceRefresh,
		"timestamp":     time.Now().Format(time.RFC3339),
	}

	if options.TriggerUser != nil {
		details["trigger_user"] = *options.TriggerUser
	}

	data, err := json.Marshal(details)
	if err != nil {
		return "{}"
	}
	return string(data)
}

// markSyncFailed marks a sync as failed with an error message.
func (s *WorkspaceSyncService) markSyncFailed(ctx context.Context, syncStatus *models.WorkspaceSyncStatus, errorMessage string) {
	syncStatus.MarkFailed(errorMessage)
	if err := s.syncStatusRepo.Update(ctx, syncStatus); err != nil {
		log.Printf("Failed to mark sync as failed: %v", err)
	}
}

// finalizeSyncOnExit ensures a sync record is not left in "running" state if the
// function exits unexpectedly (panic, context cancellation, etc.). Uses
// context.Background() so the DB write succeeds even when the request context is done.
func (s *WorkspaceSyncService) finalizeSyncOnExit(syncStatus *models.WorkspaceSyncStatus) {
	if syncStatus.Status != models.SyncStatusRunning {
		return
	}
	syncStatus.MarkFailed("sync interrupted unexpectedly")
	if err := s.syncStatusRepo.Update(context.Background(), syncStatus); err != nil {
		log.Printf("Failed to finalize interrupted sync: %v", err)
	}
}

// CleanupStaleSyncs marks any running/pending sync records as failed.
// Should be called on startup before launching new syncs.
func (s *WorkspaceSyncService) CleanupStaleSyncs(ctx context.Context) {
	count, err := s.syncStatusRepo.MarkStaleAsFailed(ctx, "interrupted by server restart")
	if err != nil {
		log.Printf("Failed to cleanup stale sync records: %v", err)
		return
	}
	if count > 0 {
		log.Printf("Cleaned up %d stale sync records from previous run", count)
	}
}

// persistSyncResult merges the sync result summary and any errors into sync_details
// so the full outcome is available when viewing sync history.
func (s *WorkspaceSyncService) persistSyncResult(syncStatus *models.WorkspaceSyncStatus, result *WorkspaceSyncResult) {
	var details map[string]interface{}
	if err := json.Unmarshal([]byte(syncStatus.SyncDetails), &details); err != nil {
		details = make(map[string]interface{})
	}

	summary := map[string]interface{}{
		"groups_synced":    result.GroupsProcessed,
		"members_synced":   result.UsersProcessed,
		"org_units_synced": result.OrgUnitsProcessed,
	}
	if len(result.GroupNames) > 0 {
		summary["groups"] = result.GroupNames
	}
	if len(result.MembersByGroup) > 0 {
		summary["members_by_group"] = result.MembersByGroup
	}
	if len(result.OrgUnitNames) > 0 {
		summary["org_units"] = result.OrgUnitNames
	}
	if result.IsDeltaSync {
		summary["is_delta_sync"] = true
		summary["changes_detected"] = result.ChangesDetected
		summary["efficiency_gained"] = result.EfficiencyGained
	}
	details["summary"] = summary

	if len(result.Changes) > 0 {
		details["changes"] = result.Changes
	}

	if len(result.ErrorsEncountered) > 0 {
		details["errors"] = result.ErrorsEncountered
	}

	data, err := json.Marshal(details)
	if err != nil {
		log.Printf("Failed to marshal sync details: %v", err)
		return
	}
	syncStatus.SyncDetails = string(data)
}

// Helper functions for creating pointers (prefixed to avoid conflicts)
func workspaceBoolPtr(b bool) *bool {
	return &b
}

func workspaceTimePtr(t time.Time) *time.Time {
	return &t
}

// PerformDeltaSync performs intelligent delta synchronization that automatically
// determines whether to use incremental or full sync based on resource state.
func (s *WorkspaceSyncService) PerformDeltaSync(ctx context.Context, options *SyncOptions) (*WorkspaceSyncResult, error) {
	if !s.IsConfigured() {
		return nil, ErrWorkspaceNotConfigured
	}
	if options == nil {
		options = &SyncOptions{SyncType: models.SyncTypeDeltaSync}
	}
	options.SyncType = models.SyncTypeDeltaSync

	// Create sync status record
	syncStatus := &models.WorkspaceSyncStatus{
		SyncType:    options.SyncType,
		Status:      models.SyncStatusRunning,
		TriggerUser: options.TriggerUser,
		SyncDetails: s.createSyncDetails(options),
	}

	if err := s.syncStatusRepo.Create(ctx, syncStatus); err != nil {
		return nil, fmt.Errorf("creating sync status: %w", err)
	}
	defer s.finalizeSyncOnExit(syncStatus)

	result := &WorkspaceSyncResult{
		SyncStatus:        syncStatus,
		ErrorsEncountered: make([]string, 0),
		MembersByGroup:    make(map[string]int),
		IsDeltaSync:       true,
	}

	// Initialize delta states if needed
	if err := s.initializeDeltaStates(ctx); err != nil {
		log.Printf("Failed to initialize delta states: %v", err)
	}

	// Determine which resources need syncing and whether to use delta or full sync
	syncPlan, err := s.createDeltaSyncPlan(ctx, options)
	if err != nil {
		s.markSyncFailed(ctx, syncStatus, fmt.Sprintf("creating sync plan failed: %v", err))
		return result, err
	}

	log.Printf("Delta sync plan created: %d resource types to sync", len(syncPlan))

	// Execute sync plan
	for resourceType, plan := range syncPlan {
		if plan.RequiresFullSync {
			log.Printf("Performing full sync for %s: %s", resourceType, plan.Reason)
			result.FallbackReason = plan.Reason

			// Perform full sync for this resource type
			if err := s.performFullSyncForResourceType(ctx, syncStatus, result, resourceType); err != nil {
				errMsg := fmt.Sprintf("full sync failed for %s: %v", resourceType, err)
				result.ErrorsEncountered = append(result.ErrorsEncountered, errMsg)
				continue
			}
		} else {
			log.Printf("Performing delta sync for %s", resourceType)

			// Perform delta sync for this resource type
			if err := s.performDeltaSyncForResourceType(ctx, syncStatus, result, resourceType, plan.DeltaState); err != nil {
				errMsg := fmt.Sprintf("delta sync failed for %s: %v", resourceType, err)
				result.ErrorsEncountered = append(result.ErrorsEncountered, errMsg)

				// Mark the resource type for full sync on next attempt
				plan.DeltaState.MarkSyncFailed(err.Error())
				if updateErr := s.deltaStateRepo.Update(ctx, plan.DeltaState); updateErr != nil {
					log.Printf("Failed to update delta state after failure: %v", updateErr)
				}
				continue
			}
		}
	}

	// Calculate overall efficiency
	result.EfficiencyGained = s.calculateOverallEfficiency(result)

	// Persist any per-record errors into sync_details before completing
	s.persistSyncResult(syncStatus, result)

	// Mark sync as completed
	syncStatus.MarkCompleted()
	if err := s.syncStatusRepo.Update(ctx, syncStatus); err != nil {
		log.Printf("Failed to update sync status: %v", err)
	}

	// Create post-sync snapshots for rollback capability with delta sync context
	s.createPostSyncSnapshots(ctx, syncStatus.ID, "delta_sync_completed")

	return result, nil
}

// DeltaSyncPlan represents the plan for syncing a specific resource type.
type DeltaSyncPlan struct {
	ResourceType     models.WorkspaceDeltaResourceType
	RequiresFullSync bool
	Reason           string                         // Reason for full sync requirement
	DeltaState       *models.WorkspaceDeltaState
}

// createDeltaSyncPlan analyzes the current state and creates a sync plan for each resource type.
func (s *WorkspaceSyncService) createDeltaSyncPlan(ctx context.Context, options *SyncOptions) (map[models.WorkspaceDeltaResourceType]*DeltaSyncPlan, error) {
	resourceTypes := []models.WorkspaceDeltaResourceType{
		models.DeltaResourceTypeGroups,
		models.DeltaResourceTypeOrgUnits,
		models.DeltaResourceTypeMembers,
	}

	syncPlan := make(map[models.WorkspaceDeltaResourceType]*DeltaSyncPlan)

	for _, resourceType := range resourceTypes {
		plan := &DeltaSyncPlan{ResourceType: resourceType}

		// Get or create delta state for this resource type
		deltaState, err := s.deltaStateRepo.GetByResourceType(ctx, resourceType)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				// Initialize new delta state
				deltaState, err = s.deltaStateRepo.InitializeResourceType(ctx, resourceType)
				if err != nil {
					return nil, fmt.Errorf("initializing delta state for %s: %w", resourceType, err)
				}
			} else {
				return nil, fmt.Errorf("getting delta state for %s: %w", resourceType, err)
			}
		}

		plan.DeltaState = deltaState

		// Determine if full sync is required
		if options.ForceFull {
			plan.RequiresFullSync = true
			plan.Reason = "forced full sync requested"
		} else if deltaState.RequiresFullSync() {
			plan.RequiresFullSync = true
			if deltaState.IsFullSyncRequired {
				plan.Reason = "initial sync or previous sync failures"
			} else {
				plan.Reason = "too many consecutive errors"
			}
		} else if deltaState.RequiresFullSyncDueToAge(30 * 24 * time.Hour) { // 30 days
			plan.RequiresFullSync = true
			plan.Reason = "last full sync too old"
		} else {
			// Check if sync token is still valid
			isValid, err := s.workspaceClient.ValidateSyncToken(deltaState.LastSyncToken)
			if err != nil || !isValid {
				plan.RequiresFullSync = true
				plan.Reason = "invalid or expired sync token"
			}
		}

		syncPlan[resourceType] = plan
	}

	return syncPlan, nil
}

// performDeltaSyncForResourceType performs delta synchronization for a specific resource type.
func (s *WorkspaceSyncService) performDeltaSyncForResourceType(ctx context.Context, syncStatus *models.WorkspaceSyncStatus, result *WorkspaceSyncResult, resourceType models.WorkspaceDeltaResourceType, deltaState *models.WorkspaceDeltaState) error {
	log.Printf("Starting delta sync for %s", resourceType)

	// Mark sync as started
	deltaState.MarkSyncStarted()
	if err := s.deltaStateRepo.Update(ctx, deltaState); err != nil {
		log.Printf("Failed to mark delta sync started: %v", err)
	}

	// Create metrics for this sync
	metrics := &models.WorkspaceDeltaSyncMetrics{
		SyncStatusID: syncStatus.ID,
		ResourceType: resourceType,
	}

	syncStartTime := time.Now()
	defer func() {
		metrics.TotalDuration = time.Since(syncStartTime)
		metrics.CalculateEfficiency()
		if err := s.deltaMetricsRepo.Create(ctx, metrics); err != nil {
			log.Printf("Failed to save delta sync metrics: %v", err)
		}
		result.DeltaMetrics = append(result.DeltaMetrics, metrics)
	}()

	// Prepare delta query options
	queryOptions := &google.DeltaQueryOptions{
		SyncToken:   deltaState.LastSyncToken,
		MaxResults:  1000, // Reasonable batch size
		Timeout:     30 * time.Second,
		IncludeBody: true,
	}

	// Perform delta query based on resource type
	var deltaResult *google.DeltaSyncResult
	var err error

	queryStartTime := time.Now()
	switch resourceType {
	case models.DeltaResourceTypeGroups:
		deltaResult, err = s.workspaceClient.ListGroupsDelta(ctx, queryOptions)
	case models.DeltaResourceTypeOrgUnits:
		deltaResult, err = s.workspaceClient.ListOrgUnitsDelta(ctx, queryOptions)
	case models.DeltaResourceTypeMembers:
		// Get all active group emails first
		groups, _, groupErr := s.groupRepo.List(ctx, &repositories.WorkspaceGroupFilter{IsActive: workspaceBoolPtr(true)}, 0, 0)
		if groupErr != nil {
			return fmt.Errorf("getting groups for membership sync: %w", groupErr)
		}
		var groupEmails []string
		for _, group := range groups {
			groupEmails = append(groupEmails, group.Email)
		}
		deltaResult, err = s.workspaceClient.ListGroupMembershipsDelta(ctx, groupEmails, queryOptions)
	default:
		return fmt.Errorf("unsupported resource type for delta sync: %s", resourceType)
	}

	metrics.DeltaQueryDuration = time.Since(queryStartTime)

	if err != nil {
		return fmt.Errorf("delta query failed: %w", err)
	}

	log.Printf("Delta query completed for %s: %d changes detected", resourceType, deltaResult.TotalChanges)
	metrics.ChangesDetected = deltaResult.TotalChanges
	result.ChangesDetected += deltaResult.TotalChanges

	// Process detected changes
	processingStartTime := time.Now()
	if err := s.processDeltaChanges(ctx, syncStatus, resourceType, deltaResult.Changes, metrics); err != nil {
		return fmt.Errorf("processing delta changes failed: %w", err)
	}
	metrics.ProcessingDuration = time.Since(processingStartTime)

	// Update delta state with successful sync
	deltaState.MarkSyncCompleted(deltaResult.NextSyncToken, false)
	if err := s.deltaStateRepo.Update(ctx, deltaState); err != nil {
		log.Printf("Failed to update delta state after successful sync: %v", err)
	}

	// Update sync status counters
	syncStatus.ProcessedRecords += deltaResult.TotalChanges
	if err := s.syncStatusRepo.Update(ctx, syncStatus); err != nil {
		log.Printf("Failed to update sync status: %v", err)
	}

	log.Printf("Delta sync completed for %s: %d changes processed", resourceType, deltaResult.TotalChanges)
	return nil
}

// processDeltaChanges processes individual changes detected during delta sync.
func (s *WorkspaceSyncService) processDeltaChanges(ctx context.Context, syncStatus *models.WorkspaceSyncStatus, resourceType models.WorkspaceDeltaResourceType, changes []google.DeltaChange, metrics *models.WorkspaceDeltaSyncMetrics) error {
	if len(changes) == 0 {
		return nil
	}

	// Convert Google delta changes to our model and record them
	var deltaChanges []*models.WorkspaceDeltaChange
	for _, change := range changes {
		deltaChange := &models.WorkspaceDeltaChange{
			SyncStatusID: syncStatus.ID,
			ResourceType: resourceType,
			ResourceID:   change.ResourceID,
			ChangeType:   s.mapGoogleChangeType(change.ChangeType),
			ChangeData:   string(change.ChangeData),
			DetectedAt:   change.Timestamp,
		}
		deltaChanges = append(deltaChanges, deltaChange)
	}

	// Bulk create change records
	if err := s.deltaChangeRepo.BulkCreate(ctx, deltaChanges); err != nil {
		return fmt.Errorf("recording delta changes: %w", err)
	}

	// Process each change
	for i, change := range changes {
		deltaChange := deltaChanges[i]

		if err := s.processSingleDeltaChange(ctx, resourceType, change, deltaChange, metrics); err != nil {
			deltaChange.MarkFailed(err.Error())
			metrics.ChangesFailed++
			log.Printf("Failed to process delta change %s: %v", change.ResourceID, err)
		} else {
			deltaChange.MarkProcessed()
			s.updateMetricsForProcessedChange(change, metrics)
		}

		// Update the change record
		if err := s.deltaChangeRepo.Update(ctx, deltaChange); err != nil {
			log.Printf("Failed to update delta change record: %v", err)
		}
	}

	return nil
}

// processSingleDeltaChange processes a single detected change.
func (s *WorkspaceSyncService) processSingleDeltaChange(ctx context.Context, resourceType models.WorkspaceDeltaResourceType, change google.DeltaChange, deltaChange *models.WorkspaceDeltaChange, metrics *models.WorkspaceDeltaSyncMetrics) error {
	switch resourceType {
	case models.DeltaResourceTypeGroups:
		return s.processGroupDeltaChange(ctx, change)
	case models.DeltaResourceTypeOrgUnits:
		return s.processOrgUnitDeltaChange(ctx, change)
	case models.DeltaResourceTypeMembers:
		return s.processMembershipDeltaChange(ctx, change)
	default:
		return fmt.Errorf("unsupported resource type: %s", resourceType)
	}
}

// processGroupDeltaChange processes a single group change.
func (s *WorkspaceSyncService) processGroupDeltaChange(ctx context.Context, change google.DeltaChange) error {
	switch change.ChangeType {
	case "created", "updated":
		// Extract group from change data
		group, ok := change.Resource.(*admin.Group)
		if !ok {
			return fmt.Errorf("invalid group data in change")
		}

		// Convert to our model
		workspaceGroup := s.convertAdminGroupToModel(group)

		// Check if group already exists
		existing, err := s.groupRepo.GetByGoogleGroupID(ctx, workspaceGroup.GoogleGroupID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				// Create new group
				return s.groupRepo.Create(ctx, workspaceGroup)
			}
			return fmt.Errorf("checking existing group: %w", err)
		}

		// Update existing group
		existing.Name = workspaceGroup.Name
		existing.Description = workspaceGroup.Description
		existing.DirectMembersCount = workspaceGroup.DirectMembersCount
		existing.GroupType = workspaceGroup.GroupType
		existing.IsActive = workspaceGroup.IsActive
		existing.LastSyncedAt = workspaceGroup.LastSyncedAt

		return s.groupRepo.Update(ctx, existing)

	case "deleted":
		// Mark group as inactive
		existing, err := s.groupRepo.GetByGoogleGroupID(ctx, change.ResourceID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil // Already doesn't exist
			}
			return fmt.Errorf("finding group for deletion: %w", err)
		}

		existing.IsActive = false
		now := time.Now()
		existing.LastSyncedAt = &now
		return s.groupRepo.Update(ctx, existing)

	default:
		return fmt.Errorf("unsupported change type: %s", change.ChangeType)
	}
}

// processOrgUnitDeltaChange processes a single organizational unit change.
func (s *WorkspaceSyncService) processOrgUnitDeltaChange(ctx context.Context, change google.DeltaChange) error {
	switch change.ChangeType {
	case "created", "updated", "moved":
		orgUnit, ok := change.Resource.(*admin.OrgUnit)
		if !ok {
			return fmt.Errorf("invalid org unit data in change")
		}

		workspaceOrgUnit := s.convertAdminOrgUnitToModel(orgUnit)

		existing, err := s.orgUnitRepo.GetByGoogleOrgUnitID(ctx, workspaceOrgUnit.GoogleOrgUnitID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return s.orgUnitRepo.Create(ctx, workspaceOrgUnit)
			}
			return fmt.Errorf("checking existing org unit: %w", err)
		}

		existing.Name = workspaceOrgUnit.Name
		existing.OrgUnitPath = workspaceOrgUnit.OrgUnitPath
		existing.ParentOrgUnitID = workspaceOrgUnit.ParentOrgUnitID
		existing.IsActive = workspaceOrgUnit.IsActive
		existing.LastSyncedAt = workspaceOrgUnit.LastSyncedAt

		return s.orgUnitRepo.Update(ctx, existing)

	case "deleted":
		existing, err := s.orgUnitRepo.GetByGoogleOrgUnitID(ctx, change.ResourceID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil
			}
			return fmt.Errorf("finding org unit for deletion: %w", err)
		}

		existing.IsActive = false
		now := time.Now()
		existing.LastSyncedAt = &now
		return s.orgUnitRepo.Update(ctx, existing)

	default:
		return fmt.Errorf("unsupported change type: %s", change.ChangeType)
	}
}

// processMembershipDeltaChange processes a single group membership change.
func (s *WorkspaceSyncService) processMembershipDeltaChange(ctx context.Context, change google.DeltaChange) error {
	// Parse the membership data from change
	var membershipData map[string]interface{}
	if err := json.Unmarshal(change.ChangeData, &membershipData); err != nil {
		return fmt.Errorf("parsing membership change data: %w", err)
	}

	groupKey, ok := membershipData["group_key"].(string)
	if !ok {
		return fmt.Errorf("missing group_key in membership change")
	}

	memberData, ok := membershipData["member"]
	if !ok {
		return fmt.Errorf("missing member data in membership change")
	}

	member, ok := memberData.(*admin.Member)
	if !ok {
		return fmt.Errorf("invalid member data in change")
	}

	// Find the group and user
	group, err := s.groupRepo.GetByEmail(ctx, groupKey)
	if err != nil {
		return fmt.Errorf("finding group %s: %w", groupKey, err)
	}

	user, err := s.userRepo.GetByEmail(ctx, member.Email)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			log.Printf("User %s not found in system, skipping membership change", member.Email)
			return nil // Skip if user not in our system
		}
		return fmt.Errorf("finding user %s: %w", member.Email, err)
	}

	switch change.ChangeType {
	case "created", "updated":
		// Create or update membership
		existing, err := s.groupMemberRepo.GetByGroupAndUser(ctx, group.ID, user.ID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				// Create new membership
				newMembership := &models.WorkspaceGroupMember{
					GroupID:    group.ID,
					UserID:     user.ID,
					MemberType: member.Role,
					JoinedAt:   time.Now(),
				}
				return s.groupMemberRepo.Create(ctx, newMembership)
			}
			return fmt.Errorf("checking existing membership: %w", err)
		}

		// Update existing membership
		existing.MemberType = member.Role
		existing.SyncedAt = time.Now()
		return s.groupMemberRepo.Update(ctx, existing)

	case "deleted":
		// Remove membership
		existing, err := s.groupMemberRepo.GetByGroupAndUser(ctx, group.ID, user.ID)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil // Already doesn't exist
			}
			return fmt.Errorf("finding membership for deletion: %w", err)
		}

		return s.groupMemberRepo.Delete(ctx, existing.ID)

	default:
		return fmt.Errorf("unsupported membership change type: %s", change.ChangeType)
	}
}

// performFullSyncForResourceType performs a full sync for a specific resource type as fallback.
func (s *WorkspaceSyncService) performFullSyncForResourceType(ctx context.Context, syncStatus *models.WorkspaceSyncStatus, result *WorkspaceSyncResult, resourceType models.WorkspaceDeltaResourceType) error {
	// Reset delta state to trigger full sync
	if err := s.deltaStateRepo.ResetSyncToken(ctx, resourceType); err != nil {
		log.Printf("Failed to reset sync token for %s: %v", resourceType, err)
	}

	// Perform the appropriate full sync based on resource type
	switch resourceType {
	case models.DeltaResourceTypeGroups:
		return s.syncGroups(ctx, syncStatus, result)
	case models.DeltaResourceTypeOrgUnits:
		return s.syncOrgUnits(ctx, syncStatus, result)
	case models.DeltaResourceTypeMembers:
		return s.syncGroupMemberships(ctx, syncStatus, result)
	default:
		return fmt.Errorf("unsupported resource type for full sync: %s", resourceType)
	}
}

// Helper functions for delta sync

// initializeDeltaStates ensures all resource types have delta state records.
func (s *WorkspaceSyncService) initializeDeltaStates(ctx context.Context) error {
	resourceTypes := []models.WorkspaceDeltaResourceType{
		models.DeltaResourceTypeGroups,
		models.DeltaResourceTypeOrgUnits,
		models.DeltaResourceTypeMembers,
	}

	for _, resourceType := range resourceTypes {
		if _, err := s.deltaStateRepo.InitializeResourceType(ctx, resourceType); err != nil {
			log.Printf("Failed to initialize delta state for %s: %v", resourceType, err)
		}
	}

	return nil
}

// mapGoogleChangeType maps Google API change types to our internal types.
func (s *WorkspaceSyncService) mapGoogleChangeType(googleChangeType string) models.WorkspaceDeltaChangeType {
	switch strings.ToLower(googleChangeType) {
	case "created":
		return models.DeltaChangeTypeCreated
	case "updated":
		return models.DeltaChangeTypeUpdated
	case "deleted":
		return models.DeltaChangeTypeDeleted
	case "moved":
		return models.DeltaChangeTypeMoved
	default:
		return models.DeltaChangeTypeUpdated // Default fallback
	}
}

// updateMetricsForProcessedChange updates metrics counters based on processed change type.
func (s *WorkspaceSyncService) updateMetricsForProcessedChange(change google.DeltaChange, metrics *models.WorkspaceDeltaSyncMetrics) {
	switch change.ChangeType {
	case "created":
		metrics.ChangesCreated++
	case "updated":
		metrics.ChangesUpdated++
	case "deleted":
		metrics.ChangesDeleted++
	default:
		metrics.ChangesUpdated++
	}
}

// calculateOverallEfficiency calculates the overall efficiency gained from delta sync.
func (s *WorkspaceSyncService) calculateOverallEfficiency(result *WorkspaceSyncResult) float64 {
	if !result.IsDeltaSync || len(result.DeltaMetrics) == 0 {
		return 0.0
	}

	totalEfficiency := 0.0
	validMetrics := 0

	for _, metrics := range result.DeltaMetrics {
		if metrics.PercentageSaved >= 0 {
			totalEfficiency += metrics.PercentageSaved
			validMetrics++
		}
	}

	if validMetrics == 0 {
		return 0.0
	}

	return totalEfficiency / float64(validMetrics)
}

// GetDeltaSyncStatus returns the current status of delta synchronization for all resource types.
func (s *WorkspaceSyncService) GetDeltaSyncStatus(ctx context.Context) (map[models.WorkspaceDeltaResourceType]*models.WorkspaceDeltaState, error) {
	resourceTypes := []models.WorkspaceDeltaResourceType{
		models.DeltaResourceTypeGroups,
		models.DeltaResourceTypeOrgUnits,
		models.DeltaResourceTypeMembers,
	}

	status := make(map[models.WorkspaceDeltaResourceType]*models.WorkspaceDeltaState)

	for _, resourceType := range resourceTypes {
		deltaState, err := s.deltaStateRepo.GetByResourceType(ctx, resourceType)
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				// Initialize if not found
				deltaState, err = s.deltaStateRepo.InitializeResourceType(ctx, resourceType)
				if err != nil {
					return nil, fmt.Errorf("initializing delta state for %s: %w", resourceType, err)
				}
			} else {
				return nil, fmt.Errorf("getting delta state for %s: %w", resourceType, err)
			}
		}
		status[resourceType] = deltaState
	}

	return status, nil
}

// ResetDeltaSyncState resets the delta sync state for a specific resource type.
func (s *WorkspaceSyncService) ResetDeltaSyncState(ctx context.Context, resourceType models.WorkspaceDeltaResourceType) error {
	return s.deltaStateRepo.ResetSyncToken(ctx, resourceType)
}

// GetDeltaSyncMetrics returns recent delta sync metrics for analysis.
func (s *WorkspaceSyncService) GetDeltaSyncMetrics(ctx context.Context, resourceType models.WorkspaceDeltaResourceType, since time.Time) ([]*models.WorkspaceDeltaSyncMetrics, error) {
	return s.deltaMetricsRepo.GetMetricsByResourceType(ctx, resourceType, since)
}

// Rollback integration methods

// createPreSyncSnapshots creates snapshots before sync operations for rollback capability.
func (s *WorkspaceSyncService) createPreSyncSnapshots(ctx context.Context, syncStatusID string) {
	if s.rollbackService == nil {
		log.Printf("Rollback service not available, skipping pre-sync snapshots")
		return
	}

	resourceTypes := []models.WorkspaceDeltaResourceType{
		models.DeltaResourceTypeGroups,
		models.DeltaResourceTypeOrgUnits,
		models.DeltaResourceTypeMembers,
	}

	for _, resourceType := range resourceTypes {
		snapshotOptions := &SnapshotOptions{
			SnapshotType:        models.SnapshotTypePreSync,
			ResourceType:        resourceType,
			TriggerType:         models.SnapshotTriggerAutomatic,
			IsRollbackTarget:    true,
			RollbackRequirement: models.RollbackRequirementApproval,
			StateDescription:    fmt.Sprintf("Pre-sync snapshot for %s before sync operation", resourceType),
			ExpirationDuration:  7 * 24 * time.Hour, // Keep for 7 days
		}

		snapshot, err := s.rollbackService.CreateSnapshot(ctx, syncStatusID, snapshotOptions)
		if err != nil {
			log.Printf("Failed to create pre-sync snapshot for %s: %v", resourceType, err)
		} else {
			log.Printf("Created pre-sync snapshot %s for %s", snapshot.ID, resourceType)
		}
	}
}

// createPostSyncSnapshots creates snapshots after successful sync operations.
func (s *WorkspaceSyncService) createPostSyncSnapshots(ctx context.Context, syncStatusID string, deltaToken string) {
	if s.rollbackService == nil {
		return
	}

	resourceTypes := []models.WorkspaceDeltaResourceType{
		models.DeltaResourceTypeGroups,
		models.DeltaResourceTypeOrgUnits,
		models.DeltaResourceTypeMembers,
	}

	for _, resourceType := range resourceTypes {
		snapshotOptions := &SnapshotOptions{
			SnapshotType:        models.SnapshotTypePostSync,
			ResourceType:        resourceType,
			TriggerType:         models.SnapshotTriggerAutomatic,
			IsRollbackTarget:    true,
			RollbackRequirement: models.RollbackRequirementNone,
			StateDescription:    fmt.Sprintf("Post-sync snapshot for %s after successful sync operation", resourceType),
			DeltaToken:          deltaToken,
			ExpirationDuration:  30 * 24 * time.Hour, // Keep for 30 days
		}

		snapshot, err := s.rollbackService.CreateSnapshot(ctx, syncStatusID, snapshotOptions)
		if err != nil {
			log.Printf("Failed to create post-sync snapshot for %s: %v", resourceType, err)
		} else {
			log.Printf("Created post-sync snapshot %s for %s", snapshot.ID, resourceType)
		}
	}
}

// createConflictSnapshot creates a snapshot when conflicts are detected during sync.
func (s *WorkspaceSyncService) createConflictSnapshot(ctx context.Context, syncStatusID string, resourceType models.WorkspaceDeltaResourceType, conflictDescription string) {
	if s.rollbackService == nil {
		return
	}

	snapshotOptions := &SnapshotOptions{
		SnapshotType:        models.SnapshotTypeConflictState,
		ResourceType:        resourceType,
		TriggerType:         models.SnapshotTriggerConflict,
		IsRollbackTarget:    true,
		RollbackRequirement: models.RollbackRequirementApproval,
		StateDescription:    fmt.Sprintf("Conflict state snapshot for %s: %s", resourceType, conflictDescription),
		ExpirationDuration:  14 * 24 * time.Hour, // Keep for 14 days
	}

	snapshot, err := s.rollbackService.CreateSnapshot(ctx, syncStatusID, snapshotOptions)
	if err != nil {
		log.Printf("Failed to create conflict snapshot for %s: %v", resourceType, err)
	} else {
		log.Printf("Created conflict snapshot %s for %s", snapshot.ID, resourceType)
	}
}

// CreateManualSnapshot creates a manual snapshot for a specific resource type.
func (s *WorkspaceSyncService) CreateManualSnapshot(ctx context.Context, resourceType models.WorkspaceDeltaResourceType, description string) (*models.WorkspaceRollbackSnapshot, error) {
	if s.rollbackService == nil {
		return nil, fmt.Errorf("rollback service not available")
	}

	// Create a temporary sync status for the manual snapshot
	syncStatus := &models.WorkspaceSyncStatus{
		SyncType:    models.SyncTypeFullSync,
		Status:      models.SyncStatusCompleted,
		SyncDetails: s.createSyncDetails(&SyncOptions{SyncType: models.SyncTypeFullSync}),
	}

	if err := s.syncStatusRepo.Create(ctx, syncStatus); err != nil {
		return nil, fmt.Errorf("creating sync status for manual snapshot: %w", err)
	}

	snapshotOptions := &SnapshotOptions{
		SnapshotType:        models.SnapshotTypeManual,
		ResourceType:        resourceType,
		TriggerType:         models.SnapshotTriggerManual,
		IsRollbackTarget:    true,
		RollbackRequirement: models.RollbackRequirementApproval,
		StateDescription:    description,
		ExpirationDuration:  30 * 24 * time.Hour, // Keep for 30 days
	}

	return s.rollbackService.CreateSnapshot(ctx, syncStatus.ID, snapshotOptions)
}