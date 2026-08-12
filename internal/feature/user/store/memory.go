package user_store

import (
	"github.com/AlexEvdokimov01/auth-service/internal/core/domain"
	core_errors "github.com/AlexEvdokimov01/auth-service/internal/core/errors"
)

func (s *InMemoryStore) Get(username string) (domain.User, error) {
	// Implement the logic to retrieve a user from the database or any other storage
	// Return the user and any error encountered

	if username == "" {
		return domain.User{}, core_errors.ErrEmptyUsername
	}

	if user, exists := s.users[username]; exists {
		return user, nil
	}

	return domain.User{}, core_errors.ErrUserNotFound
}
