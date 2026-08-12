package user_transport_http

import (
	"net/http"
	"net/http/httptest"
	"testing"

	core_errors "github.com/AlexEvdokimov01/auth-service/internal/core/errors"
	"github.com/AlexEvdokimov01/auth-service/tests/mocks"
	"go.uber.org/mock/gomock"
)

func TestHTTPHandler_Login(t *testing.T) {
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
					ValidateCredentials("alex", "password123").
					Return(true, nil)

				service.
					EXPECT().
					GenerateToken("alex").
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
					ValidateCredentials("alex", "wrong-password").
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
					ValidateCredentials("alex", "password123").
					Return(false, core_errors.ErrSomeTestError)
			},
			wantStatusCode: http.StatusUnauthorized,
		},
		{
			name:     "Generate token error",
			username: "alex",
			password: "password123",
			setupMock: func(service *mocks.MockUserService) {
				service.
					EXPECT().
					ValidateCredentials("alex", "password123").
					Return(true, nil)

				service.
					EXPECT().
					GenerateToken("alex").
					Return("", core_errors.ErrSomeTestError)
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
