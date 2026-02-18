package database

import (
	"fmt"
	"os"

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
		// Disable FK constraint creation during AutoMigrate.
		// The DB was created via SQL migrations with UUID types, but GORM models use
		// Go string (maps to text). Without this flag, GORM tries to ALTER existing
		// tables to reconcile types when creating new tables with FK references.
		// FK constraints from the original migrations remain intact.
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
	}

	return db, nil
}