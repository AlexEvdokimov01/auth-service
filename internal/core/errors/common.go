package core_errors

import "errors"

var (
	ErrUserNotFound = errors.New("user not found")
	ErrEmptyUsername = errors.New("username must be not empty")
	ErrEmptyPassword = errors.New("password must be not empty")
	ErrInvalidCredentials = errors.New("invalid username or password")
)
