package service

import (
	"context"

	"github.com/AlexEvdokimov01/auth-service/internal/domain"
)

type UserStore interface {
	Create(ctx context.Context, user domain.User) (domain.User, error)
	Get(ctx context.Context, username string) (domain.User, error)
}

type SessionStore interface {
	Create(ctx context.Context, session domain.Session) (domain.Session, error)
	GetByTokenHash(ctx context.Context, tokenHash string) (domain.Session, error)
	Delete(ctx context.Context, tokenHash string) error
}

type UserService struct {
	userStore    UserStore
	sessionStore SessionStore
	jwtSecret    string
}

func NewUserService(
	userStore UserStore,
	sessionStore SessionStore,
	jwtSecret string,
) *UserService {
	return &UserService{
		userStore:    userStore,
		sessionStore: sessionStore,
		jwtSecret:    jwtSecret,
	}
}
