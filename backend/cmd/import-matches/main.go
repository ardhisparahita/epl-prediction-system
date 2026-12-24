package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/ardhisparahita/epl-prediction-system/backend/config"
	"github.com/ardhisparahita/epl-prediction-system/backend/database"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/repository"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	filePath := flag.String(
		"file",
		"../ml-service/data/processed/historical_matches.csv",
		"Path to historical matches CSV",
	)
	flag.Parse()

	// Open CSV file.
	file, err := os.Open(*filePath)
	if err != nil {
		return fmt.Errorf("open CSV file: %w", err)
	}
	defer file.Close()

	// Load application configuration.
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	// Connect to PostgreSQL.
	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		return fmt.Errorf("connect PostgreSQL: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get database connection: %w", err)
	}
	defer sqlDB.Close()

	// Initialize match repository.
	matchRepository, err := repository.NewMatchRepository(db)
	if err != nil {
		return fmt.Errorf("initialize match repository: %w", err)
	}

	// Initialize dataset import service.
	importService, err := service.NewDatasetImportService(
		matchRepository,
	)
	if err != nil {
		return fmt.Errorf("initialize dataset import service: %w", err)
	}

	// Parse and import CSV through the shared service.
	summary, err := importService.ImportCSV(
		context.Background(),
		file,
	)
	if err != nil {
		return fmt.Errorf("import historical matches: %w", err)
	}

	log.Println("Historical matches import completed")
	log.Printf("Total CSV records : %d", summary.TotalRecords)
	log.Printf("Inserted records  : %d", summary.InsertedRecords)
	log.Printf("Skipped duplicates: %d", summary.SkippedDuplicates)

	return nil
}
