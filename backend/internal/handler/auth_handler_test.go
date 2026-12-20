package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/dto"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/service"
	"github.com/gofiber/fiber/v3"
)

type mockAuthService struct {
	email    string
	password string
	token    string
	err      error
	calls    int
}

func (m *mockAuthService) Login(
	ctx context.Context,
	email string,
	password string,
) (string, error) {
	m.calls++
	m.email = email
	m.password = password

	return m.token, m.err
}

func newAuthTestApp(authService AuthService) *fiber.App {
	app := fiber.New()

	handler := NewAuthHandler(authService)

	app.Post("/api/v1/auth/login", handler.Login)

	return app
}

func TestAuthHandlerLoginSuccess(t *testing.T) {
	mockService := &mockAuthService{
		token: "signed.admin.access.token",
	}

	app := newAuthTestApp(mockService)

	body := `{
		"email": "admin@example.com",
		"password": "AdminPassword123!"
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/login",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d", resp.StatusCode)
	}

	var result dto.LoginResponse

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if result.AccessToken != "signed.admin.access.token" {
		t.Errorf("unexpected access token: %s", result.AccessToken)
	}

	if result.TokenType != "Bearer" {
		t.Errorf("expected Bearer token type, got %s", result.TokenType)
	}

	if mockService.calls != 1 {
		t.Errorf("expected service to be called once, got %d",
			mockService.calls)
	}

	if mockService.email != "admin@example.com" {
		t.Errorf("unexpected email forwarded: %s", mockService.email)
	}

	if mockService.password != "AdminPassword123!" {
		t.Error("password was not forwarded correctly")
	}

	if resp.Header.Get("Cache-Control") != "no-store" {
		t.Error("expected Cache-Control: no-store")
	}

	if resp.Header.Get("Pragma") != "no-cache" {
		t.Error("expected Pragma: no-cache")
	}
}

func TestAuthHandlerLoginInvalidJSON(t *testing.T) {
	mockService := &mockAuthService{}

	app := newAuthTestApp(mockService)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/login",
		strings.NewReader(`{"email":`),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected HTTP 400, got %d", resp.StatusCode)
	}

	if mockService.calls != 0 {
		t.Error("auth service should not be called for invalid JSON")
	}
}

func TestAuthHandlerLoginRejectsEmptyCredentials(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{
			name: "empty email",
			body: `{
				"email": "",
				"password": "AdminPassword123!"
			}`,
		},
		{
			name: "empty password",
			body: `{
				"email": "admin@example.com",
				"password": ""
			}`,
		},
		{
			name: "both empty",
			body: `{
				"email": "",
				"password": ""
			}`,
		},
		{
			name: "email containing only spaces",
			body: `{
				"email": "   ",
				"password": "AdminPassword123!"
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &mockAuthService{}

			app := newAuthTestApp(mockService)

			req := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/auth/login",
				strings.NewReader(tt.body),
			)
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusUnprocessableEntity {
				t.Fatalf(
					"expected HTTP 422, got %d",
					resp.StatusCode,
				)
			}

			if mockService.calls != 0 {
				t.Error("auth service should not be called for empty credentials")
			}
		})
	}
}

func TestAuthHandlerLoginInvalidCredentials(t *testing.T) {
	mockService := &mockAuthService{
		err: service.ErrInvalidCredentials,
	}

	app := newAuthTestApp(mockService)

	body := `{
		"email": "admin@example.com",
		"password": "WrongPassword123!"
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/login",
		strings.NewReader(body),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected HTTP 401, got %d", resp.StatusCode)
	}

	var result map[string]string

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode error response: %v", err)
	}

	if result["message"] != "Invalid email or password" {
		t.Errorf("unexpected error message: %s", result["message"])
	}

	if mockService.calls != 1 {
		t.Error("auth service should be called once")
	}
}

func TestAuthHandlerLoginServiceNotInitialized(t *testing.T) {
	app := newAuthTestApp(nil)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/login",
		strings.NewReader(`{
			"email": "admin@example.com",
			"password": "AdminPassword123!"
		}`),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("expected HTTP 503, got %d", resp.StatusCode)
	}
}

func TestAuthHandlerLoginInternalServiceNotInitialized(t *testing.T) {
	mockService := &mockAuthService{
		err: service.ErrAuthServiceNotInitialized,
	}

	app := newAuthTestApp(mockService)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/login",
		strings.NewReader(`{
			"email": "admin@example.com",
			"password": "AdminPassword123!"
		}`),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("expected HTTP 503, got %d", resp.StatusCode)
	}
}

func TestAuthHandlerLoginInternalError(t *testing.T) {
	mockService := &mockAuthService{
		err: errors.New("database connection failed"),
	}

	app := newAuthTestApp(mockService)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/auth/login",
		strings.NewReader(`{
			"email": "admin@example.com",
			"password": "AdminPassword123!"
		}`),
	)
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("expected HTTP 500, got %d", resp.StatusCode)
	}

	var result map[string]string

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if result["message"] != "Authentication failed" {
		t.Errorf("unexpected error message: %s", result["message"])
	}
}
