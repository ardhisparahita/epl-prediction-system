package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/models"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/security"
	"gorm.io/gorm"
)

type fakeAuthUserRepository struct {
	user          *models.User
	findErr       error
	updateErr     error
	findCalls     int
	updateCalls   int
	foundEmail    string
	updatedUserID uint64
	updatedAt     time.Time
}

func (f *fakeAuthUserRepository) FindByEmail(
	ctx context.Context,
	email string,
) (*models.User, error) {
	f.findCalls++
	f.foundEmail = email

	return f.user, f.findErr
}

func (f *fakeAuthUserRepository) UpdateLastLoginAt(
	ctx context.Context,
	id uint64,
	loginAt time.Time,
) error {
	f.updateCalls++
	f.updatedUserID = id
	f.updatedAt = loginAt

	return f.updateErr
}

type fakeAccessTokenGenerator struct {
	token  string
	err    error
	calls  int
	userID uint64
	role   string
}

func (f *fakeAccessTokenGenerator) GenerateAccessToken(
	userID uint64,
	role string,
) (string, error) {
	f.calls++
	f.userID = userID
	f.role = role

	return f.token, f.err
}

func createAuthTestUser(t *testing.T) *models.User {
	t.Helper()

	hash, err := security.HashPassword("AdminPassword123!")
	if err != nil {
		t.Fatalf("failed to hash test password: %v", err)
	}

	return &models.User{
		ID:           1,
		Email:        "admin@example.com",
		PasswordHash: hash,
		Role:         models.RoleAdmin,
		IsActive:     true,
	}
}

func TestAuthServiceLoginSuccess(t *testing.T) {
	user := createAuthTestUser(t)

	userRepo := &fakeAuthUserRepository{
		user: user,
	}

	tokenGenerator := &fakeAccessTokenGenerator{
		token: "signed.admin.access.token",
	}

	authService, err := NewAuthService(userRepo, tokenGenerator)
	if err != nil {
		t.Fatalf("failed to create auth service: %v", err)
	}

	token, err := authService.Login(
		context.Background(),
		" admin@example.com ",
		"AdminPassword123!",
	)
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}

	if token != "signed.admin.access.token" {
		t.Errorf("unexpected access token: %s", token)
	}

	if userRepo.foundEmail != "admin@example.com" {
		t.Errorf("email was not normalized: %s", userRepo.foundEmail)
	}

	if tokenGenerator.userID != user.ID {
		t.Errorf("expected user ID %d, got %d",
			user.ID, tokenGenerator.userID)
	}

	if tokenGenerator.role != models.RoleAdmin {
		t.Errorf("expected admin role, got %s", tokenGenerator.role)
	}

	if userRepo.updateCalls != 1 {
		t.Fatalf("expected one login timestamp update, got %d",
			userRepo.updateCalls)
	}

	if userRepo.updatedUserID != user.ID {
		t.Errorf("unexpected updated user ID: %d",
			userRepo.updatedUserID)
	}

	if userRepo.updatedAt.IsZero() || userRepo.updatedAt.Location() != time.UTC {
		t.Error("expected a valid UTC login timestamp")
	}
}

func TestAuthServiceLoginRejectsInvalidCredentials(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
		user     *models.User
		findErr  error
	}{
		{
			name:     "empty email",
			email:    "",
			password: "AdminPassword123!",
			user:     createAuthTestUser(t),
		},
		{
			name:     "empty password",
			email:    "admin@example.com",
			password: "",
			user:     createAuthTestUser(t),
		},
		{
			name:     "user not found",
			email:    "missing@example.com",
			password: "AdminPassword123!",
			findErr:  gorm.ErrRecordNotFound,
		},
		{
			name:     "incorrect password",
			email:    "admin@example.com",
			password: "WrongPassword123!",
			user:     createAuthTestUser(t),
		},
		{
			name:     "inactive account",
			email:    "admin@example.com",
			password: "AdminPassword123!",
			user: func() *models.User {
				user := createAuthTestUser(t)
				user.IsActive = false
				return user
			}(),
		},
		{
			name:     "non-admin account",
			email:    "user@example.com",
			password: "AdminPassword123!",
			user: func() *models.User {
				user := createAuthTestUser(t)
				user.Role = models.RoleUser
				return user
			}(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRepo := &fakeAuthUserRepository{
				user:    tt.user,
				findErr: tt.findErr,
			}

			tokenGenerator := &fakeAccessTokenGenerator{
				token: "unused.token",
			}

			authService, err := NewAuthService(
				userRepo,
				tokenGenerator,
			)
			if err != nil {
				t.Fatalf("failed to create auth service: %v", err)
			}

			_, err = authService.Login(
				context.Background(),
				tt.email,
				tt.password,
			)

			if !errors.Is(err, ErrInvalidCredentials) {
				t.Fatalf("expected ErrInvalidCredentials, got %v", err)
			}

			if tokenGenerator.calls != 0 {
				t.Error("token must not be generated for invalid credentials")
			}

			if userRepo.updateCalls != 0 {
				t.Error("last login must not be updated for failed login")
			}
		})
	}
}

func TestAuthServiceLoginHandlesRepositoryError(t *testing.T) {
	expectedErr := errors.New("database unavailable")

	userRepo := &fakeAuthUserRepository{
		findErr: expectedErr,
	}

	tokenGenerator := &fakeAccessTokenGenerator{}

	authService, err := NewAuthService(userRepo, tokenGenerator)
	if err != nil {
		t.Fatalf("failed to create auth service: %v", err)
	}

	_, err = authService.Login(
		context.Background(),
		"admin@example.com",
		"AdminPassword123!",
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected repository error, got %v", err)
	}
}

func TestAuthServiceLoginHandlesTokenGenerationError(t *testing.T) {
	user := createAuthTestUser(t)
	expectedErr := errors.New("token generation failed")

	userRepo := &fakeAuthUserRepository{
		user: user,
	}

	tokenGenerator := &fakeAccessTokenGenerator{
		err: expectedErr,
	}

	authService, err := NewAuthService(userRepo, tokenGenerator)
	if err != nil {
		t.Fatalf("failed to create auth service: %v", err)
	}

	_, err = authService.Login(
		context.Background(),
		"admin@example.com",
		"AdminPassword123!",
	)

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected token generation error, got %v", err)
	}

	if userRepo.updateCalls != 0 {
		t.Error("last login must not be updated when token generation fails")
	}
}

func TestAuthServiceLoginHandlesLastLoginUpdateError(t *testing.T) {
	user := createAuthTestUser(t)
	expectedErr := errors.New("database update failed")

	userRepo := &fakeAuthUserRepository{
		user:      user,
		updateErr: expectedErr,
	}

	tokenGenerator := &fakeAccessTokenGenerator{
		token: "signed.admin.access.token",
	}

	authService, err := NewAuthService(userRepo, tokenGenerator)
	if err != nil {
		t.Fatalf("failed to create auth service: %v", err)
	}

	token, err := authService.Login(
		context.Background(),
		"admin@example.com",
		"AdminPassword123!",
	)

	if token != "" {
		t.Error("expected empty token when login timestamp update fails")
	}

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected update error, got %v", err)
	}
}

func TestNewAuthServiceRejectsNilDependencies(t *testing.T) {
	tokenGenerator := &fakeAccessTokenGenerator{}

	_, err := NewAuthService(nil, tokenGenerator)
	if err == nil {
		t.Error("expected error for nil user repository")
	}

	userRepo := &fakeAuthUserRepository{}

	_, err = NewAuthService(userRepo, nil)
	if err == nil {
		t.Error("expected error for nil token generator")
	}
}
