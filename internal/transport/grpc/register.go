package transportgrpc

import (
	"context"

	authpb "github.com/AlexEvdokimov01/auth-service/protos/gen/go/auth"
)

func (s *AuthGrpcServer) Register(
	ctx context.Context,
	req *authpb.RegisterRequest,
) (*authpb.RegisterResponse, error) {
	user, err := s.userService.RegisterUser(
		ctx,
		req.GetUsername(),
		req.GetPassword(),
	)
	if err != nil {
		return nil, toGRPCError(err)
	}

	return &authpb.RegisterResponse{
		UserId:   int64(user.ID),
		Username: user.Username,
	}, nil
}
