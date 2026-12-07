package services

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

type AutoProvisioningService interface {
	// Mapping Management
	CreateMapping(ctx context.Context, req *models.CreateMappingRequest, creatorID string) (*models.GroupApplicationMapping, error)
	GetMapping(ctx context.Context, id string) (*models.GroupApplicationMapping, error)
	UpdateMapping(ctx context.Context, id string, req *models.UpdateMappingRequest) (*models.GroupApplicationMapping, error)
	DeleteMapping(ctx context.Context, id string) error
	ListMappings(ctx context.Context, filter *models.MappingFilter, pagination *repositories.Pagination) ([]*models.GroupApplicationMapping, int64, error)

	// Provisioning Jobs
	TriggerProvisioning(ctx context.Context, req *models.ProvisioningJobRequest, executorID string) (*models.ProvisioningJob, error)
	TriggerGroupProvisioning(ctx context.Context, groupID string, executorID string) (*models.ProvisioningJob, error)
	TriggerApplicationProvisioning(ctx context.Context, applicationID string, executorID string) (*models.ProvisioningJob, error)
	GetJob(ctx context.Context, id string) (*models.ProvisioningJob, error)
	ListJobs(ctx context.Context, filter *models.ProvisioningJobFilter, pagination *repositories.Pagination) ([]*models.ProvisioningJob, int64, error)

	// Event Tracking
	GetEvents(ctx context.Context, filter *models.ProvisioningEventFilter, pagination *repositories.Pagination) ([]*models.ProvisioningEvent, int64, error)
	GetJobEvents(ctx context.Context, jobID string) ([]*models.ProvisioningEvent, error)

	// Analytics
	GetMappingStats(ctx context.Context) (*models.MappingStats, error)
	GetJobStats(ctx context.Context, days int) (*models.JobStats, error)

	// Background Processing
	ProcessProvisioningJob(ctx context.Context, jobID string) error
	SyncTriggeredProvisioning(ctx context.Context, groupID string, executorID string) error
}

type autoProvisioningService struct {
	autoRepo        repositories.AutoProvisioningRepository
	groupRepo       repositories.WorkspaceGroupRepository
	groupMemberRepo repositories.WorkspaceGroupMemberRepository
	userRepo        repositories.UserRepository
	roleRepo        repositories.RoleRepository
	appRepo         repositories.ApplicationRepository
}

func NewAutoProvisioningService(
	autoRepo repositories.AutoProvisioningRepository,
	groupRepo repositories.WorkspaceGroupRepository,
	groupMemberRepo repositories.WorkspaceGroupMemberRepository,
	userRepo repositories.UserRepository,
	roleRepo repositories.RoleRepository,
	appRepo repositories.ApplicationRepository,
) AutoProvisioningService {
	return &autoProvisioningService{
		autoRepo:        autoRepo,
		groupRepo:       groupRepo,
		groupMemberRepo: groupMemberRepo,
		userRepo:        userRepo,
		roleRepo:        roleRepo,
		appRepo:         appRepo,
	}
}

// Mapping Management

func (s *autoProvisioningService) CreateMapping(ctx context.Context, req *models.CreateMappingRequest, creatorID string) (*models.GroupApplicationMapping, error) {
	// Validate group exists
	group, err := s.groupRepo.GetByID(ctx, req.WorkspaceGroupID)
	if err != nil {
		return nil, fmt.Errorf("workspace group not found: %w", err)
	}

	// Validate application exists
	app, err := s.appRepo.GetByID(ctx, req.ApplicationID)
	if err != nil {
		return nil, fmt.Errorf("application not found: %w", err)
	}

	// Validate role if specified
	if req.RoleID != nil {
		role, err := s.roleRepo.GetByID(ctx, *req.RoleID)
		if err != nil {
			return nil, fmt.Errorf("role not found: %w", err)
		}
		if role.ApplicationID != req.ApplicationID {
			return nil, fmt.Errorf("role does not belong to specified application")
		}
	}

	// Check for duplicate mapping
	existingMappings, err := s.autoRepo.GetMappingsByGroup(ctx, req.WorkspaceGroupID)
	if err != nil {
		return nil, err
	}

	for _, mapping := range existingMappings {
		if mapping.ApplicationID == req.ApplicationID {
			return nil, fmt.Errorf("mapping already exists for group %s and application %s",
				group.Name, app.Name)
		}
	}

	mapping := &models.GroupApplicationMapping{
		WorkspaceGroupID: req.WorkspaceGroupID,
		ApplicationID:    req.ApplicationID,
		RoleID:           req.RoleID,
		AutoCreateRole:   req.AutoCreateRole,
		RoleNameTemplate: req.RoleNameTemplate,
		IsActive:         true,
		CreatedBy:        creatorID,
	}

	if mapping.RoleNameTemplate == "" {
		mapping.RoleNameTemplate = "{group_name}"
	}

	err = s.autoRepo.CreateMapping(ctx, mapping)
	if err != nil {
		return nil, fmt.Errorf("failed to create mapping: %w", err)
	}

	return s.autoRepo.GetMapping(ctx, mapping.ID)
}

func (s *autoProvisioningService) GetMapping(ctx context.Context, id string) (*models.GroupApplicationMapping, error) {
	return s.autoRepo.GetMapping(ctx, id)
}

func (s *autoProvisioningService) UpdateMapping(ctx context.Context, id string, req *models.UpdateMappingRequest) (*models.GroupApplicationMapping, error) {
	mapping, err := s.autoRepo.GetMapping(ctx, id)
	if err != nil {
		return nil, err
	}

	updateData := &models.GroupApplicationMapping{}
	hasChanges := false

	if req.RoleID != nil {
		updateData.RoleID = req.RoleID
		hasChanges = true
	}
	if req.AutoCreateRole != nil {
		updateData.AutoCreateRole = *req.AutoCreateRole
		hasChanges = true
	}
	if req.RoleNameTemplate != nil {
		updateData.RoleNameTemplate = *req.RoleNameTemplate
		hasChanges = true
	}
	if req.IsActive != nil {
		updateData.IsActive = *req.IsActive
		hasChanges = true
	}

	if !hasChanges {
		return mapping, nil
	}

	err = s.autoRepo.UpdateMapping(ctx, id, updateData)
	if err != nil {
		return nil, fmt.Errorf("failed to update mapping: %w", err)
	}

	return s.autoRepo.GetMapping(ctx, id)
}

func (s *autoProvisioningService) DeleteMapping(ctx context.Context, id string) error {
	return s.autoRepo.DeleteMapping(ctx, id)
}

func (s *autoProvisioningService) ListMappings(ctx context.Context, filter *models.MappingFilter, pagination *repositories.Pagination) ([]*models.GroupApplicationMapping, int64, error) {
	return s.autoRepo.ListMappings(ctx, filter, pagination)
}

// Provisioning Jobs

func (s *autoProvisioningService) TriggerProvisioning(ctx context.Context, req *models.ProvisioningJobRequest, executorID string) (*models.ProvisioningJob, error) {
	job := &models.ProvisioningJob{
		JobType:           req.JobType,
		TriggerType:       req.TriggerType,
		TriggerResourceID: req.TriggerResourceID,
		Status:            "pending",
		ExecutedBy:        executorID,
	}

	err := s.autoRepo.CreateJob(ctx, job)
	if err != nil {
		return nil, fmt.Errorf("failed to create provisioning job: %w", err)
	}

	// Process job asynchronously
	go func() {
		ctx := context.Background()
		if err := s.ProcessProvisioningJob(ctx, job.ID); err != nil {
			log.Printf("Failed to process provisioning job %s: %v", job.ID, err)
		}
	}()

	return job, nil
}

func (s *autoProvisioningService) TriggerGroupProvisioning(ctx context.Context, groupID string, executorID string) (*models.ProvisioningJob, error) {
	req := &models.ProvisioningJobRequest{
		JobType:           "manual",
		TriggerType:       "group_sync",
		TriggerResourceID: &groupID,
	}
	return s.TriggerProvisioning(ctx, req, executorID)
}

func (s *autoProvisioningService) TriggerApplicationProvisioning(ctx context.Context, applicationID string, executorID string) (*models.ProvisioningJob, error) {
	req := &models.ProvisioningJobRequest{
		JobType:           "manual",
		TriggerType:       "application_sync",
		TriggerResourceID: &applicationID,
	}
	return s.TriggerProvisioning(ctx, req, executorID)
}

func (s *autoProvisioningService) GetJob(ctx context.Context, id string) (*models.ProvisioningJob, error) {
	return s.autoRepo.GetJob(ctx, id)
}

func (s *autoProvisioningService) ListJobs(ctx context.Context, filter *models.ProvisioningJobFilter, pagination *repositories.Pagination) ([]*models.ProvisioningJob, int64, error) {
	return s.autoRepo.ListJobs(ctx, filter, pagination)
}

// Event Tracking

func (s *autoProvisioningService) GetEvents(ctx context.Context, filter *models.ProvisioningEventFilter, pagination *repositories.Pagination) ([]*models.ProvisioningEvent, int64, error) {
	return s.autoRepo.ListEvents(ctx, filter, pagination)
}

func (s *autoProvisioningService) GetJobEvents(ctx context.Context, jobID string) ([]*models.ProvisioningEvent, error) {
	return s.autoRepo.GetEventsByJob(ctx, jobID)
}

// Analytics

func (s *autoProvisioningService) GetMappingStats(ctx context.Context) (*models.MappingStats, error) {
	return s.autoRepo.GetMappingStats(ctx)
}

func (s *autoProvisioningService) GetJobStats(ctx context.Context, days int) (*models.JobStats, error) {
	return s.autoRepo.GetJobStats(ctx, days)
}

// Background Processing

func (s *autoProvisioningService) ProcessProvisioningJob(ctx context.Context, jobID string) error {
	job, err := s.autoRepo.GetJob(ctx, jobID)
	if err != nil {
		return fmt.Errorf("failed to get job: %w", err)
	}

	// Update job status to running
	job.Status = "running"
	err = s.autoRepo.UpdateJob(ctx, jobID, job)
	if err != nil {
		return fmt.Errorf("failed to update job status: %w", err)
	}

	var mappings []*models.GroupApplicationMapping

	// Get mappings based on trigger type
	switch job.TriggerType {
	case "group_sync":
		if job.TriggerResourceID != nil {
			mappings, err = s.autoRepo.GetMappingsByGroup(ctx, *job.TriggerResourceID)
		} else {
			mappings, err = s.autoRepo.GetActiveMappings(ctx)
		}
	case "application_sync":
		if job.TriggerResourceID != nil {
			mappings, err = s.autoRepo.GetMappingsByApplication(ctx, *job.TriggerResourceID)
		} else {
			mappings, err = s.autoRepo.GetActiveMappings(ctx)
		}
	default:
		mappings, err = s.autoRepo.GetActiveMappings(ctx)
	}

	if err != nil {
		return s.failJob(ctx, job, fmt.Errorf("failed to get mappings: %w", err))
	}

	job.TotalMappings = len(mappings)
	err = s.autoRepo.UpdateJob(ctx, jobID, job)
	if err != nil {
		return fmt.Errorf("failed to update job: %w", err)
	}

	var events []*models.ProvisioningEvent

	// Process each mapping
	for _, mapping := range mappings {
		mappingEvents, err := s.processMapping(ctx, job, mapping)
		if err != nil {
			log.Printf("Failed to process mapping %s: %v", mapping.ID, err)
			job.FailedProvisions++
		} else {
			job.SuccessfulProvisions++
		}

		job.ProcessedMappings++
		events = append(events, mappingEvents...)

		// Update progress
		err = s.autoRepo.UpdateJob(ctx, jobID, job)
		if err != nil {
			log.Printf("Failed to update job progress: %v", err)
		}
	}

	// Save all events
	if len(events) > 0 {
		err = s.autoRepo.CreateEvents(ctx, events)
		if err != nil {
			log.Printf("Failed to save events: %v", err)
		}
	}

	// Complete job
	now := time.Now()
	job.Status = "completed"
	job.CompletedAt = &now
	err = s.autoRepo.UpdateJob(ctx, jobID, job)
	if err != nil {
		return fmt.Errorf("failed to complete job: %w", err)
	}

	return nil
}

func (s *autoProvisioningService) processMapping(ctx context.Context, job *models.ProvisioningJob, mapping *models.GroupApplicationMapping) ([]*models.ProvisioningEvent, error) {
	var events []*models.ProvisioningEvent

	// Get workspace group with members
	group, err := s.groupRepo.GetByID(ctx, mapping.WorkspaceGroupID)
	if err != nil {
		return events, fmt.Errorf("failed to get group: %w", err)
	}

	// Get group members
	members, err := s.groupMemberRepo.ListByGroup(ctx, mapping.WorkspaceGroupID)
	if err != nil {
		return events, fmt.Errorf("failed to get group: %w", err)
	}

	// Get or create role
	var roleID string
	if mapping.RoleID != nil {
		roleID = *mapping.RoleID
	} else if mapping.AutoCreateRole {
		role, err := s.createRoleFromMapping(ctx, mapping, group)
		if err != nil {
			event := &models.ProvisioningEvent{
				JobID:            job.ID,
				MappingID:        mapping.ID,
				EventType:        "error",
				ApplicationID:    mapping.ApplicationID,
				WorkspaceGroupID: mapping.WorkspaceGroupID,
				Success:          false,
				ErrorMessage:     stringPtr(fmt.Sprintf("Failed to create role: %v", err)),
			}
			return []*models.ProvisioningEvent{event}, err
		}
		roleID = role.ID
		job.CreatedRoles++

		// Create event for role creation
		event := &models.ProvisioningEvent{
			JobID:            job.ID,
			MappingID:        mapping.ID,
			EventType:        "role_created",
			RoleID:           &roleID,
			ApplicationID:    mapping.ApplicationID,
			WorkspaceGroupID: mapping.WorkspaceGroupID,
			Success:          true,
			Metadata:         fmt.Sprintf(`{"role_name": "%s"}`, role.Name),
		}
		events = append(events, event)
	} else {
		return events, fmt.Errorf("no role specified and auto-create is disabled")
	}

	// Process group members
	for _, member := range members {
		if member.UserID == "" {
			continue
		}

		// Get user's current roles to check if they already have this role
		userRoles, err := s.roleRepo.GetUserRoles(ctx, member.UserID)
		if err != nil {
			log.Printf("Failed to get user roles for %s: %v", member.UserID, err)
			continue
		}

		hasRole := false
		for _, userRole := range userRoles {
			if userRole.ID == roleID {
				hasRole = true
				break
			}
		}

		if hasRole {
			continue // User already has the role
		}

		// Assign role to user
		err = s.roleRepo.AssignToUser(ctx, member.UserID, roleID, job.ExecutedBy)
		if err != nil {
			event := &models.ProvisioningEvent{
				JobID:            job.ID,
				MappingID:        mapping.ID,
				EventType:        "error",
				UserID:           &member.UserID,
				RoleID:           &roleID,
				ApplicationID:    mapping.ApplicationID,
				WorkspaceGroupID: mapping.WorkspaceGroupID,
				Success:          false,
				ErrorMessage:     stringPtr(fmt.Sprintf("Failed to assign role: %v", err)),
			}
			events = append(events, event)
			job.FailedProvisions++
			continue
		}

		// Create success event
		event := &models.ProvisioningEvent{
			JobID:            job.ID,
			MappingID:        mapping.ID,
			EventType:        "user_assigned",
			UserID:           &member.UserID,
			RoleID:           &roleID,
			ApplicationID:    mapping.ApplicationID,
			WorkspaceGroupID: mapping.WorkspaceGroupID,
			Success:          true,
		}
		events = append(events, event)
		job.AssignedUsers++
	}

	// Update mapping last provisioned time
	now := time.Now()
	mapping.LastProvisionedAt = &now
	err = s.autoRepo.UpdateMapping(ctx, mapping.ID, mapping)
	if err != nil {
		log.Printf("Failed to update mapping last provisioned time: %v", err)
	}

	return events, nil
}

func (s *autoProvisioningService) createRoleFromMapping(ctx context.Context, mapping *models.GroupApplicationMapping, group *models.WorkspaceGroup) (*models.Role, error) {
	// Generate role name from template
	roleName := strings.ReplaceAll(mapping.RoleNameTemplate, "{group_name}", group.Name)
	roleName = strings.ReplaceAll(roleName, "{group_email}", group.Email)

	// Check if role already exists
	roles, err := s.roleRepo.List(ctx, mapping.ApplicationID)
	if err != nil {
		return nil, err
	}

	for _, role := range roles {
		if role.Name == roleName {
			// Role already exists, update mapping to reference it
			mapping.RoleID = &role.ID
			err = s.autoRepo.UpdateMapping(ctx, mapping.ID, mapping)
			if err != nil {
				log.Printf("Failed to update mapping with existing role: %v", err)
			}
			return role, nil
		}
	}

	// Create new role
	role := &models.Role{
		ApplicationID: mapping.ApplicationID,
		Name:          roleName,
		Description:   fmt.Sprintf("Auto-generated role for workspace group: %s", group.Name),
		IsActive:      true,
	}

	err = s.roleRepo.Create(ctx, role)
	if err != nil {
		return nil, err
	}

	// Update mapping to reference the new role
	mapping.RoleID = &role.ID
	err = s.autoRepo.UpdateMapping(ctx, mapping.ID, mapping)
	if err != nil {
		log.Printf("Failed to update mapping with new role: %v", err)
	}

	return role, nil
}

func (s *autoProvisioningService) failJob(ctx context.Context, job *models.ProvisioningJob, err error) error {
	now := time.Now()
	job.Status = "failed"
	job.CompletedAt = &now
	job.ErrorMessages = append(job.ErrorMessages, err.Error())

	updateErr := s.autoRepo.UpdateJob(ctx, job.ID, job)
	if updateErr != nil {
		return fmt.Errorf("failed to fail job: %v (original error: %w)", updateErr, err)
	}

	return err
}

func (s *autoProvisioningService) SyncTriggeredProvisioning(ctx context.Context, groupID string, executorID string) error {
	// This method is called when workspace sync completes
	// to automatically provision users based on group membership changes
	_, err := s.TriggerGroupProvisioning(ctx, groupID, executorID)
	return err
}

// Helper function
func stringPtr(s string) *string {
	return &s
}
