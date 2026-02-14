package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

type ApprovalWorkflowsService interface {
	// Workflow Management
	CreateWorkflow(ctx context.Context, req *models.CreateWorkflowRequest, creatorID string) (*models.ApprovalWorkflow, error)
	GetWorkflow(ctx context.Context, id string) (*models.ApprovalWorkflow, error)
	UpdateWorkflow(ctx context.Context, id string, req *models.UpdateWorkflowRequest) (*models.ApprovalWorkflow, error)
	DeleteWorkflow(ctx context.Context, id string) error
	ListWorkflows(ctx context.Context, filter *models.WorkflowFilter, pagination *repositories.Pagination) ([]*models.ApprovalWorkflow, int64, error)

	// Approval Processing
	InitiateApprovalWorkflow(ctx context.Context, accessRequestID string) error
	ProcessApproval(ctx context.Context, approvalID string, req *models.ApprovalActionRequest, approverID string) error
	GetPendingApprovals(ctx context.Context, userID string) ([]*models.AccessRequestApproval, error)
	GetRequestApprovals(ctx context.Context, accessRequestID string) ([]*models.AccessRequestApproval, error)
	CheckApprovalTimeout(ctx context.Context) error

	// Delegation Management
	CreateDelegation(ctx context.Context, req *models.CreateDelegationRequest, delegatorID string) (*models.ApprovalDelegation, error)
	GetDelegation(ctx context.Context, id string) (*models.ApprovalDelegation, error)
	ListDelegations(ctx context.Context, filter *models.DelegationFilter, pagination *repositories.Pagination) ([]*models.ApprovalDelegation, int64, error)
	RevokeDelegation(ctx context.Context, id string, revokerID string) error
	GetUserDelegations(ctx context.Context, userID string) ([]*models.ApprovalDelegation, error)

	// Analytics
	GetWorkflowStats(ctx context.Context) (*models.WorkflowStats, error)
	GetApprovalStats(ctx context.Context, days int) (*models.ApprovalStats, error)
	GetWorkflowMetrics(ctx context.Context, workflowID string, days int) (map[string]interface{}, error)

	// Helper Methods
	CanUserApprove(ctx context.Context, userID string, approvalID string) (bool, error)
	ResolveApprovers(ctx context.Context, step *models.ApprovalStep, accessRequest *models.AccessRequest) ([]string, error)
}

type approvalWorkflowsService struct {
	workflowRepo       repositories.ApprovalWorkflowsRepository
	accessRequestRepo  repositories.AccessRequestRepository
	groupRepo          repositories.WorkspaceGroupRepository
	groupMemberRepo    repositories.WorkspaceGroupMemberRepository
	orgUnitRepo        repositories.WorkspaceOrgUnitRepository
	userRepo           repositories.UserRepository
}

func NewApprovalWorkflowsService(
	workflowRepo repositories.ApprovalWorkflowsRepository,
	accessRequestRepo repositories.AccessRequestRepository,
	groupRepo repositories.WorkspaceGroupRepository,
	groupMemberRepo repositories.WorkspaceGroupMemberRepository,
	orgUnitRepo repositories.WorkspaceOrgUnitRepository,
	userRepo repositories.UserRepository,
) *approvalWorkflowsService {
	return &approvalWorkflowsService{
		workflowRepo:      workflowRepo,
		accessRequestRepo: accessRequestRepo,
		groupRepo:         groupRepo,
		groupMemberRepo:   groupMemberRepo,
		orgUnitRepo:       orgUnitRepo,
		userRepo:          userRepo,
	}
}

// Workflow Management

func (s *approvalWorkflowsService) CreateWorkflow(ctx context.Context, req *models.CreateWorkflowRequest, creatorID string) (*models.ApprovalWorkflow, error) {
	workflow := &models.ApprovalWorkflow{
		Name:             req.Name,
		Description:      req.Description,
		ApplicationID:    req.ApplicationID,
		RoleID:           req.RoleID,
		WorkspaceGroupID: req.WorkspaceGroupID,
		OrgUnitID:        req.OrgUnitID,
		IsActive:         true,
		CreatedBy:        creatorID,
	}

	if req.Priority != nil {
		workflow.Priority = *req.Priority
	}
	if req.RequireAllSteps != nil {
		workflow.RequireAllSteps = *req.RequireAllSteps
	}

	err := s.workflowRepo.CreateWorkflow(ctx, workflow)
	if err != nil {
		return nil, fmt.Errorf("failed to create workflow: %w", err)
	}

	// Create steps and approvers
	for _, stepReq := range req.Steps {
		step := &models.ApprovalStep{
			WorkflowID:   workflow.ID,
			StepOrder:    stepReq.StepOrder,
			Name:         stepReq.Name,
			Description:  stepReq.Description,
			StepType:     stepReq.StepType,
			IsRequired:   true,
			TimeoutHours: stepReq.TimeoutHours,
		}

		if stepReq.IsRequired != nil {
			step.IsRequired = *stepReq.IsRequired
		}

		err = s.workflowRepo.CreateStep(ctx, step)
		if err != nil {
			return nil, fmt.Errorf("failed to create step: %w", err)
		}

		// Create approvers for this step
		for _, approverReq := range stepReq.Approvers {
			approver := &models.ApprovalApprover{
				StepID:       step.ID,
				ApproverType: approverReq.ApproverType,
				ApproverID:   approverReq.ApproverID,
				CanDelegate:  false,
				IsActive:     true,
			}

			if approverReq.CanDelegate != nil {
				approver.CanDelegate = *approverReq.CanDelegate
			}

			err = s.workflowRepo.CreateApprover(ctx, approver)
			if err != nil {
				return nil, fmt.Errorf("failed to create approver: %w", err)
			}
		}
	}

	return s.workflowRepo.GetWorkflow(ctx, workflow.ID)
}

func (s *approvalWorkflowsService) GetWorkflow(ctx context.Context, id string) (*models.ApprovalWorkflow, error) {
	return s.workflowRepo.GetWorkflow(ctx, id)
}

func (s *approvalWorkflowsService) UpdateWorkflow(ctx context.Context, id string, req *models.UpdateWorkflowRequest) (*models.ApprovalWorkflow, error) {
	workflow := &models.ApprovalWorkflow{}
	hasChanges := false

	if req.Name != nil {
		workflow.Name = *req.Name
		hasChanges = true
	}
	if req.Description != nil {
		workflow.Description = req.Description
		hasChanges = true
	}
	if req.ApplicationID != nil {
		workflow.ApplicationID = req.ApplicationID
		hasChanges = true
	}
	if req.RoleID != nil {
		workflow.RoleID = req.RoleID
		hasChanges = true
	}
	if req.WorkspaceGroupID != nil {
		workflow.WorkspaceGroupID = req.WorkspaceGroupID
		hasChanges = true
	}
	if req.OrgUnitID != nil {
		workflow.OrgUnitID = req.OrgUnitID
		hasChanges = true
	}
	if req.Priority != nil {
		workflow.Priority = *req.Priority
		hasChanges = true
	}
	if req.RequireAllSteps != nil {
		workflow.RequireAllSteps = *req.RequireAllSteps
		hasChanges = true
	}
	if req.IsActive != nil {
		workflow.IsActive = *req.IsActive
		hasChanges = true
	}

	if !hasChanges {
		return s.workflowRepo.GetWorkflow(ctx, id)
	}

	err := s.workflowRepo.UpdateWorkflow(ctx, id, workflow)
	if err != nil {
		return nil, fmt.Errorf("failed to update workflow: %w", err)
	}

	return s.workflowRepo.GetWorkflow(ctx, id)
}

func (s *approvalWorkflowsService) DeleteWorkflow(ctx context.Context, id string) error {
	return s.workflowRepo.DeleteWorkflow(ctx, id)
}

func (s *approvalWorkflowsService) ListWorkflows(ctx context.Context, filter *models.WorkflowFilter, pagination *repositories.Pagination) ([]*models.ApprovalWorkflow, int64, error) {
	return s.workflowRepo.ListWorkflows(ctx, filter, pagination)
}

// Approval Processing

func (s *approvalWorkflowsService) InitiateApprovalWorkflow(ctx context.Context, accessRequestID string) error {
	// Get access request with related data
	accessRequest, err := s.accessRequestRepo.GetByID(ctx, accessRequestID)
	if err != nil {
		return fmt.Errorf("failed to get access request: %w", err)
	}

	// Find applicable workflows
	workflows, err := s.workflowRepo.FindApplicableWorkflows(ctx, accessRequest)
	if err != nil {
		return fmt.Errorf("failed to find applicable workflows: %w", err)
	}

	if len(workflows) == 0 {
		// No approval workflow required, auto-approve
		return s.autoApproveRequest(ctx, accessRequest)
	}

	// Use the highest priority workflow (first one)
	workflow := workflows[0]

	// Create approval entries for each step
	for _, step := range workflow.Steps {
		approval := &models.AccessRequestApproval{
			AccessRequestID: accessRequestID,
			WorkflowID:      workflow.ID,
			StepID:          step.ID,
			Status:          "pending",
		}

		// Set timeout if specified
		if step.TimeoutHours != nil {
			timeout := time.Now().Add(time.Duration(*step.TimeoutHours) * time.Hour)
			approval.TimeoutAt = &timeout
		}

		// Resolve approvers for this step
		approvers, err := s.ResolveApprovers(ctx, &step, accessRequest)
		if err != nil {
			return fmt.Errorf("failed to resolve approvers for step %s: %w", step.Name, err)
		}

		// For now, assign to the first resolved approver
		// TODO: Implement multi-approver logic
		if len(approvers) > 0 {
			approval.ApproverID = &approvers[0]
		}

		err = s.workflowRepo.CreateApproval(ctx, approval)
		if err != nil {
			return fmt.Errorf("failed to create approval: %w", err)
		}
	}

	return nil
}

func (s *approvalWorkflowsService) ProcessApproval(ctx context.Context, approvalID string, req *models.ApprovalActionRequest, approverID string) error {
	approval, err := s.workflowRepo.GetApproval(ctx, approvalID)
	if err != nil {
		return fmt.Errorf("failed to get approval: %w", err)
	}

	// Verify user can approve
	canApprove, err := s.CanUserApprove(ctx, approverID, approvalID)
	if err != nil {
		return fmt.Errorf("failed to verify approval permission: %w", err)
	}
	if !canApprove {
		return fmt.Errorf("user not authorized to approve this request")
	}

	// Update approval based on action
	now := time.Now()
	updateData := &models.AccessRequestApproval{
		ApproverID: &approverID,
		Notes:      req.Notes,
		UpdatedAt:  now,
	}

	switch req.Action {
	case "approve":
		updateData.Status = "approved"
		updateData.ApprovedAt = &now

	case "reject":
		updateData.Status = "rejected"
		updateData.RejectedAt = &now

	case "delegate":
		if req.DelegateTo == nil {
			return fmt.Errorf("delegate_to is required for delegation")
		}
		updateData.Status = "delegated"
		updateData.DelegatedTo = req.DelegateTo

	default:
		return fmt.Errorf("invalid action: %s", req.Action)
	}

	err = s.workflowRepo.UpdateApproval(ctx, approvalID, updateData)
	if err != nil {
		return fmt.Errorf("failed to update approval: %w", err)
	}

	// Check if the access request workflow is complete
	return s.checkWorkflowCompletion(ctx, approval.AccessRequestID)
}

func (s *approvalWorkflowsService) GetPendingApprovals(ctx context.Context, userID string) ([]*models.AccessRequestApproval, error) {
	return s.workflowRepo.GetPendingApprovalsForUser(ctx, userID)
}

func (s *approvalWorkflowsService) GetRequestApprovals(ctx context.Context, accessRequestID string) ([]*models.AccessRequestApproval, error) {
	return s.workflowRepo.GetRequestApprovals(ctx, accessRequestID)
}

func (s *approvalWorkflowsService) CheckApprovalTimeout(ctx context.Context) error {
	timedOutApprovals, err := s.workflowRepo.GetTimedOutApprovals(ctx)
	if err != nil {
		return err
	}

	for _, approval := range timedOutApprovals {
		updateData := &models.AccessRequestApproval{
			Status:    "timeout",
			UpdatedAt: time.Now(),
		}

		err = s.workflowRepo.UpdateApproval(ctx, approval.ID, updateData)
		if err != nil {
			log.Printf("Failed to update timed out approval %s: %v", approval.ID, err)
			continue
		}

		// Check if the timeout affects the overall request status
		err = s.checkWorkflowCompletion(ctx, approval.AccessRequestID)
		if err != nil {
			log.Printf("Failed to check workflow completion for request %s: %v", approval.AccessRequestID, err)
		}
	}

	return nil
}

// Delegation Management

func (s *approvalWorkflowsService) CreateDelegation(ctx context.Context, req *models.CreateDelegationRequest, delegatorID string) (*models.ApprovalDelegation, error) {
	delegation := &models.ApprovalDelegation{
		DelegatorID:   delegatorID,
		DelegateID:    req.DelegateID,
		WorkflowID:    req.WorkflowID,
		ApplicationID: req.ApplicationID,
		StartDate:     req.StartDate,
		EndDate:       req.EndDate,
		IsActive:      true,
		Reason:        req.Reason,
		CreatedBy:     delegatorID,
	}

	err := s.workflowRepo.CreateDelegation(ctx, delegation)
	if err != nil {
		return nil, fmt.Errorf("failed to create delegation: %w", err)
	}

	return s.workflowRepo.GetDelegation(ctx, delegation.ID)
}

func (s *approvalWorkflowsService) GetDelegation(ctx context.Context, id string) (*models.ApprovalDelegation, error) {
	return s.workflowRepo.GetDelegation(ctx, id)
}

func (s *approvalWorkflowsService) ListDelegations(ctx context.Context, filter *models.DelegationFilter, pagination *repositories.Pagination) ([]*models.ApprovalDelegation, int64, error) {
	return s.workflowRepo.ListDelegations(ctx, filter, pagination)
}

func (s *approvalWorkflowsService) RevokeDelegation(ctx context.Context, id string, revokerID string) error {
	delegation, err := s.workflowRepo.GetDelegation(ctx, id)
	if err != nil {
		return err
	}

	// Verify the revoker has permission (delegator or admin)
	if delegation.DelegatorID != revokerID {
		// TODO: Check if revoker is admin
		return fmt.Errorf("not authorized to revoke this delegation")
	}

	updateData := &models.ApprovalDelegation{
		IsActive: false,
	}

	return s.workflowRepo.UpdateDelegation(ctx, id, updateData)
}

func (s *approvalWorkflowsService) GetUserDelegations(ctx context.Context, userID string) ([]*models.ApprovalDelegation, error) {
	return s.workflowRepo.GetActiveDelegations(ctx, userID)
}

// Analytics

func (s *approvalWorkflowsService) GetWorkflowStats(ctx context.Context) (*models.WorkflowStats, error) {
	return s.workflowRepo.GetWorkflowStats(ctx)
}

func (s *approvalWorkflowsService) GetApprovalStats(ctx context.Context, days int) (*models.ApprovalStats, error) {
	return s.workflowRepo.GetApprovalStats(ctx, days)
}

func (s *approvalWorkflowsService) GetWorkflowMetrics(ctx context.Context, workflowID string, days int) (map[string]interface{}, error) {
	return s.workflowRepo.GetApprovalMetrics(ctx, workflowID, days)
}

// Helper Methods

func (s *approvalWorkflowsService) CanUserApprove(ctx context.Context, userID string, approvalID string) (bool, error) {
	approval, err := s.workflowRepo.GetApproval(ctx, approvalID)
	if err != nil {
		return false, err
	}

	// Direct assignment
	if approval.ApproverID != nil && *approval.ApproverID == userID {
		return true, nil
	}

	// Delegation
	if approval.DelegatedTo != nil && *approval.DelegatedTo == userID {
		return true, nil
	}

	// Check active delegations from the original approver
	if approval.ApproverID != nil {
		delegations, err := s.workflowRepo.GetActiveDelegations(ctx, *approval.ApproverID)
		if err != nil {
			return false, err
		}

		for _, delegation := range delegations {
			if delegation.DelegateID == userID {
				// Check if delegation applies to this workflow/application
				if delegation.WorkflowID == nil || *delegation.WorkflowID == approval.WorkflowID {
					if delegation.ApplicationID == nil || (approval.AccessRequest != nil && *delegation.ApplicationID == approval.AccessRequest.Role.ApplicationID) {
						return true, nil
					}
				}
			}
		}
	}

	return false, nil
}

func (s *approvalWorkflowsService) ResolveApprovers(ctx context.Context, step *models.ApprovalStep, accessRequest *models.AccessRequest) ([]string, error) {
	var approvers []string

	stepApprovers, err := s.workflowRepo.GetStepApprovers(ctx, step.ID)
	if err != nil {
		return nil, err
	}

	for _, stepApprover := range stepApprovers {
		switch stepApprover.ApproverType {
		case "user":
			approvers = append(approvers, stepApprover.ApproverID)

		case "group":
			groupApprovers, err := s.resolveGroupApprovers(ctx, stepApprover.ApproverID, step.StepType)
			if err != nil {
				log.Printf("Failed to resolve group approvers: %v", err)
				continue
			}
			approvers = append(approvers, groupApprovers...)

		case "org_unit":
			orgApprovers, err := s.resolveOrgUnitApprovers(ctx, stepApprover.ApproverID, step.StepType)
			if err != nil {
				log.Printf("Failed to resolve org unit approvers: %v", err)
				continue
			}
			approvers = append(approvers, orgApprovers...)

		case "role":
			// TODO: Implement role-based approvers
			log.Printf("Role-based approvers not yet implemented")
		}
	}

	// Handle special step types
	switch step.StepType {
	case "manager":
		managerApprovers, err := s.resolveManagerApprovers(ctx, accessRequest.RequesterID)
		if err != nil {
			log.Printf("Failed to resolve manager approvers: %v", err)
		} else {
			approvers = append(approvers, managerApprovers...)
		}
	}

	// Remove duplicates
	approvers = removeDuplicateStrings(approvers)

	return approvers, nil
}

// Helper functions

func (s *approvalWorkflowsService) autoApproveRequest(ctx context.Context, accessRequest *models.AccessRequest) error {
	// TODO: Implement auto-approval logic
	log.Printf("Auto-approving access request %s (no approval workflow required)", accessRequest.ID)
	return nil
}

func (s *approvalWorkflowsService) checkWorkflowCompletion(ctx context.Context, accessRequestID string) error {
	approvals, err := s.workflowRepo.GetRequestApprovals(ctx, accessRequestID)
	if err != nil {
		return err
	}

	if len(approvals) == 0 {
		return nil
	}

	// Group approvals by workflow
	workflowApprovals := make(map[string][]*models.AccessRequestApproval)
	for _, approval := range approvals {
		workflowApprovals[approval.WorkflowID] = append(workflowApprovals[approval.WorkflowID], approval)
	}

	// Check each workflow completion
	for workflowID, wfApprovals := range workflowApprovals {
		workflow, err := s.workflowRepo.GetWorkflow(ctx, workflowID)
		if err != nil {
			continue
		}

		isComplete, isApproved := s.checkWorkflowStatus(workflow, wfApprovals)
		if isComplete {
			if isApproved {
				// TODO: Update access request status to approved
				log.Printf("Access request %s approved via workflow %s", accessRequestID, workflowID)
			} else {
				// TODO: Update access request status to rejected
				log.Printf("Access request %s rejected via workflow %s", accessRequestID, workflowID)
			}
			break // First completed workflow determines the outcome
		}
	}

	return nil
}

func (s *approvalWorkflowsService) checkWorkflowStatus(workflow *models.ApprovalWorkflow, approvals []*models.AccessRequestApproval) (bool, bool) {
	if workflow.RequireAllSteps {
		// All steps must be approved
		approvedCount := 0
		for _, approval := range approvals {
			switch approval.Status {
			case "approved":
				approvedCount++
			case "rejected", "timeout":
				return true, false // Immediate rejection
			}
		}
		return approvedCount == len(workflow.Steps), approvedCount == len(workflow.Steps)
	} else {
		// Any step approval is sufficient
		for _, approval := range approvals {
			if approval.Status == "approved" {
				return true, true
			}
		}
		// Check if all steps are completed (but not approved)
		completedCount := 0
		for _, approval := range approvals {
			if approval.Status != "pending" {
				completedCount++
			}
		}
		return completedCount == len(workflow.Steps), false
	}
}

func (s *approvalWorkflowsService) resolveGroupApprovers(ctx context.Context, groupID string, stepType string) ([]string, error) {
	switch stepType {
	case "group_owner":
		// Get group owners/managers
		members, err := s.groupMemberRepo.ListByGroup(ctx, groupID)
		if err != nil {
			return nil, err
		}

		var owners []string
		for _, member := range members {
			if member.MemberType == "OWNER" || member.MemberType == "MANAGER" {
				owners = append(owners, member.UserID)
			}
		}
		return owners, nil

	case "any_group_member":
		// Get all group members
		members, err := s.groupMemberRepo.ListByGroup(ctx, groupID)
		if err != nil {
			return nil, err
		}

		var allMembers []string
		for _, member := range members {
			allMembers = append(allMembers, member.UserID)
		}
		return allMembers, nil

	default:
		return nil, fmt.Errorf("unsupported step type for group: %s", stepType)
	}
}

func (s *approvalWorkflowsService) resolveOrgUnitApprovers(ctx context.Context, orgUnitID string, stepType string) ([]string, error) {
	switch stepType {
	case "org_unit_manager":
		// TODO: Implement org unit manager resolution
		return nil, fmt.Errorf("org unit manager resolution not yet implemented")

	default:
		return nil, fmt.Errorf("unsupported step type for org unit: %s", stepType)
	}
}

func (s *approvalWorkflowsService) resolveManagerApprovers(ctx context.Context, userID string) ([]string, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user.ManagerID != nil && *user.ManagerID != "" {
		return []string{*user.ManagerID}, nil
	}

	return []string{}, nil
}

func removeDuplicateStrings(slice []string) []string {
	keys := make(map[string]bool)
	var result []string

	for _, item := range slice {
		if !keys[item] {
			keys[item] = true
			result = append(result, item)
		}
	}

	return result
}