package user_service

import (
	"errors"
	"testing"
	"time"

	core_errors "github.com/AlexEvdokimov01/auth-service/internal/core/errors"
	user_store "github.com/AlexEvdokimov01/auth-service/internal/feature/user/store"
	"github.com/golang-jwt/jwt/v5"
)

func TestValidateCredentials(t *testing.T) {
	store := user_store.NewInMemoryStore()

	service := NewUserService(store, "test-secret")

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
			wantErr:  core_errors.ErrUserNotFound,
		},
		{
			name:     "Invalid password",
			username: "alex",
			password: "wrong_password",
			want:     false,
			wantErr:  core_errors.ErrInvalidCredentials,
		},
		{
			name:     "Empty username",
			username: "",
			password: "password123",
			want:     false,
			wantErr:  core_errors.ErrEmptyUsername,
		},
		{
			name:     "Empty password",
			username: "alex",
			password: "",
			want:     false,
			wantErr:  core_errors.ErrEmptyPassword,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := service.ValidateCredentials(tt.username, tt.password)

			if got != tt.want {
				t.Errorf(
					"ValidateUserCredentials() got = %v, want %v",
					got,
					tt.want,
				)
			}

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("error = %v, want %v", err, tt.wantErr)
				}
			} else if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestGenerateToken(t *testing.T) {
	store := user_store.NewInMemoryStore()

	service := NewUserService(store, "test-secret")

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
			wantErr:  core_errors.ErrEmptyUsername,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := service.GenerateToken(tt.username)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("error = %v, want %v", err, tt.wantErr)
				}
			} else if err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if tt.wantErr == nil && token == "" {
				t.Errorf("expected a token, but got an empty string")
			}
		})
	}
}

func TestRefreshToken(t *testing.T) {
	const testSecret = "test-secret"

	store := user_store.NewInMemoryStore()
	service := NewUserService(store, testSecret)

	validToken, err := service.GenerateToken("alex")
	if err != nil {
		t.Fatal(err)
	}

	otherService := NewUserService(store, "wrong-secret")

	wrongSecretToken, err := otherService.GenerateToken("alex")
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
			refreshedToken, err := service.RefreshToken(tt.token)

			if tt.wantErr {
				if err == nil {
					t.Errorf("expected an error, but got nil")
				}

				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if refreshedToken == "" {
				t.Errorf("expected a refreshed token, but got an empty string")
			}

			claims := jwt.MapClaims{}

			parsedToken, err := jwt.ParseWithClaims(
				refreshedToken,
				claims,
				func(token *jwt.Token) (interface{}, error) {
					return []byte(testSecret), nil
				},
			)

			if err != nil {
				t.Errorf("failed to parse refreshed token: %v", err)
				return
			}

			if !parsedToken.Valid {
				t.Errorf("refreshed token is invalid")
				return
			}

			gotUser, ok := claims["sub"].(string)
			if !ok {
				t.Errorf("sub claim is missing")
				return
			}

			if gotUser != tt.wantUser {
				t.Errorf("sub = %v, want %v", gotUser, tt.wantUser)
			}

			exp, ok := claims["exp"].(float64)
			if !ok {
				t.Errorf("exp claim is missing or not a float64")
				return
			}

			expiresAt := time.Unix(int64(exp), 0)

			if expiresAt.Before(time.Now().Add(59 * time.Minute)) {
				t.Errorf("token expires too early: %v", expiresAt)
			}

			if expiresAt.After(time.Now().Add(61 * time.Minute)) {
				t.Errorf("token expires too late: %v", expiresAt)
			}
		})
	}
}
