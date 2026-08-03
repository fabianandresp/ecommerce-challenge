package health

import (
	"net/http"
	"time"

	"ecommerce-challenge/internal/shared/httpx"
)

type Handler struct {
	serviceName string
	version     string
	environment string
}

type Response struct {
	Status      string `json:"status"`
	Service     string `json:"service"`
	Version     string `json:"version"`
	Environment string `json:"environment"`
	Time        string `json:"time"`
}

func NewHandler(
	serviceName string,
	version string,
	environment string,
) *Handler {
	return &Handler{
		serviceName: serviceName,
		version:     version,
		environment: environment,
	}
}

func (h *Handler) Check(
	w http.ResponseWriter,
	r *http.Request,
) {
	response := Response{
		Status:      "UP",
		Service:     h.serviceName,
		Version:     h.version,
		Environment: h.environment,
		Time:        time.Now().UTC().Format(time.RFC3339),
	}

	httpx.WriteJSON(w, http.StatusOK, response)
}
