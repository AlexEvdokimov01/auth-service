package httpserver

import (
	"context"
	"fmt"
	"net/http"

	"github.com/AlexEvdokimov01/auth-service/internal/logger"
	"go.uber.org/zap"
)

type HTTPServer struct {
	server *http.Server
	mux    *http.ServeMux
	config Config
	log    *logger.Logger
}

func NewHTTPServer(
	config Config,
	logger *logger.Logger,
) *HTTPServer {
	mux := http.NewServeMux()

	return &HTTPServer{
		server: &http.Server{
			Addr:    config.Addr,
			Handler: mux,
		},
		mux:    mux,
		config: config,
		log: logger,
	}
}

func (s *HTTPServer) Run(ctx context.Context) error {
	err := s.server.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("listen and serve HTTP: %w", err)
	}

	s.log.Info("HTTP server listening on", zap.String("addr", s.config.Addr))

	return nil
}

func (s *HTTPServer) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}

func (s *HTTPServer) RegisterRoutes(
	loginHandler http.HandlerFunc,
	verifyHandler http.HandlerFunc,
	registerHandler http.HandlerFunc,
) {
	s.mux.HandleFunc("/login", loginHandler)
	s.mux.HandleFunc("/verify", verifyHandler)
	s.mux.HandleFunc("/register", registerHandler)
}
