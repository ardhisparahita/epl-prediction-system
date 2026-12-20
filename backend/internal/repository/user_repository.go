package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/ardhisparahita/epl-prediction-system/backend/internal/models"
	"gorm.io/gorm"
)

// UserRepository handles user database operations.
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository creates a new user repository.
func NewUserRepository(db *gorm.DB) (*UserRepository, error) {
	if db == nil {
		return nil, errors.New("database connection is required")
	}

	return &UserRepository{db: db}, nil
}

// Create inserts a new user into the database.
func (r *UserRepository) Create(
	ctx context.Context,
	user *models.User,
) error {
	if r == nil || r.db == nil {
		return errors.New("user repository is not initialized")
	}

	if user == nil {
		return errors.New("user is required")
	}

	email := strings.ToLower(strings.TrimSpace(user.Email))
	if email == "" {
		return errors.New("email is required")
	}

	if strings.TrimSpace(user.PasswordHash) == "" {
		return errors.New("password hash is required")
	}

	if user.Role != models.RoleAdmin && user.Role != models.RoleUser {
		return errors.New("invalid user role")
	}

	user.Email = email

	if err := r.db.WithContext(ctx).Create(user).Error; err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	return nil
}

// CountByRole counts users with the specified role.
func (r *UserRepository) CountByRole(
	ctx context.Context,
	role string,
) (int64, error) {
	if r == nil || r.db == nil {
		return 0, errors.New("user repository is not initialized")
	}

	if role != models.RoleAdmin && role != models.RoleUser {
		return 0, errors.New("invalid user role")
	}

	var count int64

	err := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("role = ?", role).
		Count(&count).
		Error

	if err != nil {
		return 0, fmt.Errorf("count users by role: %w", err)
	}

	return count, nil
}

// FindByEmail retrieves a user by email address.
func (r *UserRepository) FindByEmail(
	ctx context.Context,
	email string,
) (*models.User, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("user repository is not initialized")
	}

	email = strings.TrimSpace(email)
	if email == "" {
		return nil, errors.New("email is required")
	}

	var user models.User

	err := r.db.WithContext(ctx).
		Where("LOWER(email) = LOWER(?)", email).
		First(&user).
		Error

	if err != nil {
		return nil, fmt.Errorf("find user by email: %w", err)
	}

	return &user, nil
}

// FindByID retrieves a user by ID.
func (r *UserRepository) FindByID(
	ctx context.Context,
	id uint64,
) (*models.User, error) {
	if r == nil || r.db == nil {
		return nil, errors.New("user repository is not initialized")
	}

	if id == 0 {
		return nil, errors.New("user ID must be greater than zero")
	}

	var user models.User

	err := r.db.WithContext(ctx).
		First(&user, id).
		Error

	if err != nil {
		return nil, fmt.Errorf("find user by ID: %w", err)
	}

	return &user, nil
}

// UpdateLastLoginAt updates the user's last login timestamp.
func (r *UserRepository) UpdateLastLoginAt(
	ctx context.Context,
	id uint64,
	loginAt time.Time,
) error {
	if r == nil || r.db == nil {
		return errors.New("user repository is not initialized")
	}

	if id == 0 {
		return errors.New("user ID must be greater than zero")
	}

	result := r.db.WithContext(ctx).
		Model(&models.User{}).
		Where("id = ?", id).
		Update("last_login_at", loginAt)

	if result.Error != nil {
		return fmt.Errorf("update user last login: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
