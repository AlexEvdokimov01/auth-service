package core_http_server

import (
	"context"
	"fmt"
	"log"
	"net/http"
)

type HTTPServer struct {
	mux    *http.ServeMux
	config Config
}

func NewHTTPServer(config Config) *HTTPServer {
	return &HTTPServer{
		mux:    http.NewServeMux(),
		config: config,
	}
}

func (s *HTTPServer) Run(ctx context.Context) error {
	server := &http.Server{
		Addr:    s.config.Addr,
		Handler: s.mux,
	}

	ch := make(chan error, 1)

	log.Printf("HTTP server started on %s", s.config.Addr)
	go func() {
		defer close(ch)

		err := server.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			ch <- err
		}
	}()

	select {
	case err := <-ch:
		if err != nil {
			return fmt.Errorf("listen and serve HTTP: %w", err)
		}
	case <-ctx.Done():
		log.Default().Println("Shutting down HTTP server...")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			s.config.ShutdownTimeout,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()

			return fmt.Errorf("shutdown HTTP server: %w", err)
		}

		log.Default().Println("HTTP server shutdown complete")
	}

	return nil
}

func (s *HTTPServer) RegisterRoutes(
	loginHandler http.HandlerFunc,
	verifyHandler http.HandlerFunc,
) {
	s.mux.HandleFunc("/login", loginHandler)
	s.mux.HandleFunc("/verify", verifyHandler)
}
