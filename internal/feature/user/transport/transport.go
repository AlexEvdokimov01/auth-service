package user_transport_http

type UserHTTPHandler struct {
	userService UserService
}

type UserService interface {
	ValidateCredentials(username, password string) (bool, error)
	GenerateToken(username string) (string, error)
	RefreshToken(token string) (string, error)
}

func NewUserHTTPHandler(
	userService UserService,
) *UserHTTPHandler {
	return &UserHTTPHandler{
		userService: userService,
	}
}
