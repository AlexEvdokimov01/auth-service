package domain

import "time"

type Session struct {
	ID        int64
	UserID    int64
	TokenHash string
	ExpiresAt time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewSession(
	id int64,
	userID int64,
	tokenHash string,
	expiresAt time.Time,
	createdAt time.Time,
	updatedAt time.Time,
) Session {
	return Session{
		ID:        id,
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
		CreatedAt: createdAt,
		UpdatedAt: updatedAt,
	}
}
