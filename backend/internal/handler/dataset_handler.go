package handler

import (
	"context"
	"errors"
	"io"
	"path/filepath"
	"strings"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/dto"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/middleware"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/service"
	"github.com/gofiber/fiber/v3"
)

const MaxDatasetFileSize int64 = 10 * 1024 * 1024

// DatasetImportAuditor defines the audited CSV import operation.
type DatasetImportAuditor interface {
	ImportCSV(
		ctx context.Context,
		adminID uint64,
		fileName string,
		fileSizeBytes int64,
		input io.Reader,
	) (service.DatasetImportSummary, error)
}

// DatasetHandler handles administrator dataset operations.
type DatasetHandler struct {
	importService DatasetImportAuditor
}

// NewDatasetHandler creates a new dataset handler.
func NewDatasetHandler(
	importService DatasetImportAuditor,
) *DatasetHandler {
	return &DatasetHandler{
		importService: importService,
	}
}

// ImportCSV handles POST /api/v1/admin/dataset/import.
func (h *DatasetHandler) ImportCSV(c fiber.Ctx) error {
	if h == nil || h.importService == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(
			fiber.Map{
				"status":  "error",
				"message": "Dataset import service is not initialized",
			},
		)
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			fiber.Map{
				"status":  "error",
				"message": "CSV file is required",
			},
		)
	}

	if fileHeader.Size > MaxDatasetFileSize {
		return c.Status(fiber.StatusRequestEntityTooLarge).JSON(
			fiber.Map{
				"status":  "error",
				"message": "CSV file exceeds the 10 MiB limit",
			},
		)
	}

	if !strings.EqualFold(
		filepath.Ext(fileHeader.Filename),
		".csv",
	) {
		return c.Status(fiber.StatusUnsupportedMediaType).JSON(
			fiber.Map{
				"status":  "error",
				"message": "Only CSV files are supported",
			},
		)
	}

	uploadedFile, err := fileHeader.Open()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(
			fiber.Map{
				"status":  "error",
				"message": "Failed to open uploaded CSV file",
			},
		)
	}
	defer uploadedFile.Close()

	adminID, ok := middleware.AuthenticatedUserID(c)
	if !ok {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"status":  "error",
			"message": "Authenticated administrator is required",
		})
	}

	summary, err := h.importService.ImportCSV(
		c,
		adminID,
		fileHeader.Filename,
		fileHeader.Size,
		uploadedFile,
	)
	if err != nil {
		if errors.Is(err, service.ErrInvalidMatchCSV) {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(
				fiber.Map{
					"status":  "error",
					"message": "Invalid CSV data",
					"details": err.Error(),
				},
			)
		}

		return c.Status(fiber.StatusInternalServerError).JSON(
			fiber.Map{
				"status":  "error",
				"message": "Failed to import dataset",
			},
		)
	}

	c.Set(fiber.HeaderCacheControl, "no-store")

	return c.Status(fiber.StatusOK).JSON(
		dto.DatasetImportResponse{
			Status: "success",
			Data: dto.DatasetImportSummary{
				TotalRecords:      summary.TotalRecords,
				InsertedRecords:   summary.InsertedRecords,
				SkippedDuplicates: summary.SkippedDuplicates,
			},
		},
	)
}
