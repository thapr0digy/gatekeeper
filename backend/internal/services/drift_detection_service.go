package services

import (
	"context"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/google/go-github/v57/github"
	ghclient "github.com/yourorg/gatekeeper/internal/integrations/github"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// DriftDetectionConfig holds configuration for the drift detection service.
type DriftDetectionConfig struct {
	ScanInterval time.Duration
	GitHubOrg    string
}

// ScanResult contains the results of a drift detection scan.
type ScanResult struct {
	MappingsScanned    int           `json:"mappings_scanned"`
	DriftEventsCreated int           `json:"drift_events_created"`
	Errors             int           `json:"errors"`
	Duration           time.Duration `json:"duration"`
	Error              string        `json:"error,omitempty"`
}

// DriftDetectionService scans GitHub team memberships against Google Workspace
// group memberships and creates drift events for discrepancies.
type DriftDetectionService struct {
	config          DriftDetectionConfig
	driftEventRepo  repositories.DriftEventRepository
	mappingRepo     repositories.ApplicationGroupMappingRepository
	groupRepo       repositories.WorkspaceGroupRepository
	groupMemberRepo repositories.WorkspaceGroupMemberRepository
	auditLogRepo    repositories.AuditLogRepository
	ghClient        *ghclient.Client

	stopCh  chan struct{}
	wg      sync.WaitGroup
	running bool
	mu      sync.Mutex
}

// NewDriftDetectionService creates a new DriftDetectionService.
func NewDriftDetectionService(
	config DriftDetectionConfig,
	driftEventRepo repositories.DriftEventRepository,
	mappingRepo repositories.ApplicationGroupMappingRepository,
	groupRepo repositories.WorkspaceGroupRepository,
	groupMemberRepo repositories.WorkspaceGroupMemberRepository,
	auditLogRepo repositories.AuditLogRepository,
	ghClient *ghclient.Client,
) *DriftDetectionService {
	if config.ScanInterval == 0 {
		config.ScanInterval = 1 * time.Hour
	}
	return &DriftDetectionService{
		config:          config,
		driftEventRepo:  driftEventRepo,
		mappingRepo:     mappingRepo,
		groupRepo:       groupRepo,
		groupMemberRepo: groupMemberRepo,
		auditLogRepo:    auditLogRepo,
		ghClient:        ghClient,
		stopCh:          make(chan struct{}),
	}
}

// Start begins the background drift detection job.
func (s *DriftDetectionService) Start() {
	s.mu.Lock()
	if s.running {
		s.mu.Unlock()
		return
	}
	s.running = true
	s.mu.Unlock()

	s.wg.Add(1)
	go s.run()
	log.Printf("Drift detection service started (interval: %v)", s.config.ScanInterval)
}

// Stop gracefully stops the background drift detection job.
func (s *DriftDetectionService) Stop() {
	s.mu.Lock()
	if !s.running {
		s.mu.Unlock()
		return
	}
	s.running = false
	s.mu.Unlock()

	close(s.stopCh)
	s.wg.Wait()
	log.Println("Drift detection service stopped")
}

// run executes the drift detection loop with an initial delay.
func (s *DriftDetectionService) run() {
	defer s.wg.Done()

	// Initial delay to let other services start
	select {
	case <-time.After(30 * time.Second):
	case <-s.stopCh:
		return
	}

	// Run immediately after initial delay
	ctx := context.Background()
	result := s.RunScan(ctx)
	log.Printf("Drift scan completed: scanned=%d created=%d errors=%d duration=%v",
		result.MappingsScanned, result.DriftEventsCreated, result.Errors, result.Duration)

	ticker := time.NewTicker(s.config.ScanInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			ctx := context.Background()
			result := s.RunScan(ctx)
			log.Printf("Drift scan completed: scanned=%d created=%d errors=%d duration=%v",
				result.MappingsScanned, result.DriftEventsCreated, result.Errors, result.Duration)
		case <-s.stopCh:
			return
		}
	}
}

// RunScan performs a full drift detection scan and returns the results.
// This can be called manually via the API or by the background ticker.
func (s *DriftDetectionService) RunScan(ctx context.Context) *ScanResult {
	start := time.Now()
	result := &ScanResult{}

	mappings, err := s.getGitHubMappings(ctx)
	if err != nil {
		result.Error = err.Error()
		result.Duration = time.Since(start)
		log.Printf("Failed to get GitHub mappings: %v", err)
		return result
	}

	for _, mapping := range mappings {
		created, err := s.scanMapping(ctx, mapping)
		result.MappingsScanned++
		result.DriftEventsCreated += created
		if err != nil {
			result.Errors++
			log.Printf("Error scanning mapping app=%s role=%s: %v",
				mapping.ApplicationID, mapping.RoleID, err)
		}
	}

	result.Duration = time.Since(start)

	// Log the scan as an audit event
	scanAudit := models.NewAuditLog(
		nil,
		models.AuditActionDriftScanRun,
		models.ResourceTypeDriftEvent,
		nil,
	).WithMetadata(map[string]any{
		"mappings_scanned":     result.MappingsScanned,
		"drift_events_created": result.DriftEventsCreated,
		"errors":               result.Errors,
		"duration_ms":          result.Duration.Milliseconds(),
	})
	if err := s.auditLogRepo.Create(ctx, scanAudit); err != nil {
		log.Printf("Failed to create drift scan audit log: %v", err)
	}

	return result
}

// getGitHubMappings returns all application group mappings for GitHub applications.
func (s *DriftDetectionService) getGitHubMappings(ctx context.Context) ([]*models.ApplicationGroupMapping, error) {
	allMappings, err := s.mappingRepo.ListAll(ctx)
	if err != nil {
		return nil, err
	}
	var githubMappings []*models.ApplicationGroupMapping
	for _, m := range allMappings {
		if m.Application != nil && m.Application.AppType == models.AppTypeGitHub {
			githubMappings = append(githubMappings, m)
		}
	}
	return githubMappings, nil
}

// scanMapping compares GitHub team members against Google Workspace group members
// and creates drift events for any discrepancies.
func (s *DriftDetectionService) scanMapping(ctx context.Context, mapping *models.ApplicationGroupMapping) (int, error) {
	if mapping.Role == nil || mapping.Application == nil {
		return 0, nil
	}

	teamSlug := mapping.Role.Name
	created := 0

	// Get expected members from Google Workspace group (source of truth)
	expectedUsernames, err := s.getExpectedGitHubUsernames(ctx, mapping.GoogleGroupEmail)
	if err != nil {
		return 0, err
	}

	// Get actual members from GitHub team
	ghMembers, err := s.ghClient.ListTeamMembers(ctx, s.config.GitHubOrg, teamSlug)
	if err != nil {
		return 0, err
	}

	actualUsernames := githubUsernameSet(ghMembers)

	// Detect unauthorized access: users in GitHub team but NOT in Google group
	for username := range actualUsernames {
		if !expectedUsernames[username] {
			eventCreated, err := s.createDriftEvent(ctx, mapping, username, models.DriftTypeUnauthorizedAccess)
			if err != nil {
				log.Printf("Failed to create drift event for unauthorized user %s: %v", username, err)
				continue
			}
			if eventCreated {
				created++
			}
		}
	}

	// Detect missing access: users in Google group but NOT in GitHub team
	for username := range expectedUsernames {
		if !actualUsernames[username] {
			eventCreated, err := s.createDriftEvent(ctx, mapping, username, models.DriftTypeMissingAccess)
			if err != nil {
				log.Printf("Failed to create drift event for missing user %s: %v", username, err)
				continue
			}
			if eventCreated {
				created++
			}
		}
	}

	return created, nil
}

// getExpectedGitHubUsernames looks up a Google Workspace group by email and
// returns a set of GitHub usernames for all members that have one configured.
func (s *DriftDetectionService) getExpectedGitHubUsernames(ctx context.Context, groupEmail string) (map[string]bool, error) {
	group, err := s.groupRepo.GetByEmail(ctx, groupEmail)
	if err != nil {
		return nil, err
	}

	members, err := s.groupMemberRepo.ListByGroup(ctx, group.ID)
	if err != nil {
		return nil, err
	}

	usernames := make(map[string]bool, len(members))
	for _, m := range members {
		if m.User.GitHubUsername != nil && *m.User.GitHubUsername != "" {
			usernames[strings.ToLower(*m.User.GitHubUsername)] = true
		}
	}
	return usernames, nil
}

// githubUsernameSet builds a set of lowercase GitHub usernames from API response.
func githubUsernameSet(users []*github.User) map[string]bool {
	set := make(map[string]bool, len(users))
	for _, u := range users {
		if u.Login != nil {
			set[strings.ToLower(u.GetLogin())] = true
		}
	}
	return set
}

// createDriftEvent checks for deduplication and creates a new drift event if needed.
// Returns true if a new event was created.
func (s *DriftDetectionService) createDriftEvent(
	ctx context.Context,
	mapping *models.ApplicationGroupMapping,
	username string,
	driftType models.DriftType,
) (bool, error) {
	externalResource := mapping.Role.Name

	exists, err := s.driftEventRepo.HasOpenEvent(ctx, username, externalResource)
	if err != nil {
		return false, err
	}
	if exists {
		return false, nil
	}

	event := &models.DriftEvent{
		Provider:          "github",
		DriftType:         driftType,
		ExternalUser:      username,
		ExternalResource:  externalResource,
		GoogleGroupEmail:  mapping.GoogleGroupEmail,
		RoleID:            &mapping.RoleID,
		ApplicationID:     &mapping.ApplicationID,
		DetectedAt:        time.Now(),
		RemediationStatus: models.DriftStatusPending,
	}

	if err := s.driftEventRepo.Create(ctx, event); err != nil {
		return false, err
	}

	auditLog := models.NewAuditLog(
		nil,
		models.AuditActionDriftDetected,
		models.ResourceTypeDriftEvent,
		&event.ID,
	).WithMetadata(map[string]any{
		"drift_type":        string(driftType),
		"external_user":     username,
		"external_resource": externalResource,
		"google_group":      mapping.GoogleGroupEmail,
		"application_id":    mapping.ApplicationID,
		"role_id":           mapping.RoleID,
	})
	if err := s.auditLogRepo.Create(ctx, auditLog); err != nil {
		log.Printf("Failed to create audit log for drift event %s: %v", event.ID, err)
	}

	return true, nil
}

// GetSummary returns drift event summary data for the dashboard.
func (s *DriftDetectionService) GetSummary(ctx context.Context) (*models.DriftSummary, error) {
	counts, err := s.driftEventRepo.CountByStatus(ctx)
	if err != nil {
		return nil, err
	}

	lastScan, err := s.driftEventRepo.GetLastScanTime(ctx)
	if err != nil {
		return nil, err
	}

	// Count pending events from the last 24 hours via the List method with a time filter
	oneDayAgo := time.Now().Add(-24 * time.Hour)
	filter := &models.DriftEventFilter{
		Status:    string(models.DriftStatusPending),
		StartDate: &oneDayAgo,
	}
	_, pendingLast24h, err := s.driftEventRepo.List(ctx, filter, 0, 0)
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
