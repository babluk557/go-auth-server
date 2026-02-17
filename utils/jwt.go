package utils

import (
	"time"

	"go-auth-server/config"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateJWT(userID string) (string, error) {

	claims := jwt.MapClaims{
		"userId": userID,
		"exp":    time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(
		[]byte(config.AppConfig.JWTSecret),
	)
}

func VerifyJWT(tokenString string) (*jwt.Token, error) {

	return jwt.Parse(
		tokenString,
		func(token *jwt.Token) (interface{}, error) {
			return []byte(config.AppConfig.JWTSecret), nil
		},
	)
}
