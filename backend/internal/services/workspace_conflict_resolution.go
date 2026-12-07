package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// WorkspaceConflictResolutionService handles detection and resolution of workspace data conflicts.
type WorkspaceConflictResolutionService struct {
	conflictRepo     repositories.WorkspaceConflictRepository
	ruleRepo         repositories.WorkspaceConflictRuleRepository
	notificationRepo repositories.WorkspaceConflictNotificationRepository
	syncStatusRepo   repositories.WorkspaceSyncStatusRepository
	userRepo         repositories.UserRepository
	groupRepo        repositories.WorkspaceGroupRepository
	orgUnitRepo      repositories.WorkspaceOrgUnitRepository
}

// NewWorkspaceConflictResolutionService creates a new conflict resolution service.
func NewWorkspaceConflictResolutionService(
	conflictRepo repositories.WorkspaceConflictRepository,
	ruleRepo repositories.WorkspaceConflictRuleRepository,
	notificationRepo repositories.WorkspaceConflictNotificationRepository,
	syncStatusRepo repositories.WorkspaceSyncStatusRepository,
	userRepo repositories.UserRepository,
	groupRepo repositories.WorkspaceGroupRepository,
	orgUnitRepo repositories.WorkspaceOrgUnitRepository,
) *WorkspaceConflictResolutionService {
	return &WorkspaceConflictResolutionService{
		conflictRepo:     conflictRepo,
		ruleRepo:         ruleRepo,
		notificationRepo: notificationRepo,
		syncStatusRepo:   syncStatusRepo,
		userRepo:         userRepo,
		groupRepo:        groupRepo,
		orgUnitRepo:      orgUnitRepo,
	}
}

// ConflictDetectionOptions contains options for conflict detection.
type ConflictDetectionOptions struct {
	SyncStatusID     string
	ResourceType     models.WorkspaceDeltaResourceType
	CheckHierarchy   bool
	CheckDuplicates  bool
	CheckConstraints bool
	MaxConflicts     int // Limit number of conflicts to detect
}

// ConflictResolutionOptions contains options for conflict resolution.
type ConflictResolutionOptions struct {
	Strategy         models.WorkspaceConflictResolutionStrategy
	AutoResolve      bool
	UserID           *string // User performing manual resolution
	ResolutionData   map[string]interface{}
	NotifyOnFailure  bool
	MaxRetries       int
}

// ConflictResolutionResult contains the results of conflict resolution.
type ConflictResolutionResult struct {
	ConflictID       string                                    `json:"conflict_id"`
	ResolutionStatus models.WorkspaceConflictResolutionStatus  `json:"resolution_status"`
	Strategy         models.WorkspaceConflictResolutionStrategy `json:"strategy"`
	Success          bool                                      `json:"success"`
	ErrorMessage     string                                    `json:"error_message,omitempty"`
	AppliedRuleID    string                                    `json:"applied_rule_id,omitempty"`
	ResolutionTime   time.Duration                             `json:"resolution_time"`
}

// DetectConflicts detects conflicts in workspace data.
func (s *WorkspaceConflictResolutionService) DetectConflicts(ctx context.Context, options *ConflictDetectionOptions) ([]*models.WorkspaceConflict, error) {
	log.Printf("Starting conflict detection for resource type: %s", options.ResourceType)

	conflicts := []*models.WorkspaceConflict{}

	// Detect field-level conflicts
	fieldConflicts, err := s.detectFieldConflicts(ctx, options)
	if err != nil {
		log.Printf("Failed to detect field conflicts: %v", err)
	} else {
		conflicts = append(conflicts, fieldConflicts...)
	}

	// Detect hierarchy conflicts if requested
	if options.CheckHierarchy {
		hierarchyConflicts, err := s.detectHierarchyConflicts(ctx, options)
		if err != nil {
			log.Printf("Failed to detect hierarchy conflicts: %v", err)
		} else {
			conflicts = append(conflicts, hierarchyConflicts...)
		}
	}

	// Detect duplicates if requested
	if options.CheckDuplicates {
		duplicateConflicts, err := s.detectDuplicateConflicts(ctx, options)
		if err != nil {
			log.Printf("Failed to detect duplicate conflicts: %v", err)
		} else {
			conflicts = append(conflicts, duplicateConflicts...)
		}
	}

	// Detect constraint violations if requested
	if options.CheckConstraints {
		constraintConflicts, err := s.detectConstraintConflicts(ctx, options)
		if err != nil {
			log.Printf("Failed to detect constraint conflicts: %v", err)
		} else {
			conflicts = append(conflicts, constraintConflicts...)
		}
	}

	// Limit number of conflicts if specified
	if options.MaxConflicts > 0 && len(conflicts) > options.MaxConflicts {
		conflicts = conflicts[:options.MaxConflicts]
	}

	// Save detected conflicts
	if len(conflicts) > 0 {
		if err := s.conflictRepo.BulkCreate(ctx, conflicts); err != nil {
			return nil, fmt.Errorf("failed to save detected conflicts: %w", err)
		}
		log.Printf("Detected and saved %d conflicts", len(conflicts))

		// Create notifications for critical conflicts
		if err := s.createCriticalConflictNotifications(ctx, conflicts); err != nil {
			log.Printf("Failed to create critical conflict notifications: %v", err)
		}
	}

	return conflicts, nil
}

// ResolveConflicts resolves conflicts using automated strategies or manual resolution.
func (s *WorkspaceConflictResolutionService) ResolveConflicts(ctx context.Context, conflictIDs []string, options *ConflictResolutionOptions) ([]*ConflictResolutionResult, error) {
	log.Printf("Starting conflict resolution for %d conflicts", len(conflictIDs))

	var results []*ConflictResolutionResult

	for _, conflictID := range conflictIDs {
		result := &ConflictResolutionResult{
			ConflictID: conflictID,
		}

		startTime := time.Now()
		err := s.resolveSingleConflict(ctx, conflictID, options, result)
		result.ResolutionTime = time.Since(startTime)

		if err != nil {
			result.Success = false
			result.ErrorMessage = err.Error()
			log.Printf("Failed to resolve conflict %s: %v", conflictID, err)
		}

		results = append(results, result)
	}

	log.Printf("Completed conflict resolution: %d total, %d successful", len(results), s.countSuccessful(results))
	return results, nil
}

// ProcessAutomaticConflictResolution processes conflicts that can be automatically resolved.
func (s *WorkspaceConflictResolutionService) ProcessAutomaticConflictResolution(ctx context.Context) (*ConflictResolutionBatchResult, error) {
	log.Println("Starting automatic conflict resolution batch")

	// Get conflicts eligible for auto-resolution
	conflicts, err := s.conflictRepo.GetConflictsForAutoResolution(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get conflicts for auto-resolution: %w", err)
	}

	if len(conflicts) == 0 {
		log.Println("No conflicts found for automatic resolution")
		return &ConflictResolutionBatchResult{}, nil
	}

	log.Printf("Found %d conflicts for automatic resolution", len(conflicts))

	batchResult := &ConflictResolutionBatchResult{
		TotalConflicts: len(conflicts),
		StartTime:      time.Now(),
	}

	// Process each conflict
	for _, conflict := range conflicts {
		result := s.processConflictWithRules(ctx, conflict)
		batchResult.Results = append(batchResult.Results, result)

		if result.Success {
			batchResult.ResolvedConflicts++
		} else {
			batchResult.FailedConflicts++
		}
	}

	batchResult.EndTime = time.Now()
	batchResult.Duration = batchResult.EndTime.Sub(batchResult.StartTime)

	log.Printf("Automatic conflict resolution completed: %d resolved, %d failed, duration: %v",
		batchResult.ResolvedConflicts, batchResult.FailedConflicts, batchResult.Duration)

	return batchResult, nil
}

// RetryFailedConflicts retries conflicts that previously failed resolution.
func (s *WorkspaceConflictResolutionService) RetryFailedConflicts(ctx context.Context) (*ConflictResolutionBatchResult, error) {
	log.Println("Starting retry of failed conflicts")

	// Get conflicts ready for retry
	conflicts, err := s.conflictRepo.GetConflictsForRetry(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get conflicts for retry: %w", err)
	}

	if len(conflicts) == 0 {
		log.Println("No conflicts found for retry")
		return &ConflictResolutionBatchResult{}, nil
	}

	log.Printf("Found %d conflicts for retry", len(conflicts))

	batchResult := &ConflictResolutionBatchResult{
		TotalConflicts: len(conflicts),
		StartTime:      time.Now(),
	}

	// Process each conflict
	for _, conflict := range conflicts {
		conflict.RetryCount++
		result := s.processConflictWithRules(ctx, conflict)
		batchResult.Results = append(batchResult.Results, result)

		if result.Success {
			batchResult.ResolvedConflicts++
		} else {
			batchResult.FailedConflicts++

			// Escalate if retry limit reached
			if conflict.RetryCount >= 5 {
				s.escalateConflict(ctx, conflict, "maximum retry limit reached")
			}
		}
	}

	batchResult.EndTime = time.Now()
	batchResult.Duration = batchResult.EndTime.Sub(batchResult.StartTime)

	log.Printf("Conflict retry completed: %d resolved, %d failed, duration: %v",
		batchResult.ResolvedConflicts, batchResult.FailedConflicts, batchResult.Duration)

	return batchResult, nil
}

// EscalateConflict escalates a conflict for manual resolution.
func (s *WorkspaceConflictResolutionService) EscalateConflict(ctx context.Context, conflictID string, escalatedBy *string, reason string) error {
	conflict, err := s.conflictRepo.GetByID(ctx, conflictID)
	if err != nil {
		return fmt.Errorf("failed to get conflict: %w", err)
	}

	conflict.MarkEscalated(escalatedBy, reason)
	if err := s.conflictRepo.Update(ctx, conflict); err != nil {
		return fmt.Errorf("failed to update conflict: %w", err)
	}

	// Create escalation notification
	if err := s.createEscalationNotification(ctx, conflict); err != nil {
		log.Printf("Failed to create escalation notification: %v", err)
	}

	return nil
}

// GetConflictAnalytics returns analytics data about conflicts.
func (s *WorkspaceConflictResolutionService) GetConflictAnalytics(ctx context.Context, resourceType models.WorkspaceDeltaResourceType, since time.Time) (*ConflictAnalytics, error) {
	analytics := &ConflictAnalytics{}

	// Get resolution metrics
	metrics, err := s.conflictRepo.GetResolutionMetrics(ctx, since)
	if err != nil {
		return nil, fmt.Errorf("failed to get resolution metrics: %w", err)
	}
	analytics.ResolutionMetrics = metrics

	// Get conflict trends
	trends, err := s.conflictRepo.GetConflictTrends(ctx, resourceType, since)
	if err != nil {
		return nil, fmt.Errorf("failed to get conflict trends: %w", err)
	}
	analytics.Trends = trends

	// Get rule performance
	rules, err := s.ruleRepo.GetActiveRules(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get active rules: %w", err)
	}

	for _, rule := range rules {
		performance := &RulePerformance{
			RuleID:      rule.ID,
			RuleName:    rule.Name,
			SuccessRate: rule.GetSuccessRate(),
			ApplyCount:  rule.SuccessCount + rule.FailureCount,
		}
		analytics.RulePerformance = append(analytics.RulePerformance, performance)
	}

	return analytics, nil
}

// ConflictResolutionBatchResult contains results from batch conflict resolution.
type ConflictResolutionBatchResult struct {
	TotalConflicts    int                         `json:"total_conflicts"`
	ResolvedConflicts int                         `json:"resolved_conflicts"`
	FailedConflicts   int                         `json:"failed_conflicts"`
	Results           []*ConflictResolutionResult `json:"results"`
	StartTime         time.Time                   `json:"start_time"`
	EndTime           time.Time                   `json:"end_time"`
	Duration          time.Duration               `json:"duration"`
}

// ConflictAnalytics contains analytics data about conflicts and resolutions.
type ConflictAnalytics struct {
	ResolutionMetrics *repositories.ConflictResolutionMetrics `json:"resolution_metrics"`
	Trends            []*repositories.ConflictTrend           `json:"trends"`
	RulePerformance   []*RulePerformance                      `json:"rule_performance"`
}

// RulePerformance contains performance metrics for conflict resolution rules.
type RulePerformance struct {
	RuleID      string  `json:"rule_id"`
	RuleName    string  `json:"rule_name"`
	SuccessRate float64 `json:"success_rate"`
	ApplyCount  int     `json:"apply_count"`
}

// Private methods for conflict detection

// detectFieldConflicts detects conflicts in field values between different data sources.
func (s *WorkspaceConflictResolutionService) detectFieldConflicts(ctx context.Context, options *ConflictDetectionOptions) ([]*models.WorkspaceConflict, error) {
	var conflicts []*models.WorkspaceConflict

	switch options.ResourceType {
	case models.DeltaResourceTypeGroups:
		return s.detectGroupFieldConflicts(ctx, options)
	case models.DeltaResourceTypeOrgUnits:
		return s.detectOrgUnitFieldConflicts(ctx, options)
	case models.DeltaResourceTypeMembers:
		return s.detectMembershipFieldConflicts(ctx, options)
	default:
		return conflicts, nil
	}
}

// detectGroupFieldConflicts detects conflicts in group data.
func (s *WorkspaceConflictResolutionService) detectGroupFieldConflicts(ctx context.Context, options *ConflictDetectionOptions) ([]*models.WorkspaceConflict, error) {
	var conflicts []*models.WorkspaceConflict

	// Get all groups to check for conflicts
	groups, _, err := s.groupRepo.List(ctx, &repositories.WorkspaceGroupFilter{}, 0, 0)
	if err != nil {
		return nil, err
	}

	for _, group := range groups {
		// Check for naming conflicts
		if conflict := s.checkGroupNamingConflict(ctx, options.SyncStatusID, group); conflict != nil {
			conflicts = append(conflicts, conflict)
		}

		// Check for email conflicts
		if conflict := s.checkGroupEmailConflict(ctx, options.SyncStatusID, group); conflict != nil {
			conflicts = append(conflicts, conflict)
		}
	}

	return conflicts, nil
}

// detectOrgUnitFieldConflicts detects conflicts in organizational unit data.
func (s *WorkspaceConflictResolutionService) detectOrgUnitFieldConflicts(ctx context.Context, options *ConflictDetectionOptions) ([]*models.WorkspaceConflict, error) {
	var conflicts []*models.WorkspaceConflict

	// Get all org units to check for conflicts
	orgUnits, _, err := s.orgUnitRepo.List(ctx, &repositories.WorkspaceOrgUnitFilter{}, 0, 0)
	if err != nil {
		return nil, err
	}

	for _, orgUnit := range orgUnits {
		// Check for path conflicts
		if conflict := s.checkOrgUnitPathConflict(ctx, options.SyncStatusID, orgUnit); conflict != nil {
			conflicts = append(conflicts, conflict)
		}
	}

	return conflicts, nil
}

// detectMembershipFieldConflicts detects conflicts in group membership data.
func (s *WorkspaceConflictResolutionService) detectMembershipFieldConflicts(ctx context.Context, options *ConflictDetectionOptions) ([]*models.WorkspaceConflict, error) {
	var conflicts []*models.WorkspaceConflict

	// Get all group members and check for role conflicts
	// This would be implemented based on specific business logic

	return conflicts, nil
}

// detectHierarchyConflicts detects hierarchy-related conflicts.
func (s *WorkspaceConflictResolutionService) detectHierarchyConflicts(ctx context.Context, options *ConflictDetectionOptions) ([]*models.WorkspaceConflict, error) {
	var conflicts []*models.WorkspaceConflict

	if options.ResourceType == models.DeltaResourceTypeOrgUnits {
		// Check for circular dependencies in org unit hierarchy
		if hierarchyConflicts := s.checkOrgUnitHierarchyLoops(ctx, options.SyncStatusID); len(hierarchyConflicts) > 0 {
			conflicts = append(conflicts, hierarchyConflicts...)
		}
	}

	if options.ResourceType == models.DeltaResourceTypeGroups || options.ResourceType == models.DeltaResourceTypeMembers {
		// Check for group membership loops
		if membershipConflicts := s.checkGroupMembershipLoops(ctx, options.SyncStatusID); len(membershipConflicts) > 0 {
			conflicts = append(conflicts, membershipConflicts...)
		}
	}

	return conflicts, nil
}

// detectDuplicateConflicts detects duplicate resources.
func (s *WorkspaceConflictResolutionService) detectDuplicateConflicts(ctx context.Context, options *ConflictDetectionOptions) ([]*models.WorkspaceConflict, error) {
	var conflicts []*models.WorkspaceConflict

	switch options.ResourceType {
	case models.DeltaResourceTypeGroups:
		duplicates := s.findDuplicateGroups(ctx, options.SyncStatusID)
		conflicts = append(conflicts, duplicates...)
	case models.DeltaResourceTypeOrgUnits:
		duplicates := s.findDuplicateOrgUnits(ctx, options.SyncStatusID)
		conflicts = append(conflicts, duplicates...)
	}

	return conflicts, nil
}

// detectConstraintConflicts detects constraint violations.
func (s *WorkspaceConflictResolutionService) detectConstraintConflicts(ctx context.Context, options *ConflictDetectionOptions) ([]*models.WorkspaceConflict, error) {
	var conflicts []*models.WorkspaceConflict

	// Check for quota violations, access permission issues, etc.
	// This would be implemented based on Google Workspace constraints

	return conflicts, nil
}

// Helper methods for specific conflict checks

// checkGroupNamingConflict checks for group naming conflicts.
func (s *WorkspaceConflictResolutionService) checkGroupNamingConflict(ctx context.Context, syncStatusID string, group *models.WorkspaceGroup) *models.WorkspaceConflict {
	// This would implement specific logic to detect group naming conflicts
	// For example, checking for groups with same name but different IDs
	return nil
}

// checkGroupEmailConflict checks for group email conflicts.
func (s *WorkspaceConflictResolutionService) checkGroupEmailConflict(ctx context.Context, syncStatusID string, group *models.WorkspaceGroup) *models.WorkspaceConflict {
	// This would implement specific logic to detect group email conflicts
	return nil
}

// checkOrgUnitPathConflict checks for org unit path conflicts.
func (s *WorkspaceConflictResolutionService) checkOrgUnitPathConflict(ctx context.Context, syncStatusID string, orgUnit *models.WorkspaceOrgUnit) *models.WorkspaceConflict {
	// This would implement specific logic to detect org unit path conflicts
	return nil
}

// checkOrgUnitHierarchyLoops checks for circular dependencies in org unit hierarchy.
func (s *WorkspaceConflictResolutionService) checkOrgUnitHierarchyLoops(ctx context.Context, syncStatusID string) []*models.WorkspaceConflict {
	var conflicts []*models.WorkspaceConflict

	// Get all org units
	orgUnits, _, err := s.orgUnitRepo.List(ctx, &repositories.WorkspaceOrgUnitFilter{}, 0, 0)
	if err != nil {
		log.Printf("Failed to get org units for hierarchy check: %v", err)
		return conflicts
	}

	// Build parent-child map
	parentMap := make(map[string]string)
	for _, orgUnit := range orgUnits {
		if orgUnit.ParentOrgUnitID != nil {
			parentMap[orgUnit.ID] = *orgUnit.ParentOrgUnitID
		}
	}

	// Check for loops using cycle detection
	visited := make(map[string]bool)
	recStack := make(map[string]bool)

	var hasCycle func(string) bool
	hasCycle = func(nodeID string) bool {
		visited[nodeID] = true
		recStack[nodeID] = true

		if parentID, exists := parentMap[nodeID]; exists {
			if !visited[parentID] && hasCycle(parentID) {
				return true
			} else if recStack[parentID] {
				// Cycle detected, create conflict
				conflict := &models.WorkspaceConflict{
					SyncStatusID: syncStatusID,
					ResourceType: models.DeltaResourceTypeOrgUnits,
					ResourceID:   nodeID,
					ConflictType: models.ConflictTypeHierarchyLoop,
					Severity:     models.ConflictSeverityCritical,
					SourceCount:  1,
				}

				conflictData := map[string]interface{}{
					"cycle_nodes": []string{nodeID, parentID},
					"description": "Circular dependency detected in organizational unit hierarchy",
				}

				data, _ := json.Marshal(conflictData)
				conflict.ConflictData = string(data)
				conflict.ConflictSources = `["hierarchy_check"]`

				conflicts = append(conflicts, conflict)
				return true
			}
		}

		recStack[nodeID] = false
		return false
	}

	for _, orgUnit := range orgUnits {
		if !visited[orgUnit.ID] {
			hasCycle(orgUnit.ID)
		}
	}

	return conflicts
}

// checkGroupMembershipLoops checks for circular group memberships.
func (s *WorkspaceConflictResolutionService) checkGroupMembershipLoops(ctx context.Context, syncStatusID string) []*models.WorkspaceConflict {
	var conflicts []*models.WorkspaceConflict
	// This would implement logic to detect circular group memberships
	// Google Workspace doesn't typically allow this, but it's worth checking
	return conflicts
}

// findDuplicateGroups finds duplicate group entries.
func (s *WorkspaceConflictResolutionService) findDuplicateGroups(ctx context.Context, syncStatusID string) []*models.WorkspaceConflict {
	var conflicts []*models.WorkspaceConflict
	// This would implement logic to find groups with same email or Google ID
	return conflicts
}

// findDuplicateOrgUnits finds duplicate org unit entries.
func (s *WorkspaceConflictResolutionService) findDuplicateOrgUnits(ctx context.Context, syncStatusID string) []*models.WorkspaceConflict {
	var conflicts []*models.WorkspaceConflict
	// This would implement logic to find org units with same path or Google ID
	return conflicts
}

// Private methods for conflict resolution

// resolveSingleConflict resolves a single conflict.
func (s *WorkspaceConflictResolutionService) resolveSingleConflict(ctx context.Context, conflictID string, options *ConflictResolutionOptions, result *ConflictResolutionResult) error {
	conflict, err := s.conflictRepo.GetByID(ctx, conflictID)
	if err != nil {
		return fmt.Errorf("failed to get conflict: %w", err)
	}

	result.Strategy = options.Strategy

	// Mark conflict as processing
	conflict.MarkProcessing(options.Strategy)
	if err := s.conflictRepo.Update(ctx, conflict); err != nil {
		return fmt.Errorf("failed to mark conflict as processing: %w", err)
	}

	// Apply resolution strategy
	switch options.Strategy {
	case models.ResolutionStrategyLastWriteWins:
		err = s.resolveLastWriteWins(ctx, conflict, options)
	case models.ResolutionStrategyPriorityBased:
		err = s.resolvePriorityBased(ctx, conflict, options)
	case models.ResolutionStrategyManualReview:
		err = s.resolveManualReview(ctx, conflict, options)
	case models.ResolutionStrategyMerge:
		err = s.resolveMerge(ctx, conflict, options)
	case models.ResolutionStrategyIgnore:
		err = s.resolveIgnore(ctx, conflict, options)
	default:
		err = fmt.Errorf("unsupported resolution strategy: %s", options.Strategy)
	}

	if err != nil {
		conflict.MarkFailed(err.Error())
		result.ResolutionStatus = models.ConflictResolutionStatusFailed
	} else {
		err = conflict.MarkResolved(options.UserID, options.ResolutionData)
		if err != nil {
			return fmt.Errorf("failed to mark conflict as resolved: %w", err)
		}
		result.ResolutionStatus = models.ConflictResolutionStatusResolved
		result.Success = true
	}

	// Update conflict in database
	if err := s.conflictRepo.Update(ctx, conflict); err != nil {
		return fmt.Errorf("failed to update conflict: %w", err)
	}

	return nil
}

// processConflictWithRules processes a conflict using applicable resolution rules.
func (s *WorkspaceConflictResolutionService) processConflictWithRules(ctx context.Context, conflict *models.WorkspaceConflict) *ConflictResolutionResult {
	result := &ConflictResolutionResult{
		ConflictID: conflict.ID,
	}

	startTime := time.Now()
	defer func() {
		result.ResolutionTime = time.Since(startTime)
	}()

	// Get applicable rules for this conflict
	rules, err := s.ruleRepo.GetApplicableRules(ctx, conflict)
	if err != nil {
		result.Success = false
		result.ErrorMessage = fmt.Sprintf("failed to get applicable rules: %v", err)
		return result
	}

	if len(rules) == 0 {
		result.Success = false
		result.ErrorMessage = "no applicable resolution rules found"
		return result
	}

	// Try each rule in priority order
	for _, rule := range rules {
		if rule.CanApplyToConflict(conflict) {
			success := s.applyResolutionRule(ctx, conflict, rule, result)

			// Update rule statistics
			if err := s.ruleRepo.UpdateRuleStatistics(ctx, rule.ID, success); err != nil {
				log.Printf("Failed to update rule statistics: %v", err)
			}

			if success {
				result.AppliedRuleID = rule.ID
				break
			}
		}
	}

	return result
}

// applyResolutionRule applies a specific resolution rule to a conflict.
func (s *WorkspaceConflictResolutionService) applyResolutionRule(ctx context.Context, conflict *models.WorkspaceConflict, rule *models.WorkspaceConflictRule, result *ConflictResolutionResult) bool {
	conflict.MarkProcessing(rule.Strategy)
	conflict.AutoResolution = true
	conflict.AutoResolutionRule = rule.Name

	result.Strategy = rule.Strategy

	var err error
	switch rule.Strategy {
	case models.ResolutionStrategyLastWriteWins:
		err = s.resolveLastWriteWins(ctx, conflict, &ConflictResolutionOptions{Strategy: rule.Strategy})
	case models.ResolutionStrategyPriorityBased:
		err = s.resolvePriorityBased(ctx, conflict, &ConflictResolutionOptions{Strategy: rule.Strategy})
	case models.ResolutionStrategyIgnore:
		err = s.resolveIgnore(ctx, conflict, &ConflictResolutionOptions{Strategy: rule.Strategy})
	default:
		err = fmt.Errorf("unsupported rule strategy: %s", rule.Strategy)
	}

	if err != nil {
		conflict.MarkFailed(err.Error())
		result.Success = false
		result.ErrorMessage = err.Error()
		result.ResolutionStatus = models.ConflictResolutionStatusFailed
	} else {
		err = conflict.MarkResolved(nil, nil)
		if err != nil {
			result.Success = false
			result.ErrorMessage = fmt.Sprintf("failed to mark as resolved: %v", err)
			result.ResolutionStatus = models.ConflictResolutionStatusFailed
		} else {
			result.Success = true
			result.ResolutionStatus = models.ConflictResolutionStatusResolved
		}
	}

	// Update conflict in database
	if err := s.conflictRepo.Update(ctx, conflict); err != nil {
		log.Printf("Failed to update conflict after rule application: %v", err)
	}

	return result.Success
}

// Resolution strategy implementations

// resolveLastWriteWins resolves conflict by using the most recent data.
func (s *WorkspaceConflictResolutionService) resolveLastWriteWins(ctx context.Context, conflict *models.WorkspaceConflict, options *ConflictResolutionOptions) error {
	// Get conflict data
	conflictData, err := conflict.GetConflictDataAsMap()
	if err != nil {
		return fmt.Errorf("failed to parse conflict data: %w", err)
	}

	// Find the source with the most recent timestamp
	var latestTimestamp time.Time
	var latestSource string

	for source, data := range conflictData {
		if dataMap, ok := data.(map[string]interface{}); ok {
			if timestampStr, exists := dataMap["timestamp"]; exists {
				if timestamp, parseErr := time.Parse(time.RFC3339, timestampStr.(string)); parseErr == nil {
					if timestamp.After(latestTimestamp) {
						latestTimestamp = timestamp
						latestSource = source
					}
				}
			}
		}
	}

	if latestSource == "" {
		return fmt.Errorf("no valid timestamp found in conflict data")
	}

	// Apply the resolution by updating the resource with latest data
	return s.applyResolutionData(ctx, conflict, latestSource, conflictData[latestSource])
}

// resolvePriorityBased resolves conflict based on source priority.
func (s *WorkspaceConflictResolutionService) resolvePriorityBased(ctx context.Context, conflict *models.WorkspaceConflict, options *ConflictResolutionOptions) error {
	// Get conflict data
	conflictData, err := conflict.GetConflictDataAsMap()
	if err != nil {
		return fmt.Errorf("failed to parse conflict data: %w", err)
	}

	// Define source priorities (higher number = higher priority)
	sourcePriorities := map[string]int{
		"google_api":     3,
		"admin_console":  2,
		"manual_update":  4,
		"sync_import":    1,
	}

	var highestPriority int
	var prioritySource string

	for source := range conflictData {
		if priority, exists := sourcePriorities[source]; exists {
			if priority > highestPriority {
				highestPriority = priority
				prioritySource = source
			}
		}
	}

	if prioritySource == "" {
		return fmt.Errorf("no prioritized source found in conflict data")
	}

	// Apply the resolution using highest priority source
	return s.applyResolutionData(ctx, conflict, prioritySource, conflictData[prioritySource])
}

// resolveManualReview marks conflict for manual review.
func (s *WorkspaceConflictResolutionService) resolveManualReview(ctx context.Context, conflict *models.WorkspaceConflict, options *ConflictResolutionOptions) error {
	// Escalate the conflict for manual resolution
	escalationReason := "conflict requires manual review"
	if options.UserID != nil {
		escalationReason = "manually escalated for review"
	}

	return s.escalateConflict(ctx, conflict, escalationReason)
}

// resolveMerge resolves conflict by merging compatible data.
func (s *WorkspaceConflictResolutionService) resolveMerge(ctx context.Context, conflict *models.WorkspaceConflict, options *ConflictResolutionOptions) error {
	// Get conflict data
	conflictData, err := conflict.GetConflictDataAsMap()
	if err != nil {
		return fmt.Errorf("failed to parse conflict data: %w", err)
	}

	// Attempt to merge the conflicting data
	mergedData := make(map[string]interface{})

	// Simple merge strategy: use non-empty values, prefer newer values for conflicts
	for source, data := range conflictData {
		if dataMap, ok := data.(map[string]interface{}); ok {
			for field, value := range dataMap {
				if field == "timestamp" || field == "source" {
					continue
				}

				// Only set if not already set or if this source has a newer timestamp
				if existing, exists := mergedData[field]; !exists || s.isNewerValue(source, existing, value, conflictData) {
					mergedData[field] = value
				}
			}
		}
	}

	// Apply the merged data
	return s.applyResolutionData(ctx, conflict, "merged", mergedData)
}

// resolveIgnore marks conflict as ignored.
func (s *WorkspaceConflictResolutionService) resolveIgnore(ctx context.Context, conflict *models.WorkspaceConflict, options *ConflictResolutionOptions) error {
	reason := "conflict ignored by resolution rule"
	if options.UserID != nil {
		reason = "manually ignored"
	}

	conflict.MarkIgnored(options.UserID, reason)
	return nil
}

// Helper methods

// applyResolutionData applies resolution data to the actual resource.
func (s *WorkspaceConflictResolutionService) applyResolutionData(ctx context.Context, conflict *models.WorkspaceConflict, source string, data interface{}) error {
	switch conflict.ResourceType {
	case models.DeltaResourceTypeGroups:
		return s.applyGroupResolution(ctx, conflict.ResourceID, source, data)
	case models.DeltaResourceTypeOrgUnits:
		return s.applyOrgUnitResolution(ctx, conflict.ResourceID, source, data)
	case models.DeltaResourceTypeMembers:
		return s.applyMembershipResolution(ctx, conflict.ResourceID, source, data)
	default:
		return fmt.Errorf("unsupported resource type for resolution: %s", conflict.ResourceType)
	}
}

// applyGroupResolution applies resolution to a group resource.
func (s *WorkspaceConflictResolutionService) applyGroupResolution(ctx context.Context, resourceID string, source string, data interface{}) error {
	group, err := s.groupRepo.GetByGoogleGroupID(ctx, resourceID)
	if err != nil {
		return fmt.Errorf("failed to get group: %w", err)
	}

	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid resolution data format")
	}

	// Update group fields based on resolution data
	if name, exists := dataMap["name"]; exists {
		if nameStr, ok := name.(string); ok {
			group.Name = nameStr
		}
	}

	if description, exists := dataMap["description"]; exists {
		if descStr, ok := description.(string); ok {
			group.Description = descStr
		}
	}

	// Update the group
	return s.groupRepo.Update(ctx, group)
}

// applyOrgUnitResolution applies resolution to an org unit resource.
func (s *WorkspaceConflictResolutionService) applyOrgUnitResolution(ctx context.Context, resourceID string, source string, data interface{}) error {
	orgUnit, err := s.orgUnitRepo.GetByGoogleOrgUnitID(ctx, resourceID)
	if err != nil {
		return fmt.Errorf("failed to get org unit: %w", err)
	}

	dataMap, ok := data.(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid resolution data format")
	}

	// Update org unit fields based on resolution data
	if name, exists := dataMap["name"]; exists {
		if nameStr, ok := name.(string); ok {
			orgUnit.Name = nameStr
		}
	}

	if path, exists := dataMap["org_unit_path"]; exists {
		if pathStr, ok := path.(string); ok {
			orgUnit.OrgUnitPath = pathStr
		}
	}

	// Update the org unit
	return s.orgUnitRepo.Update(ctx, orgUnit)
}

// applyMembershipResolution applies resolution to a membership resource.
func (s *WorkspaceConflictResolutionService) applyMembershipResolution(ctx context.Context, resourceID string, source string, data interface{}) error {
	// This would be implemented based on specific membership resolution logic
	log.Printf("Applying membership resolution for resource %s from source %s", resourceID, source)
	return nil
}

// isNewerValue checks if a value is newer than existing value during merge.
func (s *WorkspaceConflictResolutionService) isNewerValue(source string, existing, new interface{}, conflictData map[string]interface{}) bool {
	// Simple implementation - could be enhanced with actual timestamp comparison
	return true
}

// escalateConflict escalates a conflict for manual resolution.
func (s *WorkspaceConflictResolutionService) escalateConflict(ctx context.Context, conflict *models.WorkspaceConflict, reason string) error {
	conflict.MarkEscalated(nil, reason)

	// Create escalation notification
	return s.createEscalationNotification(ctx, conflict)
}

// countSuccessful counts successful resolutions.
func (s *WorkspaceConflictResolutionService) countSuccessful(results []*ConflictResolutionResult) int {
	count := 0
	for _, result := range results {
		if result.Success {
			count++
		}
	}
	return count
}

// Notification methods

// createCriticalConflictNotifications creates notifications for critical conflicts.
func (s *WorkspaceConflictResolutionService) createCriticalConflictNotifications(ctx context.Context, conflicts []*models.WorkspaceConflict) error {
	var notifications []*models.WorkspaceConflictNotification

	for _, conflict := range conflicts {
		if conflict.IsCritical() {
			// Get workspace administrators to notify
			admins, err := s.getUsersWithWorkspaceAdminRole(ctx)
			if err != nil {
				log.Printf("Failed to get workspace admins for notification: %v", err)
				continue
			}

			for _, admin := range admins {
				notification := &models.WorkspaceConflictNotification{
					ConflictID:       conflict.ID,
					RecipientID:      admin.ID,
					NotificationType: models.NotificationTypeCritical,
					Subject:          fmt.Sprintf("Critical Workspace Conflict Detected: %s", conflict.ConflictType),
					Message:          s.formatCriticalConflictMessage(conflict),
				}
				notifications = append(notifications, notification)
			}
		}
	}

	if len(notifications) > 0 {
		return s.notificationRepo.BulkCreate(ctx, notifications)
	}

	return nil
}

// createEscalationNotification creates a notification for an escalated conflict.
func (s *WorkspaceConflictResolutionService) createEscalationNotification(ctx context.Context, conflict *models.WorkspaceConflict) error {
	// Get workspace administrators to notify
	admins, err := s.getUsersWithWorkspaceAdminRole(ctx)
	if err != nil {
		return fmt.Errorf("failed to get workspace admins for escalation notification: %w", err)
	}

	var notifications []*models.WorkspaceConflictNotification
	for _, admin := range admins {
		notification := &models.WorkspaceConflictNotification{
			ConflictID:       conflict.ID,
			RecipientID:      admin.ID,
			NotificationType: models.NotificationTypeEscalation,
			Subject:          fmt.Sprintf("Workspace Conflict Escalated: %s", conflict.ConflictType),
			Message:          s.formatEscalationMessage(conflict),
		}
		notifications = append(notifications, notification)
	}

	return s.notificationRepo.BulkCreate(ctx, notifications)
}

// getUsersWithWorkspaceAdminRole gets users with workspace administration permissions.
func (s *WorkspaceConflictResolutionService) getUsersWithWorkspaceAdminRole(ctx context.Context) ([]*models.User, error) {
	// This would be implemented to get users with workspace admin role
	// For now, return empty slice
	return []*models.User{}, nil
}

// formatCriticalConflictMessage formats a message for critical conflict notification.
func (s *WorkspaceConflictResolutionService) formatCriticalConflictMessage(conflict *models.WorkspaceConflict) string {
	return fmt.Sprintf(
		"A critical workspace conflict has been detected:\n\n"+
			"Resource Type: %s\n"+
			"Resource ID: %s\n"+
			"Conflict Type: %s\n"+
			"Detected At: %s\n\n"+
			"This conflict requires immediate attention as it may impact workspace operations.\n"+
			"Please review the conflict details and resolve manually if necessary.",
		conflict.ResourceType,
		conflict.ResourceID,
		conflict.ConflictType,
		conflict.DetectedAt.Format(time.RFC3339),
	)
}

// formatEscalationMessage formats a message for escalation notification.
func (s *WorkspaceConflictResolutionService) formatEscalationMessage(conflict *models.WorkspaceConflict) string {
	return fmt.Sprintf(
		"A workspace conflict has been escalated for manual resolution:\n\n"+
			"Resource Type: %s\n"+
			"Resource ID: %s\n"+
			"Conflict Type: %s\n"+
			"Severity: %s\n"+
			"Escalation Reason: %s\n"+
			"Detected At: %s\n"+
			"Escalated At: %s\n\n"+
			"Please review the conflict details and resolve manually.",
		conflict.ResourceType,
		conflict.ResourceID,
		conflict.ConflictType,
		conflict.Severity,
		conflict.EscalationReason,
		conflict.DetectedAt.Format(time.RFC3339),
		conflict.EscalatedAt.Format(time.RFC3339),
	)
}