package grpcserver

import (
	"fmt"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"
)

func Run(server *grpc.Server, addr string) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", addr, err)
	}

	log.Printf("gRPC server listening on %s", addr)

	return server.Serve(listener)
}

func GracefulStop(server *grpc.Server, timeout time.Duration) {
	done := make(chan struct{})

	go func() {
		server.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		log.Println("gRPC server shutdown complete")

	case <-time.After(timeout):
		log.Println("gRPC graceful shutdown timeout exceeded")
		server.Stop()
	}
}