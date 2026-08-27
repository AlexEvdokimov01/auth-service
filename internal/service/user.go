package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/AlexEvdokimov01/auth-service/internal/domain"
	cerrors "github.com/AlexEvdokimov01/auth-service/internal/errors"
)

func (s *UserService) ValidateCredentials(ctx context.Context, username, password string) (bool, error) {
	if err := validateUserInput(username, password); err != nil {
		return false, fmt.Errorf("validate error: %w", err)
	}

	user, err := s.userStore.Get(ctx, username)
	if err != nil {
		return false, fmt.Errorf("failed validate user credentials: %w", err)
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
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

func (s *UserService) RegisterUser(ctx context.Context, username string, password string) (domain.User, error) {
	if err := validateUserInput(username, password); err != nil {
		return domain.User{}, fmt.Errorf("validate error: %w", err)
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return domain.User{}, fmt.Errorf("failed to hash password: %w", err)
	}

	user := domain.User{
		Username:     username,
		PasswordHash: string(passwordHash),
	}

	newUser, err := s.userStore.Create(ctx, user)
	if err != nil {
		return domain.User{}, fmt.Errorf("failed to create user in repository: %w", err)
	}

	return newUser, err
}

func validateUserInput(username, password string) error {
	if username == "" {
		return fmt.Errorf("validate credentials: %w", cerrors.ErrEmptyUsername)
	}

	if len(username) > 64 {
		return fmt.Errorf("validate credentials: %w", cerrors.ErrInvalidUsername)
	}

	if password == "" {
		return fmt.Errorf("validate credentials: %w", cerrors.ErrEmptyPassword)
	}

	return nil
}

func (s *UserService) GenerateToken(ctx context.Context, username string) (string, error) {
	if username == "" {
		return "", fmt.Errorf("failed to generate token: %w", cerrors.ErrEmptyUsername)
	}

	user, err := s.userStore.Get(ctx, username)
	if err != nil {
		return "", fmt.Errorf(
			"failed to get user for session: %w",
			err,
		)
	}

	now := time.Now()
	expiresAt := now.Add(60 * time.Minute)

	claims := jwt.MapClaims{
		"sub": username,
		"iat": now.Unix(),
		"exp": expiresAt.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", fmt.Errorf("failed to generate token: %w", err)
	}

	tokenHash := hashToken(signedToken)

	session := domain.Session{
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	}

	_, err = s.sessionStore.Create(ctx, session)
	if err != nil {
		return "", fmt.Errorf(
			"failed to create session: %w",
			err,
		)
	}

	return signedToken, nil
}

func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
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
