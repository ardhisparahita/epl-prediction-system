//go:build integration

package repository

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/models"
	"gorm.io/gorm"
)

func createImportTestAdmin(
	t *testing.T,
	tx *gorm.DB,
	suffix string,
) *models.User {
	t.Helper()

	user := &models.User{
		Email:        "import-test-" + suffix + "@example.com",
		PasswordHash: "integration-test-password-hash",
		Role:         models.RoleAdmin,
		IsActive:     true,
	}

	if err := tx.Create(user).Error; err != nil {
		t.Fatalf("failed to create test admin: %v", err)
	}

	return user
}

func createImportTestLog(
	t *testing.T,
	repo *DatasetImportLogRepository,
	adminID uint64,
	fileName string,
	createdAt time.Time,
) *models.DatasetImportLog {
	t.Helper()

	log := &models.DatasetImportLog{
		AdminID:       adminID,
		FileName:      fileName,
		FileSizeBytes: 1024,
		CreatedAt:     createdAt,
	}

	if err := repo.Create(context.Background(), log); err != nil {
		t.Fatalf("failed to create import log: %v", err)
	}

	return log
}

func TestDatasetImportLogRepositoryCreate(t *testing.T) {
	_, tx := setupMatchRepositoryIntegrationTest(t)

	repo, err := NewDatasetImportLogRepository(tx)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	admin := createImportTestAdmin(t, tx, suffix)

	log := &models.DatasetImportLog{
		AdminID:           admin.ID,
		FileName:          "historical_matches.csv",
		FileSizeBytes:     2048,
		Status:            models.DatasetImportStatusFailed,
		TotalRecords:      100,
		InsertedRecords:   80,
		SkippedDuplicates: 20,
	}

	if err := repo.Create(context.Background(), log); err != nil {
		t.Fatalf("failed to create import log: %v", err)
	}

	if log.ID == 0 {
		t.Fatal("expected generated import log ID")
	}

	var stored models.DatasetImportLog

	if err := tx.First(&stored, log.ID).Error; err != nil {
		t.Fatalf("failed to retrieve import log: %v", err)
	}

	if stored.AdminID != admin.ID {
		t.Errorf("expected admin ID %d, got %d", admin.ID, stored.AdminID)
	}

	if stored.FileName != "historical_matches.csv" {
		t.Errorf("unexpected file name: %s", stored.FileName)
	}

	if stored.Status != models.DatasetImportStatusProcessing {
		t.Errorf("expected processing status, got %s", stored.Status)
	}

	if stored.TotalRecords != 0 ||
		stored.InsertedRecords != 0 ||
		stored.SkippedDuplicates != 0 {
		t.Error("new import log should start with zero record counts")
	}

	if stored.CompletedAt != nil {
		t.Error("new import log should not have completed_at")
	}

	if stored.CreatedAt.IsZero() {
		t.Error("expected created_at to be populated")
	}
}

func TestDatasetImportLogRepositoryMarkSuccess(t *testing.T) {
	_, tx := setupMatchRepositoryIntegrationTest(t)

	repo, err := NewDatasetImportLogRepository(tx)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	admin := createImportTestAdmin(
		t,
		tx,
		fmt.Sprintf("%d", time.Now().UnixNano()),
	)

	log := createImportTestLog(
		t,
		repo,
		admin.ID,
		"historical_matches.csv",
		time.Now().UTC(),
	)

	err = repo.MarkSuccess(
		context.Background(),
		log.ID,
		100,
		80,
		20,
	)
	if err != nil {
		t.Fatalf("failed to mark import successful: %v", err)
	}

	var stored models.DatasetImportLog

	if err := tx.First(&stored, log.ID).Error; err != nil {
		t.Fatalf("failed to retrieve updated log: %v", err)
	}

	if stored.Status != models.DatasetImportStatusSuccess {
		t.Errorf("expected success status, got %s", stored.Status)
	}

	if stored.TotalRecords != 100 {
		t.Errorf("expected 100 total records, got %d", stored.TotalRecords)
	}

	if stored.InsertedRecords != 80 {
		t.Errorf("expected 80 inserted records, got %d", stored.InsertedRecords)
	}

	if stored.SkippedDuplicates != 20 {
		t.Errorf("expected 20 duplicates, got %d", stored.SkippedDuplicates)
	}

	if stored.CompletedAt == nil {
		t.Error("expected completed_at to be populated")
	}

	if stored.ErrorMessage != nil {
		t.Errorf("expected no error message, got %v", stored.ErrorMessage)
	}

	// A completed import must not be updated again.
	err = repo.MarkFailed(
		context.Background(),
		log.ID,
		100,
		"unexpected failure",
	)

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("expected ErrRecordNotFound, got %v", err)
	}
}

func TestDatasetImportLogRepositoryMarkFailed(t *testing.T) {
	_, tx := setupMatchRepositoryIntegrationTest(t)

	repo, err := NewDatasetImportLogRepository(tx)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	admin := createImportTestAdmin(
		t,
		tx,
		fmt.Sprintf("%d", time.Now().UnixNano()),
	)

	log := createImportTestLog(
		t,
		repo,
		admin.ID,
		"invalid_dataset.csv",
		time.Now().UTC(),
	)

	expectedError := "invalid CSV data: invalid FTHG"

	err = repo.MarkFailed(
		context.Background(),
		log.ID,
		25,
		expectedError,
	)
	if err != nil {
		t.Fatalf("failed to mark import as failed: %v", err)
	}

	var stored models.DatasetImportLog

	if err := tx.First(&stored, log.ID).Error; err != nil {
		t.Fatalf("failed to retrieve updated log: %v", err)
	}

	if stored.Status != models.DatasetImportStatusFailed {
		t.Errorf("expected failed status, got %s", stored.Status)
	}

	if stored.TotalRecords != 25 {
		t.Errorf("expected 25 records, got %d", stored.TotalRecords)
	}

	if stored.ErrorMessage == nil ||
		*stored.ErrorMessage != expectedError {
		t.Errorf("unexpected error message: %v", stored.ErrorMessage)
	}

	if stored.CompletedAt == nil {
		t.Error("expected completed_at to be populated")
	}

	if stored.InsertedRecords != 0 ||
		stored.SkippedDuplicates != 0 {
		t.Error("failed import should retain zero inserted and skipped records")
	}

	// A failed import must not transition to success.
	err = repo.MarkSuccess(
		context.Background(),
		log.ID,
		25,
		25,
		0,
	)

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Errorf("expected ErrRecordNotFound, got %v", err)
	}
}

func TestDatasetImportLogRepositoryFindHistory(t *testing.T) {
	_, tx := setupMatchRepositoryIntegrationTest(t)

	repo, err := NewDatasetImportLogRepository(tx)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())

	adminA := createImportTestAdmin(t, tx, suffix+"a")
	adminB := createImportTestAdmin(t, tx, suffix+"b")

	baseDate := time.Date(
		2026, 12, 1,
		10, 0, 0,
		0,
		time.UTC,
	)

	// Create three import logs for admin A.
	logA1 := createImportTestLog(
		t, repo, adminA.ID, "first.csv", baseDate,
	)

	logA2 := createImportTestLog(
		t, repo, adminA.ID, "second.csv", baseDate.Add(1*time.Hour),
	)

	logA3 := createImportTestLog(
		t, repo, adminA.ID, "third.csv", baseDate.Add(2*time.Hour),
	)

	// Create one import log for admin B.
	createImportTestLog(
		t, repo, adminB.ID, "fourth.csv", baseDate.Add(3*time.Hour),
	)

	// Change log statuses for filtering.
	if err := repo.MarkSuccess(
		context.Background(),
		logA1.ID,
		10,
		8,
		2,
	); err != nil {
		t.Fatalf("failed to update first log: %v", err)
	}

	if err := repo.MarkFailed(
		context.Background(),
		logA2.ID,
		5,
		"invalid CSV",
	); err != nil {
		t.Fatalf("failed to update second log: %v", err)
	}

	// Test pagination.
	records, total, err := repo.FindHistory(
		context.Background(),
		DatasetImportHistoryFilters{},
		2,
		0,
	)
	if err != nil {
		t.Fatalf("failed to find import history: %v", err)
	}

	if total != 4 {
		t.Errorf("expected 4 total records, got %d", total)
	}

	if len(records) != 2 {
		t.Fatalf("expected 2 records on page, got %d", len(records))
	}

	// Verify descending date order.
	if records[0].ID == 0 || records[1].ID == 0 {
		t.Error("expected valid history record IDs")
	}

	if records[0].CreatedAt.Before(records[1].CreatedAt) {
		t.Error("expected history ordered by newest first")
	}

	// Verify admin email is included.
	if records[0].AdminEmail != adminB.Email {
		t.Errorf(
			"expected admin email %s, got %s",
			adminB.Email,
			records[0].AdminEmail,
		)
	}

	// Test filtering by status.
	successRecords, successTotal, err := repo.FindHistory(
		context.Background(),
		DatasetImportHistoryFilters{
			Status: models.DatasetImportStatusSuccess,
		},
		10,
		0,
	)
	if err != nil {
		t.Fatalf("failed to filter successful imports: %v", err)
	}

	if successTotal != 1 || len(successRecords) != 1 {
		t.Errorf(
			"expected 1 successful record, total=%d returned=%d",
			successTotal,
			len(successRecords),
		)
	}

	// Test filtering by administrator.
	adminRecords, adminTotal, err := repo.FindHistory(
		context.Background(),
		DatasetImportHistoryFilters{
			AdminID: adminA.ID,
		},
		10,
		0,
	)
	if err != nil {
		t.Fatalf("failed to filter by admin: %v", err)
	}

	if adminTotal != 3 || len(adminRecords) != 3 {
		t.Errorf(
			"expected 3 records for admin A, total=%d returned=%d",
			adminTotal,
			len(adminRecords),
		)
	}

	_ = logA3
}

func TestDatasetImportLogRepositoryRejectsInvalidArguments(t *testing.T) {
	_, tx := setupMatchRepositoryIntegrationTest(t)

	repo, err := NewDatasetImportLogRepository(tx)
	if err != nil {
		t.Fatalf("failed to create repository: %v", err)
	}

	tests := []struct {
		name    string
		filters DatasetImportHistoryFilters
		limit   int
		offset  int
	}{
		{
			name:  "zero limit",
			limit: 0,
		},
		{
			name:  "negative limit",
			limit: -1,
		},
		{
			name:   "negative offset",
			limit:  10,
			offset: -1,
		},
		{
			name: "invalid status",
			filters: DatasetImportHistoryFilters{
				Status: "unknown",
			},
			limit: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := repo.FindHistory(
				context.Background(),
				tt.filters,
				tt.limit,
				tt.offset,
			)

			if err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
