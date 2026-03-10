package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jcasu/not-twitter/internal/app"
	"github.com/jcasu/not-twitter/internal/domain"
)

type jwtGenerator struct {
	secret string
}

func NewJWTGenerator(secret string) app.TokenGenerator {
	return &jwtGenerator{secret: secret}
}

func (g *jwtGenerator) Generate(user *domain.User) (string, error) {
	claims := jwt.RegisteredClaims{
		Subject:   user.ID,
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(72 * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(g.secret))
}
