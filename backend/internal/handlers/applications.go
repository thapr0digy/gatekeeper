package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/yourorg/gatekeeper/internal/middleware"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"github.com/yourorg/gatekeeper/internal/services"
	"github.com/yourorg/gatekeeper/pkg/response"
)

// ApplicationHandler handles application HTTP endpoints.
type ApplicationHandler struct {
	appRepo      repositories.ApplicationRepository
	userRepo     repositories.UserRepository
	tfGenService *services.TerraformGenService
}

// NewApplicationHandler creates a new ApplicationHandler.
func NewApplicationHandler(
	appRepo repositories.ApplicationRepository,
	userRepo repositories.UserRepository,
	tfGenService *services.TerraformGenService,
) *ApplicationHandler {
	return &ApplicationHandler{
		appRepo:      appRepo,
		userRepo:     userRepo,
		tfGenService: tfGenService,
	}
}

// List handles GET /api/v1/applications.
func (h *ApplicationHandler) List(w http.ResponseWriter, r *http.Request) {
	filter := &repositories.ApplicationFilter{
		ExcludeAppTypes: []models.AppType{models.AppTypeGoogleWorkspace},
	}

	apps, err := h.appRepo.List(r.Context(), filter)
	if err != nil {
		response.InternalServerError(w, "failed to list applications")
		return
	}

	response.Success(w, apps)
}

// ApplicationWithExpiration extends Application with expiration options for the API.
type ApplicationWithExpiration struct {
	*models.Application
	ExpirationOptions []models.ExpirationOption `json:"expiration_options"`
}

// GetByID handles GET /api/v1/applications/{id}.
func (h *ApplicationHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "invalid application ID")
		return
	}

	app, err := h.appRepo.GetByID(r.Context(), id)
	if err != nil {
		response.NotFound(w, "application not found")
		return
	}

	// Include expiration options in response
	resp := &ApplicationWithExpiration{
		Application:       app,
		ExpirationOptions: app.GetExpirationOptions(),
	}

	response.Success(w, resp)
}

type createApplicationRequest struct {
	Name                string                         `json:"name"`
	Description         string                         `json:"description"`
	AppType             models.AppType                 `json:"app_type"`
	ExternalID          string                         `json:"external_id"`
	OwnerIDs            []string                       `json:"owner_ids"`
	RequiresApproval    *bool                          `json:"requires_approval"`
	DataSensitivity     models.DataSensitivity         `json:"data_sensitivity"`
	ToolType            models.ToolType                `json:"tool_type"`
	BusinessCriticality models.BusinessCriticality     `json:"business_criticality"`
}

// Create handles POST /api/v1/applications.
func (h *ApplicationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createApplicationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if req.Name == "" || req.AppType == "" {
		response.BadRequest(w, "name and app_type are required")
		return
	}

	// Validate owners exist if provided
	if len(req.OwnerIDs) > 0 {
		for _, ownerID := range req.OwnerIDs {
			if _, err := h.userRepo.GetByID(r.Context(), ownerID); err != nil {
				response.BadRequest(w, "owner not found: "+ownerID)
				return
			}
		}
	}

	// Set defaults for three-factor classification
	dataSensitivity := req.DataSensitivity
	if dataSensitivity == "" {
		dataSensitivity = models.DataSensitivityNone
	}
	toolType := req.ToolType
	if toolType == "" {
		toolType = models.ToolTypeExternal
	}
	businessCriticality := req.BusinessCriticality
	if businessCriticality == "" {
		businessCriticality = models.BusinessCriticalityImportant
	}

	// Validate three-factor classification fields
	if err := models.ValidateDataSensitivity(dataSensitivity); err != nil {
		response.BadRequest(w, err.Error())
		return
	}
	if err := models.ValidateToolType(toolType); err != nil {
		response.BadRequest(w, err.Error())
		return
	}
	if err := models.ValidateBusinessCriticality(businessCriticality); err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	// Calculate derived criticality and default duration from three factors
	criticalityLevel, defaultDuration := models.DetermineCriticality(dataSensitivity, toolType, businessCriticality)
	criticalityConfig := models.GetCriticalityConfig(criticalityLevel)

	app := &models.Application{
		Name:                req.Name,
		Description:         req.Description,
		AppType:             req.AppType,
		ExternalID:          req.ExternalID,
		OwnerIDs:            req.OwnerIDs,
		RequiresApproval:    true,
		IsActive:            true,
		// Three-factor classification fields
		DataSensitivity:     dataSensitivity,
		ToolType:            toolType,
		BusinessCriticality: businessCriticality,
		// Derived criticality: max comes from criticality level, default from three-factor calc
		CriticalityLevel:           criticalityLevel,
		MaxAccessDurationHours:     criticalityConfig.MaxHours,
		DefaultAccessDurationHours: int(defaultDuration.Hours()),
	}

	if req.RequiresApproval != nil {
		app.RequiresApproval = *req.RequiresApproval
	}

	if err := h.appRepo.Create(r.Context(), app); err != nil {
		response.InternalServerError(w, "failed to create application")
		return
	}

	// Return with expiration options
	resp := &ApplicationWithExpiration{
		Application:       app,
		ExpirationOptions: app.GetExpirationOptions(),
	}

	response.Created(w, resp)
}

type updateApplicationRequest struct {
	Name                *string                         `json:"name"`
	Description         *string                         `json:"description"`
	ExternalID          *string                         `json:"external_id"`
	OwnerIDs            []string                        `json:"owner_ids"`
	RequiresApproval    *bool                           `json:"requires_approval"`
	IsActive            *bool                           `json:"is_active"`
	DataSensitivity     *models.DataSensitivity         `json:"data_sensitivity"`
	ToolType            *models.ToolType                `json:"tool_type"`
	BusinessCriticality *models.BusinessCriticality     `json:"business_criticality"`
}

// Update handles PATCH /api/v1/applications/{id}.
func (h *ApplicationHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "invalid application ID")
		return
	}

	app, err := h.appRepo.GetByID(r.Context(), id)
	if err != nil {
		response.NotFound(w, "application not found")
		return
	}

	var req updateApplicationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if req.Name != nil {
		app.Name = *req.Name
	}
	if req.Description != nil {
		app.Description = *req.Description
	}
	if req.ExternalID != nil {
		app.ExternalID = *req.ExternalID
	}
	if req.OwnerIDs != nil {
		app.OwnerIDs = req.OwnerIDs
	}
	if req.RequiresApproval != nil {
		app.RequiresApproval = *req.RequiresApproval
	}
	if req.IsActive != nil {
		app.IsActive = *req.IsActive
	}

	// Update three-factor classification fields if provided
	needsRecalculation := false

	if req.DataSensitivity != nil {
		if err := models.ValidateDataSensitivity(*req.DataSensitivity); err != nil {
			response.BadRequest(w, err.Error())
			return
		}
		app.DataSensitivity = *req.DataSensitivity
		needsRecalculation = true
	}
	if req.ToolType != nil {
		if err := models.ValidateToolType(*req.ToolType); err != nil {
			response.BadRequest(w, err.Error())
			return
		}
		app.ToolType = *req.ToolType
		needsRecalculation = true
	}
	if req.BusinessCriticality != nil {
		if err := models.ValidateBusinessCriticality(*req.BusinessCriticality); err != nil {
			response.BadRequest(w, err.Error())
			return
		}
		app.BusinessCriticality = *req.BusinessCriticality
		needsRecalculation = true
	}

	// Recalculate derived criticality if any classification field changed
	if needsRecalculation {
		criticalityLevel, defaultDuration := models.DetermineCriticality(
			app.DataSensitivity,
			app.ToolType,
			app.BusinessCriticality,
		)
		criticalityConfig := models.GetCriticalityConfig(criticalityLevel)
		app.CriticalityLevel = criticalityLevel
		app.MaxAccessDurationHours = criticalityConfig.MaxHours
		app.DefaultAccessDurationHours = int(defaultDuration.Hours())
	}

	if err := h.appRepo.Update(r.Context(), app); err != nil {
		response.InternalServerError(w, "failed to update application")
		return
	}

	// Return with expiration options
	resp := &ApplicationWithExpiration{
		Application:       app,
		ExpirationOptions: app.GetExpirationOptions(),
	}

	response.Success(w, resp)
}

// GenerateTerraform handles POST /api/v1/applications/{id}/generate-terraform.
func (h *ApplicationHandler) GenerateTerraform(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "invalid application ID")
		return
	}

	if _, err := h.appRepo.GetByID(r.Context(), id); err != nil {
		response.NotFound(w, "application not found")
		return
	}

	userID, _ := middleware.GetUserID(r.Context())

	ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
	defer cancel()

	prURL, err := h.tfGenService.GenerateAndPR(ctx, id, userID)
	if err != nil {
		response.InternalServerError(w, "failed to generate terraform: "+err.Error())
		return
	}

	response.Success(w, map[string]string{"pr_url": prURL})
}

// Delete handles DELETE /api/v1/applications/{id}.
func (h *ApplicationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		response.BadRequest(w, "invalid application ID")
		return
	}

	// Check if application exists
	app, err := h.appRepo.GetByID(r.Context(), id)
	if err != nil {
		response.NotFound(w, "application not found")
		return
	}

	// Check if application has any associated roles with active access requests
	// TODO: Add validation to prevent deletion if there are active access requests
	// For now, we'll allow deletion (GORM will handle cascading via foreign key constraints)

	// Delete the application
	if err := h.appRepo.Delete(r.Context(), id); err != nil {
		response.InternalServerError(w, "failed to delete application")
		return
	}

	response.Success(w, map[string]string{
		"message": "Application deleted successfully",
		"deleted_application": app.Name,
	})
}