package security

import (
	"errors"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testJWTSecret = "test-secret-for-jwt-manager-minimum-32-bytes"

func newTestJWTManager(t *testing.T) *JWTManager {
	t.Helper()

	manager, err := NewJWTManager(
		testJWTSecret,
		"epl-prediction-api",
		15*time.Minute,
	)
	if err != nil {
		t.Fatalf("failed to create JWT manager: %v", err)
	}

	return manager
}

func TestGenerateAndValidateAccessToken(t *testing.T) {
	manager := newTestJWTManager(t)

	tokenString, err := manager.GenerateAccessToken(1, "admin")
	if err != nil {
		t.Fatalf("failed to generate access token: %v", err)
	}

	claims, err := manager.ValidateAccessToken(tokenString)
	if err != nil {
		t.Fatalf("failed to validate access token: %v", err)
	}

	if claims.UserID != 1 {
		t.Errorf("expected user ID 1, got %d", claims.UserID)
	}

	if claims.Role != "admin" {
		t.Errorf("expected role admin, got %s", claims.Role)
	}

	if claims.Issuer != "epl-prediction-api" {
		t.Errorf("unexpected issuer: %s", claims.Issuer)
	}
}

func TestNewJWTManagerRejectsInvalidConfiguration(t *testing.T) {
	tests := []struct {
		name   string
		secret string
		issuer string
		ttl    time.Duration
	}{
		{
			name:   "short secret",
			secret: "short-secret",
			issuer: "epl-prediction-api",
			ttl:    15 * time.Minute,
		},
		{
			name:   "empty issuer",
			secret: testJWTSecret,
			issuer: "",
			ttl:    15 * time.Minute,
		},
		{
			name:   "zero TTL",
			secret: testJWTSecret,
			issuer: "epl-prediction-api",
			ttl:    0,
		},
		{
			name:   "negative TTL",
			secret: testJWTSecret,
			issuer: "epl-prediction-api",
			ttl:    -time.Minute,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewJWTManager(
				tt.secret,
				tt.issuer,
				tt.ttl,
			)

			if err == nil {
				t.Fatal("expected configuration error")
			}
		})
	}
}

func TestGenerateAccessTokenRejectsInvalidArguments(t *testing.T) {
	manager := newTestJWTManager(t)

	tests := []struct {
		name   string
		userID uint64
		role   string
	}{
		{
			name:   "zero user ID",
			userID: 0,
			role:   "admin",
		},
		{
			name:   "user role",
			userID: 1,
			role:   "user",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := manager.GenerateAccessToken(
				tt.userID,
				tt.role,
			)

			if err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestValidateAccessTokenRejectsMalformedToken(t *testing.T) {
	manager := newTestJWTManager(t)

	_, err := manager.ValidateAccessToken("invalid-token")

	if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestValidateAccessTokenRejectsWrongIssuer(t *testing.T) {
	manager := newTestJWTManager(t)

	otherManager, err := NewJWTManager(
		testJWTSecret,
		"another-issuer",
		15*time.Minute,
	)
	if err != nil {
		t.Fatalf("failed to create another manager: %v", err)
	}

	tokenString, err := otherManager.GenerateAccessToken(1, "admin")
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	_, err = manager.ValidateAccessToken(tokenString)

	if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestValidateAccessTokenRejectsExpiredToken(t *testing.T) {
	manager := newTestJWTManager(t)

	now := time.Now()

	claims := AccessTokenClaims{
		UserID: 1,
		Role:   "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    manager.issuer,
			Subject:   "1",
			IssuedAt:  jwt.NewNumericDate(now.Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(now.Add(-time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(manager.secret)
	if err != nil {
		t.Fatalf("failed to sign expired token: %v", err)
	}

	_, err = manager.ValidateAccessToken(tokenString)

	if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestValidateAccessTokenRejectsWrongSigningMethod(t *testing.T) {
	manager := newTestJWTManager(t)

	now := time.Now()

	claims := AccessTokenClaims{
		UserID: 1,
		Role:   "admin",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    manager.issuer,
			Subject:   "1",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS384, claims)

	tokenString, err := token.SignedString(manager.secret)
	if err != nil {
		t.Fatalf("failed to sign test token: %v", err)
	}

	_, err = manager.ValidateAccessToken(tokenString)

	if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expected ErrInvalidToken, got %v", err)
	}
}

func TestValidateAccessTokenRejectsNonAdminClaims(t *testing.T) {
	manager := newTestJWTManager(t)

	now := time.Now()

	claims := AccessTokenClaims{
		UserID: 1,
		Role:   "user",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    manager.issuer,
			Subject:   "1",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Minute)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(manager.secret)
	if err != nil {
		t.Fatalf("failed to sign test token: %v", err)
	}

	_, err = manager.ValidateAccessToken(tokenString)

	if !errors.Is(err, ErrInvalidTokenClaims) {
		t.Fatalf("expected ErrInvalidTokenClaims, got %v", err)
	}
}
