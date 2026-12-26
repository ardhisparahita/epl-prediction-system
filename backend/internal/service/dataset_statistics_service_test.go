package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/repository"
)

type datasetStatisticsRepositoryStub struct {
	statistics repository.DatasetStatistics
	err        error
	calls      int
}

func (r *datasetStatisticsRepositoryStub) GetDatasetStatistics(
	ctx context.Context,
) (repository.DatasetStatistics, error) {
	r.calls++
	return r.statistics, r.err
}

func TestNewDatasetStatisticsService(t *testing.T) {
	_, err := NewDatasetStatisticsService(nil)

	if err == nil {
		t.Fatal("expected error for nil repository")
	}

	repo := &datasetStatisticsRepositoryStub{}

	svc, err := NewDatasetStatisticsService(repo)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if svc == nil {
		t.Fatal("expected service instance")
	}
}

func TestDatasetStatisticsServiceGet(t *testing.T) {
	firstDate := time.Date(2018, 8, 10, 0, 0, 0, 0, time.UTC)
	lastDate := time.Date(2026, 11, 8, 0, 0, 0, 0, time.UTC)

	repo := &datasetStatisticsRepositoryStub{
		statistics: repository.DatasetStatistics{
			TotalMatches:   3140,
			TotalTeams:     32,
			FirstMatchDate: &firstDate,
			LastMatchDate:  &lastDate,
		},
	}

	svc, err := NewDatasetStatisticsService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	result, err := svc.Get(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.TotalMatches != 3140 {
		t.Errorf("expected 3140 matches, got %d", result.TotalMatches)
	}

	if result.TotalTeams != 32 {
		t.Errorf("expected 32 teams, got %d", result.TotalTeams)
	}

	if result.FirstMatchDate == nil ||
		*result.FirstMatchDate != "2018-08-10" {
		t.Errorf("unexpected first match date: %v", result.FirstMatchDate)
	}

	if result.LastMatchDate == nil ||
		*result.LastMatchDate != "2026-11-08" {
		t.Errorf("unexpected last match date: %v", result.LastMatchDate)
	}

	if repo.calls != 1 {
		t.Errorf("expected 1 repository call, got %d", repo.calls)
	}
}

func TestDatasetStatisticsServiceGetEmptyDataset(t *testing.T) {
	repo := &datasetStatisticsRepositoryStub{
		statistics: repository.DatasetStatistics{},
	}

	svc, err := NewDatasetStatisticsService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	result, err := svc.Get(context.Background())
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.TotalMatches != 0 || result.TotalTeams != 0 {
		t.Errorf(
			"expected zero statistics, got matches=%d teams=%d",
			result.TotalMatches,
			result.TotalTeams,
		)
	}

	if result.FirstMatchDate != nil {
		t.Errorf("expected nil first date, got %v", result.FirstMatchDate)
	}

	if result.LastMatchDate != nil {
		t.Errorf("expected nil last date, got %v", result.LastMatchDate)
	}
}

func TestDatasetStatisticsServiceGetRepositoryError(t *testing.T) {
	repo := &datasetStatisticsRepositoryStub{
		err: errors.New("database connection failed"),
	}

	svc, err := NewDatasetStatisticsService(repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	_, err = svc.Get(context.Background())
	if err == nil {
		t.Fatal("expected repository error")
	}

	var repositoryErr *RepositoryError
	if !errors.As(err, &repositoryErr) {
		t.Errorf("expected RepositoryError, got %T", err)
	}
}

func TestDatasetStatisticsServiceRejectsUninitializedService(t *testing.T) {
	var svc *DatasetStatisticsService

	_, err := svc.Get(context.Background())
	if err == nil {
		t.Fatal("expected error for nil service")
	}

	svc = &DatasetStatisticsService{}

	_, err = svc.Get(context.Background())
	if err == nil {
		t.Fatal("expected error for uninitialized service")
	}
}
