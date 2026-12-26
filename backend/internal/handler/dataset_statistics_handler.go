package handler

import (
	"context"
	"errors"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/dto"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/service"
	"github.com/gofiber/fiber/v3"
)

// DatasetStatisticsService defines the contract required by the handler.
type DatasetStatisticsService interface {
	Get(ctx context.Context) (dto.DatasetStatistics, error)
}

// DatasetStatisticsHandler handles dataset statistics requests.
type DatasetStatisticsHandler struct {
	statisticsService DatasetStatisticsService
}

// NewDatasetStatisticsHandler creates a new handler.
func NewDatasetStatisticsHandler(
	statisticsService DatasetStatisticsService,
) *DatasetStatisticsHandler {
	return &DatasetStatisticsHandler{
		statisticsService: statisticsService,
	}
}

// GetStatistics handles GET /api/v1/admin/dataset/statistics.
func (h *DatasetStatisticsHandler) GetStatistics(c fiber.Ctx) error {
	if h == nil || h.statisticsService == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{
			"status":  "error",
			"message": "Dataset statistics service is not initialized",
		})
	}

	result, err := h.statisticsService.Get(c)
	if err != nil {
		var repositoryErr *service.RepositoryError

		if errors.As(err, &repositoryErr) {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"status":  "error",
				"message": "Failed to retrieve dataset statistics",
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
