package transporthttp

import (
	"context"

	"github.com/AlexEvdokimov01/auth-service/internal/domain"
)

type UserHTTPHandler struct {
	userService UserService
}

type UserService interface {
	RegisterUser(ctx context.Context, username, password string) (domain.User, error)
	ValidateCredentials(ctx context.Context, username, password string) (bool, error)
	GenerateToken(ctx context.Context, username string) (string, error)
	RefreshToken(ctx context.Context, token string) (string, error)
}

func NewUserHTTPHandler(
	userService UserService,
) *UserHTTPHandler {
	return &UserHTTPHandler{
		userService: userService,
	}
}
