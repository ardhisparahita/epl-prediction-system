package dto

// DatasetImportSummary represents the result of a dataset import.
type DatasetImportSummary struct {
	TotalRecords      int64 `json:"total_records"`
	InsertedRecords   int64 `json:"inserted_records"`
	SkippedDuplicates int64 `json:"skipped_duplicates"`
}

// DatasetImportResponse represents a successful dataset import response.
type DatasetImportResponse struct {
	Status string               `json:"status"`
	Data   DatasetImportSummary `json:"data"`
}
