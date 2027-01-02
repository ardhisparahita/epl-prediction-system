package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/security"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/service"
	"github.com/gofiber/fiber/v3"
)

type mockDatasetImporter struct {
	summary service.DatasetImportSummary
	err     error
	calls   int
	input   string

	adminID       uint64
	fileName      string
	fileSizeBytes int64
}

func (m *mockDatasetImporter) ImportCSV(
	ctx context.Context,
	adminID uint64,
	fileName string,
	fileSizeBytes int64,
	input io.Reader,
) (service.DatasetImportSummary, error) {
	m.calls++

	m.adminID = adminID
	m.fileName = fileName
	m.fileSizeBytes = fileSizeBytes

	content, err := io.ReadAll(input)
	if err != nil {
		return service.DatasetImportSummary{}, err
	}

	m.input = string(content)

	return m.summary, m.err
}

const validDatasetTestCSV = `Date,HomeTeam,AwayTeam,FTHG,FTAG,HST,AST
2026-08-15,Arsenal,Chelsea,2,1,6,4
`

func newDatasetTestApp(importer DatasetImportAuditor) *fiber.App {
	app := fiber.New(fiber.Config{
		BodyLimit: int(MaxDatasetFileSize + 1024*1024),
	})

	handler := NewDatasetHandler(importer)

	// Simulate authenticated administrator claims from JWT middleware.
	app.Post(
		"/api/v1/admin/dataset/import",
		func(c fiber.Ctx) error {
			c.Locals("auth_claims", &security.AccessTokenClaims{
				UserID: 42,
			})

			return c.Next()
		},
		handler.ImportCSV,
	)

	return app
}

func createDatasetMultipart(
	t *testing.T,
	filename string,
	content string,
) (*bytes.Buffer, string) {
	t.Helper()

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("failed to create multipart file: %v", err)
	}

	if _, err := io.WriteString(part, content); err != nil {
		t.Fatalf("failed to write multipart content: %v", err)
	}

	if err := writer.Close(); err != nil {
		t.Fatalf("failed to close multipart writer: %v", err)
	}

	return body, writer.FormDataContentType()
}

func TestDatasetHandlerImportSuccess(t *testing.T) {
	mockService := &mockDatasetImporter{
		summary: service.DatasetImportSummary{
			TotalRecords:      3140,
			InsertedRecords:   100,
			SkippedDuplicates: 3040,
		},
	}

	app := newDatasetTestApp(mockService)

	body, contentType := createDatasetMultipart(
		t,
		"historical_matches.csv",
		validDatasetTestCSV,
	)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/admin/dataset/import",
		body,
	)
	req.Header.Set("Content-Type", contentType)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d", resp.StatusCode)
	}

	var result struct {
		Status string `json:"status"`
		Data   struct {
			TotalRecords      int64 `json:"total_records"`
			InsertedRecords   int64 `json:"inserted_records"`
			SkippedDuplicates int64 `json:"skipped_duplicates"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if result.Status != "success" {
		t.Errorf("expected success status, got %s", result.Status)
	}

	if result.Data.TotalRecords != 3140 {
		t.Errorf("expected 3140 total records, got %d",
			result.Data.TotalRecords)
	}

	if result.Data.InsertedRecords != 100 {
		t.Errorf("expected 100 inserted records, got %d",
			result.Data.InsertedRecords)
	}

	if result.Data.SkippedDuplicates != 3040 {
		t.Errorf("expected 3040 skipped records, got %d",
			result.Data.SkippedDuplicates)
	}

	if mockService.calls != 1 {
		t.Errorf("expected service to be called once, got %d",
			mockService.calls)
	}

	if mockService.adminID != 42 {
		t.Errorf(
			"expected admin ID 42, got %d",
			mockService.adminID,
		)
	}

	if mockService.fileName != "historical_matches.csv" {
		t.Errorf(
			"expected historical_matches.csv, got %s",
			mockService.fileName,
		)
	}

	if mockService.fileSizeBytes != int64(len(validDatasetTestCSV)) {
		t.Errorf(
			"expected file size %d, got %d",
			len(validDatasetTestCSV),
			mockService.fileSizeBytes,
		)
	}

	if mockService.input != validDatasetTestCSV {
		t.Error("uploaded CSV was not forwarded correctly")
	}

	if resp.Header.Get("Cache-Control") != "no-store" {
		t.Error("expected Cache-Control: no-store")
	}
}

func TestDatasetHandlerMissingFile(t *testing.T) {
	mockService := &mockDatasetImporter{}

	app := newDatasetTestApp(mockService)

	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)
	writer.WriteField("other", "value")
	writer.Close()

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/admin/dataset/import",
		body,
	)
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected HTTP 400, got %d", resp.StatusCode)
	}

	if mockService.calls != 0 {
		t.Error("service should not be called without a file")
	}
}

func TestDatasetHandlerRejectsUnsupportedExtension(t *testing.T) {
	mockService := &mockDatasetImporter{}

	app := newDatasetTestApp(mockService)

	body, contentType := createDatasetMultipart(
		t,
		"matches.txt",
		validDatasetTestCSV,
	)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/admin/dataset/import",
		body,
	)
	req.Header.Set("Content-Type", contentType)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("expected HTTP 415, got %d", resp.StatusCode)
	}

	if mockService.calls != 0 {
		t.Error("service should not be called for unsupported file extension")
	}
}

func TestDatasetHandlerRejectsOversizedFile(t *testing.T) {
	mockService := &mockDatasetImporter{}

	app := newDatasetTestApp(mockService)

	oversizedContent := strings.Repeat(
		"x",
		int(MaxDatasetFileSize)+1,
	)

	body, contentType := createDatasetMultipart(
		t,
		"large.csv",
		oversizedContent,
	)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/admin/dataset/import",
		body,
	)
	req.Header.Set("Content-Type", contentType)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected HTTP 413, got %d", resp.StatusCode)
	}

	if mockService.calls != 0 {
		t.Error("service should not be called for oversized file")
	}
}

func TestDatasetHandlerInvalidCSV(t *testing.T) {
	mockService := &mockDatasetImporter{
		err: errors.Join(
			service.ErrInvalidMatchCSV,
			errors.New("CSV line 2: invalid date"),
		),
	}

	app := newDatasetTestApp(mockService)

	body, contentType := createDatasetMultipart(
		t,
		"invalid.csv",
		"invalid CSV content",
	)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/admin/dataset/import",
		body,
	)
	req.Header.Set("Content-Type", contentType)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("expected HTTP 422, got %d", resp.StatusCode)
	}

	if mockService.calls != 1 {
		t.Error("expected import service to be called once")
	}
}

func TestDatasetHandlerRepositoryError(t *testing.T) {
	mockService := &mockDatasetImporter{
		err: errors.New("database connection failed"),
	}

	app := newDatasetTestApp(mockService)

	body, contentType := createDatasetMultipart(
		t,
		"matches.csv",
		validDatasetTestCSV,
	)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/admin/dataset/import",
		body,
	)
	req.Header.Set("Content-Type", contentType)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected HTTP 500, got %d", resp.StatusCode)
	}
}

func TestDatasetHandlerServiceNotInitialized(t *testing.T) {
	app := newDatasetTestApp(nil)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/admin/dataset/import",
		nil,
	)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("expected HTTP 503, got %d", resp.StatusCode)
	}
}

func TestDatasetHandlerRequiresAuthenticatedAdmin(t *testing.T) {
	mockService := &mockDatasetImporter{}

	app := fiber.New()

	handler := NewDatasetHandler(mockService)

	// Deliberately register without authentication claims.
	app.Post(
		"/api/v1/admin/dataset/import",
		handler.ImportCSV,
	)

	body, contentType := createDatasetMultipart(
		t,
		"historical_matches.csv",
		validDatasetTestCSV,
	)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/admin/dataset/import",
		body,
	)

	req.Header.Set("Content-Type", contentType)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf(
			"expected HTTP 401, got %d",
			resp.StatusCode,
		)
	}

	if mockService.calls != 0 {
		t.Error("import service must not be called without authenticated admin")
	}
}
