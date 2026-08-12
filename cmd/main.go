package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/AlexEvdokimov01/auth-service/internal/core/config"
	core_http_server "github.com/AlexEvdokimov01/auth-service/internal/core/transport/http/server"
	user_service "github.com/AlexEvdokimov01/auth-service/internal/feature/user/service"
	user_store "github.com/AlexEvdokimov01/auth-service/internal/feature/user/store"
	user_transport_http "github.com/AlexEvdokimov01/auth-service/internal/feature/user/transport"
	"github.com/joho/godotenv"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT, syscall.SIGTERM,
	)
	defer cancel()

	err := godotenv.Load()
	if err != nil {
		log.Fatal(err)
	}

	cfg := config.NewConfigMust()
	log.Printf("Config initialized")

	userRepository := user_store.NewInMemoryStore()

	userService := user_service.NewUserService(
		userRepository,
		cfg.JWTSecret,
	)

	userHandler := user_transport_http.NewUserHTTPHandler(userService)

	httpConfig := core_http_server.NewConfigMust()
	httpServer := core_http_server.NewHTTPServer(httpConfig)
	httpServer.RegisterRoutes(
		userHandler.Login,
		userHandler.Verify,
	)

	httpServer.Run(ctx)
}
