package utils

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v4"
        "backend-gin/config"
)

type Claims struct {
	Email string `json:"email"`
	jwt.RegisteredClaims
}

// GenerateJWT bikin token baru
func GenerateJWT(email string, ttl time.Duration) (string, error) {
	exp := time.Now().Add(ttl)
	claims := &Claims{
		Email: email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(exp),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(config.JWTKey)
}

// ParseJWT validasi token & balikin claims
func ParseJWT(tokenString string) (*Claims, error) {
	claims := &Claims{}
	tok, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("algorima signing tidak didukung: %v", token.Header["alg"])
		}
		return config.JWTKey, nil
	})
	if err != nil || !tok.Valid {
		return nil, fmt.Errorf("token tidak valid")
	}
	return claims, nil
}
