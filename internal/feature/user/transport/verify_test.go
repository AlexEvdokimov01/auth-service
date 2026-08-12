package user_transport_http

import (
	"net/http"
	"net/http/httptest"
	"testing"

	core_errors "github.com/AlexEvdokimov01/auth-service/internal/core/errors"
	"github.com/AlexEvdokimov01/auth-service/tests/mocks"
	"go.uber.org/mock/gomock"
)

func TestUserHTTPHandler_Verify(t *testing.T) {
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
					RefreshToken("valid-token").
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
					RefreshToken("invalid-token").
					Return("", core_errors.ErrSomeTestError)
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

			if rec.Code != tt.wantStatusCode {
				t.Errorf(
					"status = %d, want %d",
					rec.Code,
					tt.wantStatusCode,
				)
			}

			if tt.wantAuth != "" {
				gotAuth := rec.Header().Get("Authorization")

				if gotAuth != tt.wantAuth {
					t.Errorf(
						"Authorization = %q, want %q",
						gotAuth,
						tt.wantAuth,
					)
				}
			}
		})
	}
}
