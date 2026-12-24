package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/models"
)

type mockMatchImportRepository struct {
	matches  []models.Match
	inserted int64
	err      error
	calls    int
}

func (m *mockMatchImportRepository) ImportMatches(
	ctx context.Context,
	matches []models.Match,
) (int64, error) {
	m.calls++
	m.matches = matches

	return m.inserted, m.err
}

const datasetImportTestCSV = `Date,HomeTeam,AwayTeam,FTHG,FTAG,HST,AST
2026-08-15,Arsenal,Chelsea,2,1,6,4
2026-08-16,Liverpool,Manchester City,1,1,8,5
2026-08-17,Newcastle,Everton,3,0,7,2
`

func TestDatasetImportServiceSuccess(t *testing.T) {
	repository := &mockMatchImportRepository{
		inserted: 2,
	}

	importService, err := NewDatasetImportService(repository)
	if err != nil {
		t.Fatalf("failed to create import service: %v", err)
	}

	summary, err := importService.ImportCSV(
		context.Background(),
		strings.NewReader(datasetImportTestCSV),
	)
	if err != nil {
		t.Fatalf("failed to import CSV: %v", err)
	}

	if summary.TotalRecords != 3 {
		t.Errorf("expected 3 total records, got %d", summary.TotalRecords)
	}

	if summary.InsertedRecords != 2 {
		t.Errorf("expected 2 inserted records, got %d", summary.InsertedRecords)
	}

	if summary.SkippedDuplicates != 1 {
		t.Errorf("expected 1 skipped record, got %d", summary.SkippedDuplicates)
	}

	if repository.calls != 1 {
		t.Errorf("expected repository to be called once, got %d", repository.calls)
	}

	if len(repository.matches) != 3 {
		t.Errorf("expected 3 matches forwarded, got %d", len(repository.matches))
	}
}

func TestDatasetImportServiceEmptyCSV(t *testing.T) {
	repository := &mockMatchImportRepository{}

	importService, err := NewDatasetImportService(repository)
	if err != nil {
		t.Fatalf("failed to create import service: %v", err)
	}

	csvData := `Date,HomeTeam,AwayTeam,FTHG,FTAG,HST,AST`

	summary, err := importService.ImportCSV(
		context.Background(),
		strings.NewReader(csvData),
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if summary.TotalRecords != 0 {
		t.Errorf("expected 0 records, got %d", summary.TotalRecords)
	}

	if repository.calls != 0 {
		t.Error("repository should not be called for empty CSV")
	}
}

func TestDatasetImportServiceRejectsInvalidCSV(t *testing.T) {
	repository := &mockMatchImportRepository{}

	importService, err := NewDatasetImportService(repository)
	if err != nil {
		t.Fatalf("failed to create import service: %v", err)
	}

	csvData := `Date,HomeTeam,AwayTeam,FTHG,FTAG,HST,AST
invalid-date,Arsenal,Chelsea,2,1,6,4`

	_, err = importService.ImportCSV(
		context.Background(),
		strings.NewReader(csvData),
	)

	if err == nil {
		t.Fatal("expected CSV parsing error")
	}

	if repository.calls != 0 {
		t.Error("repository should not be called for invalid CSV")
	}
}

func TestDatasetImportServiceHandlesRepositoryError(t *testing.T) {
	expectedErr := errors.New("database connection failed")

	repository := &mockMatchImportRepository{
		err: expectedErr,
	}

	importService, err := NewDatasetImportService(repository)
	if err != nil {
		t.Fatalf("failed to create import service: %v", err)
	}

	_, err = importService.ImportCSV(
		context.Background(),
		strings.NewReader(datasetImportTestCSV),
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected repository error, got %v", err)
	}
}

func TestDatasetImportServiceRejectsInvalidRepositoryResult(t *testing.T) {
	tests := []struct {
		name     string
		inserted int64
	}{
		{
			name:     "negative inserted count",
			inserted: -1,
		},
		{
			name:     "inserted count exceeds total",
			inserted: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &mockMatchImportRepository{
				inserted: tt.inserted,
			}

			importService, err := NewDatasetImportService(repository)
			if err != nil {
				t.Fatalf("failed to create import service: %v", err)
			}

			_, err = importService.ImportCSV(
				context.Background(),
				strings.NewReader(datasetImportTestCSV),
			)

			if err == nil {
				t.Fatal("expected invalid repository result error")
			}
		})
	}
}

func TestNewDatasetImportServiceRejectsNilRepository(t *testing.T) {
	_, err := NewDatasetImportService(nil)

	if err == nil {
		t.Fatal("expected error for nil repository")
	}
}

func TestDatasetImportServiceRejectsUninitializedService(t *testing.T) {
	var importService *DatasetImportService

	_, err := importService.ImportCSV(
		context.Background(),
		strings.NewReader(datasetImportTestCSV),
	)

	if err == nil {
		t.Fatal("expected uninitialized service error")
	}
}
