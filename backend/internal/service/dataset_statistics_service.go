package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/dto"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/repository"
)

// DatasetStatisticsRepository defines the contract for retrieving dataset statistics.
type DatasetStatisticsRepository interface {
	GetDatasetStatistics(
		ctx context.Context,
	) (repository.DatasetStatistics, error)
}

// DatasetStatisticsService handles dataset statistics operations.
type DatasetStatisticsService struct {
	matchRepo DatasetStatisticsRepository
}

// NewDatasetStatisticsService creates a new DatasetStatisticsService.
func NewDatasetStatisticsService(
	matchRepo DatasetStatisticsRepository,
) (*DatasetStatisticsService, error) {
	if matchRepo == nil {
		return nil, errors.New("match repository is required")
	}

	return &DatasetStatisticsService{
		matchRepo: matchRepo,
	}, nil
}

// Get retrieves summary statistics for the historical match dataset.
func (s *DatasetStatisticsService) Get(
	ctx context.Context,
) (dto.DatasetStatistics, error) {
	var result dto.DatasetStatistics

	if s == nil || s.matchRepo == nil {
		return result, errors.New(
			"dataset statistics service is not initialized",
		)
	}

	statistics, err := s.matchRepo.GetDatasetStatistics(ctx)
	if err != nil {
		return result, &RepositoryError{
			Err: fmt.Errorf("retrieve dataset statistics: %w", err),
		}
	}

	result = dto.DatasetStatistics{
		TotalMatches: statistics.TotalMatches,
		TotalTeams:   statistics.TotalTeams,
	}

	if statistics.FirstMatchDate != nil {
		firstDate := statistics.FirstMatchDate.Format(time.DateOnly)
		result.FirstMatchDate = &firstDate
	}

	if statistics.LastMatchDate != nil {
		lastDate := statistics.LastMatchDate.Format(time.DateOnly)
		result.LastMatchDate = &lastDate
	}

	return result, nil
}
