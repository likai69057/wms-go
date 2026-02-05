package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	// ErrTokenExpired is returned when the token has expired
	ErrTokenExpired = errors.New("token has expired")
	// ErrTokenInvalid is returned when the token is invalid
	ErrTokenInvalid = errors.New("token is invalid")
	// ErrTokenMalformed is returned when the token is malformed
	ErrTokenMalformed = errors.New("token is malformed")
)

// Claims represents the JWT claims
type Claims struct {
	UserID   uint64 `json:"userId"`
	Username string `json:"username"`
	Name     string `json:"name"`
	jwt.RegisteredClaims
}

// Config holds JWT configuration
type Config struct {
	Secret     string
	ExpireHour int
}

var config *Config

// Init initializes the JWT configuration
func Init(cfg *Config) {
	config = cfg
}

// GenerateToken generates a new JWT token for the given user
func GenerateToken(userID uint64, username, name string) (string, int64, error) {
	if config == nil {
		return "", 0, errors.New("JWT config not initialized")
	}

	expireTime := time.Now().Add(time.Duration(config.ExpireHour) * time.Hour)
	claims := &Claims{
		UserID:   userID,
		Username: username,
		Name:     name,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expireTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "wms",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(config.Secret))
	if err != nil {
		return "", 0, err
	}

	return tokenString, expireTime.Unix(), nil
}

// ParseToken parses and validates a JWT token
func ParseToken(tokenString string) (*Claims, error) {
	if config == nil {
		return nil, errors.New("JWT config not initialized")
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrTokenInvalid
		}
		return []byte(config.Secret), nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrTokenExpired
		}
		if errors.Is(err, jwt.ErrTokenMalformed) {
			return nil, ErrTokenMalformed
		}
		return nil, ErrTokenInvalid
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, ErrTokenInvalid
}
