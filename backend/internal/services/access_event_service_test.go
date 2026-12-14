package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
	"gorm.io/gorm"
)

// fakeMappingRepo returns mapping, or lookupErr when set, for every lookup.
type fakeMappingRepo struct {
	repositories.ApplicationGroupMappingRepository
	mapping   *models.ApplicationGroupMapping
	lookupErr error
}

func (r fakeMappingRepo) GetByApplicationRole(context.Context, string, string) (*models.ApplicationGroupMapping, error) {
	if r.lookupErr != nil {
		return nil, r.lookupErr
	}
	return r.mapping, nil
}

type fakeEventUserRepo struct{ repositories.UserRepository }

func (fakeEventUserRepo) GetByID(_ context.Context, id string) (*models.User, error) {
	return &models.User{ID: id, Email: id + "@example.com"}, nil
}

type fakeEventUserRoleRepo struct {
	repositories.UserRoleRepository
}

func (fakeEventUserRoleRepo) UpdateProvisioningStatus(context.Context, string, string, string) error {
	return nil
}

func TestAccessEventService_MappingLookup(t *testing.T) {
	publishers := map[string]func(AccessEventService, context.Context, string, string, string) error{
		"granted": AccessEventService.PublishGranted,
		"revoked": AccessEventService.PublishRevoked,
		"expired": AccessEventService.PublishExpired,
	}
	cases := map[string]struct {
		repo          fakeMappingRepo
		wantErr       bool
		wantGroupCall bool
	}{
		"mapping found changes the group": {
			repo:          fakeMappingRepo{mapping: &models.ApplicationGroupMapping{GoogleGroupEmail: "eng@example.com"}},
			wantGroupCall: true,
		},
		"no mapping is skipped without error": {
			repo: fakeMappingRepo{lookupErr: gorm.ErrRecordNotFound},
		},
		"lookup failure is returned, not skipped": {
			repo:    fakeMappingRepo{lookupErr: errTransient},
			wantErr: true,
		},
	}

	for pubName, publish := range publishers {
		for caseName, tc := range cases {
			t.Run(pubName+"/"+caseName, func(t *testing.T) {
				groups := &mockGroupSvc{}
				groups.On("AddUserToGroup", mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()
				groups.On("RemoveUserFromGroup", mock.Anything, mock.Anything, mock.Anything).Return(nil).Maybe()
				svc := NewDirectAccessEventService(fakeEventUserRepo{}, tc.repo, groups, nil, fakeEventUserRoleRepo{})

				err := publish(svc, context.Background(), "user-1", "role-1", "app-1")

				if tc.wantErr {
					require.ErrorIs(t, err, errTransient)
				} else {
					require.NoError(t, err)
				}
				assert.Equal(t, tc.wantGroupCall, len(groups.Calls) == 1)
			})
		}
	}
}
