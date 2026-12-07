package database

import (
	"fmt"
	"os"

	"gorm.io/gorm"
)

type Config interface {
	GetDBDriver() string
	GetDBPath() string
	GetDatabaseURL() string
}

func NewDatabase() (*gorm.DB, error) {
	driver := os.Getenv("DB_DRIVER")

	switch driver {
	case "postgres":
		return NewPostgreSQL()
	case "sqlite", "":
		return NewSQLite() // existing function
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", driver)
	}
}

func NewDatabaseWithConfig(config Config) (*gorm.DB, error) {
	switch config.GetDBDriver() {
	case "postgres":
		return NewPostgreSQLWithConfig(config.GetDatabaseURL())
	case "sqlite", "":
		return NewSQLiteWithConfig(config.GetDBPath())
	default:
		return nil, fmt.Errorf("unsupported database driver: %s", config.GetDBDriver())
	}
}
