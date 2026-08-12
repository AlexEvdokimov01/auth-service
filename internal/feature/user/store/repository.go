package user_store

import "github.com/AlexEvdokimov01/auth-service/internal/core/domain"

type InMemoryStore struct {
	users map[string]domain.User
}

func NewInMemoryStore() *InMemoryStore {
	return &InMemoryStore{
		users: map[string]domain.User{
			"alex": {
				ID:       "1",
				Username: "alex",
				Password: "password123",
			},
		},
	}
}
