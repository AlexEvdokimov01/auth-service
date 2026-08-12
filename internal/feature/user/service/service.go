package user_service

import "github.com/AlexEvdokimov01/auth-service/internal/core/domain"

type UserStore interface {
	Get(username string) (domain.User, error)
}

type UserService struct {
	userStore UserStore
	jwtSecret string
}

func NewUserService(
	userStore UserStore,
	jwtSecret string,
) *UserService {
	return &UserService{
		userStore: userStore,
		jwtSecret: jwtSecret,
	}
}
