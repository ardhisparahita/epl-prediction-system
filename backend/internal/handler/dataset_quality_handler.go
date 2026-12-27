package handler

import (
	"context"
	"errors"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/dto"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/service"
	"github.com/gofiber/fiber/v3"
)

// DatasetQualityService defines the contract required by the handler.
type DatasetQualityService interface {
	GetReport(
		ctx context.Context,
	) (dto.DatasetQualityReport, error)
}

// DatasetQualityHandler handles dataset quality requests.
type DatasetQualityHandler struct {
	qualityService DatasetQualityService
}

// NewDatasetQualityHandler creates a new handler.
func NewDatasetQualityHandler(
	qualityService DatasetQualityService,
) *DatasetQualityHandler {
	return &DatasetQualityHandler{
		qualityService: qualityService,
	}
}

// GetReport handles GET /api/v1/admin/dataset/quality.
func (h *DatasetQualityHandler) GetReport(c fiber.Ctx) error {
	if h == nil || h.qualityService == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status":  "error",
			"message": "Dataset quality service is not initialized",
		})
	}

	result, err := h.qualityService.GetReport(c)
	if err != nil {
		var repositoryErr *service.RepositoryError

		if errors.As(err, &repositoryErr) {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "error",
				"message": "Failed to retrieve dataset quality report",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"status":  "error",
			"message": "Internal server error",
		})
	}

	c.Set("Cache-Control", "no-store")

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success",
		"data":   result,
	})
}
