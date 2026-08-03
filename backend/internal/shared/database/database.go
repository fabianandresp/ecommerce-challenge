package database

import (
	"fmt"

	"ecommerce-challenge/internal/shared/config"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func Connect(cfg *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(
		sqlite.Open(cfg.DatabasePath),
		&gorm.Config{},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to connect to SQLite: %w", err)
	}

	return db, nil
}
