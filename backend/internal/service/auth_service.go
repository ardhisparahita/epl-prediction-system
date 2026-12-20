package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/models"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/security"
	"gorm.io/gorm"
)

var (
	ErrInvalidCredentials        = errors.New("invalid email or password")
	ErrAuthServiceNotInitialized = errors.New(
		"auth service is not initialized",
	)
)

// AuthUserRepository defines user database operations required by AuthService.
type AuthUserRepository interface {
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	UpdateLastLoginAt(ctx context.Context, id uint64, loginAt time.Time) error
}

// AccessTokenGenerator defines access token generation.
type AccessTokenGenerator interface {
	GenerateAccessToken(userID uint64, role string) (string, error)
}

// AuthService handles administrator authentication.
type AuthService struct {
	userRepository AuthUserRepository
	tokenGenerator AccessTokenGenerator
}

// NewAuthService creates a new authentication service.
func NewAuthService(
	userRepository AuthUserRepository,
	tokenGenerator AccessTokenGenerator,
) (*AuthService, error) {
	if userRepository == nil {
		return nil, errors.New("user repository is required")
	}

	if tokenGenerator == nil {
		return nil, errors.New("token generator is required")
	}

	return &AuthService{
		userRepository: userRepository,
		tokenGenerator: tokenGenerator,
	}, nil
}

// Login authenticates an administrator and generates an access token.
func (s *AuthService) Login(
	ctx context.Context,
	email string,
	password string,
) (string, error) {
	if s == nil || s.userRepository == nil || s.tokenGenerator == nil {
		return "", ErrAuthServiceNotInitialized
	}

	email = strings.TrimSpace(email)

	if email == "" || password == "" {
		return "", ErrInvalidCredentials
	}

	user, err := s.userRepository.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", ErrInvalidCredentials
		}

		return "", fmt.Errorf("find user for authentication: %w", err)
	}

	if user == nil {
		return "", ErrInvalidCredentials
	}

	// Only active administrator accounts can authenticate.
	if user.Role != models.RoleAdmin || !user.IsActive {
		return "", ErrInvalidCredentials
	}

	// Verify the supplied password against the stored bcrypt hash.
	if err := security.ComparePassword(user.PasswordHash, password); err != nil {
		return "", ErrInvalidCredentials
	}

	// Generate the access token.
	token, err := s.tokenGenerator.GenerateAccessToken(
		user.ID,
		user.Role,
	)
	if err != nil {
		return "", fmt.Errorf("generate access token: %w", err)
	}

	// Record the successful login timestamp.
	if err := s.userRepository.UpdateLastLoginAt(
		ctx,
		user.ID,
		time.Now().UTC(),
	); err != nil {
		return "", fmt.Errorf("update last login: %w", err)
	}

	return token, nil
}
