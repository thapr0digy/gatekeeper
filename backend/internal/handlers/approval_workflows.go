package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/yourorg/gatekeeper/internal/middleware"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/services"
	"github.com/yourorg/gatekeeper/pkg/response"
)

type ApprovalWorkflowsHandler struct {
	approvalWorkflowsService services.ApprovalWorkflowsService
}

func NewApprovalWorkflowsHandler(approvalWorkflowsService services.ApprovalWorkflowsService) *ApprovalWorkflowsHandler {
	return &ApprovalWorkflowsHandler{
		approvalWorkflowsService: approvalWorkflowsService,
	}
}

// Workflow Management Endpoints

func (h *ApprovalWorkflowsHandler) CreateWorkflow(w http.ResponseWriter, r *http.Request) {
	var req models.CreateWorkflowRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user ID required")
		return
	}

	workflow, err := h.approvalWorkflowsService.CreateWorkflow(r.Context(), &req, userID)
	if err != nil {
		response.InternalServerError(w, "operation failed")
		return
	}

	response.Created(w, workflow)
}

func (h *ApprovalWorkflowsHandler) GetWorkflow(w http.ResponseWriter, r *http.Request) {
	workflowID := r.PathValue("id")
	if workflowID == "" {
		response.BadRequest(w, "workflow ID is required")
		return
	}

	workflow, err := h.approvalWorkflowsService.GetWorkflow(r.Context(), workflowID)
	if err != nil {
		response.InternalServerError(w, "operation failed")
		return
	}

	response.Success(w, workflow)
}

func (h *ApprovalWorkflowsHandler) UpdateWorkflow(w http.ResponseWriter, r *http.Request) {
	workflowID := r.PathValue("id")
	if workflowID == "" {
		response.BadRequest(w, "workflow ID is required")
		return
	}

	var req models.UpdateWorkflowRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	workflow, err := h.approvalWorkflowsService.UpdateWorkflow(r.Context(), workflowID, &req)
	if err != nil {
		response.InternalServerError(w, "operation failed")
		return
	}

	response.Success(w, workflow)
}

func (h *ApprovalWorkflowsHandler) DeleteWorkflow(w http.ResponseWriter, r *http.Request) {
	workflowID := r.PathValue("id")
	if workflowID == "" {
		response.BadRequest(w, "workflow ID is required")
		return
	}

	err := h.approvalWorkflowsService.DeleteWorkflow(r.Context(), workflowID)
	if err != nil {
		response.InternalServerError(w, "operation failed")
		return
	}

	response.Success(w, map[string]string{"message": "Workflow deleted successfully"})
}

func (h *ApprovalWorkflowsHandler) ListWorkflows(w http.ResponseWriter, r *http.Request) {
	filter := &models.WorkflowFilter{}

	// Parse query parameters
	if applicationID := r.URL.Query().Get("application_id"); applicationID != "" {
		filter.ApplicationID = &applicationID
	}
	if roleID := r.URL.Query().Get("role_id"); roleID != "" {
		filter.RoleID = &roleID
	}
	if workspaceGroupID := r.URL.Query().Get("workspace_group_id"); workspaceGroupID != "" {
		filter.WorkspaceGroupID = &workspaceGroupID
	}
	if orgUnitID := r.URL.Query().Get("org_unit_id"); orgUnitID != "" {
		filter.OrgUnitID = &orgUnitID
	}
	if isActiveStr := r.URL.Query().Get("is_active"); isActiveStr != "" {
		if isActive, err := strconv.ParseBool(isActiveStr); err == nil {
			filter.IsActive = &isActive
		}
	}
	if createdBy := r.URL.Query().Get("created_by"); createdBy != "" {
		filter.CreatedBy = &createdBy
	}

	// Parse pagination
	pagination := parsePagination(r)

	workflows, total, err := h.approvalWorkflowsService.ListWorkflows(r.Context(), filter, pagination)
	if err != nil {
		response.InternalServerError(w, "operation failed")
		return
	}

	response.Success(w, map[string]interface{}{
		"workflows": workflows,
		"total":     total,
		"page":      pagination.Offset/pagination.Limit + 1,
		"per_page":  pagination.Limit,
	})
}

// Approval Processing Endpoints

func (h *ApprovalWorkflowsHandler) ProcessApproval(w http.ResponseWriter, r *http.Request) {
	approvalID := r.PathValue("id")
	if approvalID == "" {
		response.BadRequest(w, "approval ID is required")
		return
	}

	var req models.ApprovalActionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user ID required")
		return
	}

	err := h.approvalWorkflowsService.ProcessApproval(r.Context(), approvalID, &req, userID)
	if err != nil {
		response.InternalServerError(w, "operation failed")
		return
	}

	response.Success(w, map[string]string{"message": "Approval processed successfully"})
}

func (h *ApprovalWorkflowsHandler) GetPendingApprovals(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user ID required")
		return
	}

	approvals, err := h.approvalWorkflowsService.GetPendingApprovals(r.Context(), userID)
	if err != nil {
		response.InternalServerError(w, "operation failed")
		return
	}

	response.Success(w, map[string]interface{}{
		"approvals": approvals,
		"count":     len(approvals),
	})
}

func (h *ApprovalWorkflowsHandler) GetRequestApprovals(w http.ResponseWriter, r *http.Request) {
	requestID := r.PathValue("id")
	if requestID == "" {
		response.BadRequest(w, "request ID is required")
		return
	}

	approvals, err := h.approvalWorkflowsService.GetRequestApprovals(r.Context(), requestID)
	if err != nil {
		response.InternalServerError(w, "operation failed")
		return
	}

	response.Success(w, map[string]interface{}{
		"approvals": approvals,
	})
}

// Delegation Management Endpoints

func (h *ApprovalWorkflowsHandler) CreateDelegation(w http.ResponseWriter, r *http.Request) {
	var req models.CreateDelegationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user ID required")
		return
	}

	delegation, err := h.approvalWorkflowsService.CreateDelegation(r.Context(), &req, userID)
	if err != nil {
		response.InternalServerError(w, "operation failed")
		return
	}

	response.Created(w, delegation)
}

func (h *ApprovalWorkflowsHandler) GetDelegation(w http.ResponseWriter, r *http.Request) {
	delegationID := r.PathValue("id")
	if delegationID == "" {
		response.BadRequest(w, "delegation ID is required")
		return
	}

	delegation, err := h.approvalWorkflowsService.GetDelegation(r.Context(), delegationID)
	if err != nil {
		response.InternalServerError(w, "operation failed")
		return
	}

	response.Success(w, delegation)
}

func (h *ApprovalWorkflowsHandler) ListDelegations(w http.ResponseWriter, r *http.Request) {
	filter := &models.DelegationFilter{}

	// Parse query parameters
	if delegatorID := r.URL.Query().Get("delegator_id"); delegatorID != "" {
		filter.DelegatorID = &delegatorID
	}
	if delegateID := r.URL.Query().Get("delegate_id"); delegateID != "" {
		filter.DelegateID = &delegateID
	}
	if workflowID := r.URL.Query().Get("workflow_id"); workflowID != "" {
		filter.WorkflowID = &workflowID
	}
	if applicationID := r.URL.Query().Get("application_id"); applicationID != "" {
		filter.ApplicationID = &applicationID
	}
	if isActiveStr := r.URL.Query().Get("is_active"); isActiveStr != "" {
		if isActive, err := strconv.ParseBool(isActiveStr); err == nil {
			filter.IsActive = &isActive
		}
	}

	// Parse pagination
	pagination := parsePagination(r)

	delegations, total, err := h.approvalWorkflowsService.ListDelegations(r.Context(), filter, pagination)
	if err != nil {
		response.InternalServerError(w, "operation failed")
		return
	}

	response.Success(w, map[string]interface{}{
		"delegations": delegations,
		"total":       total,
		"page":        pagination.Offset/pagination.Limit + 1,
		"per_page":    pagination.Limit,
	})
}

func (h *ApprovalWorkflowsHandler) RevokeDelegation(w http.ResponseWriter, r *http.Request) {
	delegationID := r.PathValue("id")
	if delegationID == "" {
		response.BadRequest(w, "delegation ID is required")
		return
	}

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user ID required")
		return
	}

	err := h.approvalWorkflowsService.RevokeDelegation(r.Context(), delegationID, userID)
	if err != nil {
		response.InternalServerError(w, "operation failed")
		return
	}

	response.Success(w, map[string]string{"message": "Delegation revoked successfully"})
}

func (h *ApprovalWorkflowsHandler) GetMyDelegations(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user ID required")
		return
	}

	delegations, err := h.approvalWorkflowsService.GetUserDelegations(r.Context(), userID)
	if err != nil {
		response.InternalServerError(w, "operation failed")
		return
	}

	response.Success(w, map[string]interface{}{
		"delegations": delegations,
	})
}

// Analytics Endpoints

func (h *ApprovalWorkflowsHandler) GetWorkflowStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.approvalWorkflowsService.GetWorkflowStats(r.Context())
	if err != nil {
		response.InternalServerError(w, "operation failed")
		return
	}

	response.Success(w, stats)
}

func (h *ApprovalWorkflowsHandler) GetApprovalStats(w http.ResponseWriter, r *http.Request) {
	days := 30 // default
	if daysStr := r.URL.Query().Get("days"); daysStr != "" {
		if parsedDays, err := strconv.Atoi(daysStr); err == nil && parsedDays > 0 {
			days = parsedDays
		}
	}

	stats, err := h.approvalWorkflowsService.GetApprovalStats(r.Context(), days)
	if err != nil {
		response.InternalServerError(w, "operation failed")
		return
	}

	response.Success(w, stats)
}

func (h *ApprovalWorkflowsHandler) GetWorkflowMetrics(w http.ResponseWriter, r *http.Request) {
	workflowID := r.PathValue("id")
	if workflowID == "" {
		response.BadRequest(w, "workflow ID is required")
		return
	}

	days := 30 // default
	if daysStr := r.URL.Query().Get("days"); daysStr != "" {
		if parsedDays, err := strconv.Atoi(daysStr); err == nil && parsedDays > 0 {
			days = parsedDays
		}
	}

	metrics, err := h.approvalWorkflowsService.GetWorkflowMetrics(r.Context(), workflowID, days)
	if err != nil {
		response.InternalServerError(w, "operation failed")
		return
	}

	response.Success(w, metrics)
}

// Helper functions are now in utils.go
