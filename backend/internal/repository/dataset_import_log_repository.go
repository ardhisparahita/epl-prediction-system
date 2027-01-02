package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/models"
	"gorm.io/gorm"
)

const (
	defaultImportHistoryLimit = 10
)

// DatasetImportHistoryFilters defines import history filters.
type DatasetImportHistoryFilters struct {
	Status  string
	AdminID uint64
}

// DatasetImportHistoryRecord represents an import history item
// with administrator information.
type DatasetImportHistoryRecord struct {
	ID                uint64     `gorm:"column:id"`
	AdminID           uint64     `gorm:"column:admin_id"`
	AdminEmail        string     `gorm:"column:admin_email"`
	FileName          string     `gorm:"column:file_name"`
	FileSizeBytes     int64      `gorm:"column:file_size_bytes"`
	Status            string     `gorm:"column:status"`
	TotalRecords      int64      `gorm:"column:total_records"`
	InsertedRecords   int64      `gorm:"column:inserted_records"`
	SkippedDuplicates int64      `gorm:"column:skipped_duplicates"`
	ErrorMessage      *string    `gorm:"column:error_message"`
	CreatedAt         time.Time  `gorm:"column:created_at"`
	CompletedAt       *time.Time `gorm:"column:completed_at"`
}

// DatasetImportLogRepository handles dataset import audit records.
type DatasetImportLogRepository struct {
	db *gorm.DB
}

// NewDatasetImportLogRepository creates a new repository.
func NewDatasetImportLogRepository(
	db *gorm.DB,
) (*DatasetImportLogRepository, error) {
	if db == nil {
		return nil, errors.New("database connection is required")
	}

	return &DatasetImportLogRepository{db: db}, nil
}

// Create inserts a new import log with processing status.
func (r *DatasetImportLogRepository) Create(
	ctx context.Context,
	log *models.DatasetImportLog,
) error {
	if r == nil || r.db == nil {
		return errors.New("dataset import log repository is not initialized")
	}

	if log == nil {
		return errors.New("dataset import log is required")
	}

	if log.AdminID == 0 {
		return errors.New("admin ID must be greater than zero")
	}

	log.FileName = strings.TrimSpace(log.FileName)
	if log.FileName == "" {
		return errors.New("file name is required")
	}

	if len(log.FileName) > 255 {
		return errors.New("file name exceeds 255 characters")
	}

	if log.FileSizeBytes < 0 {
		return errors.New("file size cannot be negative")
	}

	log.Status = models.DatasetImportStatusProcessing
	log.TotalRecords = 0
	log.InsertedRecords = 0
	log.SkippedDuplicates = 0
	log.ErrorMessage = nil
	log.CompletedAt = nil

	if log.CreatedAt.IsZero() {
		log.CreatedAt = time.Now().UTC()
	}

	if err := r.db.WithContext(ctx).Create(log).Error; err != nil {
		return fmt.Errorf("create dataset import log: %w", err)
	}

	return nil
}

// MarkSuccess marks an import log as successful.
func (r *DatasetImportLogRepository) MarkSuccess(
	ctx context.Context,
	id uint64,
	totalRecords int64,
	insertedRecords int64,
	skippedDuplicates int64,
) error {
	if r == nil || r.db == nil {
		return errors.New("dataset import log repository is not initialized")
	}

	if id == 0 {
		return errors.New("import log ID must be greater than zero")
	}

	if totalRecords < 0 || insertedRecords < 0 || skippedDuplicates < 0 {
		return errors.New("import record counts cannot be negative")
	}

	if insertedRecords+skippedDuplicates != totalRecords {
		return errors.New("import record counts do not match total records")
	}

	result := r.db.WithContext(ctx).
		Model(&models.DatasetImportLog{}).
		Where(
			"id = ? AND status = ?",
			id,
			models.DatasetImportStatusProcessing,
		).
		Updates(map[string]any{
			"status":             models.DatasetImportStatusSuccess,
			"total_records":      totalRecords,
			"inserted_records":   insertedRecords,
			"skipped_duplicates": skippedDuplicates,
			"error_message":      nil,
			"completed_at":       time.Now().UTC(),
		})

	if result.Error != nil {
		return fmt.Errorf("mark dataset import successful: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

// MarkFailed marks an import log as failed.
func (r *DatasetImportLogRepository) MarkFailed(
	ctx context.Context,
	id uint64,
	totalRecords int64,
	errorMessage string,
) error {
	if r == nil || r.db == nil {
		return errors.New("dataset import log repository is not initialized")
	}

	if id == 0 {
		return errors.New("import log ID must be greater than zero")
	}

	if totalRecords < 0 {
		return errors.New("total records cannot be negative")
	}

	errorMessage = strings.TrimSpace(errorMessage)
	if errorMessage == "" {
		return errors.New("error message is required")
	}

	result := r.db.WithContext(ctx).
		Model(&models.DatasetImportLog{}).
		Where(
			"id = ? AND status = ?",
			id,
			models.DatasetImportStatusProcessing,
		).
		Updates(map[string]any{
			"status":        models.DatasetImportStatusFailed,
			"total_records": totalRecords,
			"error_message": errorMessage,
			"completed_at":  time.Now().UTC(),
		})

	if result.Error != nil {
		return fmt.Errorf("mark dataset import failed: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

// FindHistory retrieves import logs with filtering and pagination.
func (r *DatasetImportLogRepository) FindHistory(
	ctx context.Context,
	filters DatasetImportHistoryFilters,
	limit int,
	offset int,
) ([]DatasetImportHistoryRecord, int64, error) {
	if r == nil || r.db == nil {
		return nil, 0, errors.New("dataset import log repository is not initialized")
	}

	if limit <= 0 {
		return nil, 0, errors.New("limit must be greater than zero")
	}

	if offset < 0 {
		return nil, 0, errors.New("offset must not be negative")
	}

	filters.Status = strings.TrimSpace(strings.ToLower(filters.Status))

	if filters.Status != "" &&
		filters.Status != models.DatasetImportStatusProcessing &&
		filters.Status != models.DatasetImportStatusSuccess &&
		filters.Status != models.DatasetImportStatusFailed {
		return nil, 0, errors.New("invalid import status")
	}

	applyFilters := func(query *gorm.DB) *gorm.DB {
		if filters.Status != "" {
			query = query.Where("logs.status = ?", filters.Status)
		}

		if filters.AdminID > 0 {
			query = query.Where("logs.admin_id = ?", filters.AdminID)
		}

		return query
	}

	countQuery := applyFilters(
		r.db.WithContext(ctx).
			Table("dataset_import_logs AS logs"),
	)

	var total int64

	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("count dataset import history: %w", err)
	}

	var records []DatasetImportHistoryRecord

	listQuery := applyFilters(
		r.db.WithContext(ctx).
			Table("dataset_import_logs AS logs"),
	)

	err := listQuery.
		Select(`
			logs.id,
			logs.admin_id,
			users.email AS admin_email,
			logs.file_name,
			logs.file_size_bytes,
			logs.status,
			logs.total_records,
			logs.inserted_records,
			logs.skipped_duplicates,
			logs.error_message,
			logs.created_at,
			logs.completed_at
		`).
		Joins("JOIN users ON users.id = logs.admin_id").
		Order("logs.created_at DESC").
		Order("logs.id DESC").
		Limit(limit).
		Offset(offset).
		Scan(&records).
		Error

	if err != nil {
		return nil, 0, fmt.Errorf("find dataset import history: %w", err)
	}

	return records, total, nil
}
