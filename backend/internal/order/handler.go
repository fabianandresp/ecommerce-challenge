package order

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"ecommerce-challenge/internal/product"
	"ecommerce-challenge/internal/shared/httpx"

	"github.com/go-chi/chi/v5"
)

type Handler struct {
	service Service
}

func NewHandler(service Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var request CreateOrderRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httpx.WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_REQUEST_BODY",
			"Invalid JSON request body",
		)
		return
	}

	response, err := h.service.Create(request)
	if err != nil {
		handleOrderError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, response)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	value := chi.URLParam(r, "id")

	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 {
		httpx.WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_ORDER_ID",
			"Order ID must be a positive integer",
		)
		return
	}

	response, err := h.service.GetByID(uint(id))
	if err != nil {
		handleOrderError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, response)
}

func handleOrderError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, product.ErrProductNotFound):
		httpx.WriteError(
			w,
			http.StatusNotFound,
			"PRODUCT_NOT_FOUND",
			err.Error(),
		)

	case errors.Is(err, ErrOrderNotFound):
		httpx.WriteError(
			w,
			http.StatusNotFound,
			"ORDER_NOT_FOUND",
			err.Error(),
		)

	case errors.Is(err, ErrInvalidProductID),
		errors.Is(err, ErrInvalidQuantity):
		httpx.WriteError(
			w,
			http.StatusBadRequest,
			"VALIDATION_ERROR",
			err.Error(),
		)

	case errors.Is(err, ErrInsufficientStock):
		httpx.WriteError(
			w,
			http.StatusConflict,
			"INSUFFICIENT_STOCK",
			err.Error(),
		)

	case errors.Is(err, ErrPaymentRejected):
		httpx.WriteError(
			w,
			http.StatusPaymentRequired,
			"PAYMENT_REJECTED",
			err.Error(),
		)

	default:
		httpx.WriteError(
			w,
			http.StatusInternalServerError,
			"INTERNAL_ERROR",
			"An unexpected error occurred",
		)
	}
}
