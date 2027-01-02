package middleware

import (
	"context"
	"errors"
	"strings"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/models"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/security"
	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
)

const authClaimsLocalKey = "auth_claims"

// Auth validates the Bearer JWT access token.
func Auth(jwtManager *security.JWTManager) fiber.Handler {
	return func(c fiber.Ctx) error {
		if jwtManager == nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(
				fiber.Map{
					"status":  "error",
					"message": "Authentication is not configured",
				},
			)
		}

		authorization := strings.TrimSpace(
			c.Get(fiber.HeaderAuthorization),
		)

		parts := strings.Fields(authorization)

		if len(parts) != 2 ||
			!strings.EqualFold(parts[0], "Bearer") {
			return c.Status(fiber.StatusUnauthorized).JSON(
				fiber.Map{
					"status":  "error",
					"message": "Bearer token is required",
				},
			)
		}

		claims, err := jwtManager.ValidateAccessToken(parts[1])
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(
				fiber.Map{
					"status":  "error",
					"message": "Invalid or expired access token",
				},
			)
		}

		// Store validated claims for downstream handlers.
		c.Locals(authClaimsLocalKey, claims)

		return c.Next()
	}
}

// AdminUserRepository defines user lookup required for admin authorization.
type AdminUserRepository interface {
	FindByID(
		ctx context.Context,
		id uint64,
	) (*models.User, error)
}

// RequireAdmin ensures that the authenticated user is an active admin.
func RequireAdmin(userRepository AdminUserRepository) fiber.Handler {
	return func(c fiber.Ctx) error {
		if userRepository == nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(
				fiber.Map{
					"status":  "error",
					"message": "Authorization is not configured",
				},
			)
		}

		claims, ok := c.Locals(
			authClaimsLocalKey,
		).(*security.AccessTokenClaims)

		if !ok || claims == nil || claims.UserID == 0 {
			return c.Status(fiber.StatusUnauthorized).JSON(
				fiber.Map{
					"status":  "error",
					"message": "Authentication is required",
				},
			)
		}

		if claims.Role != models.RoleAdmin {
			return c.Status(fiber.StatusForbidden).JSON(
				fiber.Map{
					"status":  "error",
					"message": "Administrator access is required",
				},
			)
		}

		user, err := userRepository.FindByID(c, claims.UserID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return c.Status(fiber.StatusUnauthorized).JSON(
					fiber.Map{
						"status":  "error",
						"message": "Account is no longer available",
					},
				)
			}

			return c.Status(fiber.StatusInternalServerError).JSON(
				fiber.Map{
					"status":  "error",
					"message": "Failed to verify administrator account",
				},
			)
		}

		if user == nil || !user.IsActive {
			return c.Status(fiber.StatusUnauthorized).JSON(
				fiber.Map{
					"status":  "error",
					"message": "Account is inactive",
				},
			)
		}

		if user.Role != models.RoleAdmin {
			return c.Status(fiber.StatusForbidden).JSON(
				fiber.Map{
					"status":  "error",
					"message": "Administrator access is required",
				},
			)
		}

		return c.Next()
	}
}

// AuthenticatedUserID returns the authenticated user ID from JWT claims.
func AuthenticatedUserID(c fiber.Ctx) (uint64, bool) {
	claims, ok := c.Locals(
		authClaimsLocalKey,
	).(*security.AccessTokenClaims)

	if !ok || claims == nil || claims.UserID == 0 {
		return 0, false
	}

	return claims.UserID, true
}
