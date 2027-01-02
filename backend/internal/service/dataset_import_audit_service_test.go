package service

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/models"
)

type datasetImportExecutorStub struct {
	summary DatasetImportSummary
	err     error
	calls   int
}

func (s *datasetImportExecutorStub) ImportCSV(
	ctx context.Context,
	input io.Reader,
) (DatasetImportSummary, error) {
	s.calls++
	return s.summary, s.err
}

type datasetImportAuditRepositoryStub struct {
	log *models.DatasetImportLog

	createErr      error
	markSuccessErr error
	markFailedErr  error

	createCalls      int
	markSuccessCalls int
	markFailedCalls  int

	failedMessage string
	failedTotal   int64
}

func (r *datasetImportAuditRepositoryStub) Create(
	ctx context.Context,
	log *models.DatasetImportLog,
) error {
	r.createCalls++

	if r.createErr != nil {
		return r.createErr
	}

	log.ID = 100
	log.Status = models.DatasetImportStatusProcessing

	r.log = log
	return nil
}

func (r *datasetImportAuditRepositoryStub) MarkSuccess(
	ctx context.Context,
	id uint64,
	totalRecords int64,
	insertedRecords int64,
	skippedDuplicates int64,
) error {
	r.markSuccessCalls++

	if id != 100 {
		return errors.New("unexpected import log ID")
	}

	if r.markSuccessErr != nil {
		return r.markSuccessErr
	}

	return nil
}

func (r *datasetImportAuditRepositoryStub) MarkFailed(
	ctx context.Context,
	id uint64,
	totalRecords int64,
	errorMessage string,
) error {
	r.markFailedCalls++

	r.failedTotal = totalRecords
	r.failedMessage = errorMessage

	if id != 100 {
		return errors.New("unexpected import log ID")
	}

	return r.markFailedErr
}

func TestNewDatasetImportAuditService(t *testing.T) {
	importer := &datasetImportExecutorStub{}
	repo := &datasetImportAuditRepositoryStub{}

	_, err := NewDatasetImportAuditService(nil, repo)
	if err == nil {
		t.Fatal("expected error for nil importer")
	}

	_, err = NewDatasetImportAuditService(importer, nil)
	if err == nil {
		t.Fatal("expected error for nil audit repository")
	}

	svc, err := NewDatasetImportAuditService(importer, repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	if svc == nil {
		t.Fatal("expected service instance")
	}
}

func TestDatasetImportAuditServiceImportSuccess(t *testing.T) {
	importer := &datasetImportExecutorStub{
		summary: DatasetImportSummary{
			TotalRecords:      100,
			InsertedRecords:   80,
			SkippedDuplicates: 20,
		},
	}

	repo := &datasetImportAuditRepositoryStub{}

	svc, err := NewDatasetImportAuditService(importer, repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	result, err := svc.ImportCSV(
		context.Background(),
		1,
		"historical_matches.csv",
		2048,
		strings.NewReader("test CSV"),
	)
	if err != nil {
		t.Fatalf("expected successful import, got %v", err)
	}

	if result.TotalRecords != 100 {
		t.Errorf("expected 100 total records, got %d", result.TotalRecords)
	}

	if repo.createCalls != 1 {
		t.Errorf("expected 1 audit creation, got %d", repo.createCalls)
	}

	if repo.markSuccessCalls != 1 {
		t.Errorf("expected 1 success update, got %d", repo.markSuccessCalls)
	}

	if repo.markFailedCalls != 0 {
		t.Errorf("expected 0 failed updates, got %d", repo.markFailedCalls)
	}

	if importer.calls != 1 {
		t.Errorf("expected 1 import call, got %d", importer.calls)
	}

	if repo.log == nil {
		t.Fatal("expected audit log to be created")
	}

	if repo.log.AdminID != 1 {
		t.Errorf("expected admin ID 1, got %d", repo.log.AdminID)
	}

	if repo.log.Status != models.DatasetImportStatusProcessing {
		t.Errorf("expected processing status, got %s", repo.log.Status)
	}
}

func TestDatasetImportAuditServiceImportFailure(t *testing.T) {
	importer := &datasetImportExecutorStub{
		err: errors.New("invalid CSV data"),
	}

	repo := &datasetImportAuditRepositoryStub{}

	svc, err := NewDatasetImportAuditService(importer, repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	_, err = svc.ImportCSV(
		context.Background(),
		1,
		"invalid.csv",
		1024,
		strings.NewReader("invalid data"),
	)

	if err == nil {
		t.Fatal("expected import error")
	}

	if repo.createCalls != 1 {
		t.Errorf("expected 1 audit creation, got %d", repo.createCalls)
	}

	if repo.markFailedCalls != 1 {
		t.Errorf("expected 1 failed update, got %d", repo.markFailedCalls)
	}

	if repo.markSuccessCalls != 0 {
		t.Errorf("expected 0 success updates, got %d", repo.markSuccessCalls)
	}

	if repo.failedMessage != "invalid CSV data" {
		t.Errorf("unexpected error message: %s", repo.failedMessage)
	}
}

func TestDatasetImportAuditServiceCreateAuditFailure(t *testing.T) {
	importer := &datasetImportExecutorStub{}

	repo := &datasetImportAuditRepositoryStub{
		createErr: errors.New("database unavailable"),
	}

	svc, err := NewDatasetImportAuditService(importer, repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	_, err = svc.ImportCSV(
		context.Background(),
		1,
		"historical_matches.csv",
		1024,
		strings.NewReader("test CSV"),
	)

	if err == nil {
		t.Fatal("expected audit creation error")
	}

	if importer.calls != 0 {
		t.Error("import must not execute when audit creation fails")
	}
}

func TestDatasetImportAuditServiceMarkFailedError(t *testing.T) {
	importer := &datasetImportExecutorStub{
		err: errors.New("invalid CSV"),
	}

	repo := &datasetImportAuditRepositoryStub{
		markFailedErr: errors.New("audit update failed"),
	}

	svc, err := NewDatasetImportAuditService(importer, repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	_, err = svc.ImportCSV(
		context.Background(),
		1,
		"invalid.csv",
		1024,
		strings.NewReader("invalid"),
	)

	if err == nil {
		t.Fatal("expected combined error")
	}
}

func TestDatasetImportAuditServiceMarkSuccessError(t *testing.T) {
	importer := &datasetImportExecutorStub{
		summary: DatasetImportSummary{
			TotalRecords:      10,
			InsertedRecords:   10,
			SkippedDuplicates: 0,
		},
	}

	repo := &datasetImportAuditRepositoryStub{
		markSuccessErr: errors.New("audit update failed"),
	}

	svc, err := NewDatasetImportAuditService(importer, repo)
	if err != nil {
		t.Fatalf("failed to create service: %v", err)
	}

	_, err = svc.ImportCSV(
		context.Background(),
		1,
		"matches.csv",
		1024,
		strings.NewReader("test"),
	)

	if err == nil {
		t.Fatal("expected audit finalization error")
	}
}

func TestDatasetImportAuditServiceRejectsInvalidArguments(t *testing.T) {
	tests := []struct {
		name     string
		adminID  uint64
		fileName string
		fileSize int64
		input    io.Reader
	}{
		{
			name:     "zero admin ID",
			adminID:  0,
			fileName: "matches.csv",
			fileSize: 100,
			input:    strings.NewReader("test"),
		},
		{
			name:     "empty file name",
			adminID:  1,
			fileName: "",
			fileSize: 100,
			input:    strings.NewReader("test"),
		},
		{
			name:     "negative file size",
			adminID:  1,
			fileName: "matches.csv",
			fileSize: -1,
			input:    strings.NewReader("test"),
		},
		{
			name:     "nil input",
			adminID:  1,
			fileName: "matches.csv",
			fileSize: 100,
			input:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			importer := &datasetImportExecutorStub{}
			repo := &datasetImportAuditRepositoryStub{}

			svc, err := NewDatasetImportAuditService(importer, repo)
			if err != nil {
				t.Fatal(err)
			}

			_, err = svc.ImportCSV(
				context.Background(),
				tt.adminID,
				tt.fileName,
				tt.fileSize,
				tt.input,
			)

			if err == nil {
				t.Fatal("expected validation error")
			}

			if repo.createCalls != 0 {
				t.Error("invalid input must not create audit log")
			}

			if importer.calls != 0 {
				t.Error("invalid input must not execute import")
			}
		})
	}
}

func TestTruncateAuditError(t *testing.T) {
	message := strings.Repeat("A", maxAuditErrorLength+100)

	result := truncateAuditError(message)

	if len([]rune(result)) != maxAuditErrorLength {
		t.Errorf(
			"expected %d characters, got %d",
			maxAuditErrorLength,
			len([]rune(result)),
		)
	}
}
