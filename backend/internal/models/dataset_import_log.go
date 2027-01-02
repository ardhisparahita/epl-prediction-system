package models

import "time"

const (
	DatasetImportStatusProcessing = "processing"
	DatasetImportStatusSuccess    = "success"
	DatasetImportStatusFailed     = "failed"
)

// DatasetImportLog represents an administrator dataset import activity.
type DatasetImportLog struct {
	ID uint64 `gorm:"primaryKey;autoIncrement"`

	AdminID uint64 `gorm:"column:admin_id;not null"`

	FileName      string `gorm:"column:file_name;type:varchar(255);not null"`
	FileSizeBytes int64  `gorm:"column:file_size_bytes;not null"`

	Status string `gorm:"type:varchar(20);not null"`

	TotalRecords      int64 `gorm:"not null;default:0"`
	InsertedRecords   int64 `gorm:"not null;default:0"`
	SkippedDuplicates int64 `gorm:"not null;default:0"`

	ErrorMessage *string `gorm:"column:error_message;type:text"`

	CreatedAt   time.Time  `gorm:"column:created_at;not null;autoCreateTime"`
	CompletedAt *time.Time `gorm:"column:completed_at"`
}

// TableName explicitly defines the PostgreSQL table name.
func (DatasetImportLog) TableName() string {
	return "dataset_import_logs"
}
