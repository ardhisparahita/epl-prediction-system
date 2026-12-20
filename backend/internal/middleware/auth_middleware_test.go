package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/models"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/security"
	"github.com/gofiber/fiber/v3"
)

const middlewareTestJWTSecret = "middleware-test-secret-at-least-32-bytes"

type mockAdminUserRepository struct {
	user *models.User
	err  error
}

func (m *mockAdminUserRepository) FindByID(
	ctx context.Context,
	id uint64,
) (*models.User, error) {
	return m.user, m.err
}

func newTestJWTManager(t *testing.T) *security.JWTManager {
	t.Helper()

	manager, err := security.NewJWTManager(
		middlewareTestJWTSecret,
		"epl-prediction-api",
		15*time.Minute,
	)
	if err != nil {
		t.Fatalf("failed to create JWT manager: %v", err)
	}

	return manager
}

func TestAuthMiddlewareSuccess(t *testing.T) {
	manager := newTestJWTManager(t)

	token, err := manager.GenerateAccessToken(10, models.RoleAdmin)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	app := fiber.New()

	app.Get(
		"/admin",
		Auth(manager),
		RequireAdmin(&mockAdminUserRepository{
			user: &models.User{
				ID:       10,
				Role:     models.RoleAdmin,
				IsActive: true,
			},
		}),
		func(c fiber.Ctx) error {
			claims := c.Locals(
				authClaimsLocalKey,
			).(*security.AccessTokenClaims)

			return c.JSON(fiber.Map{
				"user_id": claims.UserID,
				"role":    claims.Role,
			})
		},
	)

	req := httptest.NewRequest(http.MethodGet, "/admin", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected HTTP 200, got %d", resp.StatusCode)
	}
}

func TestAuthMiddlewareRejectsInvalidAuthorization(t *testing.T) {
	manager := newTestJWTManager(t)

	tests := []struct {
		name  string
		value string
	}{
		{
			name:  "missing authorization",
			value: "",
		},
		{
			name:  "wrong scheme",
			value: "Basic invalid-token",
		},
		{
			name:  "missing token",
			value: "Bearer",
		},
		{
			name:  "extra authorization value",
			value: "Bearer token extra",
		},
		{
			name:  "invalid token",
			value: "Bearer invalid-token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()

			app.Get(
				"/admin",
				Auth(manager),
				func(c fiber.Ctx) error {
					return c.SendStatus(http.StatusOK)
				},
			)

			req := httptest.NewRequest(http.MethodGet, "/admin", nil)

			if tt.value != "" {
				req.Header.Set("Authorization", tt.value)
			}

			resp, err := app.Test(req)
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusUnauthorized {
				t.Errorf(
					"expected HTTP 401, got %d",
					resp.StatusCode,
				)
			}
		})
	}
}

func TestAuthMiddlewareRejectsNilJWTManager(t *testing.T) {
	app := fiber.New()

	app.Get(
		"/admin",
		Auth(nil),
		func(c fiber.Ctx) error {
			return c.SendStatus(http.StatusOK)
		},
	)

	req := httptest.NewRequest(http.MethodGet, "/admin", nil)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("expected HTTP 503, got %d", resp.StatusCode)
	}
}

func TestRequireAdminRejectsMissingClaims(t *testing.T) {
	app := fiber.New()

	app.Get(
		"/admin",
		RequireAdmin(&mockAdminUserRepository{
			user: &models.User{
				ID:       10,
				Role:     models.RoleAdmin,
				IsActive: true,
			},
		}),
		func(c fiber.Ctx) error {
			return c.SendStatus(http.StatusOK)
		},
	)

	req := httptest.NewRequest(http.MethodGet, "/admin", nil)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected HTTP 401, got %d", resp.StatusCode)
	}
}

func TestRequireAdminRejectsNonAdminRole(t *testing.T) {
	app := fiber.New()

	app.Get(
		"/admin",
		func(c fiber.Ctx) error {
			c.Locals(
				authClaimsLocalKey,
				&security.AccessTokenClaims{
					UserID: 20,
					Role:   models.RoleUser,
				},
			)

			return c.Next()
		},
		RequireAdmin(&mockAdminUserRepository{
			user: &models.User{
				ID:       20,
				Role:     models.RoleUser,
				IsActive: true,
			},
		}),
		func(c fiber.Ctx) error {
			return c.SendStatus(http.StatusOK)
		},
	)

	req := httptest.NewRequest(http.MethodGet, "/admin", nil)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected HTTP 403, got %d", resp.StatusCode)
	}
}

func TestRequireAdminRejectsInactiveAccount(t *testing.T) {
	app := fiber.New()

	app.Get(
		"/admin",
		func(c fiber.Ctx) error {
			c.Locals(
				authClaimsLocalKey,
				&security.AccessTokenClaims{
					UserID: 10,
					Role:   models.RoleAdmin,
				},
			)
			return c.Next()
		},
		RequireAdmin(&mockAdminUserRepository{
			user: &models.User{
				ID:       10,
				Role:     models.RoleAdmin,
				IsActive: false,
			},
		}),
		func(c fiber.Ctx) error {
			return c.SendStatus(http.StatusOK)
		},
	)

	req := httptest.NewRequest(http.MethodGet, "/admin", nil)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected HTTP 401, got %d", resp.StatusCode)
	}
}
