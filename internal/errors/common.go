package coreerrors

import "errors"

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrEmptyUsername      = errors.New("username must be not empty")
	ErrEmptyPassword      = errors.New("password must be not empty")
	ErrInvalidUsername    = errors.New("invalid username, must be no longer then 64 characters")
	ErrInvalidCredentials = errors.New("invalid username or password")

	ErrUsernameAlreadyExists = errors.New("username already exists")

	ErrSessionNotFound = errors.New("session not found")
)
