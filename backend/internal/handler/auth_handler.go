package handler

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/dto"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/service"
	"github.com/gofiber/fiber/v3"
)

// AuthService defines the contract required by the authentication handler.
type AuthService interface {
	Login(
		ctx context.Context,
		email string,
		password string,
	) (string, error)
}

// AuthHandler handles authentication requests.
type AuthHandler struct {
	authService AuthService
}

// NewAuthHandler creates a new authentication handler.
func NewAuthHandler(authService AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// Login handles POST /api/v1/auth/login.
func (h *AuthHandler) Login(c fiber.Ctx) error {
	if h == nil || h.authService == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(
			fiber.Map{
				"status":  "error",
				"message": "Authentication service is not initialized",
			},
		)
	}

	var payload dto.LoginRequest

	if err := json.Unmarshal(c.Body(), &payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(
			fiber.Map{
				"status":  "error",
				"message": "Invalid JSON request body",
			},
		)
	}

	if strings.TrimSpace(payload.Email) == "" ||
		payload.Password == "" {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(
			fiber.Map{
				"status":  "error",
				"message": "Email and password are required",
			},
		)
	}

	token, err := h.authService.Login(
		c,
		payload.Email,
		payload.Password,
	)

	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			return c.Status(fiber.StatusUnauthorized).JSON(
				fiber.Map{
					"status":  "error",
					"message": "Invalid email or password",
				},
			)
		}

		if errors.Is(err, service.ErrAuthServiceNotInitialized) {
			return c.Status(fiber.StatusServiceUnavailable).JSON(
				fiber.Map{
					"status":  "error",
					"message": "Authentication service is not initialized",
				},
			)
		}

		return c.Status(fiber.StatusInternalServerError).JSON(
			fiber.Map{
				"status":  "error",
				"message": "Authentication failed",
			},
		)
	}

	// Prevent browsers and proxies from caching access tokens.
	c.Set(fiber.HeaderCacheControl, "no-store")
	c.Set(fiber.HeaderPragma, "no-cache")

	return c.Status(fiber.StatusOK).JSON(
		dto.LoginResponse{
			AccessToken: token,
			TokenType:   "Bearer",
		},
	)
}
