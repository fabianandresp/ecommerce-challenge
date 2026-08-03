package order

import (
	"errors"
	"fmt"

	"ecommerce-challenge/internal/product"

	"gorm.io/gorm"
)

type Repository interface {
	CreatePurchase(
		productID uint,
		quantity int,
		transactionID string,
	) (*Order, error)

	GetByID(id uint) (*Order, error)
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{
		db: db,
	}
}

func (r *repository) CreatePurchase(
	productID uint,
	quantity int,
	transactionID string,
) (*Order, error) {
	var createdOrder Order

	err := r.db.Transaction(func(tx *gorm.DB) error {
		var selectedProduct product.Product

		err := tx.First(&selectedProduct, productID).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return product.ErrProductNotFound
		}

		if err != nil {
			return err
		}

		result := tx.Model(&product.Product{}).
			Where(
				"id = ? AND stock >= ?",
				productID,
				quantity,
			).
			UpdateColumn(
				"stock",
				gorm.Expr("stock - ?", quantity),
			)

		if result.Error != nil {
			return result.Error
		}

		if result.RowsAffected == 0 {
			return ErrInsufficientStock
		}

		itemTotal := selectedProduct.PriceCents * int64(quantity)

		createdOrder = Order{
			Status:               "paid",
			TotalCents:           itemTotal,
			PaymentTransactionID: transactionID,
		}

		if err := tx.Create(&createdOrder).Error; err != nil {
			return fmt.Errorf("failed to create order: %w", err)
		}

		item := OrderItem{
			OrderID:        createdOrder.ID,
			ProductID:      selectedProduct.ID,
			ProductName:    selectedProduct.Name,
			ProductSKU:     selectedProduct.SKU,
			Quantity:       quantity,
			UnitPriceCents: selectedProduct.PriceCents,
			TotalCents:     itemTotal,
		}

		if err := tx.Create(&item).Error; err != nil {
			return fmt.Errorf("failed to create order item: %w", err)
		}

		createdOrder.Items = []OrderItem{item}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &createdOrder, nil
}

func (r *repository) GetByID(id uint) (*Order, error) {
	var selectedOrder Order

	err := r.db.
		Preload("Items").
		First(&selectedOrder, id).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrOrderNotFound
	}

	if err != nil {
		return nil, err
	}

	return &selectedOrder, nil
}
