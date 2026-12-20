package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/mail"
	"os"
	"strings"

	"github.com/ardhisparahita/epl-prediction-system/backend/config"
	"github.com/ardhisparahita/epl-prediction-system/backend/database"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/models"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/repository"
	"github.com/ardhisparahita/epl-prediction-system/backend/internal/security"
	"gorm.io/gorm"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	email := strings.ToLower(
		strings.TrimSpace(os.Getenv("ADMIN_EMAIL")),
	)
	password := os.Getenv("ADMIN_PASSWORD")

	if email == "" || password == "" {
		return errors.New(
			"ADMIN_EMAIL and ADMIN_PASSWORD are required",
		)
	}

	parsedEmail, err := mail.ParseAddress(email)
	if err != nil || parsedEmail.Address != email {
		return errors.New("invalid admin email address")
	}

	if len([]byte(password)) < 12 {
		return errors.New("admin password must be at least 12 bytes")
	}

	hash, err := security.HashPassword(password)
	if err != nil {
		return fmt.Errorf("hash admin password: %w", err)
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}

	db, err := database.ConnectPostgres(cfg)
	if err != nil {
		return fmt.Errorf("connect PostgreSQL: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get SQL database: %w", err)
	}
	defer sqlDB.Close()

	user := models.User{
		Email:        email,
		PasswordHash: hash,
		Role:         models.RoleAdmin,
		IsActive:     true,
	}

	// Serialize bootstrap attempts to prevent concurrent
	// executions from creating multiple initial admins.
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(
			"LOCK TABLE users IN EXCLUSIVE MODE",
		).Error; err != nil {
			return fmt.Errorf("lock users table: %w", err)
		}

		userRepo, err := repository.NewUserRepository(tx)
		if err != nil {
			return err
		}

		count, err := userRepo.CountByRole(
			context.Background(),
			models.RoleAdmin,
		)
		if err != nil {
			return fmt.Errorf("count existing admins: %w", err)
		}

		if count > 0 {
			return errors.New(
				"an admin account already exists; bootstrap is disabled",
			)
		}

		return userRepo.Create(context.Background(), &user)
	})

	if err != nil {
		return fmt.Errorf("bootstrap admin: %w", err)
	}

	fmt.Printf("Admin account created successfully: %s\n", email)

	return nil
}
