//go:build integration

package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ardhisparahita/epl-prediction-system/backend/config"
	"github.com/ardhisparahita/epl-prediction-system/backend/database"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/models"
	"gorm.io/gorm"
)

// setupUserRepositoryIntegrationTest initializes PostgreSQL
// and a transaction for user repository integration tests.
func setupUserRepositoryIntegrationTest(
	t *testing.T,
) (*UserRepository, *gorm.DB) {
	t.Helper()

	originalWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}

	backendDir := filepath.Clean(
		filepath.Join(originalWD, "..", ".."),
	)

	if err := os.Chdir(backendDir); err != nil {
		t.Fatalf("failed to change working directory: %v", err)
	}

	t.Cleanup(func() {
		if err := os.Chdir(originalWD); err != nil {
			t.Errorf("failed to restore working directory: %v", err)
		}
	})

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		t.Fatalf("failed to connect PostgreSQL: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("failed to get SQL database: %v", err)
	}

	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("failed to close database connection: %v", err)
		}
	})

	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("failed to begin transaction: %v", tx.Error)
	}

	t.Cleanup(func() {
		_ = tx.Rollback().Error
	})

	repo, err := NewUserRepository(tx)
	if err != nil {
		t.Fatalf("failed to create user repository: %v", err)
	}

	return repo, tx
}

func createTestUser(
	t *testing.T,
	tx *gorm.DB,
	email string,
) models.User {
	t.Helper()

	user := models.User{
		Email:        email,
		PasswordHash: "test-password-hash",
		Role:         models.RoleAdmin,
		IsActive:     true,
	}

	if err := tx.Create(&user).Error; err != nil {
		t.Fatalf("failed to create test user: %v", err)
	}

	return user
}

// TestFindByEmail verifies case-insensitive email lookup.
func TestFindByEmail(t *testing.T) {
	repo, tx := setupUserRepositoryIntegrationTest(t)

	email := fmt.Sprintf(
		"Admin%d@example.com",
		time.Now().UnixNano(),
	)

	expected := createTestUser(t, tx, email)

	actual, err := repo.FindByEmail(
		context.Background(),
		"  "+email,
	)
	if err != nil {
		t.Fatalf("failed to find user: %v", err)
	}

	if actual.ID != expected.ID {
		t.Errorf("expected user ID %d, got %d", expected.ID, actual.ID)
	}

	if actual.Email != expected.Email {
		t.Errorf("expected email %s, got %s", expected.Email, actual.Email)
	}
}

// TestFindByEmailReturnsNotFound verifies missing email handling.
func TestFindByEmailReturnsNotFound(t *testing.T) {
	repo, _ := setupUserRepositoryIntegrationTest(t)

	email := fmt.Sprintf(
		"missing%d@example.com",
		time.Now().UnixNano(),
	)

	_, err := repo.FindByEmail(context.Background(), email)

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected record not found, got %v", err)
	}
}

// TestFindByID verifies user retrieval by ID.
func TestFindByID(t *testing.T) {
	repo, tx := setupUserRepositoryIntegrationTest(t)

	email := fmt.Sprintf(
		"findbyid%d@example.com",
		time.Now().UnixNano(),
	)

	expected := createTestUser(t, tx, email)

	actual, err := repo.FindByID(
		context.Background(),
		expected.ID,
	)
	if err != nil {
		t.Fatalf("failed to find user by ID: %v", err)
	}

	if actual.ID != expected.ID {
		t.Errorf("expected ID %d, got %d", expected.ID, actual.ID)
	}

	if actual.Email != expected.Email {
		t.Errorf("expected email %s, got %s", expected.Email, actual.Email)
	}
}

// TestFindByIDReturnsNotFound verifies missing ID handling.
func TestFindByIDReturnsNotFound(t *testing.T) {
	repo, _ := setupUserRepositoryIntegrationTest(t)

	_, err := repo.FindByID(
		context.Background(),
		999999999,
	)

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("expected record not found, got %v", err)
	}
}

// TestUpdateLastLoginAt verifies the login timestamp update.
func TestUpdateLastLoginAt(t *testing.T) {
	repo, tx := setupUserRepositoryIntegrationTest(t)

	email := fmt.Sprintf(
		"lastlogin%d@example.com",
		time.Now().UnixNano(),
	)

	user := createTestUser(t, tx, email)

	loginAt := time.Date(
		2026, time.December, 18,
		15, 30, 0, 0,
		time.UTC,
	)

	err := repo.UpdateLastLoginAt(
		context.Background(),
		user.ID,
		loginAt,
	)
	if err != nil {
		t.Fatalf("failed to update last login: %v", err)
	}

	actual, err := repo.FindByID(context.Background(), user.ID)
	if err != nil {
		t.Fatalf("failed to retrieve updated user: %v", err)
	}

	if actual.LastLoginAt == nil {
		t.Fatal("expected last login timestamp, got nil")
	}

	if !actual.LastLoginAt.Equal(loginAt) {
		t.Errorf(
			"expected last login %v, got %v",
			loginAt,
			*actual.LastLoginAt,
		)
	}
}

// TestUserRepositoryRejectsInvalidArguments verifies input validation.
func TestUserRepositoryRejectsInvalidArguments(t *testing.T) {
	repo, _ := setupUserRepositoryIntegrationTest(t)

	t.Run("empty email", func(t *testing.T) {
		_, err := repo.FindByEmail(context.Background(), "   ")

		if err == nil {
			t.Fatal("expected validation error")
		}
	})

	t.Run("zero user ID", func(t *testing.T) {
		_, err := repo.FindByID(context.Background(), 0)

		if err == nil {
			t.Fatal("expected validation error")
		}
	})

	t.Run("zero ID for last login", func(t *testing.T) {
		err := repo.UpdateLastLoginAt(
			context.Background(),
			0,
			time.Now(),
		)

		if err == nil {
			t.Fatal("expected validation error")
		}
	})
}

func TestCreateAndCountByRole(t *testing.T) {
	repo, tx := setupUserRepositoryIntegrationTest(t)

	ctx := context.Background()

	initialCount, err := repo.CountByRole(ctx, models.RoleAdmin)
	if err != nil {
		t.Fatalf("failed to count admins: %v", err)
	}

	email := fmt.Sprintf(
		"NewAdmin%d@example.com",
		time.Now().UnixNano(),
	)

	user := models.User{
		Email:        email,
		PasswordHash: "test-bcrypt-hash",
		Role:         models.RoleAdmin,
		IsActive:     true,
	}

	if err := repo.Create(ctx, &user); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	if user.ID == 0 {
		t.Fatal("expected generated user ID")
	}

	if user.Email != strings.ToLower(email) {
		t.Errorf("expected normalized email, got %s", user.Email)
	}

	finalCount, err := repo.CountByRole(ctx, models.RoleAdmin)
	if err != nil {
		t.Fatalf("failed to count admins: %v", err)
	}

	if finalCount != initialCount+1 {
		t.Errorf(
			"expected admin count %d, got %d",
			initialCount+1,
			finalCount,
		)
	}

	var stored models.User

	if err := tx.First(&stored, user.ID).Error; err != nil {
		t.Fatalf("failed to retrieve created user: %v", err)
	}

	if stored.Role != models.RoleAdmin {
		t.Errorf("expected admin role, got %s", stored.Role)
	}

	if !stored.IsActive {
		t.Error("expected newly created admin to be active")
	}
}

func TestCreateRejectsInvalidUser(t *testing.T) {
	repo, _ := setupUserRepositoryIntegrationTest(t)

	tests := []struct {
		name string
		user *models.User
	}{
		{
			name: "nil user",
			user: nil,
		},
		{
			name: "empty email",
			user: &models.User{
				PasswordHash: "test-hash",
				Role:         models.RoleAdmin,
			},
		},
		{
			name: "empty password hash",
			user: &models.User{
				Email: "admin@example.com",
				Role:  models.RoleAdmin,
			},
		},
		{
			name: "invalid role",
			user: &models.User{
				Email:        "admin@example.com",
				PasswordHash: "test-hash",
				Role:         "superadmin",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := repo.Create(context.Background(), tt.user)

			if err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}
