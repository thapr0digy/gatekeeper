package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"github.com/yourorg/gatekeeper/pkg/response"
)

// RoleHandler handles role HTTP endpoints.
type RoleHandler struct {
	roleRepo repositories.RoleRepository
	appRepo  repositories.ApplicationRepository
}

// NewRoleHandler creates a new RoleHandler.
func NewRoleHandler(roleRepo repositories.RoleRepository, appRepo repositories.ApplicationRepository) *RoleHandler {
	return &RoleHandler{roleRepo: roleRepo, appRepo: appRepo}
}

// List handles GET /api/v1/roles.
func (h *RoleHandler) List(w http.ResponseWriter, r *http.Request) {
	applicationID := r.URL.Query().Get("application_id")

	roles, err := h.roleRepo.List(r.Context(), applicationID)
	if err != nil {
		response.InternalServerError(w, "failed to list roles")
		return
	}

	response.Success(w, roles)
}

// GetByID handles GET /api/v1/roles/{id}.
func (h *RoleHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "invalid role ID")
		return
	}

	role, err := h.roleRepo.GetByID(r.Context(), id)
	if err != nil {
		response.NotFound(w, "role not found")
		return
	}

	response.Success(w, role)
}

type createRoleRequest struct {
	ApplicationID string `json:"application_id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Permission    string `json:"permission"`
}

// Create handles POST /api/v1/roles.
func (h *RoleHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if req.ApplicationID == "" || req.Name == "" {
		response.BadRequest(w, "application_id and name are required")
		return
	}

	// Validate application exists
	if _, err := h.appRepo.GetByID(r.Context(), req.ApplicationID); err != nil {
		response.BadRequest(w, "application not found")
		return
	}

	role := &models.Role{
		ApplicationID: req.ApplicationID,
		Name:          req.Name,
		Description:   req.Description,
		Permission:    req.Permission,
		IsActive:      true,
	}
	if role.Permission == "" {
		role.Permission = "pull"
	}

	if err := h.roleRepo.Create(r.Context(), role); err != nil {
		response.InternalServerError(w, "failed to create role")
		return
	}

	response.Created(w, role)
}

type updateRoleRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Permission  *string `json:"permission"`
	IsActive    *bool   `json:"is_active"`
}

// Update handles PATCH /api/v1/roles/{id}.
func (h *RoleHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "invalid role ID")
		return
	}

	role, err := h.roleRepo.GetByID(r.Context(), id)
	if err != nil {
		response.NotFound(w, "role not found")
		return
	}

	var req updateRoleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if req.Name != nil {
		role.Name = *req.Name
	}
	if req.Description != nil {
		role.Description = *req.Description
	}
	if req.Permission != nil {
		role.Permission = *req.Permission
	}
	if req.IsActive != nil {
		role.IsActive = *req.IsActive
	}

	if err := h.roleRepo.Update(r.Context(), role); err != nil {
		response.InternalServerError(w, "failed to update role")
		return
	}

	response.Success(w, role)
}
