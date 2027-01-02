package route

import (
	"go_api/internal/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func JWTGenerate(users *models.Users, secret string) (string, error) {
	claims := jwt.MapClaims{
		"user_id": users.ID,
		"email":   users.Email,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
		"iat":     time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
