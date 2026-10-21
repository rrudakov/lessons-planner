package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func shutdownServer(server *http.Server, serverErrCh <-chan error) error {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	shutdownErr := server.Shutdown(shutdownCtx)
	serveErr := <-serverErrCh
	if errors.Is(serveErr, http.ErrServerClosed) {
		serveErr = nil
	}

	if joinedErr := errors.Join(shutdownErr, serveErr); joinedErr != nil {
		return fmt.Errorf("shutdown: %w", joinedErr)
	}

	return nil
}

func run(ctx context.Context) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErrCh := make(chan error)

	mux := http.NewServeMux()
	server := &http.Server{
		Addr:              ":3005",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		serverErrCh <- server.ListenAndServe()
	}()

	log.Println("Server is started")
	select {
	case err := <-serverErrCh:
		return fmt.Errorf("listen: %w", err)
	case <-ctx.Done():
		stop()
		return shutdownServer(server, serverErrCh)
	}
}

func main() {
	ctx := context.Background()

	if err := run(ctx); err != nil {
		log.Fatal(err)
	}

	log.Println("Server shutdown gracefully")
}
