package auth

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	jwt.RegisteredClaims

	Role string `json:"role"`
}

func CreateToken(jwtSecret string, userID string, role string) (string, error) {
	now := time.Now().UTC()
	exp := now.Add(time.Hour * 24 * 7) // expires in 7 days

	claims := Claims{
		Subject:   userID,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(exp),
		Role:      role,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedTokenStr, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	return signedTokenStr, nil
}

func ParseToken(jwtSecret string, tokenStr string) (Claims, error) {
	var claims Claims

	parsedToken, err := jwt.ParseWithClaims(tokenStr, &claims, func(token *jwt.Token) (any, error) {
		if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		return []byte(jwtSecret), nil
	},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)

	if err != nil {
		return Claims{}, fmt.Errorf("failed to parse token: %w", err)
	}

	if !parsedToken.Valid {
		return Claims{}, fmt.Errorf("invalid token")
	}

	if claims.Subject == "" {
		return Claims{}, fmt.Errorf("token subject is empty")
	}

	return claims, nil
}
