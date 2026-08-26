package service

import (
	"context"

	"github.com/AlexEvdokimov01/auth-service/internal/domain"
)

type UserStore interface {
	Get(ctx context.Context, username string) (domain.User, error)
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
