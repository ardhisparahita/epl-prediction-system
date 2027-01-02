package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/dto"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/repository"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/service"
	"github.com/gofiber/fiber/v3"
)

type mockDatasetImportHistoryService struct {
	result service.DatasetImportHistoryResult
	err    error
	calls  int
	query  service.DatasetImportHistoryQuery
}

func (m *mockDatasetImportHistoryService) List(
	ctx context.Context,
	query service.DatasetImportHistoryQuery,
) (service.DatasetImportHistoryResult, error) {
	m.calls++
	m.query = query

	return m.result, m.err
}

func newDatasetImportHistoryTestApp(
	historyService DatasetImportHistoryService,
) *fiber.App {
	app := fiber.New()

	handler := NewDatasetImportHistoryHandler(historyService)

	app.Get(
		"/api/v1/admin/dataset/import-history",
		handler.GetHistory,
	)

	return app
}

func TestDatasetImportHistoryHandlerGetHistorySuccess(t *testing.T) {
	createdAt := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	completedAt := createdAt.Add(time.Second)

	mockService := &mockDatasetImportHistoryService{
		result: service.DatasetImportHistoryResult{
			Items: []repository.DatasetImportHistoryRecord{
				{
					ID:                8,
					AdminID:           8,
					AdminEmail:        "admin@example.com",
					FileName:          "historical_matches.csv",
					FileSizeBytes:     121398,
					Status:            "success",
					TotalRecords:      3140,
					InsertedRecords:   0,
					SkippedDuplicates: 3140,
					CreatedAt:         createdAt,
					CompletedAt:       &completedAt,
				},
			},
			Page:       2,
			Limit:      5,
			Total:      6,
			TotalPages: 2,
		},
	}

	app := newDatasetImportHistoryTestApp(mockService)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/admin/dataset/import-history?page=2&limit=5&status=success",
		nil,
	)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("failed to perform request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, resp.StatusCode)
	}

	var body struct {
		Status string                       `json:"status"`
		Data   dto.DatasetImportHistoryData `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if body.Status != "success" {
		t.Errorf("expected status success, got %s", body.Status)
	}

	if len(body.Data.Items) != 1 {
		t.Fatalf("expected 1 history item, got %d", len(body.Data.Items))
	}

	item := body.Data.Items[0]

	if item.ID != 8 {
		t.Errorf("expected ID 8, got %d", item.ID)
	}

	if item.AdminEmail != "admin@example.com" {
		t.Errorf("unexpected admin email: %s", item.AdminEmail)
	}

	if item.TotalRecords != 3140 {
		t.Errorf("expected 3140 total records, got %d", item.TotalRecords)
	}

	if item.SkippedDuplicates != 3140 {
		t.Errorf("expected 3140 skipped duplicates, got %d", item.SkippedDuplicates)
	}

	if body.Data.Pagination.Page != 2 {
		t.Errorf("expected page 2, got %d", body.Data.Pagination.Page)
	}

	if body.Data.Pagination.Limit != 5 {
		t.Errorf("expected limit 5, got %d", body.Data.Pagination.Limit)
	}

	if body.Data.Pagination.Total != 6 {
		t.Errorf("expected total 6, got %d", body.Data.Pagination.Total)
	}

	if mockService.calls != 1 {
		t.Errorf("expected service to be called once, got %d", mockService.calls)
	}

	if mockService.query.Page != 2 ||
		mockService.query.Limit != 5 ||
		mockService.query.Status != "success" {
		t.Errorf("unexpected query forwarded to service: %+v", mockService.query)
	}

	if got := resp.Header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("expected Cache-Control no-store, got %q", got)
	}
}

func TestDatasetImportHistoryHandlerDefaultQuery(t *testing.T) {
	mockService := &mockDatasetImportHistoryService{
		result: service.DatasetImportHistoryResult{
			Items:      []repository.DatasetImportHistoryRecord{},
			Page:       1,
			Limit:      10,
			Total:      0,
			TotalPages: 0,
		},
	}

	app := newDatasetImportHistoryTestApp(mockService)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/admin/dataset/import-history",
		nil,
	)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("failed to perform request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected status 200, got %d", resp.StatusCode)
	}

	if mockService.query.Page != 0 || mockService.query.Limit != 0 {
		t.Errorf("expected default query values to be forwarded, got %+v", mockService.query)
	}

	if mockService.result.Page != 1 || mockService.result.Limit != 10 {
		t.Error("unexpected default pagination result")
	}
}

func TestDatasetImportHistoryHandlerInvalidQuery(t *testing.T) {
	tests := []struct {
		name  string
		query string
	}{
		{
			name:  "invalid page",
			query: "?page=abc",
		},
		{
			name:  "zero page",
			query: "?page=0",
		},
		{
			name:  "negative page",
			query: "?page=-1",
		},
		{
			name:  "invalid limit",
			query: "?limit=abc",
		},
		{
			name:  "zero limit",
			query: "?limit=0",
		},
		{
			name:  "negative limit",
			query: "?limit=-1",
		},
		{
			name:  "limit exceeds maximum",
			query: "?limit=101",
		},
		{
			name:  "invalid status",
			query: "?status=unknown",
		},
		{
			name:  "pagination offset overflow",
			query: "?page=" + strconv.Itoa(int(^uint(0)>>1)) + "&limit=100",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &mockDatasetImportHistoryService{}
			app := newDatasetImportHistoryTestApp(mockService)

			req := httptest.NewRequest(
				http.MethodGet,
				"/api/v1/admin/dataset/import-history"+tt.query,
				nil,
			)

			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("failed to perform request: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf(
					"expected status 400, got %d",
					resp.StatusCode,
				)
			}

			if mockService.calls != 0 {
				t.Error("service should not be called for invalid query")
			}
		})
	}
}

func TestDatasetImportHistoryHandlerServiceError(t *testing.T) {
	mockService := &mockDatasetImportHistoryService{
		err: errors.New("database connection failed"),
	}

	app := newDatasetImportHistoryTestApp(mockService)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/admin/dataset/import-history",
		nil,
	)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("failed to perform request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Errorf(
			"expected status 500, got %d",
			resp.StatusCode,
		)
	}

	if mockService.calls != 1 {
		t.Errorf("expected service to be called once, got %d", mockService.calls)
	}
}

func TestDatasetImportHistoryHandlerServiceNotInitialized(t *testing.T) {
	app := newDatasetImportHistoryTestApp(nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/admin/dataset/import-history",
		nil,
	)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("failed to perform request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf(
			"expected status 503, got %d",
			resp.StatusCode,
		)
	}
}
