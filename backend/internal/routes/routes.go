package routes

import (
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/handler"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/middleware"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/security"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/service"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

func SetupRoutes(
	app *fiber.App,
	db *gorm.DB,
	predictionService *service.PredictionService,
	matchService *service.MatchService,
	datasetImportAuditService *service.DatasetImportAuditService,
	datasetImportHistoryService *service.DatasetImportHistoryService,
	authService *service.AuthService,
	jwtManager *security.JWTManager,
	userRepository middleware.AdminUserRepository,
	evaluationProvider handler.EvaluationProvider,
	datasetStatisticsService *service.DatasetStatisticsService,
	datasetQualityService *service.DatasetQualityService,
) {
	api := app.Group("/api/v1")

	// Authentication endpoints.
	authHandler := handler.NewAuthHandler(authService)
	api.Post("/auth/login", authHandler.Login)

	// Protected admin routes.
	admin := api.Group(
		"/admin",
		middleware.Auth(jwtManager),
		middleware.RequireAdmin(userRepository),
	)

	// Dataset management endpoints.
	datasetHandler := handler.NewDatasetHandler(datasetImportAuditService)
	admin.Post("/dataset/import", datasetHandler.ImportCSV)

	// Dataset import history endpoint.
	datasetImportHistoryHandler := handler.NewDatasetImportHistoryHandler(
		datasetImportHistoryService,
	)

	admin.Get(
		"/dataset/import-history",
		datasetImportHistoryHandler.GetHistory,
	)

	datasetStatisticsHandler := handler.NewDatasetStatisticsHandler(
		datasetStatisticsService,
	)

	admin.Get(
		"/dataset/statistics",
		datasetStatisticsHandler.GetStatistics,
	)

	// Dataset quality endpoint.
	datasetQualityHandler := handler.NewDatasetQualityHandler(
		datasetQualityService,
	)

	admin.Get("/dataset/quality", datasetQualityHandler.GetReport)

	// Temporary endpoint for verifying admin authorization.
	admin.Get("/access", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "success",
			"message": "Admin access granted",
		})
	})

	// Health endpoints.
	api.Get("/health", handler.HealthCheck)
	api.Get("/health/db", handler.DatabaseHealth(db))

	// Prediction endpoint.
	predictionHandler := handler.NewPredictionHandler(predictionService)
	api.Post("/predictions", predictionHandler.Predict)

	// Match history endpoint.
	matchHandler := handler.NewMatchHandler(matchService)
	api.Get("/matches", matchHandler.List)

	// Model evaluation endpoints.
	evaluationHandler := handler.NewEvaluationHandler(evaluationProvider)
	api.Get("/evaluation", evaluationHandler.GetReport)
	api.Get("/evaluation/feature-importance", evaluationHandler.GetFeatureImportance)
}
