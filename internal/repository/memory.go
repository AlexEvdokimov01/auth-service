package repository

import (
	"context"

	"github.com/AlexEvdokimov01/auth-service/internal/domain"
	cerrors "github.com/AlexEvdokimov01/auth-service/internal/errors"
)

func (s *InMemoryStore) Get(ctx context.Context, username string) (domain.User, error) {
	if username == "" {
		return domain.User{}, cerrors.ErrEmptyUsername
	}

	if user, exists := s.users[username]; exists {
		return user, nil
	}

	return domain.User{}, cerrors.ErrUserNotFound
}
