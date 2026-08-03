package product

import "time"

func ToResponse(product Product) ProductResponse {
	return ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		SKU:         product.SKU,
		Description: product.Description,
		Category:    product.Category,
		Price:       centsToPrice(product.PriceCents),
		Stock:       product.Stock,
		WeightKg:    product.WeightKg,
		CreatedAt:   product.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   product.UpdatedAt.Format(time.RFC3339),
	}
}

func ToResponseList(products []Product) []ProductResponse {
	responses := make([]ProductResponse, 0, len(products))

	for _, item := range products {
		responses = append(responses, ToResponse(item))
	}

	return responses
}

func priceToCents(price float64) int64 {
	return int64(price*100 + 0.5)
}

func centsToPrice(cents int64) float64 {
	return float64(cents) / 100
}
