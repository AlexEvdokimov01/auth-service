package transporthttp

import (
	"errors"
	"net/http"

	coreerrors "github.com/AlexEvdokimov01/auth-service/internal/errors"
)

func errResponse(w http.ResponseWriter, err error) {
	var (
		statusCode int
		msg        string
	)
	switch {
	case errors.Is(err, coreerrors.ErrEmptyUsername):
		statusCode = http.StatusBadRequest
		msg = "empty username"

	case errors.Is(err, coreerrors.ErrInvalidUsername):
		statusCode = http.StatusBadRequest
		msg = "invalid username"

	case errors.Is(err, coreerrors.ErrEmptyPassword):
		statusCode = http.StatusBadRequest
		msg = "empty password"

	case errors.Is(err, coreerrors.ErrUsernameAlreadyExists):
		statusCode = http.StatusConflict
		msg = "username already exists"

	default:
		statusCode = http.StatusInternalServerError
		msg = "internal server error"
	}

	http.Error(w, msg, statusCode)
}
