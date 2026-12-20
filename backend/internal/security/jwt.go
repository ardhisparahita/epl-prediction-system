package security

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	jwtSigningMethod = "HS256"
	adminRole        = "admin"
	minSecretLength  = 32
)

var (
	ErrInvalidJWTSecret = errors.New("JWT secret must be at least 32 bytes")
	ErrInvalidJWTIssuer = errors.New("JWT issuer is required")
	ErrInvalidTokenTTL  = errors.New("JWT token TTL must be greater than zero")

	ErrJWTManagerNotInitialized = errors.New("JWT manager is not initialized")
	ErrInvalidUserID            = errors.New("user ID must be greater than zero")
	ErrInvalidRole              = errors.New("invalid user role")
	ErrInvalidToken             = errors.New("invalid or expired token")
	ErrInvalidTokenClaims       = errors.New("invalid token claims")
)

// JWTManager handles access token generation and validation.
type JWTManager struct {
	secret []byte
	issuer string
	ttl    time.Duration
}

// AccessTokenClaims represents the claims stored in an admin access token.
type AccessTokenClaims struct {
	UserID uint64 `json:"user_id"`
	Role   string `json:"role"`

	jwt.RegisteredClaims
}

// NewJWTManager creates a new JWT manager.
func NewJWTManager(
	secret string,
	issuer string,
	ttl time.Duration,
) (*JWTManager, error) {
	secret = strings.TrimSpace(secret)
	issuer = strings.TrimSpace(issuer)

	if len([]byte(secret)) < minSecretLength {
		return nil, ErrInvalidJWTSecret
	}

	if issuer == "" {
		return nil, ErrInvalidJWTIssuer
	}

	if ttl <= 0 {
		return nil, ErrInvalidTokenTTL
	}

	return &JWTManager{
		secret: []byte(secret),
		issuer: issuer,
		ttl:    ttl,
	}, nil
}

// GenerateAccessToken generates a signed JWT for an admin.
func (m *JWTManager) GenerateAccessToken(
	userID uint64,
	role string,
) (string, error) {
	if m == nil {
		return "", ErrJWTManagerNotInitialized
	}

	if userID == 0 {
		return "", ErrInvalidUserID
	}

	if role != adminRole {
		return "", ErrInvalidRole
	}

	now := time.Now()

	claims := AccessTokenClaims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   strconv.FormatUint(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.ttl)),
		},
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	signedToken, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}

	return signedToken, nil
}

// ValidateAccessToken validates a signed admin access token.
func (m *JWTManager) ValidateAccessToken(
	tokenString string,
) (*AccessTokenClaims, error) {
	if m == nil {
		return nil, ErrJWTManagerNotInitialized
	}

	tokenString = strings.TrimSpace(tokenString)
	if tokenString == "" {
		return nil, ErrInvalidToken
	}

	claims := &AccessTokenClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method.Alg() != jwtSigningMethod {
				return nil, ErrInvalidToken
			}

			return m.secret, nil
		},
		jwt.WithValidMethods([]string{jwtSigningMethod}),
		jwt.WithIssuer(m.issuer),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)

	if err != nil || !token.Valid {
		return nil, ErrInvalidToken
	}

	if claims.UserID == 0 ||
		claims.Role != adminRole ||
		claims.Subject != strconv.FormatUint(claims.UserID, 10) {
		return nil, ErrInvalidTokenClaims
	}

	return claims, nil
}
