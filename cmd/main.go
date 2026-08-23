package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/AlexEvdokimov01/auth-service/config"
	repository "github.com/AlexEvdokimov01/auth-service/internal/repository"
	httpserver "github.com/AlexEvdokimov01/auth-service/internal/server"
	service "github.com/AlexEvdokimov01/auth-service/internal/service"
	transport "github.com/AlexEvdokimov01/auth-service/internal/transport"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	cfg := config.NewConfigMust()
	log.Printf("Config initialized")

	userRepository := repository.NewInMemoryStore()

	userService := service.NewUserService(
		userRepository,
		cfg.JWTSecret,
	)

	userHandler := transport.NewUserHTTPHandler(userService)

	httpConfig := httpserver.NewConfigMust()
	httpServer := httpserver.NewHTTPServer(httpConfig)
	httpServer.RegisterRoutes(
		userHandler.Login,
		userHandler.Verify,
	)

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- httpServer.Run(ctx)
	}()

	select {
	case err := <-serverErr:
		if err != nil {
			log.Fatalf("HTTP server error: %v", err)
		}
	case <-ctx.Done():
		log.Println("Shutting down HTTP server...")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			httpConfig.ShutdownTimeout,
		)
		defer cancel()

		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			log.Fatalf("HTTP server shutdown error: %v", err)
		}

		log.Println("HTTP server shutdown complete")
	}
}
