package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"log"

	"github.com/yourorg/gatekeeper/internal/middleware"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"github.com/yourorg/gatekeeper/internal/services"
	"github.com/yourorg/gatekeeper/pkg/response"
)

// AccessRequestHandler handles access request HTTP endpoints.
type AccessRequestHandler struct {
	requestRepo      repositories.AccessRequestRepository
	roleRepo         repositories.RoleRepository
	userRepo         repositories.UserRepository
	appRepo          repositories.ApplicationRepository
	auditLogRepo     repositories.AuditLogRepository
	accessEventSvc   services.AccessEventService
}

// NewAccessRequestHandler creates a new AccessRequestHandler.
func NewAccessRequestHandler(
	requestRepo repositories.AccessRequestRepository,
	roleRepo repositories.RoleRepository,
	userRepo repositories.UserRepository,
	appRepo repositories.ApplicationRepository,
	auditLogRepo repositories.AuditLogRepository,
	accessEventSvc services.AccessEventService,
) *AccessRequestHandler {
	return &AccessRequestHandler{
		requestRepo:    requestRepo,
		roleRepo:       roleRepo,
		userRepo:       userRepo,
		appRepo:        appRepo,
		auditLogRepo:   auditLogRepo,
		accessEventSvc: accessEventSvc,
	}
}

// CreateAccessRequest represents the request body for creating an access request.
type CreateAccessRequest struct {
	RoleID        string  `json:"role_id"`
	Justification string  `json:"justification"`
	ExpiresAt     *string `json:"expires_at,omitempty"` // RFC3339 format, required (defaults applied if empty)
}

// AccessRequestResponse extends AccessRequest with expiration metadata.
type AccessRequestResponse struct {
	*models.AccessRequest
	Application         *ApplicationSummary `json:"application,omitempty"`
	ExpirationValidated bool                `json:"expiration_validated"`
}

// ApplicationSummary provides minimal app info for response.
type ApplicationSummary struct {
	ID               string                   `json:"id"`
	Name             string                   `json:"name"`
	CriticalityLevel models.CriticalityLevel  `json:"criticality_level"`
}

// Create handles POST /api/v1/access-requests.
func (h *AccessRequestHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	var req CreateAccessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if req.Justification == "" {
		response.BadRequest(w, "justification is required")
		return
	}

	if req.RoleID == "" {
		response.BadRequest(w, "role_id is required")
		return
	}

	// Verify role exists and is active
	role, err := h.roleRepo.GetByID(r.Context(), req.RoleID)
	if err != nil {
		response.NotFound(w, "role not found")
		return
	}
	if !role.IsActive {
		response.BadRequest(w, "role is not active")
		return
	}

	// Verify the parent application is active
	app, err := h.appRepo.GetByID(r.Context(), role.ApplicationID)
	if err != nil {
		response.InternalServerError(w, "failed to verify application")
		return
	}
	if !app.IsActive {
		response.BadRequest(w, "application is not active")
		return
	}

	// Check if user already has admin access to this application
	userRoles, err := h.roleRepo.GetUserRoles(r.Context(), userID)
	if err != nil {
		response.InternalServerError(w, "failed to check existing roles")
		return
	}
	for _, existingRole := range userRoles {
		if existingRole.ApplicationID == role.ApplicationID && existingRole.Permission == "admin" {
			response.BadRequest(w, "you already have admin access to this application and cannot request additional roles")
			return
		}
	}

	// Parse expiration time if provided
	var requestedExpiry *time.Time
	if req.ExpiresAt != nil && *req.ExpiresAt != "" {
		expiresAt, err := time.Parse(time.RFC3339, *req.ExpiresAt)
		if err != nil {
			response.BadRequest(w, "invalid expires_at format, expected RFC3339")
			return
		}
		requestedExpiry = &expiresAt
	}

	// Validate expiration against application criticality constraints
	validatedExpiry, err := models.ValidateAccessRequestExpiration(requestedExpiry, app)
	if err != nil {
		if validationErr, ok := err.(*models.ValidationError); ok {
			response.JSON(w, http.StatusBadRequest, map[string]any{
				"error":   "validation_error",
				"message": validationErr.Message,
				"details": validationErr.Details,
			})
			return
		}
		response.BadRequest(w, err.Error())
		return
	}

	accessRequest := &models.AccessRequest{
		RequesterID:   userID,
		ApplicationID: app.ID,
		RoleID:        req.RoleID,
		Justification: req.Justification,
		Status:        models.RequestStatusPending,
		ExpiresAt:     validatedExpiry,
	}

	if err := h.requestRepo.Create(r.Context(), accessRequest); err != nil {
		response.InternalServerError(w, "failed to create access request")
		return
	}

	// Create audit log
	auditLog := models.NewAuditLog(&userID, models.AuditActionAccessRequestCreate, models.ResourceTypeAccessRequest, &accessRequest.ID).
		WithMetadata(map[string]any{
			"role_id":       req.RoleID,
			"role_name":     role.Name,
			"application":   app.Name,
			"justification": req.Justification,
		})
	_ = h.auditLogRepo.Create(r.Context(), auditLog)

	// Return response with application context
	resp := &AccessRequestResponse{
		AccessRequest:       accessRequest,
		ExpirationValidated: true,
		Application: &ApplicationSummary{
			ID:               app.ID,
			Name:             app.Name,
			CriticalityLevel: app.CriticalityLevel,
		},
	}

	response.Created(w, resp)
}

// GetByID handles GET /api/v1/access-requests/{id}.
func (h *AccessRequestHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	callerID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "invalid request ID")
		return
	}

	request, err := h.requestRepo.GetByID(r.Context(), id)
	if err != nil {
		response.NotFound(w, "access request not found")
		return
	}

	// H-3: Only requester, requester's manager, or admin can view
	if !middleware.IsAdmin(r.Context()) && request.RequesterID != callerID {
		requester, err := h.userRepo.GetByID(r.Context(), request.RequesterID)
		if err != nil || requester.ManagerID == nil || *requester.ManagerID != callerID {
			response.Forbidden(w, "you do not have permission to view this request")
			return
		}
	}

	response.Success(w, request)
}

// List handles GET /api/v1/access-requests.
func (h *AccessRequestHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	status := query.Get("status")

	page, _ := strconv.Atoi(query.Get("page"))
	perPage, _ := strconv.Atoi(query.Get("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	var filter *repositories.AccessRequestFilter
	if status != "" {
		filter = &repositories.AccessRequestFilter{
			Status: models.RequestStatus(status),
		}
	}

	requests, total, err := h.requestRepo.List(r.Context(), filter, page, perPage)
	if err != nil {
		response.InternalServerError(w, "failed to list access requests")
		return
	}

	totalPages := (total + perPage - 1) / perPage
	response.SuccessWithMeta(w, requests, &response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	})
}

// ReviewAccessRequest represents the request body for reviewing an access request.
type ReviewAccessRequest struct {
	Action           string `json:"action"` // "approve" or "reject"
	Notes            string `json:"notes,omitempty"`
	RejectionMessage string `json:"rejection_message,omitempty"` // Required when rejecting
}

// Review handles POST /api/v1/access-requests/{id}/review.
// Implements dual-approval: both manager and system owner must approve.
func (h *AccessRequestHandler) Review(w http.ResponseWriter, r *http.Request) {
	reviewerID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "invalid request ID")
		return
	}

	var req ReviewAccessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if req.Action != "approve" && req.Action != "reject" {
		response.BadRequest(w, "action must be 'approve' or 'reject'")
		return
	}

	// Rejection requires a message
	if req.Action == "reject" && req.RejectionMessage == "" {
		response.BadRequest(w, "rejection_message is required when rejecting")
		return
	}

	request, err := h.requestRepo.GetByID(r.Context(), id)
	if err != nil {
		response.NotFound(w, "access request not found")
		return
	}

	if !request.IsPending() {
		response.BadRequest(w, "access request has already been reviewed")
		return
	}

	// H-4: Block self-approval
	if request.RequesterID == reviewerID {
		response.Forbidden(w, "you cannot review your own access request")
		return
	}

	// Determine reviewer's role(s): manager, owner, or admin
	isAdmin := middleware.IsAdmin(r.Context())
	isManager := request.IsManagerOf(reviewerID)
	isOwner := request.IsOwnerOf(reviewerID)

	// Must be manager, owner, or admin to review
	if !isAdmin && !isManager && !isOwner {
		response.Forbidden(w, "you are not authorized to review this request")
		return
	}

	now := time.Now()
	approvalStatus := models.ApprovalStatusApproved
	if req.Action == "reject" {
		approvalStatus = models.ApprovalStatusRejected
	}

	// Track what was updated for audit log
	var updatedRoles []string

	// Update manager approval if reviewer is manager (or admin acting as manager)
	if isManager || (isAdmin && request.ManagerStatus == models.ApprovalStatusPending) {
		if request.ManagerStatus == models.ApprovalStatusPending {
			request.ManagerStatus = approvalStatus
			request.ManagerReviewedBy = &reviewerID
			request.ManagerReviewedAt = &now
			request.ManagerNotes = req.Notes
			updatedRoles = append(updatedRoles, "manager")
		}
	}

	// Update owner approval if reviewer is owner (or admin acting as owner)
	if isOwner || (isAdmin && request.OwnerStatus == models.ApprovalStatusPending) {
		if request.OwnerStatus == models.ApprovalStatusPending {
			request.OwnerStatus = approvalStatus
			request.OwnerReviewedBy = &reviewerID
			request.OwnerReviewedAt = &now
			request.OwnerNotes = req.Notes
			updatedRoles = append(updatedRoles, "owner")
		}
	}

	// If nothing was updated, the reviewer already reviewed their part
	if len(updatedRoles) == 0 {
		response.BadRequest(w, "you have already reviewed this request")
		return
	}

	// Set rejection message if rejecting
	if req.Action == "reject" {
		request.RejectionMessage = req.RejectionMessage
	}

	// Update overall status based on both approvals
	request.UpdateOverallStatus()

	// Legacy fields for backwards compatibility
	request.ReviewedBy = &reviewerID
	request.ReviewedAt = &now
	request.ReviewNotes = req.Notes

	if err := h.requestRepo.Update(r.Context(), request); err != nil {
		response.InternalServerError(w, "failed to update access request")
		return
	}

	// If fully approved, grant the role and sync group membership
	if request.Status == models.RequestStatusApproved {
		if err := h.roleRepo.AssignToUser(r.Context(), request.RequesterID, request.RoleID, reviewerID); err != nil {
			log.Printf("Failed to assign role %s to user %s: %v", request.RoleID, request.RequesterID, err)
		}

		// Trigger Google Workspace group membership sync
		if h.accessEventSvc != nil {
			if err := h.accessEventSvc.PublishGranted(r.Context(), request.RequesterID, request.RoleID, request.ApplicationID); err != nil {
				log.Printf("Failed to sync group membership for user %s role %s: %v", request.RequesterID, request.RoleID, err)
			}
		}
	}

	// Create audit log
	action := models.AuditActionAccessRequestApprove
	if req.Action == "reject" {
		action = models.AuditActionAccessRequestReject
	}
	auditLog := models.NewAuditLog(&reviewerID, action, models.ResourceTypeAccessRequest, &id).
		WithMetadata(map[string]any{
			"requester_id":      request.RequesterID,
			"role_id":           request.RoleID,
			"notes":             req.Notes,
			"approval_roles":    updatedRoles,
			"manager_status":    string(request.ManagerStatus),
			"owner_status":      string(request.OwnerStatus),
			"overall_status":    string(request.Status),
			"rejection_message": request.RejectionMessage,
		})
	_ = h.auditLogRepo.Create(r.Context(), auditLog)

	response.Success(w, request)
}

// GetMyRequests handles GET /api/v1/access-requests/me.
func (h *AccessRequestHandler) GetMyRequests(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	requests, err := h.requestRepo.GetByRequester(r.Context(), userID)
	if err != nil {
		response.InternalServerError(w, "failed to get access requests")
		return
	}

	response.Success(w, requests)
}

// Cancel handles DELETE /api/v1/access-requests/{id}.
// Only the requester can cancel their own pending request.
func (h *AccessRequestHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "invalid request ID")
		return
	}

	request, err := h.requestRepo.GetByID(r.Context(), id)
	if err != nil {
		response.NotFound(w, "access request not found")
		return
	}

	// Only the requester can cancel their own request
	if request.RequesterID != userID {
		response.Forbidden(w, "you can only cancel your own requests")
		return
	}

	// Can only cancel pending requests
	if !request.IsPending() {
		response.BadRequest(w, "only pending requests can be cancelled")
		return
	}

	// Delete the request
	if err := h.requestRepo.Delete(r.Context(), id); err != nil {
		response.InternalServerError(w, "failed to cancel access request")
		return
	}

	// Create audit log
	auditLog := models.NewAuditLog(&userID, models.AuditActionAccessRequestCancel, models.ResourceTypeAccessRequest, &id).
		WithMetadata(map[string]any{
			"role_id": request.RoleID,
		})
	_ = h.auditLogRepo.Create(r.Context(), auditLog)

	response.NoContent(w)
}

// GetPendingApprovals handles GET /api/v1/access-requests/pending-approvals.
func (h *AccessRequestHandler) GetPendingApprovals(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	requests, err := h.requestRepo.GetPendingForApprover(r.Context(), userID)
	if err != nil {
		response.InternalServerError(w, "failed to get pending approvals")
		return
	}

	response.Success(w, requests)
}
