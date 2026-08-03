package product

import "time"

type Product struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"type:varchar(150);not null" json:"name"`
	SKU         string    `gorm:"type:varchar(100);not null;uniqueIndex" json:"sku"`
	Description string    `gorm:"type:text" json:"description"`
	Category    string    `gorm:"type:varchar(100);not null;index" json:"category"`
	PriceCents  int64     `gorm:"not null" json:"priceCents"`
	Stock       int       `gorm:"not null;default:0" json:"stock"`
	WeightKg    float64   `gorm:"not null" json:"weightKg"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (Product) TableName() string {
	return "products"
}
