
package utils

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID string `json:"user_id"`
	Email  string `json:"email"`

	jwt.RegisteredClaims
}

func GenerateToken(userID int64, email string) (string, error) {
	jwtSecret := os.Getenv("JWT_SECRET")

	if len(jwtSecret) < 32 {
		return "", errors.New("JWT_SECRET minimal harus 32 karakter")
	}

	now := time.Now()

	claims := Claims{
		UserID: strconv.FormatInt(userID, 10),
		Email:  email,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", fmt.Errorf("gagal membuat JWT: %w", err)
	}

	return signedToken, nil
}

func ValidateToken(tokenString string) (*Claims, error) {
	jwtSecret := os.Getenv("JWT_SECRET")

	if len(jwtSecret) < 32 {
		return nil, errors.New("JWT_SECRET minimal harus 32 karakter")
	}

	claims := &Claims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, errors.New("metode signing token tidak valid")
			}

			return []byte(jwtSecret), nil
		},
		jwt.WithExpirationRequired(),
	)

	if err != nil {
		return nil, fmt.Errorf("token tidak valid: %w", err)
	}

	if !token.Valid {
		return nil, errors.New("token tidak valid")
	}

	userID, err := strconv.ParseInt(claims.UserID, 10, 64)
	if err != nil || userID <= 0 {
		return nil, errors.New("user ID pada token tidak valid")
	}

	if claims.Subject != claims.UserID {
		return nil, errors.New("subject token tidak valid")
	}

	return claims, nil
}
