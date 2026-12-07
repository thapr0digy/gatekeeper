package services

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// --- Mock implementations ---

// mockTerraformResourceRepo implements repositories.TerraformResourceRepository.
type mockTerraformResourceRepo struct {
	resources map[string]*models.TerraformResource // keyed by terraform_key
	created   []*models.TerraformResource
}

func newMockTerraformResourceRepo() *mockTerraformResourceRepo {
	return &mockTerraformResourceRepo{
		resources: make(map[string]*models.TerraformResource),
	}
}

func (m *mockTerraformResourceRepo) Create(_ context.Context, r *models.TerraformResource) error {
	m.created = append(m.created, r)
	return nil
}
func (m *mockTerraformResourceRepo) GetByID(_ context.Context, id string) (*models.TerraformResource, error) {
	return nil, nil
}
func (m *mockTerraformResourceRepo) Update(_ context.Context, r *models.TerraformResource) error {
	return nil
}
func (m *mockTerraformResourceRepo) Delete(_ context.Context, id string) error { return nil }
func (m *mockTerraformResourceRepo) GetByTerraformKey(_ context.Context, provider, terraformKey string) (*models.TerraformResource, error) {
	return nil, nil
}
func (m *mockTerraformResourceRepo) GetByExternalID(_ context.Context, provider, externalID string) (*models.TerraformResource, error) {
	return nil, nil
}
func (m *mockTerraformResourceRepo) GetByProvider(_ context.Context, provider string) ([]*models.TerraformResource, error) {
	return nil, nil
}
func (m *mockTerraformResourceRepo) GetByResourceType(_ context.Context, provider, resourceType string) ([]*models.TerraformResource, error) {
	return nil, nil
}
func (m *mockTerraformResourceRepo) GetAll(_ context.Context) ([]*models.TerraformResource, error) {
	return nil, nil
}
func (m *mockTerraformResourceRepo) GetExistingResourcesByProvider(_ context.Context, provider string) (map[string]*models.TerraformResource, error) {
	result := make(map[string]*models.TerraformResource)
	for k, v := range m.resources {
		if v.Provider == provider {
			result[k] = v
		}
	}
	return result, nil
}
func (m *mockTerraformResourceRepo) CreateBatch(_ context.Context, resources []*models.TerraformResource) error {
	return nil
}
func (m *mockTerraformResourceRepo) UpdateBatch(_ context.Context, resources []*models.TerraformResource) error {
	return nil
}

// mockSyncOperationRepo implements repositories.TerraformSyncOperationRepository.
type mockSyncOperationRepo struct {
	operations []*models.TerraformSyncOperation
}

func (m *mockSyncOperationRepo) Create(_ context.Context, op *models.TerraformSyncOperation) error {
	op.ID = "test-op-id"
	m.operations = append(m.operations, op)
	return nil
}
func (m *mockSyncOperationRepo) GetByID(_ context.Context, id string) (*models.TerraformSyncOperation, error) {
	return nil, nil
}
func (m *mockSyncOperationRepo) Update(_ context.Context, op *models.TerraformSyncOperation) error {
	return nil
}
func (m *mockSyncOperationRepo) GetLatest(_ context.Context, provider *string) (*models.TerraformSyncOperation, error) {
	return nil, nil
}
func (m *mockSyncOperationRepo) GetLatestByProvider(_ context.Context, provider string) (*models.TerraformSyncOperation, error) {
	return nil, nil
}
func (m *mockSyncOperationRepo) List(_ context.Context, limit int) ([]*models.TerraformSyncOperation, error) {
	return nil, nil
}

// mockApplicationRepo implements repositories.ApplicationRepository.
type mockApplicationRepo struct {
	apps []*models.Application
}

func (m *mockApplicationRepo) Create(_ context.Context, app *models.Application) error {
	if app.ID == "" {
		app.ID = "test-app-id"
	}
	m.apps = append(m.apps, app)
	return nil
}
func (m *mockApplicationRepo) GetByID(_ context.Context, id string) (*models.Application, error) {
	return nil, nil
}
func (m *mockApplicationRepo) GetByExternalID(_ context.Context, externalID string) (*models.Application, error) {
	return nil, nil
}
func (m *mockApplicationRepo) Update(_ context.Context, app *models.Application) error { return nil }
func (m *mockApplicationRepo) Delete(_ context.Context, id string) error               { return nil }
func (m *mockApplicationRepo) List(_ context.Context, filter *repositories.ApplicationFilter) ([]*models.Application, error) {
	return nil, nil
}
func (m *mockApplicationRepo) GetByOwner(_ context.Context, ownerID string) ([]*models.Application, error) {
	return nil, nil
}
func (m *mockApplicationRepo) GetByType(_ context.Context, appType string) ([]*models.Application, error) {
	// Return existing apps that match, or empty slice to trigger auto-creation
	var result []*models.Application
	for _, a := range m.apps {
		if string(a.AppType) == appType {
			result = append(result, a)
		}
	}
	return result, nil
}

// mockRoleRepo implements repositories.RoleRepository.
type mockRoleRepo struct {
	roles []*models.Role
}

func (m *mockRoleRepo) Create(_ context.Context, role *models.Role) error {
	if role.ID == "" {
		role.ID = "test-role-id"
	}
	m.roles = append(m.roles, role)
	return nil
}
func (m *mockRoleRepo) GetByID(_ context.Context, id string) (*models.Role, error) {
	return nil, nil
}
func (m *mockRoleRepo) GetByName(_ context.Context, name string) (*models.Role, error) {
	for _, r := range m.roles {
		if r.Name == name {
			return r, nil
		}
	}
	return nil, nil
}
func (m *mockRoleRepo) Update(_ context.Context, role *models.Role) error { return nil }
func (m *mockRoleRepo) Delete(_ context.Context, id string) error         { return nil }
func (m *mockRoleRepo) List(_ context.Context, applicationID string) ([]*models.Role, error) {
	return nil, nil
}
func (m *mockRoleRepo) AssignToUser(_ context.Context, userID, roleID, grantedBy string) error {
	return nil
}
func (m *mockRoleRepo) AssignToUserBySystem(_ context.Context, userID, roleID string) error {
	return nil
}
func (m *mockRoleRepo) RevokeFromUser(_ context.Context, userID, roleID string) error { return nil }
func (m *mockRoleRepo) GetUserRoles(_ context.Context, userID string) ([]*models.Role, error) {
	return nil, nil
}
func (m *mockRoleRepo) GetByTerraformKey(_ context.Context, terraformKey string) (*models.Role, error) {
	return nil, nil
}
func (m *mockRoleRepo) GetByExternalResourceID(_ context.Context, provider, externalResourceID string) (*models.Role, error) {
	return nil, nil
}
func (m *mockRoleRepo) GetByProvider(_ context.Context, provider string) ([]*models.Role, error) {
	return nil, nil
}

// mockAuditLogRepo implements repositories.AuditLogRepository.
type mockAuditLogRepo struct{}

func (m *mockAuditLogRepo) Create(_ context.Context, log *models.AuditLog) error { return nil }
func (m *mockAuditLogRepo) GetByID(_ context.Context, id string) (*models.AuditLog, error) {
	return nil, nil
}
func (m *mockAuditLogRepo) List(_ context.Context, filter *repositories.AuditLogFilter, limit, offset int) ([]*models.AuditLog, int64, error) {
	return nil, 0, nil
}
func (m *mockAuditLogRepo) GetByUser(_ context.Context, userID string, limit int) ([]*models.AuditLog, error) {
	return nil, nil
}
func (m *mockAuditLogRepo) GetByResource(_ context.Context, resourceType models.ResourceType, resourceID string) ([]*models.AuditLog, error) {
	return nil, nil
}
func (m *mockAuditLogRepo) CountByActions(_ context.Context, _ []models.AuditAction, _ *time.Time) (map[models.AuditAction]int64, error) {
	return nil, nil
}

// --- Tests ---

func TestSyncFromOutputs_GitHubTeams(t *testing.T) {
	terraformResourceRepo := newMockTerraformResourceRepo()
	syncOpRepo := &mockSyncOperationRepo{}
	appRepo := &mockApplicationRepo{}
	roleRepo := &mockRoleRepo{}
	auditRepo := &mockAuditLogRepo{}

	svc := NewTerraformSyncService(
		terraformResourceRepo,
		syncOpRepo,
		roleRepo,
		appRepo,
		auditRepo,
		nil, // appGroupMappingRepo not needed for GitHub teams
		// AutoCreateApps must be true so syncGitHubTeam can create the GitHub
		// application and associated role when they don't already exist.
		&TerraformSyncConfig{AutoCreateApps: true},
		slog.Default(),
	)

	outputs := map[string]any{
		"github_teams": map[string]any{
			"value": map[string]any{
				"engineering": map[string]any{
					"id":          "12345",
					"name":        "Engineering",
					"description": "Core engineering team",
				},
			},
		},
	}

	result, err := svc.SyncFromOutputs(context.Background(), outputs, "webhook")
	if err != nil {
		t.Fatalf("SyncFromOutputs returned unexpected error: %v", err)
	}
	if result == nil {
		t.Fatal("SyncFromOutputs returned nil result")
	}
	if result.Operation == nil {
		t.Fatal("expected non-nil Operation on result")
	}
	if result.Operation.TriggeredBy != "webhook" {
		t.Errorf("expected TriggeredBy=webhook, got %s", result.Operation.TriggeredBy)
	}
	if result.ResourcesCreated != 1 {
		t.Errorf("expected 1 resource created, got %d", result.ResourcesCreated)
	}
	if result.RolesCreated != 1 {
		t.Errorf("expected 1 role created, got %d", result.RolesCreated)
	}
	if len(result.Errors) != 0 {
		t.Errorf("expected no errors, got %v", result.Errors)
	}
}

func TestSyncFromOutputs_EmptyOutputs(t *testing.T) {
	syncOpRepo := &mockSyncOperationRepo{}

	svc := NewTerraformSyncService(
		newMockTerraformResourceRepo(),
		syncOpRepo,
		&mockRoleRepo{},
		&mockApplicationRepo{},
		&mockAuditLogRepo{},
		nil, // appGroupMappingRepo not needed for empty outputs
		&TerraformSyncConfig{},
		slog.Default(),
	)

	result, err := svc.SyncFromOutputs(context.Background(), map[string]any{}, "scheduled")
	if err != nil {
		t.Fatalf("SyncFromOutputs returned unexpected error: %v", err)
	}
	if result == nil {
		t.Fatal("SyncFromOutputs returned nil result")
	}
	if result.ResourcesCreated != 0 {
		t.Errorf("expected 0 resources created, got %d", result.ResourcesCreated)
	}
	if result.ResourcesUpdated != 0 {
		t.Errorf("expected 0 resources updated, got %d", result.ResourcesUpdated)
	}
	if result.RolesCreated != 0 {
		t.Errorf("expected 0 roles created, got %d", result.RolesCreated)
	}
	if result.Operation.TriggeredBy != "scheduled" {
		t.Errorf("expected TriggeredBy=scheduled, got %s", result.Operation.TriggeredBy)
	}
	if result.Operation.Status != "completed" {
		t.Errorf("expected status=completed, got %s", result.Operation.Status)
	}
}
