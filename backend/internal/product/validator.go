package product

import "strings"

func ValidateCreateRequest(request CreateProductRequest) error {
	if strings.TrimSpace(request.Name) == "" {
		return ErrInvalidName
	}

	if strings.TrimSpace(request.SKU) == "" {
		return ErrInvalidSKU
	}

	if strings.TrimSpace(request.Category) == "" {
		return ErrInvalidCategory
	}

	if request.Price <= 0 {
		return ErrInvalidPrice
	}

	if request.Stock < 0 {
		return ErrInvalidStock
	}

	if request.WeightKg <= 0 {
		return ErrInvalidWeight
	}

	return nil
}

func ValidateUpdateRequest(request UpdateProductRequest) error {
	if strings.TrimSpace(request.Name) == "" {
		return ErrInvalidName
	}

	if strings.TrimSpace(request.SKU) == "" {
		return ErrInvalidSKU
	}

	if strings.TrimSpace(request.Category) == "" {
		return ErrInvalidCategory
	}

	if request.Price <= 0 {
		return ErrInvalidPrice
	}

	if request.Stock < 0 {
		return ErrInvalidStock
	}

	if request.WeightKg <= 0 {
		return ErrInvalidWeight
	}

	return nil
}
