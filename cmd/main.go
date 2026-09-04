package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/AlexEvdokimov01/auth-service/config"
	"github.com/AlexEvdokimov01/auth-service/internal/infrastructure/postgres/conn"
	"github.com/AlexEvdokimov01/auth-service/internal/logger"
	"github.com/AlexEvdokimov01/auth-service/internal/repository/postgres"
	"github.com/AlexEvdokimov01/auth-service/internal/server/grpc"
	"github.com/AlexEvdokimov01/auth-service/internal/server/http"
	"github.com/AlexEvdokimov01/auth-service/internal/service"
	"github.com/AlexEvdokimov01/auth-service/internal/transport/grpc"
	"github.com/AlexEvdokimov01/auth-service/internal/transport/http"
	"go.uber.org/zap"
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

	logger, err := logger.NewLogger(logger.NewConfigMust())
	if err != nil {
		fmt.Println("failed to init application logger:", err)
		os.Exit(1)
	}
	defer logger.Close()

	userRepository := postgresrepo.NewUsersRepository(pool)
	sessionRepository := postgresrepo.NewSessionsRepository(pool)

	userService := service.NewUserService(
		logger,
		userRepository,
		sessionRepository,
		cfg.JWTSecret,
	)

	userHandler := transporthttp.NewUserHTTPHandler(userService)

	httpConfig := httpserver.NewConfigMust()
	httpServer := httpserver.NewHTTPServer(
		httpConfig,
		logger,
	)

	httpServer.RegisterRoutes(
		userHandler.Login,
		userHandler.Verify,
		userHandler.Register,
	)

	grpcConfig := grpcserver.NewConfigMust()
	grpcServer := grpcserver.NewServer(logger)

	authServer := transportgrpc.NewAuthServer(userService)
	grpcServer.RegisterAuthServer(authServer)

	go func() {
		logger.Info("start HTTP server", zap.String("addr", httpConfig.Addr))

		if err := httpServer.Run(ctx); err != nil {
			logger.Error("HTTP server error:", zap.Error(err))
		}
	}()

	go func() {
		logger.Info("start gRPC server", zap.String("addr", grpcConfig.Addr))

		if err := grpcserver.Run(grpcServer, grpcConfig.Addr); err != nil {
			logger.Error("gRPC server run error:", zap.Error(err))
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
