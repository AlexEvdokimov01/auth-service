package httpserver

import (
	"context"
	"fmt"
	"log"
	"net/http"
)

type HTTPServer struct {
	server *http.Server
	mux    *http.ServeMux
	config Config
}

func NewHTTPServer(config Config) *HTTPServer {
	mux := http.NewServeMux()

	return &HTTPServer{
		server: &http.Server{
			Addr:    config.Addr,
			Handler: mux,
		},
		mux:    mux,
		config: config,
	}
}

func (s *HTTPServer) Run(ctx context.Context) error {
	log.Printf("HTTP server started on %s", s.config.Addr)
	err := s.server.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("listen and serve HTTP: %w", err)
	}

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
