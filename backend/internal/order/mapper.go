package order

import "time"

func ToResponse(order Order) OrderResponse {
	items := make([]OrderItemResponse, 0, len(order.Items))

	for _, item := range order.Items {
		items = append(items, OrderItemResponse{
			ID:          item.ID,
			ProductID:   item.ProductID,
			ProductName: item.ProductName,
			ProductSKU:  item.ProductSKU,
			Quantity:    item.Quantity,
			UnitPrice:   centsToPrice(item.UnitPriceCents),
			Total:       centsToPrice(item.TotalCents),
		})
	}

	return OrderResponse{
		ID:                   order.ID,
		Status:               order.Status,
		Total:                centsToPrice(order.TotalCents),
		PaymentTransactionID: order.PaymentTransactionID,
		Items:                items,
		CreatedAt:            order.CreatedAt.Format(time.RFC3339),
	}
}

func centsToPrice(value int64) float64 {
	return float64(value) / 100
}
