package transporthttp

import "context"

type UserHTTPHandler struct {
	userService UserService
}

type UserService interface {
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
