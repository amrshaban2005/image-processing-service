package security

import (
	"image-processing-service/internal/domain"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type JWTProvider struct {
	secret   []byte
	duration time.Duration
}

func NewJWTProvider(
	secret string,
	duration time.Duration,
) *JWTProvider {
	return &JWTProvider{
		secret:   []byte(secret),
		duration: duration,
	}
}

func (p *JWTProvider) Generate(userID string) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:  userID,
		IssuedAt: jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(
			time.Now().Add(p.duration),
		),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(p.secret)
}

func (p *JWTProvider) Validate(tokenString string) (string, error) {
	claims := &jwt.RegisteredClaims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			return p.secret, nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
		jwt.WithExpirationRequired(),
	)

	if err != nil || !token.Valid || claims.Subject == "" {
		return "", domain.ErrInvalidToken
	}

	return claims.Subject, nil
}
