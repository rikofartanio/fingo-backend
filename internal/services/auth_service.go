package services

import (
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type AuthService struct {
    secret string
    expiry time.Duration
}

func NewAuthService() *AuthService {
    secret := os.Getenv("JWT_SECRET")
    if secret == "" {
        secret = "dev_secret"
    }
    return &AuthService{
        secret: secret,
        expiry: time.Hour * 72,
    }
}

func (a *AuthService) GenerateToken(userID uint) (string, error) {
    claims := &jwt.RegisteredClaims{
        Subject:   strconv.FormatUint(uint64(userID), 10),
        ExpiresAt: jwt.NewNumericDate(time.Now().Add(a.expiry)),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString([]byte(a.secret))
}

func (a *AuthService) ParseToken(tokenStr string) (uint, error) {
    token, err := jwt.ParseWithClaims(tokenStr, &jwt.RegisteredClaims{}, func(t *jwt.Token) (any, error) {
        return []byte(a.secret), nil
    })
    if err != nil {
        return 0, err
    }
    if claims, ok := token.Claims.(*jwt.RegisteredClaims); ok && token.Valid {
        id, err := strconv.ParseUint(claims.Subject, 10, 64)
        if err != nil {
            return 0, err
        }
        return uint(id), nil
    }
    return 0, errors.New("invalid token")
}
