package handlers

import (
	"bytes"
	"context"
	"errors"
	"log"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/yourorg/gatekeeper/internal/models"
)

func TestParsePageParams(t *testing.T) {
	tests := []struct {
		name        string
		query       string
		wantPage    int
		wantPerPage int
	}{
		{"defaults", "", 1, 20},
		{"valid values", "?page=3&per_page=50", 3, 50},
		{"max per_page accepted", "?per_page=100", 1, 100},
		{"per_page over max ignored", "?per_page=101", 1, 20},
		{"zero and negative ignored", "?page=0&per_page=-5", 1, 20},
		{"non-numeric ignored", "?page=abc&per_page=xyz", 1, 20},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/items"+tt.query, nil)

			page, perPage := parsePageParams(r)
			assert.Equal(t, tt.wantPage, page)
			assert.Equal(t, tt.wantPerPage, perPage)

			pagination := parsePagination(r)
			assert.Equal(t, (tt.wantPage-1)*tt.wantPerPage, pagination.Offset)
			assert.Equal(t, tt.wantPerPage, pagination.Limit)
		})
	}
}

func TestPaginationMeta(t *testing.T) {
	tests := []struct {
		name           string
		page, perPage  int
		total          int64
		wantTotalPages int
		wantNext       bool
		wantPrev       bool
	}{
		{"empty", 1, 20, 0, 0, false, false},
		{"single partial page", 1, 20, 5, 1, false, false},
		{"first of several", 1, 20, 45, 3, true, false},
		{"middle page", 2, 20, 45, 3, true, true},
		{"last page exact fit", 2, 20, 40, 2, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			meta := paginationMeta(tt.page, tt.perPage, tt.total)
			assert.Equal(t, map[string]interface{}{
				"current_page": tt.page,
				"per_page":     tt.perPage,
				"total_count":  tt.total,
				"total_pages":  tt.wantTotalPages,
				"has_next":     tt.wantNext,
				"has_prev":     tt.wantPrev,
			}, meta)
		})
	}
}

func TestRecordAudit(t *testing.T) {
	tests := []struct {
		name    string
		repoErr error
		wantLog string
	}{
		{"successful write logs nothing", nil, ""},
		{"failed write is logged", errors.New("db down"), "Failed to record audit log access_request.create on access_request: db down"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var logged bytes.Buffer
			log.SetOutput(&logged)
			t.Cleanup(func() { log.SetOutput(os.Stderr) })

			entry := models.NewAuditLog(nil, models.AuditActionAccessRequestCreate, models.ResourceTypeAccessRequest, nil)
			recordAudit(context.Background(), &stubAuditRepo{err: tt.repoErr}, entry)

			if tt.wantLog == "" {
				assert.Empty(t, logged.String())
			} else {
				assert.Contains(t, logged.String(), tt.wantLog)
			}
		})
	}
}
