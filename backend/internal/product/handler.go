package product

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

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
	var request CreateProductRequest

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
		handleProductError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, response)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseProductID(r)
	if err != nil {
		httpx.WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_PRODUCT_ID",
			"Product ID must be a positive integer",
		)
		return
	}

	response, err := h.service.GetByID(id)
	if err != nil {
		handleProductError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, response)
}

func (h *Handler) GetAll(w http.ResponseWriter, r *http.Request) {
	filters := SearchFilters{
		Query:    r.URL.Query().Get("query"),
		SKU:      r.URL.Query().Get("sku"),
		Category: r.URL.Query().Get("category"),
	}

	response, err := h.service.Search(filters)
	if err != nil {
		handleProductError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, response)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseProductID(r)
	if err != nil {
		httpx.WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_PRODUCT_ID",
			"Product ID must be a positive integer",
		)
		return
	}

	var request UpdateProductRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		httpx.WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_REQUEST_BODY",
			"Invalid JSON request body",
		)
		return
	}

	response, err := h.service.Update(id, request)
	if err != nil {
		handleProductError(w, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, response)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseProductID(r)
	if err != nil {
		httpx.WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_PRODUCT_ID",
			"Product ID must be a positive integer",
		)
		return
	}

	if err := h.service.Delete(id); err != nil {
		handleProductError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseProductID(r *http.Request) (uint, error) {
	value := chi.URLParam(r, "id")

	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil || id == 0 {
		return 0, errors.New("invalid product ID")
	}

	return uint(id), nil
}

func handleProductError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrProductNotFound):
		httpx.WriteError(
			w,
			http.StatusNotFound,
			"PRODUCT_NOT_FOUND",
			err.Error(),
		)

	case errors.Is(err, ErrSKUAlreadyExists):
		httpx.WriteError(
			w,
			http.StatusConflict,
			"SKU_ALREADY_EXISTS",
			err.Error(),
		)

	case errors.Is(err, ErrInvalidName),
		errors.Is(err, ErrInvalidSKU),
		errors.Is(err, ErrInvalidCategory),
		errors.Is(err, ErrInvalidPrice),
		errors.Is(err, ErrInvalidStock),
		errors.Is(err, ErrInvalidWeight):
		httpx.WriteError(
			w,
			http.StatusBadRequest,
			"VALIDATION_ERROR",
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
