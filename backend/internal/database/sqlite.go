package database

import (
	"fmt"
	"os"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func NewSQLite() (*gorm.DB, error) {
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "gatekeeper.db" // default value
	}

	return NewSQLiteWithConfig(dbPath)
}

func NewSQLiteWithConfig(dbPath string) (*gorm.DB, error) {
	if dbPath == "" {
		dbPath = "gatekeeper.db" // default value
	}

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("failed to connect to SQLite: %w", err)
	}

	// Enable foreign keys for SQLite
	db.Exec("PRAGMA foreign_keys = ON")

	return db, nil
}
