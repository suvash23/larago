package models

type LeadImportError struct {
	ID        int64  `json:"id"`
	ImportID  int64  `json:"import_id"`
	RowNumber int64  `json:"row_number"`
	Message   string `json:"message"`

	Import *LeadImport `json:"import,omitzero" model:"belongs_to"`
}
