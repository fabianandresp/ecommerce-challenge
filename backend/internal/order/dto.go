package order

type CreateOrderRequest struct {
	ProductID uint `json:"productId"`
	Quantity  int  `json:"quantity"`
}

type OrderItemResponse struct {
	ID          uint    `json:"id"`
	ProductID   uint    `json:"productId"`
	ProductName string  `json:"productName"`
	ProductSKU  string  `json:"productSku"`
	Quantity    int     `json:"quantity"`
	UnitPrice   float64 `json:"unitPrice"`
	Total       float64 `json:"total"`
}

type OrderResponse struct {
	ID                   uint                `json:"id"`
	Status               string              `json:"status"`
	Total                float64             `json:"total"`
	PaymentTransactionID string              `json:"paymentTransactionId"`
	Items                []OrderItemResponse `json:"items"`
	CreatedAt            string              `json:"createdAt"`
}
