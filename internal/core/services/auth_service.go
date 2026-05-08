package services

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"smart-parking-system/internal/core/ports"
	"smart-parking-system/internal/domain"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo  ports.UserRepository
	secretKey string
	tokenTTL  time.Duration
}

func NewAuthService(ur ports.UserRepository, key string, ttl time.Duration) *AuthService {
	return &AuthService{
		userRepo:  ur,
		secretKey: key,
		tokenTTL:  ttl,
	}
}

func (service *AuthService) Login(ctx context.Context, login, password string) (string, error) {
	user, err := service.userRepo.GetByLogin(ctx, login)

	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return "", domain.ErrInvalidCredentials
		}
		return "", fmt.Errorf("service.auth.Login: %w", err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "", domain.ErrInvalidCredentials
	}

	now := time.Now()

	claims := domain.UserClaims{
		UserID: user.ID,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(now.Add(service.tokenTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(service.secretKey))
}

func (service *AuthService) ParseToken(tokenString string) (*domain.UserClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &domain.UserClaims{},
		func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				slog.Warn("suspicious: unexpected signing method",
					"alg", token.Header["alg"])
				return nil, fmt.Errorf("wrong algorithm")
			}
			return []byte(service.secretKey), nil
		})

	if err != nil {
		return nil, fmt.Errorf("service.auth.ParseToken: %w", err)
	}

	claims, ok := token.Claims.(*domain.UserClaims)

	if ok && token.Valid {
		return claims, nil
	}
	return nil, domain.ErrInvalidToken
}
