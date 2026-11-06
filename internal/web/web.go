// Package web contains HTTP handlers and their dependencies.
package web

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rrudakov/lessons-planner/internal/db"
)

type env struct {
	logger  *slog.Logger
	dbPool  *pgxpool.Pool
	queries *db.Queries
}

func (e *env) getHealth(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

// NewHandler returns an HTTP handler that holds all the app routes.
func NewHandler(logger *slog.Logger, dbPool *pgxpool.Pool) http.Handler {
	queries := db.New(dbPool)
	e := &env{
		logger:  logger,
		dbPool:  dbPool,
		queries: queries,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", e.getHealth)

	return withRequestID(e.withLogging(e.recoverPanic(mux)))
}
