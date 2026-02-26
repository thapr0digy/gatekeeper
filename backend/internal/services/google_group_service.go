package services

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"

	admin "google.golang.org/api/admin/directory/v1"
	"google.golang.org/api/googleapi"
)

// GoogleAPIError wraps Google API errors with classification methods
// for retry and not-found detection.
type GoogleAPIError struct {
	StatusCode int
	Message    string
	Err        error
}

func (e *GoogleAPIError) Error() string {
	return fmt.Sprintf("google api error (status %d): %s", e.StatusCode, e.Message)
}

func (e *GoogleAPIError) Unwrap() error {
	return e.Err
}

func (e *GoogleAPIError) IsRetryable() bool {
	switch e.StatusCode {
	case http.StatusTooManyRequests, http.StatusInternalServerError,
		http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	case 0:
		return true // Network errors (no HTTP status)
	}
	return false
}

func (e *GoogleAPIError) IsNotFound() bool {
	return e.StatusCode == http.StatusNotFound
}

func classifyError(err error) *GoogleAPIError {
	if err == nil {
		return nil
	}
	var gErr *googleapi.Error
	if errors.As(err, &gErr) {
		return &GoogleAPIError{StatusCode: gErr.Code, Message: gErr.Message, Err: err}
	}
	return &GoogleAPIError{StatusCode: 0, Message: err.Error(), Err: err}
}

type googleAdminGroupService struct {
	adminService *admin.Service
}

// NewGoogleAdminGroupService creates a TerraformGroupService backed by the
// Google Admin SDK Directory API for managing group membership.
func NewGoogleAdminGroupService(adminService *admin.Service) TerraformGroupService {
	return &googleAdminGroupService{adminService: adminService}
}

func (s *googleAdminGroupService) AddUserToGroup(ctx context.Context, userEmail, groupEmail string) error {
	member := &admin.Member{Email: userEmail, Role: "MEMBER"}
	_, err := s.adminService.Members.Insert(groupEmail, member).Context(ctx).Do()
	if err != nil {
		apiErr := classifyError(err)
		if apiErr.StatusCode == http.StatusConflict {
			log.Printf("User %s already in group %s, treating as success", userEmail, groupEmail)
			return nil
		}
		return apiErr
	}
	log.Printf("Added %s to group %s", userEmail, groupEmail)
	return nil
}

func (s *googleAdminGroupService) RemoveUserFromGroup(ctx context.Context, userEmail, groupEmail string) error {
	err := s.adminService.Members.Delete(groupEmail, userEmail).Context(ctx).Do()
	if err != nil {
		apiErr := classifyError(err)
		if apiErr.IsNotFound() {
			log.Printf("User %s not in group %s, treating as success", userEmail, groupEmail)
			return nil
		}
		return apiErr
	}
	log.Printf("Removed %s from group %s", userEmail, groupEmail)
	return nil
}
