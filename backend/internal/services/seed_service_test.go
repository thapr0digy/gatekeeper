package services

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"gorm.io/gorm"
)

var errTransient = errors.New("connection reset by peer")

// seedAppRepo is a map-backed ApplicationRepository that, like the GORM one,
// returns gorm.ErrRecordNotFound for a missing record. lookupErr, when set,
// replaces every lookup result. Methods the seed does not call are left nil.
type seedAppRepo struct {
	repositories.ApplicationRepository
	byExternalID map[string]*models.Application
	lookupErr    error
	creates      int
}

func newSeedAppRepo() *seedAppRepo {
	return &seedAppRepo{byExternalID: map[string]*models.Application{}}
}

func (r *seedAppRepo) GetByExternalID(_ context.Context, externalID string) (*models.Application, error) {
	if r.lookupErr != nil {
		return nil, r.lookupErr
	}
	if app, ok := r.byExternalID[externalID]; ok {
		return app, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (r *seedAppRepo) Create(_ context.Context, app *models.Application) error {
	r.creates++
	app.ID = fmt.Sprintf("app-%d", r.creates)
	r.byExternalID[app.ExternalID] = app
	return nil
}

type seedRoleRepo struct {
	repositories.RoleRepository
	byName    map[string]*models.Role
	lookupErr error
	creates   int
	updates   int
}

func newSeedRoleRepo() *seedRoleRepo {
	return &seedRoleRepo{byName: map[string]*models.Role{}}
}

func (r *seedRoleRepo) GetByName(_ context.Context, name string) (*models.Role, error) {
	if r.lookupErr != nil {
		return nil, r.lookupErr
	}
	if role, ok := r.byName[name]; ok {
		return role, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (r *seedRoleRepo) Create(_ context.Context, role *models.Role) error {
	r.creates++
	role.ID = fmt.Sprintf("role-%d", r.creates)
	r.byName[role.Name] = role
	return nil
}

func (r *seedRoleRepo) Update(_ context.Context, role *models.Role) error {
	r.updates++
	r.byName[role.Name] = role
	return nil
}

func (r *seedRoleRepo) GetUserRoles(context.Context, string) ([]*models.Role, error) {
	return nil, nil
}

type seedUserRepo struct{ repositories.UserRepository }

func (seedUserRepo) List(context.Context, *repositories.UserFilter, int, int) ([]*models.User, int64, error) {
	return nil, 0, nil
}

func newTestSeedService(apps *seedAppRepo, roles *seedRoleRepo) *SeedService {
	return NewSeedService(apps, roles, seedUserRepo{}, nil, nil, "", "acme")
}

func TestIsNotFound_OnlyRecordNotFoundMeansMissing(t *testing.T) {
	assert.True(t, isNotFound(gorm.ErrRecordNotFound))
	assert.True(t, isNotFound(fmt.Errorf("wrapped: %w", gorm.ErrRecordNotFound)))
	assert.False(t, isNotFound(errTransient))
	assert.False(t, isNotFound(nil))
}

func TestSeed_TransientAppLookupErrorNeverCreatesApplication(t *testing.T) {
	seeders := map[string]func(*SeedService, context.Context) error{
		"github":     (*SeedService).seedGitHubApplication,
		"gatekeeper": (*SeedService).seedGatekeeperApplication,
	}
	for name, seed := range seeders {
		t.Run(name, func(t *testing.T) {
			apps, roles := newSeedAppRepo(), newSeedRoleRepo()
			apps.lookupErr = errTransient

			err := seed(newTestSeedService(apps, roles), context.Background())

			assert.ErrorIs(t, err, errTransient)
			assert.Zero(t, apps.creates)
			assert.Zero(t, roles.creates)
		})
	}
}

func TestSeed_TransientRoleLookupErrorNeverCreatesRole(t *testing.T) {
	seeders := map[string]func(*SeedService, context.Context) error{
		"github":     (*SeedService).seedGitHubApplication,
		"gatekeeper": (*SeedService).seedGatekeeperApplication,
	}
	for name, seed := range seeders {
		t.Run(name, func(t *testing.T) {
			apps, roles := newSeedAppRepo(), newSeedRoleRepo()
			roles.lookupErr = errTransient

			err := seed(newTestSeedService(apps, roles), context.Background())

			assert.ErrorIs(t, err, errTransient)
			assert.Zero(t, roles.creates)
		})
	}
}

func TestSeedGitHubApplication_CreatesOnceThenIsIdempotent(t *testing.T) {
	apps, roles := newSeedAppRepo(), newSeedRoleRepo()
	svc := newTestSeedService(apps, roles)
	ctx := context.Background()

	require.NoError(t, svc.seedGitHubApplication(ctx))
	app := apps.byExternalID["acme"]
	require.NotNil(t, app)
	assert.Equal(t, "GitHub organization access for acme", app.Description)
	assert.Equal(t, 8, roles.creates)
	devTeam := roles.byName["dev-team"]
	require.NotNil(t, devTeam)
	assert.Equal(t, app.ID, devTeam.ApplicationID)
	assert.Equal(t, "github_team.dev-team", devTeam.TerraformResource)
	assert.Equal(t, "push", devTeam.Permission)

	require.NoError(t, svc.seedGitHubApplication(ctx))
	assert.Equal(t, 1, apps.creates)
	assert.Equal(t, 8, roles.creates)
	assert.Zero(t, roles.updates)
}

func TestSeedGitHubApplication_ReconcilesDriftedRole(t *testing.T) {
	apps, roles := newSeedAppRepo(), newSeedRoleRepo()
	roles.byName["infra-team"] = &models.Role{
		ID: "existing", Name: "infra-team", ApplicationID: "old-app",
		Description: "stale", TerraformResource: "stale", Permission: "pull",
	}

	require.NoError(t, newTestSeedService(apps, roles).seedGitHubApplication(context.Background()))

	infra := roles.byName["infra-team"]
	assert.Equal(t, "existing", infra.ID)
	assert.Equal(t, apps.byExternalID["acme"].ID, infra.ApplicationID)
	assert.Equal(t, "Infra Team", infra.Description)
	assert.Equal(t, "github_team.infra-team", infra.TerraformResource)
	assert.Equal(t, "maintain", infra.Permission)
	assert.Equal(t, 1, roles.updates)
	assert.Equal(t, 7, roles.creates)
}

// The Gatekeeper seed owns description, application and permission only; it must
// leave a TerraformResource set elsewhere untouched.
func TestSeedGatekeeperApplication_ReconcilesOnlyOwnedFields(t *testing.T) {
	apps, roles := newSeedAppRepo(), newSeedRoleRepo()
	roles.byName["Gatekeeper Admin"] = &models.Role{
		ID: "existing", Name: "Gatekeeper Admin", Description: "stale",
		Permission: "user", TerraformResource: "set-by-terraform",
	}

	require.NoError(t, newTestSeedService(apps, roles).seedGatekeeperApplication(context.Background()))

	admin := roles.byName["Gatekeeper Admin"]
	assert.Equal(t, "Administrator access to Gatekeeper", admin.Description)
	assert.Equal(t, "admin", admin.Permission)
	assert.Equal(t, apps.byExternalID["gatekeeper"].ID, admin.ApplicationID)
	assert.Equal(t, "set-by-terraform", admin.TerraformResource)
	assert.Equal(t, 1, roles.creates, "only Gatekeeper User is new")
	assert.Equal(t, 1, roles.updates)
}
