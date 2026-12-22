package services

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	JWT JWT
}

type JWT struct {
	Secret []byte
	TTL    time.Duration
}

func (j JWT) Generate(userID int64) (string, error) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
	    "iss": "webadmin-issuer",
		"sub": strconv.FormatInt(userID, 10),
		"iat": now.Unix(),
		"exp": now.Add(j.TTL).Unix(),
	})
	return token.SignedString(j.Secret)
}

func (j JWT) Parse(tokenString string) (string, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return j.Secret, nil
	})
	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", fmt.Errorf("invalid token")
	}

	sub, ok := claims["sub"].(string)
	if !ok {
		return "", fmt.Errorf("invalid subject claim")
	}
	return sub, nil
}

func New(env *config.Env, app *laravel.App) Services {
	secret := env.String("JWT_SECRET")
	ttl := env.Int("JWT_TTL", 60)
	return Services{
		JWT: JWT{
			Secret: []byte(secret),
			TTL:    time.Duration(ttl) * time.Minute,
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
