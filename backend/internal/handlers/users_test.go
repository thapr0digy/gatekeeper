package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/yourorg/gatekeeper/internal/models"
	"github.com/yourorg/gatekeeper/internal/repositories"
)

// stubUserRepo records the page arguments ListUsers passes to List; the
// other UserRepository methods are not called by these tests.
type stubUserRepo struct {
	repositories.UserRepository
	lastPage    int
	lastPerPage int
}

func (s *stubUserRepo) List(_ context.Context, _ *repositories.UserFilter, page, perPage int) ([]*models.User, int64, error) {
	s.lastPage = page
	s.lastPerPage = perPage
	return []*models.User{}, 0, nil
}

func TestUserHandler_ListUsers_Pagination(t *testing.T) {
	tests := []struct {
		name        string
		query       string
		wantPage    int
		wantPerPage int
	}{
		{"defaults", "", 1, 20},
		{"valid values", "?page=3&per_page=50", 3, 50},
		{"hierarchy view loads 1000", "?per_page=1000", 1, 1000},
		{"per_page over 1000 ignored", "?per_page=1001", 1, 20},
		{"zero and negative ignored", "?page=0&per_page=-5", 1, 20},
		{"non-numeric ignored", "?page=abc&per_page=xyz", 1, 20},
		{"page beyond int range ignored", "?page=99999999999999999999", 1, 20},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &stubUserRepo{}
			handler := NewUserHandler(repo, nil)

			rr := httptest.NewRecorder()
			handler.ListUsers(rr, httptest.NewRequest(http.MethodGet, "/api/v1/users"+tt.query, nil))

			assert.Equal(t, http.StatusOK, rr.Code)
			assert.Equal(t, tt.wantPage, repo.lastPage)
			assert.Equal(t, tt.wantPerPage, repo.lastPerPage)
		})
	}
}
