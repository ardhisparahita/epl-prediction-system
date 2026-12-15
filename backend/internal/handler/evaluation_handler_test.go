package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/dto"
	"github.com/gofiber/fiber/v3"
)

type mockEvaluationProvider struct {
	response      dto.EvaluationResponse
	image         []byte
	evaluationErr error
	imageErr      error
	called        bool
}

func (m *mockEvaluationProvider) GetEvaluation(
	ctx context.Context,
) (dto.EvaluationResponse, error) {
	m.called = true
	return m.response, m.evaluationErr
}

func (m *mockEvaluationProvider) GetFeatureImportance(
	ctx context.Context,
) ([]byte, error) {
	m.called = true
	return m.image, m.imageErr
}

func newEvaluationTestApp(provider EvaluationProvider) *fiber.App {
	app := fiber.New()

	handler := NewEvaluationHandler(provider)

	app.Get("/api/v1/evaluation", handler.GetReport)
	app.Get(
		"/api/v1/evaluation/feature-importance",
		handler.GetFeatureImportance,
	)

	return app
}

func TestEvaluationHandlerGetReportSuccess(t *testing.T) {
	mockProvider := &mockEvaluationProvider{
		response: dto.EvaluationResponse{
			Metadata: dto.EvaluationMetadata{
				EvaluationSeason:       "2025/2026",
				TrainRows:              2226,
				ValidationRows:         377,
				TestRows:               377,
				FeatureCount:           12,
				ProductionModelVersion: "epl-result-live-2026-2027-v1",
			},
			Metrics: []dto.EvaluationMetric{
				{
					Model:    "Logistic Regression",
					Accuracy: 0.408488,
					MacroF1:  0.385866,
				},
			},
		},
	}

	app := newEvaluationTestApp(mockProvider)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/evaluation",
		nil,
	)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d", resp.StatusCode)
	}

	var result dto.EvaluationResponse

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if result.Metadata.TestRows != 377 {
		t.Errorf("expected 377 test rows, got %d", result.Metadata.TestRows)
	}

	if len(result.Metrics) != 1 {
		t.Errorf("expected 1 metric, got %d", len(result.Metrics))
	}

	if !mockProvider.called {
		t.Error("evaluation provider was not called")
	}
}

func TestEvaluationHandlerFeatureImportanceSuccess(t *testing.T) {
	expectedImage := []byte("\x89PNG\r\n\x1a\nfeature-importance")

	mockProvider := &mockEvaluationProvider{
		image: expectedImage,
	}

	app := newEvaluationTestApp(mockProvider)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/evaluation/feature-importance",
		nil,
	)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d", resp.StatusCode)
	}

	if resp.Header.Get("Content-Type") != "image/png" {
		t.Errorf(
			"expected image/png, got %s",
			resp.Header.Get("Content-Type"),
		)
	}

	result := make([]byte, len(expectedImage))
	if _, err := resp.Body.Read(result); err != nil && len(result) == 0 {
		t.Fatalf("failed to read image response: %v", err)
	}

	if string(result) != string(expectedImage) {
		t.Error("image response does not match expected content")
	}
}

func TestEvaluationHandlerProviderError(t *testing.T) {
	mockProvider := &mockEvaluationProvider{
		evaluationErr: errors.New("ML service connection failed"),
	}

	app := newEvaluationTestApp(mockProvider)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/evaluation",
		nil,
	)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("expected HTTP 502, got %d", resp.StatusCode)
	}
}

func TestEvaluationHandlerEmptyFeatureImportance(t *testing.T) {
	mockProvider := &mockEvaluationProvider{
		image: []byte{},
	}

	app := newEvaluationTestApp(mockProvider)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/evaluation/feature-importance",
		nil,
	)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadGateway {
		t.Fatalf("expected HTTP 502, got %d", resp.StatusCode)
	}
}

func TestEvaluationHandlerServiceNotInitialized(t *testing.T) {
	app := newEvaluationTestApp(nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/evaluation",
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
