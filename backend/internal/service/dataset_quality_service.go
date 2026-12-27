package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/dto"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/repository"
)

type DatasetQualityRepository interface {
	GetDatasetQualityReport(
		ctx context.Context,
	) (repository.DatasetQualityReport, error)
}

type DatasetQualityService struct {
	matchRepo DatasetQualityRepository
}

func NewDatasetQualityService(
	matchRepo DatasetQualityRepository,
) (*DatasetQualityService, error) {
	if matchRepo == nil {
		return nil, errors.New("match repository is required")
	}

	return &DatasetQualityService{
		matchRepo: matchRepo,
	}, nil
}

func (s *DatasetQualityService) GetReport(
	ctx context.Context,
) (dto.DatasetQualityReport, error) {
	var result dto.DatasetQualityReport

	if s == nil || s.matchRepo == nil {
		return result, errors.New(
			"dataset quality service is not initialized",
		)
	}

	report, err := s.matchRepo.GetDatasetQualityReport(ctx)
	if err != nil {
		return result, &RepositoryError{
			Err: fmt.Errorf("retrieve dataset quality report: %w", err),
		}
	}

	result = dto.DatasetQualityReport{
		TotalMatches:               report.TotalMatches,
		MissingHSTRecords:          report.MissingHSTRecords,
		MissingASTRecords:          report.MissingASTRecords,
		IncompleteShotRecords:      report.IncompleteShotRecords,
		EmptyHomeTeamNames:         report.EmptyHomeTeamNames,
		EmptyAwayTeamNames:         report.EmptyAwayTeamNames,
		SameTeamFixtures:           report.SameTeamFixtures,
		TeamNameVariantGroups:      report.TeamNameVariantGroups,
		TeamNameVariantNames:       report.TeamNameVariantNames,
		NormalizedDuplicateGroups:  report.NormalizedDuplicateGroups,
		NormalizedDuplicateRecords: report.NormalizedDuplicateRecords,
	}

	return result, nil
}
