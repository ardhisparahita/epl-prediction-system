package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv  string
	AppPort string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string
	DBTimezone string

	MLServiceURL       string
	JWTSecret          string
	JWTIssuer          string
	AccessTokenMinutes int
}

func Load() (Config, error) {
	if err := godotenv.Load("../.env"); err != nil &&
		!errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("load env: %w", err)
	}
	accessTokenMinutes, err := strconv.Atoi(
		getEnv("ACCESS_TOKEN_MINUTES", "15"),
	)
	if err != nil || accessTokenMinutes <= 0 {
		return Config{}, fmt.Errorf(
			"ACCESS_TOKEN_MINUTES must be a positive integer",
		)
	}

	cfg := Config{
		AppEnv:  getEnv("APP_ENV", "development"),
		AppPort: getEnv("APP_PORT", "8080"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5433"),
		DBUser:     os.Getenv("DB_USER"),
		DBPassword: os.Getenv("DB_PASSWORD"),
		DBName:     os.Getenv("DB_NAME"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),
		DBTimezone: getEnv("DB_TIMEZONE", "Asia/Jakarta"),

		MLServiceURL: getEnv(
			"ML_SERVICE_URL",
			"http://localhost:8000",
		),
		JWTSecret:          getEnv("JWT_SECRET", ""),
		JWTIssuer:          getEnv("JWT_ISSUER", ""),
		AccessTokenMinutes: accessTokenMinutes,
	}

	required := map[string]string{
		"DB_USER":     cfg.DBUser,
		"DB_PASSWORD": cfg.DBPassword,
		"DB_NAME":     cfg.DBName,
	}
	if len([]byte(cfg.JWTSecret)) < 32 {
		return Config{}, errors.New(
			"JWT_SECRET must be at least 32 bytes",
		)
	}

	if strings.TrimSpace(cfg.JWTIssuer) == "" {
		return Config{}, errors.New(
			"JWT_ISSUER is required",
		)
	}

	for key, value := range required {
		if strings.TrimSpace(value) == "" {
			return Config{}, fmt.Errorf(
				"environment variable %s is required", key,
			)
		}
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))

	if value == "" {
		return fallback
	}

	return value
}
