package database

import (
	"fmt"

	"ecommerce-challenge/internal/order"
	"ecommerce-challenge/internal/product"

	"gorm.io/gorm"
)

func Migrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&product.Product{},
		&order.Order{},
		&order.OrderItem{},
	); err != nil {
		return fmt.Errorf(
			"failed to run database migrations: %w",
			err,
		)
	}

	return nil
}
