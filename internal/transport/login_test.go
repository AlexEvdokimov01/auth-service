package transporthttp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	cerrors "github.com/AlexEvdokimov01/auth-service/internal/errors"
	"github.com/AlexEvdokimov01/auth-service/tests/mocks"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

func TestHTTPHandler_Login(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name           string
		username       string
		password       string
		setupMock      func(*mocks.MockUserService)
		wantStatusCode int
		wantAuth       string
	}{
		{
			name:     "Valid credentials",
			username: "alex",
			password: "password123",
			setupMock: func(service *mocks.MockUserService) {
				service.
					EXPECT().
					ValidateCredentials(ctx, "alex", "password123").
					Return(true, nil)

				service.
					EXPECT().
					GenerateToken(ctx, "alex").
					Return("test-token", nil)
			},
			wantStatusCode: http.StatusOK,
			wantAuth:       "Bearer test-token",
		},
		{
			name:     "Invalid credentials",
			username: "alex",
			password: "wrong-password",
			setupMock: func(service *mocks.MockUserService) {
				service.
					EXPECT().
					ValidateCredentials(ctx, "alex", "wrong-password").
					Return(false, nil)
			},
			wantStatusCode: http.StatusUnauthorized,
		},
		{
			name:     "Validate credentials error",
			username: "alex",
			password: "password123",
			setupMock: func(service *mocks.MockUserService) {
				service.
					EXPECT().
					ValidateCredentials(ctx, "alex", "password123").
					Return(false, cerrors.ErrSomeTestError)
			},
			wantStatusCode: http.StatusInternalServerError,
		},
		{
			name:     "Generate token error",
			username: "alex",
			password: "password123",
			setupMock: func(service *mocks.MockUserService) {
				service.
					EXPECT().
					ValidateCredentials(ctx, "alex", "password123").
					Return(true, nil)

				service.
					EXPECT().
					GenerateToken(ctx, "alex").
					Return("", cerrors.ErrSomeTestError)
			},
			wantStatusCode: http.StatusInternalServerError,
		},
		{
			name:           "Missing authorization",
			wantStatusCode: http.StatusUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)

			mockService := mocks.NewMockUserService(ctrl)

			if tt.setupMock != nil {
				tt.setupMock(mockService)
			}

			handler := NewUserHTTPHandler(mockService)

			req := httptest.NewRequest(
				http.MethodGet,
				"/login",
				nil,
			)

			if tt.username != "" || tt.password != "" {
				req.SetBasicAuth(tt.username, tt.password)
			}

			rec := httptest.NewRecorder()

			handler.Login(rec, req)

			assert.Equal(t, tt.wantStatusCode, rec.Code)

			if tt.wantAuth != "" {
				gotAuth := rec.Header().Get("Authorization")

				assert.Equal(t, tt.wantAuth, gotAuth)
			}
		})
	}
}
