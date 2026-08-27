package domain

type User struct {
	ID           int64
	Username     string
	PasswordHash string
}

func NewUser(
	id int64,
	username string,
	passwordHash string,
) User {
	return User{
		ID:           id,
		Username:     username,
		PasswordHash: passwordHash,
	}
}
