package handler

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/dto"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/service"
	"github.com/gofiber/fiber/v3"
)

const maxImportHistoryHandlerLimit = 100

// DatasetImportHistoryService defines the contract required by the handler.
type DatasetImportHistoryService interface {
	List(
		ctx context.Context,
		query service.DatasetImportHistoryQuery,
	) (service.DatasetImportHistoryResult, error)
}

// DatasetImportHistoryHandler handles import history requests.
type DatasetImportHistoryHandler struct {
	historyService DatasetImportHistoryService
}

// NewDatasetImportHistoryHandler creates a new handler.
func NewDatasetImportHistoryHandler(
	historyService DatasetImportHistoryService,
) *DatasetImportHistoryHandler {
	return &DatasetImportHistoryHandler{
		historyService: historyService,
	}
}

// GetHistory handles GET /api/v1/admin/dataset/import-history.
func (h *DatasetImportHistoryHandler) GetHistory(c fiber.Ctx) error {
	if h == nil || h.historyService == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status":  "error",
			"message": "Dataset import history service is not initialized",
		})
	}

	page, err := parseImportHistoryQueryInt(c, "page")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid page parameter",
		})
	}

	limit, err := parseImportHistoryQueryInt(c, "limit")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid limit parameter",
		})
	}

	if limit > maxImportHistoryHandlerLimit {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Limit cannot exceed 100",
		})
	}

	status := strings.ToLower(strings.TrimSpace(c.Query("status")))

	switch status {
	case "", "processing", "success", "failed":
	default:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Invalid status parameter",
		})
	}

	// Check offset overflow before passing pagination to the service.
	effectivePage := page
	if effectivePage == 0 {
		effectivePage = 1
	}

	effectiveLimit := limit
	if effectiveLimit == 0 {
		effectiveLimit = 10
	}

	maxInt := int(^uint(0) >> 1)
	if effectivePage-1 > maxInt/effectiveLimit {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"status":  "error",
			"message": "Pagination offset is too large",
		})
	}

	result, err := h.historyService.List(c, service.DatasetImportHistoryQuery{
		Status: status,
		Page:   page,
		Limit:  limit,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Failed to retrieve dataset import history",
		})
	}

	items := make([]dto.DatasetImportHistoryItem, 0, len(result.Items))

	for _, item := range result.Items {
		items = append(items, dto.DatasetImportHistoryItem{
			ID:                item.ID,
			AdminID:           item.AdminID,
			AdminEmail:        item.AdminEmail,
			FileName:          item.FileName,
			FileSizeBytes:     item.FileSizeBytes,
			Status:            item.Status,
			TotalRecords:      item.TotalRecords,
			InsertedRecords:   item.InsertedRecords,
			SkippedDuplicates: item.SkippedDuplicates,
			ErrorMessage:      item.ErrorMessage,
			CreatedAt:         item.CreatedAt,
			CompletedAt:       item.CompletedAt,
		})
	}

	response := dto.DatasetImportHistoryData{
		Items: items,
		Pagination: dto.DatasetImportHistoryPagination{
			Page:       result.Page,
			Limit:      result.Limit,
			Total:      result.Total,
			TotalPages: result.TotalPages,
		},
	}

	c.Set("Cache-Control", "no-store")

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success",
		"data":   response,
	})
}

// parseImportHistoryQueryInt parses an optional positive integer query parameter.
func parseImportHistoryQueryInt(c fiber.Ctx, key string) (int, error) {
	value := strings.TrimSpace(c.Query(key))

	if value == "" {
		return 0, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < 1 {
		return 0, errors.New("query parameter must be a positive integer")
	}

	return parsed, nil
}
