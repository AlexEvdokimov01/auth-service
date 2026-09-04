package transportgrpc

import (
	"errors"

	cerrors "github.com/AlexEvdokimov01/auth-service/internal/errors"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func toGRPCError(err error) error {
	switch {
	case errors.Is(err, cerrors.ErrEmptyUsername),
		errors.Is(err, cerrors.ErrInvalidUsername),
		errors.Is(err, cerrors.ErrEmptyPassword):
		return status.Error(codes.InvalidArgument, err.Error())

	case errors.Is(err, cerrors.ErrUsernameAlreadyExists):
		return status.Error(codes.AlreadyExists, err.Error())

	case errors.Is(err, cerrors.ErrUserNotFound):
		return status.Error(codes.NotFound, err.Error())

	case errors.Is(err, cerrors.ErrInvalidCredentials):
		return status.Error(codes.Unauthenticated, err.Error())

	default:
		return status.Error(codes.Internal, "internal server error")
	}
}
