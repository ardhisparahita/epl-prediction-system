package service

import (
	"context"
	"errors"
	"testing"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/repository"
)

type datasetQualityRepositoryStub struct {
	report repository.DatasetQualityReport
	err    error
	calls  int
}

func (r *datasetQualityRepositoryStub) GetDatasetQualityReport(
	ctx context.Context,
) (repository.DatasetQualityReport, error) {
	r.calls++
	return r.report, r.err
}

func TestNewDatasetQualityService(t *testing.T) {
	_, err := NewDatasetQualityService(nil)

	if err == nil {
		t.Fatal("expected error for nil repository")
	}

	repo := &datasetQualityRepositoryStub{}

	svc, err := NewDatasetQualityService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	if svc == nil {
		t.Fatal("expected service instance")
	}
}

func TestDatasetQualityServiceGetReport(t *testing.T) {
	repo := &datasetQualityRepositoryStub{
		report: repository.DatasetQualityReport{
			TotalMatches:               3140,
			MissingHSTRecords:          100,
			MissingASTRecords:          120,
			IncompleteShotRecords:      150,
			EmptyHomeTeamNames:         0,
			EmptyAwayTeamNames:         0,
			SameTeamFixtures:           0,
			TeamNameVariantGroups:      2,
			TeamNameVariantNames:       4,
			NormalizedDuplicateGroups:  1,
			NormalizedDuplicateRecords: 2,
		},
	}

	svc, err := NewDatasetQualityService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	result, err := svc.GetReport(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	tests := []struct {
		name     string
		expected int64
		actual   int64
	}{
		{"total matches", 3140, result.TotalMatches},
		{"missing HST", 100, result.MissingHSTRecords},
		{"missing AST", 120, result.MissingASTRecords},
		{"incomplete shots", 150, result.IncompleteShotRecords},
		{"empty home teams", 0, result.EmptyHomeTeamNames},
		{"empty away teams", 0, result.EmptyAwayTeamNames},
		{"same team fixtures", 0, result.SameTeamFixtures},
		{"team name variant groups", 2, result.TeamNameVariantGroups},
		{"team name variant names", 4, result.TeamNameVariantNames},
		{"normalized duplicate groups", 1, result.NormalizedDuplicateGroups},
		{"normalized duplicate records", 2, result.NormalizedDuplicateRecords},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.actual != tt.expected {
				t.Errorf("expected %d, got %d", tt.expected, tt.actual)
			}
		})
	}

	if repo.calls != 1 {
		t.Errorf("expected 1 repository call, got %d", repo.calls)
	}
}

func TestDatasetQualityServiceGetReportRepositoryError(t *testing.T) {
	repo := &datasetQualityRepositoryStub{
		err: errors.New("database connection failed"),
	}

	svc, err := NewDatasetQualityService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	_, err = svc.GetReport(context.Background())
	if err == nil {
		t.Fatal("expected repository error")
	}

	var repositoryErr *RepositoryError
	if !errors.As(err, &repositoryErr) {
		t.Errorf("expected RepositoryError, got %T", err)
	}
}

func TestDatasetQualityServiceRejectsUninitializedService(t *testing.T) {
	var svc *DatasetQualityService

	_, err := svc.GetReport(context.Background())
	if err == nil {
		t.Fatal("expected error for nil service")
	}

	svc = &DatasetQualityService{}

	_, err = svc.GetReport(context.Background())
	if err == nil {
		t.Fatal("expected error for uninitialized service")
	}
}
