package main

import (
	"context"
	"fmt"
	"log"
	"os/signal"
	"syscall"

	"github.com/AlexEvdokimov01/auth-service/config"
	"github.com/AlexEvdokimov01/auth-service/internal/infrastructure/postgres/conn"
	"github.com/AlexEvdokimov01/auth-service/internal/repository/postgres"
	"github.com/AlexEvdokimov01/auth-service/internal/server/grpc"
	"github.com/AlexEvdokimov01/auth-service/internal/server/http"
	"github.com/AlexEvdokimov01/auth-service/internal/service"
	"github.com/AlexEvdokimov01/auth-service/internal/transport/grpc"
	"github.com/AlexEvdokimov01/auth-service/internal/transport/http"
	"google.golang.org/grpc"

	authpb "github.com/AlexEvdokimov01/auth-service/protos/gen/go/auth"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	cfg := config.NewConfigMust()
	log.Printf("Config initialized")

	pool, err := postgrespool.NewConnectionPool(
		ctx,
		postgrespool.NewConfigMust(),
	)
	if err != nil {
		err = fmt.Errorf("failed to init postgres connection pool")
		panic(err)
	}
	userRepository := postgresrepo.NewUsersRepository(pool)
	sessionRepository := postgresrepo.NewSessionsRepository(pool)

	userService := service.NewUserService(
		userRepository,
		sessionRepository,
		cfg.JWTSecret,
	)

	userHandler := transporthttp.NewUserHTTPHandler(userService)

	httpConfig := httpserver.NewConfigMust()
	httpServer := httpserver.NewHTTPServer(httpConfig)

	httpServer.RegisterRoutes(
		userHandler.Login,
		userHandler.Verify,
		userHandler.Register,
	)

	grpcConfig := grpcserver.NewConfigMust()
	grpcServer := grpc.NewServer()

	authServer := transportgrpc.NewAuthServer(userService)
	authpb.RegisterAuthServer(grpcServer, authServer)

	go func() {
		if err := httpServer.Run(ctx); err != nil {
        log.Printf("HTTP server error: %v", err)
    }
	}()

	go func() {
		if err := grpcserver.Run(grpcServer, grpcConfig.Addr); err != nil {
			log.Fatalf("gRPC server run error: %v", err)
		}
	}()

	<-ctx.Done()

	log.Println("Shutting down servers...")

	shutdownCtx, cancelShutdown := context.WithTimeout(
		context.Background(),
		httpConfig.ShutdownTimeout,
	)
	defer cancelShutdown()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	}

	grpcserver.GracefulStop(
		grpcServer,
		grpcConfig.ShutdownTimeout,
	)

	log.Println("Servers shutdown complete")
}
