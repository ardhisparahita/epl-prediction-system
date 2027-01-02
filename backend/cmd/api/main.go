package main

import (
	"fmt"
	"log"
	"time"

	"github.com/ardhisparahita/epl-prediction-system/backend/config"
	"github.com/ardhisparahita/epl-prediction-system/backend/database"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/client"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/repository"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/routes"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/security"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/service"

	"github.com/gofiber/fiber/v3"
)

const mlServiceTimeout = 15 * time.Second

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Load application configuration.
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	// Connect to PostgreSQL.
	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get database instance: %w", err)
	}
	defer sqlDB.Close()

	// Initialize match history repository.
	matchRepository, err := repository.NewMatchRepository(db)
	if err != nil {
		return fmt.Errorf(
			"initialize match repository: %w",
			err,
		)
	}

	// Initialize dataset import service.
	datasetImportService, err := service.NewDatasetImportService(
		matchRepository,
	)
	if err != nil {
		return fmt.Errorf("initialize dataset import service: %w", err)
	}

	// Initialize dataset import log repository.
	datasetImportLogRepository, err := repository.NewDatasetImportLogRepository(db)
	if err != nil {
		return fmt.Errorf("initialize dataset import log repository: %w", err)
	}

	// Initialize dataset import audit service.
	datasetImportAuditService, err := service.NewDatasetImportAuditService(
		datasetImportService,
		datasetImportLogRepository,
	)
	if err != nil {
		return fmt.Errorf("initialize dataset import audit service: %w", err)
	}

	// Initialize dataset import history service.
	datasetImportHistoryService, err := service.NewDatasetImportHistoryService(
		datasetImportLogRepository,
	)
	if err != nil {
		return fmt.Errorf("initialize dataset import history service: %w", err)
	}

	// Initialize dataset statistics service.
	datasetStatisticsService, err := service.NewDatasetStatisticsService(
		matchRepository,
	)
	if err != nil {
		return fmt.Errorf(
			"initialize dataset statistics service: %w",
			err,
		)
	}

	// Initialize dataset quality service.
	datasetQualityService, err := service.NewDatasetQualityService(
		matchRepository,
	)
	if err != nil {
		return fmt.Errorf(
			"initialize dataset quality service: %w",
			err,
		)
	}

	// Initialize user repository.
	userRepository, err := repository.NewUserRepository(db)
	if err != nil {
		return fmt.Errorf("initialize user repository: %w", err)
	}

	// Initialize JWT manager.
	jwtManager, err := security.NewJWTManager(
		cfg.JWTSecret,
		cfg.JWTIssuer,
		time.Duration(cfg.AccessTokenMinutes)*time.Minute,
	)
	if err != nil {
		return fmt.Errorf("initialize JWT manager: %w", err)
	}

	// Initialize authentication service.
	authService, err := service.NewAuthService(
		userRepository,
		jwtManager,
	)
	if err != nil {
		return fmt.Errorf("initialize auth service: %w", err)
	}

	// Initialize Python ML Service client.
	mlClient, err := client.NewMLClient(
		cfg.MLServiceURL,
		mlServiceTimeout,
	)
	if err != nil {
		return fmt.Errorf("initialize ML client: %w", err)
	}

	// Initialize prediction service.
	predictionService, err := service.NewPredictionService(
		mlClient,
		matchRepository,
	)
	if err != nil {
		return fmt.Errorf("initialize prediction service: %w", err)
	}

	matchService, err := service.NewMatchService(matchRepository)
	if err != nil {
		return fmt.Errorf("initialize match service: %w", err)
	}

	// Initialize Fiber application.
	app := fiber.New(fiber.Config{
		AppName:   "EPL Prediction API",
		BodyLimit: 11 * 1024 * 1024,
	})

	// Register application routes.
	routes.SetupRoutes(
		app,
		db,
		predictionService,
		matchService,
		datasetImportAuditService,
		datasetImportHistoryService,
		authService,
		jwtManager,
		userRepository,
		mlClient,
		datasetStatisticsService,
		datasetQualityService,
	)

	log.Printf(
		"EPL Prediction API starting on port %s",
		cfg.AppPort,
	)

	log.Printf(
		"ML Service configured at %s",
		cfg.MLServiceURL,
	)

	return app.Listen(":" + cfg.AppPort)
}
