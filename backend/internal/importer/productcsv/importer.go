package productcsv

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"ecommerce-challenge/internal/product"
)

var requiredHeaders = []string{
	"name",
	"sku",
	"description",
	"category",
	"price",
	"stock",
	"weight_kg",
}

type Importer struct {
	productService product.Service
}

func NewImporter(productService product.Service) *Importer {
	return &Importer{
		productService: productService,
	}
}

func (i *Importer) Import(reader io.Reader) (*ImportResponse, error) {
	csvReader := csv.NewReader(reader)
	csvReader.TrimLeadingSpace = true
	csvReader.FieldsPerRecord = -1

	headers, err := csvReader.Read()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, ErrInvalidCSV
		}

		return nil, fmt.Errorf("%w: %v", ErrInvalidCSV, err)
	}

	indexes, err := buildHeaderIndexes(headers)
	if err != nil {
		return nil, err
	}

	response := &ImportResponse{
		Success: true,
		Errors:  make([]RowError, 0),
	}

	rowNumber := 1

	for {
		rowNumber++

		record, readErr := csvReader.Read()
		if errors.Is(readErr, io.EOF) {
			break
		}

		if readErr != nil {
			response.TotalRows++
			addError(response, rowNumber, "", "", readErr.Error())
			continue
		}

		if isEmptyRecord(record) {
			continue
		}

		response.TotalRows++

		request, field, parseErr := parseRecord(record, indexes)
		if parseErr != nil {
			addError(
				response,
				rowNumber,
				getRecordValue(record, indexes["sku"]),
				field,
				parseErr.Error(),
			)
			continue
		}

		if _, createErr := i.productService.Create(request); createErr != nil {
			addError(
				response,
				rowNumber,
				request.SKU,
				resolveProductErrorField(createErr),
				createErr.Error(),
			)
			continue
		}

		response.Imported++
	}

	return response, nil
}

func addError(
	response *ImportResponse,
	row int,
	sku string,
	field string,
	message string,
) {
	response.Failed++
	response.Errors = append(response.Errors, RowError{
		Row:     row,
		SKU:     sku,
		Field:   field,
		Message: message,
	})
}

func buildHeaderIndexes(headers []string) (map[string]int, error) {
	indexes := make(map[string]int, len(headers))

	for index, header := range headers {
		normalized := strings.ToLower(strings.TrimSpace(header))
		indexes[normalized] = index
	}

	for _, requiredHeader := range requiredHeaders {
		if _, exists := indexes[requiredHeader]; !exists {
			return nil, fmt.Errorf(
				"%w: missing column %q",
				ErrCSVHeaders,
				requiredHeader,
			)
		}
	}

	return indexes, nil
}

func parseRecord(
	record []string,
	indexes map[string]int,
) (product.CreateProductRequest, string, error) {
	price, err := strconv.ParseFloat(
		getRecordValue(record, indexes["price"]),
		64,
	)
	if err != nil {
		return product.CreateProductRequest{},
			"price",
			errors.New("price must be a valid decimal")
	}

	stock, err := strconv.Atoi(
		getRecordValue(record, indexes["stock"]),
	)
	if err != nil {
		return product.CreateProductRequest{},
			"stock",
			errors.New("stock must be a valid integer")
	}

	weightKg, err := strconv.ParseFloat(
		getRecordValue(record, indexes["weight_kg"]),
		64,
	)
	if err != nil {
		return product.CreateProductRequest{},
			"weight_kg",
			errors.New("weight_kg must be a valid decimal")
	}

	return product.CreateProductRequest{
		Name:        getRecordValue(record, indexes["name"]),
		SKU:         getRecordValue(record, indexes["sku"]),
		Description: getRecordValue(record, indexes["description"]),
		Category:    getRecordValue(record, indexes["category"]),
		Price:       price,
		Stock:       stock,
		WeightKg:    weightKg,
	}, "", nil
}

func resolveProductErrorField(err error) string {
	switch {
	case errors.Is(err, product.ErrInvalidName):
		return "name"
	case errors.Is(err, product.ErrInvalidSKU),
		errors.Is(err, product.ErrSKUAlreadyExists):
		return "sku"
	case errors.Is(err, product.ErrInvalidCategory):
		return "category"
	case errors.Is(err, product.ErrInvalidPrice):
		return "price"
	case errors.Is(err, product.ErrInvalidStock):
		return "stock"
	case errors.Is(err, product.ErrInvalidWeight):
		return "weight_kg"
	default:
		return ""
	}
}

func getRecordValue(record []string, index int) string {
	if index < 0 || index >= len(record) {
		return ""
	}

	return strings.TrimSpace(record[index])
}

func isEmptyRecord(record []string) bool {
	for _, value := range record {
		if strings.TrimSpace(value) != "" {
			return false
		}
	}

	return true
}
