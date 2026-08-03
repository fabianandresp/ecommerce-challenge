package product

import (
	"errors"
	"strings"
)

type Service interface {
	Create(request CreateProductRequest) (*ProductResponse, error)
	GetByID(id uint) (*ProductResponse, error)
	Search(filters SearchFilters) ([]ProductResponse, error)
	Update(id uint, request UpdateProductRequest) (*ProductResponse, error)
	Delete(id uint) error
}

type service struct {
	repository Repository
}

func NewService(repository Repository) Service {
	return &service{
		repository: repository,
	}
}

func (s *service) Create(request CreateProductRequest) (*ProductResponse, error) {
	if err := ValidateCreateRequest(request); err != nil {
		return nil, err
	}

	sku := strings.TrimSpace(request.SKU)

	existingProduct, err := s.repository.GetBySKU(sku)
	if err == nil && existingProduct != nil {
		return nil, ErrSKUAlreadyExists
	}

	if err != nil && !errors.Is(err, ErrProductNotFound) {
		return nil, err
	}

	product := Product{
		Name:        strings.TrimSpace(request.Name),
		SKU:         sku,
		Description: strings.TrimSpace(request.Description),
		Category:    strings.TrimSpace(request.Category),
		PriceCents:  priceToCents(request.Price),
		Stock:       request.Stock,
		WeightKg:    request.WeightKg,
	}

	if err := s.repository.Create(&product); err != nil {
		return nil, err
	}

	response := ToResponse(product)

	return &response, nil
}

func (s *service) GetByID(id uint) (*ProductResponse, error) {
	product, err := s.repository.GetByID(id)
	if err != nil {
		return nil, err
	}

	response := ToResponse(*product)

	return &response, nil
}

func (s *service) Search(filters SearchFilters) ([]ProductResponse, error) {
	products, err := s.repository.Search(filters)
	if err != nil {
		return nil, err
	}

	return ToResponseList(products), nil
}

func (s *service) Update(
	id uint,
	request UpdateProductRequest,
) (*ProductResponse, error) {
	if err := ValidateUpdateRequest(request); err != nil {
		return nil, err
	}

	currentProduct, err := s.repository.GetByID(id)
	if err != nil {
		return nil, err
	}

	sku := strings.TrimSpace(request.SKU)

	if currentProduct.SKU != sku {
		existingProduct, findErr := s.repository.GetBySKU(sku)

		if findErr == nil && existingProduct != nil {
			return nil, ErrSKUAlreadyExists
		}

		if findErr != nil && !errors.Is(findErr, ErrProductNotFound) {
			return nil, findErr
		}
	}

	currentProduct.Name = strings.TrimSpace(request.Name)
	currentProduct.SKU = sku
	currentProduct.Description = strings.TrimSpace(request.Description)
	currentProduct.Category = strings.TrimSpace(request.Category)
	currentProduct.PriceCents = priceToCents(request.Price)
	currentProduct.Stock = request.Stock
	currentProduct.WeightKg = request.WeightKg

	if err := s.repository.Update(currentProduct); err != nil {
		return nil, err
	}

	response := ToResponse(*currentProduct)

	return &response, nil
}

func (s *service) Delete(id uint) error {
	if _, err := s.repository.GetByID(id); err != nil {
		return err
	}

	return s.repository.Delete(id)
}
