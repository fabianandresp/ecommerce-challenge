package order

import (
	"ecommerce-challenge/internal/payment"
	"ecommerce-challenge/internal/product"
)

type Service interface {
	Create(request CreateOrderRequest) (*OrderResponse, error)
	GetByID(id uint) (*OrderResponse, error)
}

type service struct {
	repository        Repository
	productRepository product.Repository
	paymentService    payment.Service
}

func NewService(
	repository Repository,
	productRepository product.Repository,
	paymentService payment.Service,
) Service {
	return &service{
		repository:        repository,
		productRepository: productRepository,
		paymentService:    paymentService,
	}
}

func (s *service) Create(
	request CreateOrderRequest,
) (*OrderResponse, error) {
	if request.ProductID == 0 {
		return nil, ErrInvalidProductID
	}

	if request.Quantity <= 0 {
		return nil, ErrInvalidQuantity
	}

	selectedProduct, err := s.productRepository.GetByID(request.ProductID)
	if err != nil {
		return nil, err
	}

	if selectedProduct.Stock < request.Quantity {
		return nil, ErrInsufficientStock
	}

	totalCents := selectedProduct.PriceCents * int64(request.Quantity)

	paymentResult := s.paymentService.Process(totalCents)
	if !paymentResult.Approved {
		return nil, ErrPaymentRejected
	}

	createdOrder, err := s.repository.CreatePurchase(
		request.ProductID,
		request.Quantity,
		paymentResult.TransactionID,
	)
	if err != nil {
		return nil, err
	}

	response := ToResponse(*createdOrder)

	return &response, nil
}

func (s *service) GetByID(id uint) (*OrderResponse, error) {
	if id == 0 {
		return nil, ErrOrderNotFound
	}

	selectedOrder, err := s.repository.GetByID(id)
	if err != nil {
		return nil, err
	}

	response := ToResponse(*selectedOrder)

	return &response, nil
}
