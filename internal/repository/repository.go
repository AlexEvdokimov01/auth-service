package repository

import (
	"github.com/AlexEvdokimov01/auth-service/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type InMemoryStore struct {
	users map[string]domain.User
}

func NewInMemoryStore() *InMemoryStore {
	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte("password123"),
		bcrypt.DefaultCost,
	)
	if err != nil {
		panic(err)
	}
	return &InMemoryStore{
		users: map[string]domain.User{
			"alex": {
				ID:       "1",
				Username: "alex",
				Password: string(passwordHash),
			},
		},
	}
}
