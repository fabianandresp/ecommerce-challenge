package order

import "errors"

var (
	ErrInvalidProductID  = errors.New("product ID must be greater than zero")
	ErrInvalidQuantity   = errors.New("quantity must be greater than zero")
	ErrInsufficientStock = errors.New("insufficient product stock")
	ErrPaymentRejected   = errors.New("payment was rejected")
	ErrOrderNotFound     = errors.New("order not found")
)
