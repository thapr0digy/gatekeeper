package database

import (
	"fmt"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewPostgreSQL() (*gorm.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return nil, fmt.Errorf("DATABASE_URL environment variable is required")
	}

	return NewPostgreSQLWithConfig(dsn)
}

func NewPostgreSQLWithConfig(dsn string) (*gorm.DB, error) {
	if dsn == "" {
		return nil, fmt.Errorf("database URL is required")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		// Use UTC for all GORM-managed timestamps (autoCreateTime, autoUpdateTime)
		// to avoid timezone mismatches when PostgreSQL TIMESTAMP columns strip tz info.
		NowFunc: func() time.Time {
			return time.Now().UTC()
		},
		// Disable FK constraint creation during AutoMigrate.
		// Models now carry gorm:"type:uuid" tags so GORM maps columns correctly,
		// but this flag is kept for safety with self-referential (e.g. User.ManagerID)
		// and many-to-many relationships where migration order matters.
		// FK constraints from the original SQL migrations remain intact.
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	return db, nil
}
