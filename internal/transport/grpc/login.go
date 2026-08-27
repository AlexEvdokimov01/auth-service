package transportgrpc

import (
	"context"

	authpb "github.com/AlexEvdokimov01/auth-service/protos/gen/go/auth"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *AuthGrpcServer) Login(
	ctx context.Context,
	req *authpb.LoginRequest,
) (*authpb.LoginResponse, error) {
	valid, err := s.userService.ValidateCredentials(
		ctx,
		req.GetUsername(),
		req.GetPassword(),
	)
	if err != nil {
		return nil, toGRPCError(err)
	}
	if !valid {
		return nil, status.Error(
			codes.Unauthenticated,
			"invalid credentials",
		)
	}

	token, err := s.userService.GenerateToken(
		ctx,
		req.GetUsername(),
	)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &authpb.LoginResponse{
		Token: token,
	}, nil

}
