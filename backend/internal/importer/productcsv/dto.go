package productcsv

type RowError struct {
	Row     int    `json:"row"`
	SKU     string `json:"sku,omitempty"`
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

type ImportResponse struct {
	Success   bool       `json:"success"`
	TotalRows int        `json:"totalRows"`
	Imported  int        `json:"imported"`
	Failed    int        `json:"failed"`
	Errors    []RowError `json:"errors"`
}
