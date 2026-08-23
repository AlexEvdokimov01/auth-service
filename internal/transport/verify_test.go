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

func TestUserHTTPHandler_Verify(t *testing.T) {
	ctx := context.Background()

	tests := []struct {
		name           string
		authHeader     string
		setupMock      func(*mocks.MockUserService)
		wantStatusCode int
		wantAuth       string
	}{
		{
			name:       "Valid token",
			authHeader: "Bearer valid-token",
			setupMock: func(service *mocks.MockUserService) {
				service.
					EXPECT().
					RefreshToken(ctx, "valid-token").
					Return("new-token", nil)
			},
			wantStatusCode: http.StatusOK,
			wantAuth:       "Bearer new-token",
		},
		{
			name:           "Missing authorization",
			authHeader:     "",
			wantStatusCode: http.StatusUnauthorized,
		},
		{
			name:           "Invalid authorization scheme",
			authHeader:     "Basic some-token",
			wantStatusCode: http.StatusUnauthorized,
		},
		{
			name:           "Empty bearer token",
			authHeader:     "Bearer ",
			wantStatusCode: http.StatusUnauthorized,
		},
		{
			name:       "Invalid token",
			authHeader: "Bearer invalid-token",
			setupMock: func(service *mocks.MockUserService) {
				service.
					EXPECT().
					RefreshToken(ctx, "invalid-token").
					Return("", cerrors.ErrSomeTestError)
			},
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
				"/verify",
				nil,
			)

			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}

			rec := httptest.NewRecorder()

			handler.Verify(rec, req)

			assert.Equal(t, tt.wantStatusCode, rec.Code)

			if tt.wantAuth != "" {
				gotAuth := rec.Header().Get("Authorization")

				assert.Equal(t, tt.wantAuth, gotAuth)
			}
		})
	}
}
