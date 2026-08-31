package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/AlexEvdokimov01/auth-service/internal/domain"
	cerrors "github.com/AlexEvdokimov01/auth-service/internal/errors"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

func (s *UserService) ValidateCredentials(
	ctx context.Context,
	username, password string,
) (bool, error) {

	const op = "service.UserService.ValidateCredentials"

	s.log.Debug(
		"validating user credentials",
		zap.String("op", op),
		zap.String("username", username),
	)

	if err := validateUserInput(username, password); err != nil {
		s.log.Warn(
			"invalid user input",
			zap.String("op", op),
			zap.String("username", username),
			zap.Error(err),
		)

		return false, fmt.Errorf("validate error: %w", err)
	}

	user, err := s.userStore.Get(ctx, username)
	if err != nil {
		s.log.Error(
			"failed to get user",
			zap.String("op", op),
			zap.String("username", username),
			zap.Error(err),
		)

		return false, fmt.Errorf("failed validate user credentials: %w", err)
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(password),
	)

	if err != nil {
		s.log.Warn(
			"invalid credentials",
			zap.String("op", op),
			zap.String("username", username),
			zap.Error(cerrors.ErrInvalidCredentials),
		)

		return false, fmt.Errorf(
			"failed validate user credentials: %w",
			cerrors.ErrInvalidCredentials,
		)
	}

	s.log.Debug(
		"user credentials validated successfully",
		zap.String("op", op),
		zap.String("username", username),
	)

	return true, nil
}

func (s *UserService) RegisterUser(
	ctx context.Context,
	username string,
	password string,
) (domain.User, error) {

	const op = "service.UserService.RegisterUser"

	s.log.Debug(
		"registering user",
		zap.String("op", op),
		zap.String("username", username),
	)

	if err := validateUserInput(username, password); err != nil {
		s.log.Warn(
			"invalid user input",
			zap.String("op", op),
			zap.String("username", username),
			zap.Error(err),
		)

		return domain.User{}, fmt.Errorf("validate error: %w", err)
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		s.log.Error(
			"failed to hash password",
			zap.String("op", op),
			zap.String("username", username),
			zap.Error(err),
		)

		return domain.User{}, fmt.Errorf(
			"failed to hash password: %w",
			err,
		)
	}

	user := domain.User{
		Username:     username,
		PasswordHash: string(passwordHash),
	}

	newUser, err := s.userStore.Create(ctx, user)
	if err != nil {
		s.log.Error(
			"failed to create user",
			zap.String("op", op),
			zap.String("username", username),
			zap.Error(err),
		)

		return domain.User{}, fmt.Errorf(
			"failed to create user in repository: %w",
			err,
		)
	}

	s.log.Info(
		"user registered successfully",
		zap.String("op", op),
		zap.Int64("user_id", newUser.ID),
		zap.String("username", newUser.Username),
	)

	return newUser, err
}

func validateUserInput(username, password string) error {
	if username == "" {
		return fmt.Errorf(
			"validate credentials: %w",
			cerrors.ErrEmptyUsername,
		)
	}

	if len([]rune(username)) > 64 {
		return fmt.Errorf(
			"validate credentials: %w",
			cerrors.ErrInvalidUsername,
		)
	}

	if password == "" {
		return fmt.Errorf(
			"validate credentials: %w",
			cerrors.ErrEmptyPassword,
		)
	}

	return nil
}

func (s *UserService) GenerateToken(
	ctx context.Context,
	username string,
) (string, error) {

	const op = "service.UserService.GenerateToken"

	s.log.Debug(
		"generating token",
		zap.String("op", op),
		zap.String("username", username),
	)

	if username == "" {
		err := fmt.Errorf(
			"failed to generate token: %w",
			cerrors.ErrEmptyUsername,
		)

		s.log.Warn(
			"failed to generate token due to invalid username",
			zap.String("op", op),
			zap.Error(err),
		)

		return "", err
	}

	user, err := s.userStore.Get(ctx, username)
	if err != nil {
		s.log.Error(
			"failed to get user for session",
			zap.String("op", op),
			zap.String("username", username),
			zap.Error(err),
		)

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

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	signedToken, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		s.log.Error(
			"failed to sign token",
			zap.String("op", op),
			zap.String("username", username),
			zap.Error(err),
		)

		return "", fmt.Errorf(
			"failed to generate token: %w",
			err,
		)
	}

	tokenHash := hashToken(signedToken)

	session := domain.Session{
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	}

	_, err = s.sessionStore.Create(ctx, session)
	if err != nil {
		s.log.Error(
			"failed to create session",
			zap.String("op", op),
			zap.Int64("user_id", user.ID),
			zap.Error(err),
		)

		return "", fmt.Errorf(
			"failed to create session: %w",
			err,
		)
	}

	s.log.Info(
		"token generated and session created successfully",
		zap.String("op", op),
		zap.Int64("user_id", user.ID),
		zap.Time("expires_at", expiresAt),
	)

	return signedToken, nil
}

func hashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}

func (s *UserService) RefreshToken(
	ctx context.Context,
	token string,
) (string, error) {

	const op = "service.UserService.RefreshToken"

	s.log.Debug(
		"refreshing token",
		zap.String("op", op),
	)

	claims := jwt.MapClaims{}

	parsedToken, err := jwt.ParseWithClaims(
		token,
		claims,
		func(token *jwt.Token) (interface{}, error) {

			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf(
					"unexpected signing method: %v",
					token.Header["alg"],
				)
			}

			return []byte(s.jwtSecret), nil
		},
	)

	if err != nil {
		s.log.Warn(
			"failed to parse token",
			zap.String("op", op),
			zap.Error(err),
		)

		return "", fmt.Errorf(
			"failed to parse token: %w",
			err,
		)
	}

	if !parsedToken.Valid {
		err := fmt.Errorf("invalid token")

		s.log.Warn(
			"invalid token",
			zap.String("op", op),
			zap.Error(err),
		)

		return "", err
	}

	username, ok := claims["sub"].(string)
	if !ok || username == "" {
		err := fmt.Errorf("token subject is missing")

		s.log.Warn(
			"token subject is missing",
			zap.String("op", op),
			zap.Error(err),
		)

		return "", err
	}

	s.log.Debug(
		"token parsed successfully",
		zap.String("op", op),
		zap.String("username", username),
	)

	newToken, err := s.GenerateToken(ctx, username)
	if err != nil {
		s.log.Error(
			"failed to generate refreshed token",
			zap.String("op", op),
			zap.String("username", username),
			zap.Error(err),
		)

		return "", err
	}

	s.log.Info(
		"token refreshed successfully",
		zap.String("op", op),
		zap.String("username", username),
	)

	return newToken, nil
}