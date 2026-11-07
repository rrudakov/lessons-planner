// Package web contains HTTP handlers and their dependencies.
package web

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rrudakov/lessons-planner/internal/db"
)

const pingTimeout = 1 * time.Second

type env struct {
	logger   *slog.Logger
	dbPool   *pgxpool.Pool
	queries  *db.Queries
	dbPinger pinger
	spaces   currentSpaceFetcher
}

type pinger interface {
	Ping(ctx context.Context) error
}

func (e *env) getHealth(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func (e *env) getReady(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), pingTimeout)
	defer cancel()
	err := e.dbPinger.Ping(ctx)
	if err != nil {
		e.logger.WarnContext(
			r.Context(),
			"Database unavailable",
			"error", err,
		)
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// NewHandler returns an HTTP handler that holds all the app routes.
func NewHandler(logger *slog.Logger, dbPool *pgxpool.Pool) http.Handler {
	queries := db.New(dbPool)
	e := &env{
		logger:   logger,
		dbPool:   dbPool,
		dbPinger: dbPool,
		queries:  queries,
		spaces:   queries,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", e.getHealth)
	mux.HandleFunc("GET /readyz", e.getReady)

	return withRequestID(e.withLogging(e.recoverPanic(mux)))
}
