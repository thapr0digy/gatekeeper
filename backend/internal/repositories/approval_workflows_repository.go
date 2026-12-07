package repositories

import (
	"context"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"gorm.io/gorm"
)

type ApprovalWorkflowsRepository interface {
	// Workflow Management
	CreateWorkflow(ctx context.Context, workflow *models.ApprovalWorkflow) error
	GetWorkflow(ctx context.Context, id string) (*models.ApprovalWorkflow, error)
	UpdateWorkflow(ctx context.Context, id string, workflow *models.ApprovalWorkflow) error
	DeleteWorkflow(ctx context.Context, id string) error
	ListWorkflows(ctx context.Context, filter *models.WorkflowFilter, pagination *Pagination) ([]*models.ApprovalWorkflow, int64, error)
	FindApplicableWorkflows(ctx context.Context, accessRequest *models.AccessRequest) ([]*models.ApprovalWorkflow, error)

	// Step Management
	CreateStep(ctx context.Context, step *models.ApprovalStep) error
	GetStep(ctx context.Context, id string) (*models.ApprovalStep, error)
	UpdateStep(ctx context.Context, id string, step *models.ApprovalStep) error
	DeleteStep(ctx context.Context, id string) error
	GetWorkflowSteps(ctx context.Context, workflowID string) ([]*models.ApprovalStep, error)

	// Approver Management
	CreateApprover(ctx context.Context, approver *models.ApprovalApprover) error
	DeleteApprover(ctx context.Context, id string) error
	GetStepApprovers(ctx context.Context, stepID string) ([]*models.ApprovalApprover, error)
	GetApproversByType(ctx context.Context, approverType, approverID string) ([]*models.ApprovalApprover, error)

	// Access Request Approvals
	CreateApproval(ctx context.Context, approval *models.AccessRequestApproval) error
	GetApproval(ctx context.Context, id string) (*models.AccessRequestApproval, error)
	UpdateApproval(ctx context.Context, id string, approval *models.AccessRequestApproval) error
	ListApprovals(ctx context.Context, filter *models.ApprovalFilter, pagination *Pagination) ([]*models.AccessRequestApproval, int64, error)
	GetRequestApprovals(ctx context.Context, accessRequestID string) ([]*models.AccessRequestApproval, error)
	GetPendingApprovalsForUser(ctx context.Context, userID string) ([]*models.AccessRequestApproval, error)
	GetTimedOutApprovals(ctx context.Context) ([]*models.AccessRequestApproval, error)

	// Delegation Management
	CreateDelegation(ctx context.Context, delegation *models.ApprovalDelegation) error
	GetDelegation(ctx context.Context, id string) (*models.ApprovalDelegation, error)
	UpdateDelegation(ctx context.Context, id string, delegation *models.ApprovalDelegation) error
	DeleteDelegation(ctx context.Context, id string) error
	ListDelegations(ctx context.Context, filter *models.DelegationFilter, pagination *Pagination) ([]*models.ApprovalDelegation, int64, error)
	GetActiveDelegations(ctx context.Context, delegatorID string) ([]*models.ApprovalDelegation, error)
	GetDelegatedApprovals(ctx context.Context, delegateID string) ([]*models.ApprovalDelegation, error)
	ExpireDelegations(ctx context.Context) error

	// Analytics and Stats
	GetWorkflowStats(ctx context.Context) (*models.WorkflowStats, error)
	GetApprovalStats(ctx context.Context, days int) (*models.ApprovalStats, error)
	GetApprovalMetrics(ctx context.Context, workflowID string, days int) (map[string]interface{}, error)
}

type approvalWorkflowsRepository struct {
	db *gorm.DB
}

func NewApprovalWorkflowsRepository(db *gorm.DB) ApprovalWorkflowsRepository {
	return &approvalWorkflowsRepository{db: db}
}

// Workflow Management

func (r *approvalWorkflowsRepository) CreateWorkflow(ctx context.Context, workflow *models.ApprovalWorkflow) error {
	return r.db.WithContext(ctx).Create(workflow).Error
}

func (r *approvalWorkflowsRepository) GetWorkflow(ctx context.Context, id string) (*models.ApprovalWorkflow, error) {
	var workflow models.ApprovalWorkflow
	err := r.db.WithContext(ctx).
		Preload("Application").
		Preload("Role").
		Preload("WorkspaceGroup").
		Preload("OrgUnit").
		Preload("Creator").
		Preload("Steps", func(db *gorm.DB) *gorm.DB {
			return db.Order("step_order ASC")
		}).
		Preload("Steps.Approvers").
		First(&workflow, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &workflow, nil
}

func (r *approvalWorkflowsRepository) UpdateWorkflow(ctx context.Context, id string, workflow *models.ApprovalWorkflow) error {
	return r.db.WithContext(ctx).Model(&models.ApprovalWorkflow{}).Where("id = ?", id).Updates(workflow).Error
}

func (r *approvalWorkflowsRepository) DeleteWorkflow(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.ApprovalWorkflow{}, "id = ?", id).Error
}

func (r *approvalWorkflowsRepository) ListWorkflows(ctx context.Context, filter *models.WorkflowFilter, pagination *Pagination) ([]*models.ApprovalWorkflow, int64, error) {
	var workflows []*models.ApprovalWorkflow
	var total int64

	query := r.db.WithContext(ctx).Model(&models.ApprovalWorkflow{})

	// Apply filters
	if filter != nil {
		if filter.ApplicationID != nil {
			query = query.Where("application_id = ? OR application_id IS NULL", *filter.ApplicationID)
		}
		if filter.RoleID != nil {
			query = query.Where("role_id = ? OR role_id IS NULL", *filter.RoleID)
		}
		if filter.WorkspaceGroupID != nil {
			query = query.Where("workspace_group_id = ? OR workspace_group_id IS NULL", *filter.WorkspaceGroupID)
		}
		if filter.OrgUnitID != nil {
			query = query.Where("org_unit_id = ? OR org_unit_id IS NULL", *filter.OrgUnitID)
		}
		if filter.IsActive != nil {
			query = query.Where("is_active = ?", *filter.IsActive)
		}
		if filter.CreatedBy != nil {
			query = query.Where("created_by = ?", *filter.CreatedBy)
		}
	}

	// Count total
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination and preloads
	query = query.
		Preload("Application").
		Preload("Role").
		Preload("WorkspaceGroup").
		Preload("OrgUnit").
		Preload("Creator").
		Order("priority ASC, created_at DESC")

	if pagination != nil {
		query = query.Offset(pagination.Offset).Limit(pagination.Limit)
	}

	err = query.Find(&workflows).Error
	return workflows, total, err
}

func (r *approvalWorkflowsRepository) FindApplicableWorkflows(ctx context.Context, accessRequest *models.AccessRequest) ([]*models.ApprovalWorkflow, error) {
	var workflows []*models.ApprovalWorkflow

	// Get user's workspace groups and org unit
	var user models.User
	err := r.db.WithContext(ctx).
		Preload("WorkspaceGroups").
		Preload("OrgUnit").
		First(&user, "id = ?", accessRequest.RequesterID).Error
	if err != nil {
		return nil, err
	}

	// Build complex query to find applicable workflows
	query := r.db.WithContext(ctx).
		Where("is_active = true").
		Where(
			r.db.Where("application_id IS NULL OR application_id = ?", accessRequest.Role.ApplicationID).
				Where("role_id IS NULL OR role_id = ?", accessRequest.RoleID),
		)

	// Add workspace group condition
	if len(user.WorkspaceGroups) > 0 {
		groupIDs := make([]string, len(user.WorkspaceGroups))
		for i, group := range user.WorkspaceGroups {
			groupIDs[i] = group.ID
		}
		query = query.Where("workspace_group_id IS NULL OR workspace_group_id IN ?", groupIDs)
	} else {
		query = query.Where("workspace_group_id IS NULL")
	}

	// Add org unit condition (including parent org units)
	if user.OrgUnit != nil {
		// Get all parent org units
		orgUnitIDs := []string{user.OrgUnit.ID}
		// TODO: Add logic to get parent org units if needed
		query = query.Where("org_unit_id IS NULL OR org_unit_id IN ?", orgUnitIDs)
	} else {
		query = query.Where("org_unit_id IS NULL")
	}

	err = query.
		Preload("Steps", func(db *gorm.DB) *gorm.DB {
			return db.Order("step_order ASC")
		}).
		Preload("Steps.Approvers").
		Order("priority ASC").
		Find(&workflows).Error

	return workflows, err
}

// Step Management

func (r *approvalWorkflowsRepository) CreateStep(ctx context.Context, step *models.ApprovalStep) error {
	return r.db.WithContext(ctx).Create(step).Error
}

func (r *approvalWorkflowsRepository) GetStep(ctx context.Context, id string) (*models.ApprovalStep, error) {
	var step models.ApprovalStep
	err := r.db.WithContext(ctx).
		Preload("Workflow").
		Preload("Approvers").
		First(&step, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &step, nil
}

func (r *approvalWorkflowsRepository) UpdateStep(ctx context.Context, id string, step *models.ApprovalStep) error {
	return r.db.WithContext(ctx).Model(&models.ApprovalStep{}).Where("id = ?", id).Updates(step).Error
}

func (r *approvalWorkflowsRepository) DeleteStep(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.ApprovalStep{}, "id = ?", id).Error
}

func (r *approvalWorkflowsRepository) GetWorkflowSteps(ctx context.Context, workflowID string) ([]*models.ApprovalStep, error) {
	var steps []*models.ApprovalStep
	err := r.db.WithContext(ctx).
		Where("workflow_id = ?", workflowID).
		Preload("Approvers").
		Order("step_order ASC").
		Find(&steps).Error
	return steps, err
}

// Approver Management

func (r *approvalWorkflowsRepository) CreateApprover(ctx context.Context, approver *models.ApprovalApprover) error {
	return r.db.WithContext(ctx).Create(approver).Error
}

func (r *approvalWorkflowsRepository) DeleteApprover(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.ApprovalApprover{}, "id = ?", id).Error
}

func (r *approvalWorkflowsRepository) GetStepApprovers(ctx context.Context, stepID string) ([]*models.ApprovalApprover, error) {
	var approvers []*models.ApprovalApprover
	err := r.db.WithContext(ctx).
		Where("step_id = ? AND is_active = true", stepID).
		Find(&approvers).Error
	return approvers, err
}

func (r *approvalWorkflowsRepository) GetApproversByType(ctx context.Context, approverType, approverID string) ([]*models.ApprovalApprover, error) {
	var approvers []*models.ApprovalApprover
	err := r.db.WithContext(ctx).
		Where("approver_type = ? AND approver_id = ? AND is_active = true", approverType, approverID).
		Preload("Step").
		Preload("Step.Workflow").
		Find(&approvers).Error
	return approvers, err
}

// Access Request Approvals

func (r *approvalWorkflowsRepository) CreateApproval(ctx context.Context, approval *models.AccessRequestApproval) error {
	return r.db.WithContext(ctx).Create(approval).Error
}

func (r *approvalWorkflowsRepository) GetApproval(ctx context.Context, id string) (*models.AccessRequestApproval, error) {
	var approval models.AccessRequestApproval
	err := r.db.WithContext(ctx).
		Preload("AccessRequest").
		Preload("Workflow").
		Preload("Step").
		Preload("Approver").
		Preload("DelegatedUser").
		First(&approval, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &approval, nil
}

func (r *approvalWorkflowsRepository) UpdateApproval(ctx context.Context, id string, approval *models.AccessRequestApproval) error {
	return r.db.WithContext(ctx).Model(&models.AccessRequestApproval{}).Where("id = ?", id).Updates(approval).Error
}

func (r *approvalWorkflowsRepository) ListApprovals(ctx context.Context, filter *models.ApprovalFilter, pagination *Pagination) ([]*models.AccessRequestApproval, int64, error) {
	var approvals []*models.AccessRequestApproval
	var total int64

	query := r.db.WithContext(ctx).Model(&models.AccessRequestApproval{})

	// Apply filters
	if filter != nil {
		if filter.AccessRequestID != nil {
			query = query.Where("access_request_id = ?", *filter.AccessRequestID)
		}
		if filter.WorkflowID != nil {
			query = query.Where("workflow_id = ?", *filter.WorkflowID)
		}
		if filter.StepID != nil {
			query = query.Where("step_id = ?", *filter.StepID)
		}
		if filter.Status != nil {
			query = query.Where("status = ?", *filter.Status)
		}
		if filter.ApproverID != nil {
			query = query.Where("approver_id = ?", *filter.ApproverID)
		}
	}

	// Count total
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination and preloads
	query = query.
		Preload("AccessRequest").
		Preload("Workflow").
		Preload("Step").
		Preload("Approver").
		Order("created_at DESC")

	if pagination != nil {
		query = query.Offset(pagination.Offset).Limit(pagination.Limit)
	}

	err = query.Find(&approvals).Error
	return approvals, total, err
}

func (r *approvalWorkflowsRepository) GetRequestApprovals(ctx context.Context, accessRequestID string) ([]*models.AccessRequestApproval, error) {
	var approvals []*models.AccessRequestApproval
	err := r.db.WithContext(ctx).
		Where("access_request_id = ?", accessRequestID).
		Preload("Workflow").
		Preload("Step").
		Preload("Approver").
		Order("step_id ASC, created_at ASC").
		Find(&approvals).Error
	return approvals, err
}

func (r *approvalWorkflowsRepository) GetPendingApprovalsForUser(ctx context.Context, userID string) ([]*models.AccessRequestApproval, error) {
	var approvals []*models.AccessRequestApproval
	err := r.db.WithContext(ctx).
		Where("status = 'pending'").
		Where("approver_id = ? OR delegated_to = ?", userID, userID).
		Where("timeout_at IS NULL OR timeout_at > ?", time.Now()).
		Preload("AccessRequest").
		Preload("AccessRequest.Requester").
		Preload("AccessRequest.Role").
		Preload("AccessRequest.Role.Application").
		Preload("Workflow").
		Preload("Step").
		Order("created_at ASC").
		Find(&approvals).Error
	return approvals, err
}

func (r *approvalWorkflowsRepository) GetTimedOutApprovals(ctx context.Context) ([]*models.AccessRequestApproval, error) {
	var approvals []*models.AccessRequestApproval
	err := r.db.WithContext(ctx).
		Where("status = 'pending'").
		Where("timeout_at IS NOT NULL AND timeout_at <= ?", time.Now()).
		Find(&approvals).Error
	return approvals, err
}

// Delegation Management

func (r *approvalWorkflowsRepository) CreateDelegation(ctx context.Context, delegation *models.ApprovalDelegation) error {
	return r.db.WithContext(ctx).Create(delegation).Error
}

func (r *approvalWorkflowsRepository) GetDelegation(ctx context.Context, id string) (*models.ApprovalDelegation, error) {
	var delegation models.ApprovalDelegation
	err := r.db.WithContext(ctx).
		Preload("Delegator").
		Preload("Delegate").
		Preload("Workflow").
		Preload("Application").
		Preload("Creator").
		First(&delegation, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &delegation, nil
}

func (r *approvalWorkflowsRepository) UpdateDelegation(ctx context.Context, id string, delegation *models.ApprovalDelegation) error {
	return r.db.WithContext(ctx).Model(&models.ApprovalDelegation{}).Where("id = ?", id).Updates(delegation).Error
}

func (r *approvalWorkflowsRepository) DeleteDelegation(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&models.ApprovalDelegation{}, "id = ?", id).Error
}

func (r *approvalWorkflowsRepository) ListDelegations(ctx context.Context, filter *models.DelegationFilter, pagination *Pagination) ([]*models.ApprovalDelegation, int64, error) {
	var delegations []*models.ApprovalDelegation
	var total int64

	query := r.db.WithContext(ctx).Model(&models.ApprovalDelegation{})

	// Apply filters
	if filter != nil {
		if filter.DelegatorID != nil {
			query = query.Where("delegator_id = ?", *filter.DelegatorID)
		}
		if filter.DelegateID != nil {
			query = query.Where("delegate_id = ?", *filter.DelegateID)
		}
		if filter.WorkflowID != nil {
			query = query.Where("workflow_id = ?", *filter.WorkflowID)
		}
		if filter.ApplicationID != nil {
			query = query.Where("application_id = ?", *filter.ApplicationID)
		}
		if filter.IsActive != nil {
			query = query.Where("is_active = ?", *filter.IsActive)
		}
	}

	// Count total
	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination and preloads
	query = query.
		Preload("Delegator").
		Preload("Delegate").
		Preload("Workflow").
		Preload("Application").
		Order("created_at DESC")

	if pagination != nil {
		query = query.Offset(pagination.Offset).Limit(pagination.Limit)
	}

	err = query.Find(&delegations).Error
	return delegations, total, err
}

func (r *approvalWorkflowsRepository) GetActiveDelegations(ctx context.Context, delegatorID string) ([]*models.ApprovalDelegation, error) {
	var delegations []*models.ApprovalDelegation
	now := time.Now()
	err := r.db.WithContext(ctx).
		Where("delegator_id = ?", delegatorID).
		Where("is_active = true").
		Where("start_date <= ? AND end_date >= ?", now, now).
		Preload("Delegate").
		Preload("Workflow").
		Preload("Application").
		Find(&delegations).Error
	return delegations, err
}

func (r *approvalWorkflowsRepository) GetDelegatedApprovals(ctx context.Context, delegateID string) ([]*models.ApprovalDelegation, error) {
	var delegations []*models.ApprovalDelegation
	now := time.Now()
	err := r.db.WithContext(ctx).
		Where("delegate_id = ?", delegateID).
		Where("is_active = true").
		Where("start_date <= ? AND end_date >= ?", now, now).
		Preload("Delegator").
		Preload("Workflow").
		Preload("Application").
		Find(&delegations).Error
	return delegations, err
}

func (r *approvalWorkflowsRepository) ExpireDelegations(ctx context.Context) error {
	return r.db.WithContext(ctx).
		Model(&models.ApprovalDelegation{}).
		Where("is_active = true AND end_date < ?", time.Now()).
		Update("is_active", false).Error
}

// Analytics and Stats

func (r *approvalWorkflowsRepository) GetWorkflowStats(ctx context.Context) (*models.WorkflowStats, error) {
	var stats models.WorkflowStats

	// Total workflows
	err := r.db.WithContext(ctx).Model(&models.ApprovalWorkflow{}).Count(&stats.TotalWorkflows).Error
	if err != nil {
		return nil, err
	}

	// Active workflows
	err = r.db.WithContext(ctx).Model(&models.ApprovalWorkflow{}).Where("is_active = true").Count(&stats.ActiveWorkflows).Error
	if err != nil {
		return nil, err
	}

	// Total steps
	err = r.db.WithContext(ctx).Model(&models.ApprovalStep{}).Count(&stats.TotalSteps).Error
	if err != nil {
		return nil, err
	}

	// Average steps per workflow
	if stats.TotalWorkflows > 0 {
		stats.AverageStepsPerWorkflow = float64(stats.TotalSteps) / float64(stats.TotalWorkflows)
	}

	return &stats, nil
}

func (r *approvalWorkflowsRepository) GetApprovalStats(ctx context.Context, days int) (*models.ApprovalStats, error) {
	var stats models.ApprovalStats

	baseQuery := r.db.WithContext(ctx).Model(&models.AccessRequestApproval{})
	if days > 0 {
		baseQuery = baseQuery.Where("created_at >= ?", time.Now().AddDate(0, 0, -days))
	}

	// Total approvals
	err := baseQuery.Count(&stats.TotalApprovals).Error
	if err != nil {
		return nil, err
	}

	// Status counts
	err = baseQuery.Where("status = 'pending'").Count(&stats.PendingApprovals).Error
	if err != nil {
		return nil, err
	}

	err = baseQuery.Where("status = 'approved'").Count(&stats.ApprovedCount).Error
	if err != nil {
		return nil, err
	}

	err = baseQuery.Where("status = 'rejected'").Count(&stats.RejectedCount).Error
	if err != nil {
		return nil, err
	}

	err = baseQuery.Where("status = 'timeout'").Count(&stats.TimeoutCount).Error
	if err != nil {
		return nil, err
	}

	// Average approval time (for completed approvals)
	var avgResult struct {
		AverageHours float64
	}
	err = baseQuery.
		Where("status IN ('approved', 'rejected') AND approved_at IS NOT NULL").
		Select("AVG(EXTRACT(EPOCH FROM (COALESCE(approved_at, rejected_at) - created_at))/3600) as average_hours").
		Scan(&avgResult).Error
	if err != nil {
		return nil, err
	}
	stats.AverageApprovalTime = avgResult.AverageHours

	return &stats, nil
}

func (r *approvalWorkflowsRepository) GetApprovalMetrics(ctx context.Context, workflowID string, days int) (map[string]interface{}, error) {
	baseQuery := r.db.WithContext(ctx).Model(&models.AccessRequestApproval{}).Where("workflow_id = ?", workflowID)
	if days > 0 {
		baseQuery = baseQuery.Where("created_at >= ?", time.Now().AddDate(0, 0, -days))
	}

	metrics := make(map[string]interface{})

	// Status distribution
	statusCounts := make(map[string]int64)
	rows, err := baseQuery.Select("status, COUNT(*) as count").Group("status").Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var status string
		var count int64
		if err := rows.Scan(&status, &count); err == nil {
			statusCounts[status] = count
		}
	}
	metrics["status_distribution"] = statusCounts

	// Average time by step
	stepTimes := make(map[string]float64)
	stepRows, err := baseQuery.
		Joins("JOIN approval_steps ON approval_steps.id = access_request_approvals.step_id").
		Where("status IN ('approved', 'rejected') AND approved_at IS NOT NULL").
		Select("approval_steps.name, AVG(EXTRACT(EPOCH FROM (COALESCE(approved_at, rejected_at) - access_request_approvals.created_at))/3600) as average_hours").
		Group("approval_steps.id, approval_steps.name").
		Rows()
	if err != nil {
		return nil, err
	}
	defer stepRows.Close()

	for stepRows.Next() {
		var stepName string
		var avgHours float64
		if err := stepRows.Scan(&stepName, &avgHours); err == nil {
			stepTimes[stepName] = avgHours
		}
	}
	metrics["average_time_by_step"] = stepTimes

	return metrics, nil
}
