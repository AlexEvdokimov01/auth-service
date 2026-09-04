package transportgrpc

import (
	"github.com/AlexEvdokimov01/auth-service/internal/service"
	
	authpb "github.com/AlexEvdokimov01/auth-service/protos/gen/go/auth"
)

type AuthGrpcServer struct {
	authpb.UnimplementedAuthServer

	userService *service.UserService
}

func NewAuthServer(userService *service.UserService) *AuthGrpcServer {
	return &AuthGrpcServer{
		userService: userService,
	}
}

