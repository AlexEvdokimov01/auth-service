package service

import (
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	cerrors "github.com/AlexEvdokimov01/auth-service/internal/errors"
)

func (s *UserService) ValidateCredentials(ctx context.Context, username, password string) (bool, error) {
	if username == "" {
		return false, fmt.Errorf("failed validate user credentials: %w", cerrors.ErrEmptyUsername)
	}

	if password == "" {
		return false, fmt.Errorf("failed validate user credentials: %w", cerrors.ErrEmptyPassword)
	}

	user, err := s.userStore.Get(ctx, username)
	if err != nil {
		return false, fmt.Errorf("failed validate user credentials: %w", err)
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(password),
	)
	if err != nil {
		return false, fmt.Errorf(
			"failed validate user credentials: %w",
			cerrors.ErrInvalidCredentials,
		)
	}

	return true, nil
}

func (s *UserService) GenerateToken(ctx context.Context, username string) (string, error) {
	if username == "" {
		return "", fmt.Errorf("failed to generate token: %w", cerrors.ErrEmptyUsername)
	}

	now := time.Now()

	claims := jwt.MapClaims{
		"sub": username,
		"iat": now.Unix(),
		"exp": now.Add(60 * time.Minute).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	return signedToken, nil
}

func (s *UserService) RefreshToken(ctx context.Context, token string) (string, error) {
	claims := jwt.MapClaims{}

	parsedToken, err := jwt.ParseWithClaims(
		token,
		claims,
		func(token *jwt.Token) (interface{}, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}

			return []byte(s.jwtSecret), nil
		},
	)

	if err != nil {
		return "", fmt.Errorf("failed to parse token: %w", err)
	}

	if !parsedToken.Valid {
		return "", fmt.Errorf("invalid token")
	}

	username, ok := claims["sub"].(string)
	if !ok || username == "" {
		return "", fmt.Errorf("token subject is missing")
	}

	return s.GenerateToken(ctx, username)
}
