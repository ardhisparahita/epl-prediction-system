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

type datasetStatisticsServiceStub struct {
	result dto.DatasetStatistics
	err    error
}

func (s *datasetStatisticsServiceStub) Get(
	ctx context.Context,
) (dto.DatasetStatistics, error) {
	return s.result, s.err
}

func TestDatasetStatisticsHandlerGetStatistics(t *testing.T) {
	tests := []struct {
		name           string
		service        DatasetStatisticsService
		expectedStatus int
		expectedBody   string
	}{
		{
			name: "successful statistics retrieval",
			service: &datasetStatisticsServiceStub{
				result: dto.DatasetStatistics{
					TotalMatches: 3140,
					TotalTeams:   32,
				},
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `"status":"success"`,
		},
		{
			name: "repository error",
			service: &datasetStatisticsServiceStub{
				err: errors.New("database error"),
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   `"message":"Internal server error"`,
		},
		{
			name:           "unavailable service",
			service:        nil,
			expectedStatus: http.StatusServiceUnavailable,
			expectedBody:   `"message":"Dataset statistics service is not initialized"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()

			handler := NewDatasetStatisticsHandler(tt.service)
			app.Get("/statistics", handler.GetStatistics)

			req := httptest.NewRequest(
				http.MethodGet,
				"/statistics",
				nil,
			)

			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("failed to perform request: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != tt.expectedStatus {
				t.Fatalf(
					"expected status %d, got %d",
					tt.expectedStatus,
					resp.StatusCode,
				)
			}

			var body map[string]any

			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			encodedBody, err := json.Marshal(body)
			if err != nil {
				t.Fatalf("failed to encode response: %v", err)
			}

			if !contains(string(encodedBody), tt.expectedBody) {
				t.Errorf(
					"expected response to contain %s, got %s",
					tt.expectedBody,
					encodedBody,
				)
			}

			if tt.expectedStatus == http.StatusOK {
				if resp.Header.Get("Cache-Control") != "no-store" {
					t.Error("expected Cache-Control: no-store")
				}

				data, ok := body["data"].(map[string]any)
				if !ok {
					t.Fatal("expected data object in response")
				}

				if data["total_matches"] != float64(3140) {
					t.Errorf(
						"expected 3140 matches, got %v",
						data["total_matches"],
					)
				}

				if data["total_teams"] != float64(32) {
					t.Errorf(
						"expected 32 teams, got %v",
						data["total_teams"],
					)
				}
			}
		})
	}
}

func contains(value, substr string) bool {
	return len(value) >= len(substr) &&
		findSubstring(value, substr)
}

func findSubstring(value, substr string) bool {
	for i := 0; i <= len(value)-len(substr); i++ {
		if value[i:i+len(substr)] == substr {
			return true
		}
	}

	return false
}
