package service

import (
	"context"
	"testing"
	"time"

	cerrors "github.com/AlexEvdokimov01/auth-service/internal/errors"
	repository "github.com/AlexEvdokimov01/auth-service/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateCredentials(t *testing.T) {
	ctx := context.Background()

	store, err := repository.NewInMemoryStore()
	require.NoError(t, err)

	sessionStore := repository.NewInMemorySessionStore()

	service := NewUserService(
		store,
		sessionStore,
		"test-secret",
	)
	tests := []struct {
		name     string
		username string
		password string
		want     bool
		wantErr  error
	}{
		{
			name:     "Valid credentials",
			username: "alex",
			password: "password123",
			want:     true,
			wantErr:  nil,
		},
		{
			name:     "Invalid username",
			username: "invalid_user",
			password: "password123",
			want:     false,
			wantErr:  cerrors.ErrUserNotFound,
		},
		{
			name:     "Invalid password",
			username: "alex",
			password: "wrong_password",
			want:     false,
			wantErr:  cerrors.ErrInvalidCredentials,
		},
		{
			name:     "Empty username",
			username: "",
			password: "password123",
			want:     false,
			wantErr:  cerrors.ErrEmptyUsername,
		},
		{
			name:     "Empty password",
			username: "alex",
			password: "",
			want:     false,
			wantErr:  cerrors.ErrEmptyPassword,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := service.ValidateCredentials(ctx, tt.username, tt.password)

			assert.Equal(t, tt.want, got)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else if err != nil {
				require.NoError(t, err)
			}
		})
	}
}

func TestGenerateToken(t *testing.T) {
	ctx := context.Background()

	store, err := repository.NewInMemoryStore()
	require.NoError(t, err)

	sessionStore := repository.NewInMemorySessionStore()

	service := NewUserService(
		store,
		sessionStore,
		"test-secret",
	)

	tests := []struct {
		name     string
		username string
		wantErr  error
	}{
		{
			name:     "Valid username",
			username: "alex",
			wantErr:  nil,
		},
		{
			name:     "Empty username",
			username: "",
			wantErr:  cerrors.ErrEmptyUsername,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := service.GenerateToken(ctx, tt.username)

			if tt.wantErr != nil {
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}

			if tt.wantErr == nil && token == "" {
				assert.NotEmpty(t, token)
			}
		})
	}
}

func TestRefreshToken(t *testing.T) {
	const testSecret = "test-secret"

	ctx := context.Background()

	userStore, err := repository.NewInMemoryStore()
	require.NoError(t, err)
	sessionStore := repository.NewInMemorySessionStore()

	service := NewUserService(userStore, sessionStore, testSecret)

	validToken, err := service.GenerateToken(ctx, "alex")
	if err != nil {
		t.Fatal(err)
	}

	otherService := NewUserService(userStore, sessionStore, "wrong-secret")

	wrongSecretToken, err := otherService.GenerateToken(ctx, "alex")
	if err != nil {
		t.Fatal(err)
	}

	expiredToken := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"sub": "alex",
			"iat": time.Now().Add(-2 * time.Hour).Unix(),
			"exp": time.Now().Add(-1 * time.Hour).Unix(),
		},
	)

	expiredTokenString, err := expiredToken.SignedString([]byte(testSecret))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		token    string
		wantErr  bool
		wantUser string
	}{
		{
			name:     "Valid token",
			token:    validToken,
			wantErr:  false,
			wantUser: "alex",
		},
		{
			name:     "Invalid token",
			token:    "invalid.token.here",
			wantErr:  true,
			wantUser: "",
		},
		{
			name:    "Empty token",
			token:   "",
			wantErr: true,
		},
		{
			name:     "Expired token",
			token:    expiredTokenString,
			wantErr:  true,
			wantUser: "",
		},
		{
			name:     "Token with wrong secret",
			token:    wrongSecretToken,
			wantErr:  true,
			wantUser: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			refreshedToken, err := service.RefreshToken(ctx, tt.token)

			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)

			assert.NotEmpty(t, refreshedToken)

			claims := jwt.MapClaims{}

			parsedToken, err := jwt.ParseWithClaims(
				refreshedToken,
				claims,
				func(token *jwt.Token) (interface{}, error) {
					return []byte(testSecret), nil
				},
			)

			require.NoError(t, err)

			require.True(t, parsedToken.Valid)

			gotUser, ok := claims["sub"].(string)
			require.True(t, ok)
			assert.Equal(t, tt.wantUser, gotUser)

			exp, ok := claims["exp"].(float64)
			require.True(t, ok)

			expiresAt := time.Unix(int64(exp), 0)

			assert.False(
				t,
				expiresAt.Before(time.Now().Add(59*time.Minute)),
			)

			assert.False(
				t,
				expiresAt.After(time.Now().Add(61*time.Minute)),
			)
		})
	}
}
