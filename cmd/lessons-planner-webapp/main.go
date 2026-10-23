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

	"github.com/rrudakov/lessons-planner/internal/config"
)

const serverShutdownTimeout = 5 * time.Second

func shutdownServer(server *http.Server, serverErrCh <-chan error) error {
	shutdownCtx, cancel := context.WithTimeout(context.Background(), serverShutdownTimeout)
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

func run(ctx context.Context, conf config.Config) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErrCh := make(chan error)

	mux := http.NewServeMux()
	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", conf.Port),
		Handler:           mux,
		ReadHeaderTimeout: conf.ReadHeaderTimeout,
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
	conf, err := config.Load(os.LookupEnv)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	if err := run(ctx, conf); err != nil {
		log.Fatal(err)
	}

	log.Println("Server shutdown gracefully")
}
