package productcsv

import "errors"

var (
	ErrInvalidCSV = errors.New("invalid CSV file")
	ErrCSVHeaders = errors.New("CSV file does not contain the required headers")
)
