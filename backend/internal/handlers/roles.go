package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/yourorg/gatekeeper/internal/middleware"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"github.com/yourorg/gatekeeper/internal/services"
	"github.com/yourorg/gatekeeper/pkg/response"
	"gorm.io/gorm"
)

// RoleHandler handles role HTTP endpoints.
type RoleHandler struct {
	roleRepo       repositories.RoleRepository
	appRepo        repositories.ApplicationRepository
	mappingRepo    repositories.ApplicationGroupMappingRepository
	userRoleRepo   repositories.UserRoleRepository
	auditLogRepo   repositories.AuditLogRepository
	accessEventSvc services.AccessEventService
}

// NewRoleHandler creates a new RoleHandler.
func NewRoleHandler(
	roleRepo repositories.RoleRepository,
	appRepo repositories.ApplicationRepository,
	mappingRepo repositories.ApplicationGroupMappingRepository,
	userRoleRepo repositories.UserRoleRepository,
	auditLogRepo repositories.AuditLogRepository,
	accessEventSvc services.AccessEventService,
) *RoleHandler {
	return &RoleHandler{
		roleRepo:       roleRepo,
		appRepo:        appRepo,
		mappingRepo:    mappingRepo,
		userRoleRepo:   userRoleRepo,
		auditLogRepo:   auditLogRepo,
		accessEventSvc: accessEventSvc,
	}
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
	ApplicationID    string  `json:"application_id"`
	Name             string  `json:"name"`
	Description      string  `json:"description"`
	Permission       string  `json:"permission"`
	GoogleGroupEmail *string `json:"google_group_email"`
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

	// Create group mapping if google_group_email is provided
	if req.GoogleGroupEmail != nil && *req.GoogleGroupEmail != "" {
		mapping := &models.ApplicationGroupMapping{
			ApplicationID:    req.ApplicationID,
			RoleID:           role.ID,
			GoogleGroupEmail: *req.GoogleGroupEmail,
		}
		if err := h.mappingRepo.Create(r.Context(), mapping); err != nil {
			log.Printf("Failed to create group mapping for role %s: %v", role.ID, err)
		}
	}

	response.Created(w, role)
}

type updateRoleRequest struct {
	Name             *string `json:"name"`
	Description      *string `json:"description"`
	Permission       *string `json:"permission"`
	IsActive         *bool   `json:"is_active"`
	GoogleGroupEmail *string `json:"google_group_email"`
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

	// Handle group mapping changes
	if req.GoogleGroupEmail != nil {
		h.handleGroupMappingChange(r, role, *req.GoogleGroupEmail)
	}

	response.Success(w, role)
}

// handleGroupMappingChange manages group mapping updates and revokes access when the group changes.
func (h *RoleHandler) handleGroupMappingChange(r *http.Request, role *models.Role, newEmail string) {
	ctx := r.Context()
	userID, _ := middleware.GetUserID(ctx)

	currentMapping, err := h.mappingRepo.GetByApplicationRole(ctx, role.ApplicationID, role.ID)
	currentEmail := ""
	if err == nil && currentMapping != nil {
		currentEmail = currentMapping.GoogleGroupEmail
	}

	// No change needed
	if currentEmail == newEmail {
		return
	}

	// Revoke all active user_roles for this role when the group changes
	if currentEmail != "" {
		activeUserRoles, err := h.userRoleRepo.GetActiveByRole(ctx, role.ID)
		if err != nil {
			log.Printf("Failed to get active user roles for role %s: %v", role.ID, err)
		} else {
			for _, ur := range activeUserRoles {
				_ = h.accessEventSvc.PublishRevoked(ctx, ur.UserID, role.ID, role.ApplicationID)
				_ = h.roleRepo.RevokeFromUser(ctx, ur.UserID, role.ID)
			}
			if len(activeUserRoles) > 0 {
				log.Printf("Revoked %d active user roles for role %s due to group mapping change", len(activeUserRoles), role.ID)
			}
		}
	}

	// Update or create or delete the mapping
	if newEmail == "" {
		// Remove mapping
		if currentMapping != nil {
			if err := h.mappingRepo.Delete(ctx, currentMapping.ID); err != nil {
				log.Printf("Failed to delete group mapping %s: %v", currentMapping.ID, err)
			}
		}
	} else if currentMapping != nil {
		// Update existing mapping
		currentMapping.GoogleGroupEmail = newEmail
		if err := h.mappingRepo.Update(ctx, currentMapping); err != nil {
			log.Printf("Failed to update group mapping %s: %v", currentMapping.ID, err)
		}
	} else {
		// Create new mapping
		mapping := &models.ApplicationGroupMapping{
			ApplicationID:    role.ApplicationID,
			RoleID:           role.ID,
			GoogleGroupEmail: newEmail,
		}
		if err := h.mappingRepo.Create(ctx, mapping); err != nil {
			log.Printf("Failed to create group mapping for role %s: %v", role.ID, err)
		}
	}

	// Audit log
	auditLog := models.NewAuditLog(&userID, models.AuditAction("role.group_mapping_changed"), models.ResourceType("role"), &role.ID)
	auditLog.WithMetadata(map[string]any{
		"role_name":        role.Name,
		"application_id":   role.ApplicationID,
		"previous_group":   currentEmail,
		"new_group":        newEmail,
	})
	if err := h.auditLogRepo.Create(ctx, auditLog); err != nil {
		log.Printf("Failed to create audit log for group mapping change: %v", err)
	}
}

// GetMapping handles GET /api/v1/roles/{id}/group-mapping.
func (h *RoleHandler) GetMapping(w http.ResponseWriter, r *http.Request) {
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

	mapping, err := h.mappingRepo.GetByApplicationRole(r.Context(), role.ApplicationID, role.ID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			response.NotFound(w, "no group mapping for this role")
			return
		}
		response.InternalServerError(w, "failed to get group mapping")
		return
	}

	response.Success(w, mapping)
}

// ListMappingsByApplication handles GET /api/v1/applications/{id}/group-mappings.
func (h *RoleHandler) ListMappingsByApplication(w http.ResponseWriter, r *http.Request) {
	appID := r.PathValue("id")
	if appID == "" {
		response.BadRequest(w, "invalid application ID")
		return
	}

	mappings, err := h.mappingRepo.ListByApplication(r.Context(), appID)
	if err != nil {
		response.InternalServerError(w, "failed to list group mappings")
		return
	}

	response.Success(w, map[string]any{
		"mappings": mappings,
	})
}
