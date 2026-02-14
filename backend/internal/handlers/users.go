package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/yourorg/gatekeeper/internal/middleware"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"github.com/yourorg/gatekeeper/pkg/response"
)

// UserHandler handles user-related HTTP requests.
type UserHandler struct {
	userRepo repositories.UserRepository
	roleRepo repositories.RoleRepository
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(userRepo repositories.UserRepository, roleRepo repositories.RoleRepository) *UserHandler {
	return &UserHandler{userRepo: userRepo, roleRepo: roleRepo}
}

// GetCurrentUser returns the currently authenticated user.
func (h *UserHandler) GetCurrentUser(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	user, err := h.userRepo.GetByID(r.Context(), userID)
	if err != nil {
		response.NotFound(w, "user not found")
		return
	}

	response.Success(w, user)
}

// GetUser returns a user by ID.
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "invalid user ID")
		return
	}

	user, err := h.userRepo.GetByID(r.Context(), id)
	if err != nil {
		response.NotFound(w, "user not found")
		return
	}

	response.Success(w, user)
}

// ListUsers returns a paginated list of users.
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	perPage, _ := strconv.Atoi(query.Get("per_page"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 1000 {
		perPage = 20
	}

	users, total, err := h.userRepo.List(r.Context(), nil, page, perPage)
	if err != nil {
		response.InternalServerError(w, "failed to list users")
		return
	}

	response.Success(w, map[string]interface{}{
		"data":     users,
		"total":    total,
		"page":     page,
		"per_page": perPage,
	})
}

// UpdateUserRequest represents the request body for updating a user.
type UpdateUserRequest struct {
	FirstName      *string `json:"first_name,omitempty"`
	LastName       *string `json:"last_name,omitempty"`
	Department     *string `json:"department,omitempty"`
	JobTitle       *string `json:"job_title,omitempty"`
	GitHubUsername *string `json:"github_username,omitempty"`
}

// UpdateUser updates a user's profile.
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "invalid user ID")
		return
	}

	// H-1: Only the user themselves or an admin can update a profile
	callerID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}
	if id != callerID && !middleware.IsAdmin(r.Context()) {
		response.Forbidden(w, "you can only update your own profile")
		return
	}

	var req UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	user, err := h.userRepo.GetByID(r.Context(), id)
	if err != nil {
		response.NotFound(w, "user not found")
		return
	}

	// Apply updates
	if req.FirstName != nil {
		user.FirstName = *req.FirstName
	}
	if req.LastName != nil {
		user.LastName = *req.LastName
	}
	if req.Department != nil {
		user.Department = *req.Department
	}
	if req.JobTitle != nil {
		user.JobTitle = *req.JobTitle
	}
	if req.GitHubUsername != nil {
		user.GitHubUsername = req.GitHubUsername
	}

	if err := h.userRepo.Update(r.Context(), user); err != nil {
		response.InternalServerError(w, "failed to update user")
		return
	}

	response.Success(w, user)
}

// GetMyRoles returns the current user's active role assignments with applications.
func (h *UserHandler) GetMyRoles(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "user not authenticated")
		return
	}

	roles, err := h.roleRepo.GetUserRoles(r.Context(), userID)
	if err != nil {
		response.InternalServerError(w, "failed to get user roles")
		return
	}

	response.Success(w, roles)
}

// GetDirectReports returns a user's direct reports.
func (h *UserHandler) GetDirectReports(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "invalid user ID")
		return
	}

	reports, err := h.userRepo.GetDirectReports(r.Context(), id)
	if err != nil {
		response.InternalServerError(w, "failed to get direct reports")
		return
	}

	response.Success(w, reports)
}

// GetUserRoles returns the roles assigned to a specific user.
func (h *UserHandler) GetUserRoles(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "invalid user ID")
		return
	}

	roles, err := h.roleRepo.GetUserRoles(r.Context(), id)
	if err != nil {
		response.InternalServerError(w, "failed to get user roles")
		return
	}

	response.Success(w, roles)
}
