package security

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

var (
	ErrEmptyPassword     = errors.New("password is required")
	ErrEmptyPasswordHash = errors.New("password hash is required")
	ErrPasswordTooLong   = errors.New("password must not exceed 72 bytes")
)

// HashPassword generates a bcrypt hash from a plaintext password.
func HashPassword(password string) (string, error) {
	if password == "" {
		return "", ErrEmptyPassword
	}

	if len([]byte(password)) > 72 {
		return "", ErrPasswordTooLong
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcryptCost,
	)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

// ComparePassword verifies a plaintext password against its bcrypt hash.
func ComparePassword(
	passwordHash string,
	password string,
) error {
	if passwordHash == "" {
		return ErrEmptyPasswordHash
	}

	if password == "" {
		return ErrEmptyPassword
	}

	if len([]byte(password)) > 72 {
		return ErrPasswordTooLong
	}

	return bcrypt.CompareHashAndPassword(
		[]byte(passwordHash),
		[]byte(password),
	)
}
