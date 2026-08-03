package order

import "time"

type Order struct {
	ID                   uint   `gorm:"primaryKey"`
	Status               string `gorm:"type:varchar(30);not null"`
	TotalCents           int64  `gorm:"not null"`
	PaymentTransactionID string `gorm:"type:varchar(100);not null"`
	CreatedAt            time.Time
	UpdatedAt            time.Time
	Items                []OrderItem `gorm:"foreignKey:OrderID"`
}

func (Order) TableName() string {
	return "orders"
}

type OrderItem struct {
	ID             uint   `gorm:"primaryKey"`
	OrderID        uint   `gorm:"not null;index"`
	ProductID      uint   `gorm:"not null;index"`
	ProductName    string `gorm:"type:varchar(150);not null"`
	ProductSKU     string `gorm:"type:varchar(100);not null"`
	Quantity       int    `gorm:"not null"`
	UnitPriceCents int64  `gorm:"not null"`
	TotalCents     int64  `gorm:"not null"`
}

func (OrderItem) TableName() string {
	return "order_items"
}
