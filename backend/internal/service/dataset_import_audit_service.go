package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/models"
)

const maxAuditErrorLength = 2000

// DatasetImportExecutor defines the existing CSV import operation.
type DatasetImportExecutor interface {
	ImportCSV(
		ctx context.Context,
		input io.Reader,
	) (DatasetImportSummary, error)
}

// DatasetImportAuditRepository defines audit log operations.
type DatasetImportAuditRepository interface {
	Create(
		ctx context.Context,
		log *models.DatasetImportLog,
	) error

	MarkSuccess(
		ctx context.Context,
		id uint64,
		totalRecords int64,
		insertedRecords int64,
		skippedDuplicates int64,
	) error

	MarkFailed(
		ctx context.Context,
		id uint64,
		totalRecords int64,
		errorMessage string,
	) error
}

// DatasetImportAuditService coordinates CSV imports and audit logging.
type DatasetImportAuditService struct {
	importer  DatasetImportExecutor
	auditRepo DatasetImportAuditRepository
}

// NewDatasetImportAuditService creates a new audit service.
func NewDatasetImportAuditService(
	importer DatasetImportExecutor,
	auditRepo DatasetImportAuditRepository,
) (*DatasetImportAuditService, error) {
	if importer == nil {
		return nil, errors.New("dataset importer is required")
	}

	if auditRepo == nil {
		return nil, errors.New("dataset import audit repository is required")
	}

	return &DatasetImportAuditService{
		importer:  importer,
		auditRepo: auditRepo,
	}, nil
}

// ImportCSV imports a CSV file and records its audit history.
func (s *DatasetImportAuditService) ImportCSV(
	ctx context.Context,
	adminID uint64,
	fileName string,
	fileSizeBytes int64,
	input io.Reader,
) (DatasetImportSummary, error) {
	if s == nil || s.importer == nil || s.auditRepo == nil {
		return DatasetImportSummary{}, errors.New(
			"dataset import audit service is not initialized",
		)
	}

	if adminID == 0 {
		return DatasetImportSummary{}, errors.New(
			"admin ID must be greater than zero",
		)
	}

	fileName = strings.TrimSpace(fileName)

	if fileName == "" {
		return DatasetImportSummary{}, errors.New("file name is required")
	}

	if len(fileName) > 255 {
		return DatasetImportSummary{}, errors.New(
			"file name exceeds 255 characters",
		)
	}

	if fileSizeBytes < 0 {
		return DatasetImportSummary{}, errors.New(
			"file size cannot be negative",
		)
	}

	if input == nil {
		return DatasetImportSummary{}, errors.New("CSV input is required")
	}

	// Create the audit record before starting the import.
	auditLog := &models.DatasetImportLog{
		AdminID:       adminID,
		FileName:      fileName,
		FileSizeBytes: fileSizeBytes,
		Status:        models.DatasetImportStatusProcessing,
	}

	if err := s.auditRepo.Create(ctx, auditLog); err != nil {
		return DatasetImportSummary{}, fmt.Errorf(
			"create dataset import audit log: %w",
			err,
		)
	}

	if auditLog.ID == 0 {
		return DatasetImportSummary{}, errors.New(
			"audit repository did not return an import log ID",
		)
	}

	// Execute the existing CSV import service.
	summary, importErr := s.importer.ImportCSV(ctx, input)

	if importErr != nil {
		errorMessage := truncateAuditError(importErr.Error())

		if err := s.auditRepo.MarkFailed(
			ctx,
			auditLog.ID,
			summary.TotalRecords,
			errorMessage,
		); err != nil {
			return summary, fmt.Errorf(
				"dataset import failed: %w; additionally failed to record audit failure: %v",
				importErr,
				err,
			)
		}

		return summary, fmt.Errorf("import dataset: %w", importErr)
	}

	// Finalize the audit record after successful import.
	if err := s.auditRepo.MarkSuccess(
		ctx,
		auditLog.ID,
		summary.TotalRecords,
		summary.InsertedRecords,
		summary.SkippedDuplicates,
	); err != nil {
		return summary, fmt.Errorf(
			"dataset import completed but audit log finalization failed: %w",
			err,
		)
	}

	return summary, nil
}

func truncateAuditError(message string) string {
	message = strings.TrimSpace(message)

	runes := []rune(message)

	if len(runes) > maxAuditErrorLength {
		return string(runes[:maxAuditErrorLength])
	}

	return message
}
