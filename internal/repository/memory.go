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

func (s *InMemoryStore) Create(ctx context.Context, user domain.User) (domain.User, error) {

	if user.Username == "" {
		return domain.User{}, cerrors.ErrEmptyUsername
	}

	if _, exists := s.users[user.Username]; exists {
		return domain.User{}, cerrors.ErrUsernameAlreadyExists
	}

	user.ID = int64(len(s.users) + 1)

	s.users[user.Username] = user

	return user, nil
}

func (s *InMemorySessionStore) Create(
	ctx context.Context,
	session domain.Session,
) (domain.Session, error) {
	s.sessions[session.TokenHash] = session

	return session, nil
}

func (s *InMemorySessionStore) GetByTokenHash(
	ctx context.Context,
	tokenHash string,
) (domain.Session, error) {
	session, ok := s.sessions[tokenHash]
	if !ok {
		return domain.Session{}, cerrors.ErrSessionNotFound
	}

	return session, nil
}

func (s *InMemorySessionStore) Delete(
	ctx context.Context,
	tokenHash string,
) error {
	delete(s.sessions, tokenHash)

	return nil
}
