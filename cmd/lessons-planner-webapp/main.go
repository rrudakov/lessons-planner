// Package main has the main entry point for the web application.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rrudakov/lessons-planner/internal/config"
	"github.com/rrudakov/lessons-planner/internal/postgres"
	"github.com/rrudakov/lessons-planner/internal/requestid"
	"github.com/rrudakov/lessons-planner/internal/space"
	"github.com/rrudakov/lessons-planner/internal/student"
	"github.com/rrudakov/lessons-planner/internal/web"
)

const (
	serverShutdownTimeout = 5 * time.Second
	dbPingTimeout         = 5 * time.Second
)

func shutdownServer(server *http.Server, serverErrCh <-chan error, logger *slog.Logger) error {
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

	logger.InfoContext(shutdownCtx, "Server shutdown gracefully")
	return nil
}

func newLogger(conf config.Config, w io.Writer) (*slog.Logger, error) {
	opts := &slog.HandlerOptions{
		Level: conf.LogLevel,
	}

	var logHandler slog.Handler
	switch conf.LogFormat {
	case config.LogFormatJSON:
		logHandler = slog.NewJSONHandler(w, opts)
	case config.LogFormatText:
		logHandler = slog.NewTextHandler(w, opts)
	default:
		return nil, fmt.Errorf("unknown log format %v", conf.LogFormat)
	}

	wrappedHandler := requestid.NewLogHandler(logHandler)

	return slog.New(wrappedHandler), nil
}

func pingPool(ctx context.Context, pool *pgxpool.Pool) error {
	ctx, cancel := context.WithTimeout(ctx, dbPingTimeout)
	defer cancel()
	return pool.Ping(ctx)
}

func run(ctx context.Context, conf config.Config, w io.Writer) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger, err := newLogger(conf, w)
	if err != nil {
		return fmt.Errorf("create logger: %w", err)
	}

	slog.SetDefault(logger)

	dbPool, err := pgxpool.New(ctx, conf.DatabaseURL)
	if err != nil {
		return fmt.Errorf("create db pool: %w", err)
	}
	defer dbPool.Close()

	if err := pingPool(ctx, dbPool); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}

	logger.InfoContext(ctx, "Database connection pool is initialized")

	serverErrCh := make(chan error)

	spacesRepo := postgres.NewSpaceRepository(dbPool)
	spaceService := space.NewService(spacesRepo)

	studentsRepo := postgres.NewStudentRepository(dbPool)
	studentService := student.NewService(studentsRepo)

	handler := web.NewHandler(
		logger,
		dbPool,
		studentService,
		spaceService,
	)

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", conf.Port),
		Handler:           handler,
		ReadHeaderTimeout: conf.ReadHeaderTimeout,
		ReadTimeout:       conf.ReadTimeout,
		WriteTimeout:      conf.WriteTimeout,
		IdleTimeout:       conf.IdleTimeout,
	}

	go func() {
		serverErrCh <- server.ListenAndServe()
	}()

	logger.InfoContext(
		ctx,
		"Server is started",
		"listenAddress", server.Addr,
		"logLevel", conf.LogLevel,
		"logFormat", conf.LogFormat,
	)
	select {
	case err := <-serverErrCh:
		return fmt.Errorf("listen: %w", err)
	case <-ctx.Done():
		stop()
		return shutdownServer(server, serverErrCh, logger)
	}
}

func main() {
	ctx := context.Background()
	conf, err := config.Load(os.LookupEnv)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	if err := run(ctx, conf, os.Stdout); err != nil {
		log.Fatal(err)
	}
}
