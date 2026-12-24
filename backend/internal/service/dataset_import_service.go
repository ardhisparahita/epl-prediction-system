package service

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/models"
)

// MatchImportRepository defines the repository operation required
// by DatasetImportService.
type MatchImportRepository interface {
	ImportMatches(
		ctx context.Context,
		matches []models.Match,
	) (int64, error)
}

// DatasetImportSummary represents the result of a CSV import.
type DatasetImportSummary struct {
	TotalRecords      int64
	InsertedRecords   int64
	SkippedDuplicates int64
}

// DatasetImportService handles historical match dataset imports.
type DatasetImportService struct {
	matchRepository MatchImportRepository
}

var ErrInvalidMatchCSV = errors.New("invalid match CSV")

// NewDatasetImportService creates a new dataset import service.
func NewDatasetImportService(
	matchRepository MatchImportRepository,
) (*DatasetImportService, error) {
	if matchRepository == nil {
		return nil, errors.New("match repository is required")
	}

	return &DatasetImportService{
		matchRepository: matchRepository,
	}, nil
}

// ImportCSV parses, validates, and imports historical match records.
func (s *DatasetImportService) ImportCSV(
	ctx context.Context,
	input io.Reader,
) (DatasetImportSummary, error) {
	if s == nil || s.matchRepository == nil {
		return DatasetImportSummary{}, errors.New(
			"dataset import service is not initialized",
		)
	}

	matches, err := ParseMatchesCSV(input)
	if err != nil {
		return DatasetImportSummary{}, fmt.Errorf(
			"%w: %w",
			ErrInvalidMatchCSV,
			err,
		)
	}

	total := int64(len(matches))

	summary := DatasetImportSummary{
		TotalRecords: total,
	}

	if total == 0 {
		return summary, nil
	}

	inserted, err := s.matchRepository.ImportMatches(ctx, matches)
	if err != nil {
		return DatasetImportSummary{}, fmt.Errorf(
			"import match records: %w",
			err,
		)
	}

	if inserted < 0 || inserted > total {
		return DatasetImportSummary{}, fmt.Errorf(
			"invalid repository result: inserted %d of %d records",
			inserted,
			total,
		)
	}

	summary.InsertedRecords = inserted
	summary.SkippedDuplicates = total - inserted

	return summary, nil
}
