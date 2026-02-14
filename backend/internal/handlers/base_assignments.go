package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/yourorg/gatekeeper/internal/middleware"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"github.com/yourorg/gatekeeper/pkg/response"
)

// BaseAssignmentHandler handles base application assignment HTTP endpoints.
type BaseAssignmentHandler struct {
	assignmentRepo repositories.BaseAssignmentRepository
	appRepo        repositories.ApplicationRepository
	userRepo       repositories.UserRepository
}

// NewBaseAssignmentHandler creates a new BaseAssignmentHandler.
func NewBaseAssignmentHandler(
	assignmentRepo repositories.BaseAssignmentRepository,
	appRepo repositories.ApplicationRepository,
	userRepo repositories.UserRepository,
) *BaseAssignmentHandler {
	return &BaseAssignmentHandler{
		assignmentRepo: assignmentRepo,
		appRepo:        appRepo,
		userRepo:       userRepo,
	}
}

// CreateBaseAssignmentRequest represents the request body for creating a base assignment.
type CreateBaseAssignmentRequest struct {
	ApplicationID   string                 `json:"application_id"`
	AssignmentType  models.AssignmentType  `json:"assignment_type"`
	AssignmentValue string                 `json:"assignment_value"`
	AccessLevel     string                 `json:"access_level"`
}

// BaseAssignmentResponse extends the base assignment with affected users count.
type BaseAssignmentResponse struct {
	*models.BaseApplicationAssignment
	AffectedUsersCount int `json:"affected_users_count"`
}

// Create handles POST /api/v1/admin/base-assignments.
func (h *BaseAssignmentHandler) Create(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	var req CreateBaseAssignmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	// Validate required fields
	if req.ApplicationID == "" {
		response.BadRequest(w, "application_id is required")
		return
	}
	if req.AssignmentValue == "" {
		response.BadRequest(w, "assignment_value is required")
		return
	}

	// Validate assignment type
	if err := models.ValidateAssignmentType(req.AssignmentType); err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	// Validate access level (default to "read" if not specified)
	if req.AccessLevel == "" {
		req.AccessLevel = "read"
	}
	if err := models.ValidateAccessLevel(req.AccessLevel); err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	// Verify application exists
	app, err := h.appRepo.GetByID(r.Context(), req.ApplicationID)
	if err != nil {
		response.NotFound(w, "application not found")
		return
	}

	// Check for duplicate assignment
	existing, err := h.assignmentRepo.GetByApplicationAndCriteria(r.Context(), req.ApplicationID, req.AssignmentType, req.AssignmentValue)
	if err == nil && existing != nil {
		response.BadRequest(w, "base assignment already exists for this application and criteria")
		return
	}

	// Create assignment
	assignment := &models.BaseApplicationAssignment{
		ApplicationID:   req.ApplicationID,
		AssignmentType:  req.AssignmentType,
		AssignmentValue: req.AssignmentValue,
		AccessLevel:     req.AccessLevel,
		AssignedBy:      &adminID,
	}

	if err := h.assignmentRepo.Create(r.Context(), assignment); err != nil {
		response.InternalServerError(w, "failed to create base assignment")
		return
	}

	// Count affected users
	affectedCount, err := h.countAffectedUsers(r.Context(), assignment)
	if err != nil {
		affectedCount = 0 // Non-critical, continue with 0
	}

	// Reload with associations
	assignment, _ = h.assignmentRepo.GetByID(r.Context(), assignment.ID)
	assignment.Application = app

	resp := &BaseAssignmentResponse{
		BaseApplicationAssignment: assignment,
		AffectedUsersCount:        affectedCount,
	}

	response.Created(w, resp)
}

// GetByID handles GET /api/v1/admin/base-assignments/{id}.
func (h *BaseAssignmentHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "invalid assignment ID")
		return
	}

	assignment, err := h.assignmentRepo.GetByID(r.Context(), id)
	if err != nil {
		response.NotFound(w, "base assignment not found")
		return
	}

	affectedCount, _ := h.countAffectedUsers(r.Context(), assignment)

	resp := &BaseAssignmentResponse{
		BaseApplicationAssignment: assignment,
		AffectedUsersCount:        affectedCount,
	}

	response.Success(w, resp)
}

// List handles GET /api/v1/admin/base-assignments.
func (h *BaseAssignmentHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	var filter *repositories.BaseAssignmentFilter
	appID := query.Get("application_id")
	assignmentType := query.Get("assignment_type")
	assignmentValue := query.Get("assignment_value")

	if appID != "" || assignmentType != "" || assignmentValue != "" {
		filter = &repositories.BaseAssignmentFilter{}
		if appID != "" {
			filter.ApplicationID = &appID
		}
		if assignmentType != "" {
			filter.AssignmentType = models.AssignmentType(assignmentType)
		}
		if assignmentValue != "" {
			filter.AssignmentValue = assignmentValue
		}
	}

	assignments, err := h.assignmentRepo.List(r.Context(), filter)
	if err != nil {
		response.InternalServerError(w, "failed to list base assignments")
		return
	}

	response.Success(w, assignments)
}

// UpdateBaseAssignmentRequest represents the request body for updating a base assignment.
type UpdateBaseAssignmentRequest struct {
	AccessLevel *string `json:"access_level,omitempty"`
}

// Update handles PATCH /api/v1/admin/base-assignments/{id}.
func (h *BaseAssignmentHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "invalid assignment ID")
		return
	}

	var req UpdateBaseAssignmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	assignment, err := h.assignmentRepo.GetByID(r.Context(), id)
	if err != nil {
		response.NotFound(w, "base assignment not found")
		return
	}

	if req.AccessLevel != nil {
		if err := models.ValidateAccessLevel(*req.AccessLevel); err != nil {
			response.BadRequest(w, err.Error())
			return
		}
		assignment.AccessLevel = *req.AccessLevel
	}

	if err := h.assignmentRepo.Update(r.Context(), assignment); err != nil {
		response.InternalServerError(w, "failed to update base assignment")
		return
	}

	response.Success(w, assignment)
}

// Delete handles DELETE /api/v1/admin/base-assignments/{id}.
func (h *BaseAssignmentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "invalid assignment ID")
		return
	}

	_, err := h.assignmentRepo.GetByID(r.Context(), id)
	if err != nil {
		response.NotFound(w, "base assignment not found")
		return
	}

	if err := h.assignmentRepo.Delete(r.Context(), id); err != nil {
		response.InternalServerError(w, "failed to delete base assignment")
		return
	}

	response.NoContent(w)
}

// GetByApplication handles GET /api/v1/applications/{id}/base-assignments.
func (h *BaseAssignmentHandler) GetByApplication(w http.ResponseWriter, r *http.Request) {
	appID := r.PathValue("id")
	if appID == "" {
		response.BadRequest(w, "invalid application ID")
		return
	}

	assignments, err := h.assignmentRepo.GetByApplicationID(r.Context(), appID)
	if err != nil {
		response.InternalServerError(w, "failed to get base assignments")
		return
	}

	response.Success(w, assignments)
}

// countAffectedUsers counts users matching the assignment criteria.
func (h *BaseAssignmentHandler) countAffectedUsers(ctx context.Context, assignment *models.BaseApplicationAssignment) (int, error) {
	// Get active users only
	isActive := true
	filter := &repositories.UserFilter{IsActive: &isActive}

	// Get all users with pagination (use large page size)
	users, _, err := h.userRepo.List(ctx, filter, 1, 10000)
	if err != nil {
		return 0, err
	}

	count := 0
	for _, user := range users {
		if assignment.MatchesUser(user) {
			count++
		}
	}
	return count, nil
}
