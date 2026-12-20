package security

import (
	"errors"
	"strings"
	"testing"
)

func TestHashPasswordAndComparePassword(t *testing.T) {
	password := "AdminSecurePassword123!"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	if hash == password {
		t.Fatal("password hash must not equal plaintext password")
	}

	if err := ComparePassword(hash, password); err != nil {
		t.Fatalf("expected password verification to succeed: %v", err)
	}
}

func TestComparePasswordRejectsWrongPassword(t *testing.T) {
	hash, err := HashPassword("AdminSecurePassword123!")
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	err = ComparePassword(hash, "WrongPassword123!")

	if err == nil {
		t.Fatal("expected password verification to fail")
	}
}

func TestHashPasswordRejectsEmptyPassword(t *testing.T) {
	_, err := HashPassword("")

	if !errors.Is(err, ErrEmptyPassword) {
		t.Fatalf("expected ErrEmptyPassword, got %v", err)
	}
}

func TestHashPasswordRejectsPasswordTooLong(t *testing.T) {
	password := strings.Repeat("a", 73)

	_, err := HashPassword(password)

	if !errors.Is(err, ErrPasswordTooLong) {
		t.Fatalf("expected ErrPasswordTooLong, got %v", err)
	}
}

func TestComparePasswordRejectsEmptyHash(t *testing.T) {
	err := ComparePassword("", "AdminSecurePassword123!")

	if !errors.Is(err, ErrEmptyPasswordHash) {
		t.Fatalf("expected ErrEmptyPasswordHash, got %v", err)
	}
}
