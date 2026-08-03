package productcsv

import (
	"errors"
	"net/http"
	"strings"

	"ecommerce-challenge/internal/shared/httpx"
)

type Handler struct {
	importer *Importer
}

func NewHandler(importer *Importer) *Handler {
	return &Handler{
		importer: importer,
	}
}

func (h *Handler) Import(w http.ResponseWriter, r *http.Request) {
	const maxUploadSize = 5 << 20

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)

	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		httpx.WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_MULTIPART_FORM",
			"The uploaded file is invalid or exceeds 5 MB",
		)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		httpx.WriteError(
			w,
			http.StatusBadRequest,
			"CSV_FILE_REQUIRED",
			"A CSV file must be provided using the file field",
		)
		return
	}

	defer file.Close()

	if !strings.HasSuffix(strings.ToLower(header.Filename), ".csv") {
		httpx.WriteError(
			w,
			http.StatusBadRequest,
			"INVALID_FILE_TYPE",
			"The uploaded file must have a .csv extension",
		)
		return
	}

	response, err := h.importer.Import(file)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidCSV),
			errors.Is(err, ErrCSVHeaders):
			httpx.WriteError(
				w,
				http.StatusBadRequest,
				"INVALID_CSV",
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

		return
	}

	httpx.WriteJSON(w, http.StatusOK, response)
}
