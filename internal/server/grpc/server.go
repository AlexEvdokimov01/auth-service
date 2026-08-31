package grpcserver

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/AlexEvdokimov01/auth-service/internal/logger"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	"go.uber.org/zap"
	"google.golang.org/grpc"

	authpb "github.com/AlexEvdokimov01/auth-service/protos/gen/go/auth"
)

type Server struct {
	grpcServer *grpc.Server
	log        *logger.Logger
}

func NewServer(appLogger *logger.Logger) *Server {
	return &Server{
		grpcServer: grpc.NewServer(
			grpc.ChainUnaryInterceptor(
				UnaryLoggingInterceptor(appLogger),
				recovery.UnaryServerInterceptor(),
			),
		),
		log: appLogger,
	}

}

func UnaryLoggingInterceptor(log *logger.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {

		start := time.Now()

		log.Info("gRPC request started",
			zap.String("method", info.FullMethod),
		)

		resp, err := handler(ctx, req)

		log.Info("gRPC request finished",
			zap.String("method", info.FullMethod),
			zap.Duration("duration", time.Since(start)),
			zap.Error(err),
		)

		return resp, err
	}
}

func (s *Server) RegisterAuthServer(authServer authpb.AuthServer) {
	authpb.RegisterAuthServer(s.grpcServer, authServer)
}

func Run(s *Server, addr string) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}

	s.log.Info("gRPC server listening on", zap.String("addr", addr))

	return s.grpcServer.Serve(listener)
}

func GracefulStop(s *Server, timeout time.Duration) {
	done := make(chan struct{})

	go func() {
		s.grpcServer.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		s.log.Info("gRPC server shutdown complete")

	case <-time.After(timeout):
		s.log.Info("gRPC graceful shutdown timeout exceeded")
		s.grpcServer.Stop()
	}
}
