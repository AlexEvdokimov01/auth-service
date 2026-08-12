package user_service

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"

	core_errors "github.com/AlexEvdokimov01/auth-service/internal/core/errors"
)

func (s *UserService) ValidateCredentials(username, password string) (bool, error) {
	// Implement the logic to validate user credentials against the database or any other storage
	// Return true if valid, false otherwise, along with any error encountered
	if username == "" {
		return false, fmt.Errorf("failed validate user credentials: %w", core_errors.ErrEmptyUsername)
	}

	if password == "" {
		return false, fmt.Errorf("failed validate user credentials: %w", core_errors.ErrEmptyPassword)
	}

	user, err := s.userStore.Get(username)
	if err != nil {
		return false, fmt.Errorf("failed validate user credentials: %w", err)
	}

	if user.Password != password {
		return false, fmt.Errorf("failed validate user credentials: %w", core_errors.ErrInvalidCredentials)
	}

	return true, nil // Placeholder implementation
}

func (s *UserService) GenerateToken(username string) (string, error) {
	// Implement the logic to generate a token for the given user ID
	// Return the generated token and any error encountered
	if username == "" {
		return "", fmt.Errorf("failed to generate token: %w", core_errors.ErrEmptyUsername)
	}

	now := time.Now()

	claims := jwt.MapClaims{
		"sub": username,
		"iat": now.Unix(),
		"exp": now.Add(60 * time.Minute).Unix(), // Token expires in 60 minutes
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	return signedToken, nil
}

func (s *UserService) RefreshToken(token string) (string, error) {
	// Implement the logic to refresh the given token
	// Return the refreshed token and any error encountered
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

	return s.GenerateToken(username)
}
