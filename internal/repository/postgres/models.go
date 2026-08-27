package postgresrepo

import "time"

type UserModel struct {
	ID           int64
	Username     string
	PasswordHash string
}

type SessionModel struct {
	ID        int64
	UserID    int64
	TokenHash string
	ExpiresAt time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}
