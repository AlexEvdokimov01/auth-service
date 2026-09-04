package postgresrepo

import postgrespool "github.com/AlexEvdokimov01/auth-service/internal/infrastructure/postgres/conn"

type UsersRepository struct {
	pool postgrespool.Pool
}

func NewUsersRepository(
	pool postgrespool.Pool,
) *UsersRepository {
	return &UsersRepository{
		pool: pool,
	}
}

type SessionsRepository struct {
	pool postgrespool.Pool
}

func NewSessionsRepository(
	pool postgrespool.Pool,
) *SessionsRepository {
	return &SessionsRepository{
		pool: pool,
	}
}
