package repositories

import (
	"errors"

	"gorm.io/gorm"
)

// IsNotFound reports whether a repository lookup failed only because the record
// does not exist. Any other error (timeout, lost connection) is not "not found",
// so callers must not treat it as a missing record.
func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
