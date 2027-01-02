package dto

import "time"

type DatasetImportHistoryItem struct {
	ID                uint64     `json:"id"`
	AdminID           uint64     `json:"admin_id"`
	AdminEmail        string     `json:"admin_email"`
	FileName          string     `json:"file_name"`
	FileSizeBytes     int64      `json:"file_size_bytes"`
	Status            string     `json:"status"`
	TotalRecords      int64      `json:"total_records"`
	InsertedRecords   int64      `json:"inserted_records"`
	SkippedDuplicates int64      `json:"skipped_duplicates"`
	ErrorMessage      *string    `json:"error_message"`
	CreatedAt         time.Time  `json:"created_at"`
	CompletedAt       *time.Time `json:"completed_at"`
}

type DatasetImportHistoryPagination struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"total_pages"`
}

type DatasetImportHistoryData struct {
	Items      []DatasetImportHistoryItem     `json:"items"`
	Pagination DatasetImportHistoryPagination `json:"pagination"`
}
