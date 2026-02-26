package services

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGoogleAPIError_Retryable(t *testing.T) {
	err := &GoogleAPIError{StatusCode: 429, Message: "rate limit"}
	assert.True(t, err.IsRetryable())

	err = &GoogleAPIError{StatusCode: 503, Message: "service unavailable"}
	assert.True(t, err.IsRetryable())
}

func TestGoogleAPIError_Permanent(t *testing.T) {
	err := &GoogleAPIError{StatusCode: 404, Message: "not found"}
	assert.False(t, err.IsRetryable())
	assert.True(t, err.IsNotFound())

	err = &GoogleAPIError{StatusCode: 403, Message: "forbidden"}
	assert.False(t, err.IsRetryable())
}

func TestClassifyError_GenericError(t *testing.T) {
	result := classifyError(errors.New("connection refused"))
	assert.True(t, result.IsRetryable())
}

func TestClassifyError_NilError(t *testing.T) {
	result := classifyError(nil)
	assert.Nil(t, result)
}
