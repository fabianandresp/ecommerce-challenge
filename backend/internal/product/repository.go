package product

import (
	"errors"
	"strings"

	"gorm.io/gorm"
)

type Repository interface {
	Create(product *Product) error
	GetByID(id uint) (*Product, error)
	GetBySKU(sku string) (*Product, error)
	Search(filters SearchFilters) ([]Product, error)
	Update(product *Product) error
	Delete(id uint) error
}

type repository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &repository{
		db: db,
	}
}

func (r *repository) Create(product *Product) error {
	if err := r.db.Create(product).Error; err != nil {
		return err
	}

	return nil
}

func (r *repository) GetByID(id uint) (*Product, error) {
	var product Product

	err := r.db.First(&product, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrProductNotFound
	}

	if err != nil {
		return nil, err
	}

	return &product, nil
}

func (r *repository) GetBySKU(sku string) (*Product, error) {
	var product Product

	err := r.db.Where("sku = ?", sku).First(&product).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrProductNotFound
	}

	if err != nil {
		return nil, err
	}

	return &product, nil
}

func (r *repository) Search(filters SearchFilters) ([]Product, error) {
	var products []Product

	query := r.db.Model(&Product{})

	if value := strings.TrimSpace(filters.Query); value != "" {
		searchValue := "%" + strings.ToLower(value) + "%"

		query = query.Where(
			`LOWER(name) LIKE ?
			OR LOWER(description) LIKE ?
			OR LOWER(sku) LIKE ?
			OR LOWER(category) LIKE ?`,
			searchValue,
			searchValue,
			searchValue,
			searchValue,
		)
	}

	if value := strings.TrimSpace(filters.SKU); value != "" {
		query = query.Where("LOWER(sku) = ?", strings.ToLower(value))
	}

	if value := strings.TrimSpace(filters.Category); value != "" {
		query = query.Where("LOWER(category) = ?", strings.ToLower(value))
	}

	if err := query.Order("created_at DESC").Find(&products).Error; err != nil {
		return nil, err
	}

	return products, nil
}

func (r *repository) Update(product *Product) error {
	result := r.db.Save(product)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrProductNotFound
	}

	return nil
}

func (r *repository) Delete(id uint) error {
	result := r.db.Delete(&Product{}, id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrProductNotFound
	}

	return nil
}
