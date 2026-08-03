package product

import "errors"

var (
	ErrProductNotFound  = errors.New("product not found")
	ErrSKUAlreadyExists = errors.New("product SKU already exists")
	ErrInvalidName      = errors.New("product name is required")
	ErrInvalidSKU       = errors.New("product SKU is required")
	ErrInvalidCategory  = errors.New("product category is required")
	ErrInvalidPrice     = errors.New("product price must be greater than zero")
	ErrInvalidStock     = errors.New("product stock cannot be negative")
	ErrInvalidWeight    = errors.New("product weight must be greater than zero")
)
