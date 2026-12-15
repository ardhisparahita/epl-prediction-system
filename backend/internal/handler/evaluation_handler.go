package handler

import (
	"context"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/dto"
	"github.com/gofiber/fiber/v3"
)

// EvaluationProvider defines the evaluation operations required by the handler.
type EvaluationProvider interface {
	GetEvaluation(
		ctx context.Context,
	) (dto.EvaluationResponse, error)

	GetFeatureImportance(
		ctx context.Context,
	) ([]byte, error)
}

// EvaluationHandler handles model evaluation requests.
type EvaluationHandler struct {
	evaluationProvider EvaluationProvider
}

// NewEvaluationHandler creates a new evaluation handler.
func NewEvaluationHandler(
	evaluationProvider EvaluationProvider,
) *EvaluationHandler {
	return &EvaluationHandler{
		evaluationProvider: evaluationProvider,
	}
}

// GetReport handles GET /api/v1/evaluation.
func (h *EvaluationHandler) GetReport(c fiber.Ctx) error {
	if h == nil || h.evaluationProvider == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(
			fiber.Map{
				"status":  "error",
				"message": "Evaluation service is not initialized",
			},
		)
	}

	result, err := h.evaluationProvider.GetEvaluation(c)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(
			fiber.Map{
				"status":  "error",
				"message": "ML evaluation service is unavailable",
			},
		)
	}

	return c.Status(fiber.StatusOK).JSON(result)
}

// GetFeatureImportance handles GET /api/v1/evaluation/feature-importance.
func (h *EvaluationHandler) GetFeatureImportance(c fiber.Ctx) error {
	if h == nil || h.evaluationProvider == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(
			fiber.Map{
				"status":  "error",
				"message": "Evaluation service is not initialized",
			},
		)
	}

	image, err := h.evaluationProvider.GetFeatureImportance(c)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(
			fiber.Map{
				"status":  "error",
				"message": "ML feature importance is unavailable",
			},
		)
	}

	if len(image) == 0 {
		return c.Status(fiber.StatusBadGateway).JSON(
			fiber.Map{
				"status":  "error",
				"message": "ML feature importance image is empty",
			},
		)
	}

	c.Set("Content-Type", "image/png")
	c.Set("Content-Disposition", "inline; filename=feature_importance_random_forest.png")

	return c.Status(fiber.StatusOK).Send(image)
}
