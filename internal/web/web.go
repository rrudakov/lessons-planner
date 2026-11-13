// Package web contains HTTP handlers and their dependencies.
package web

import (
	"log/slog"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rrudakov/lessons-planner/internal/db"
)

func (e *env) handler() http.Handler {
	mux := http.NewServeMux()
	e.addRoutes(mux)
	return withRequestID(e.withLogging(e.recoverPanic(mux)))
}

// NewHandler returns an HTTP handler that holds all the app routes.
func NewHandler(logger *slog.Logger, dbPool *pgxpool.Pool) http.Handler {
	queries := db.New(dbPool)
	e := &env{
		logger:   logger,
		dbPinger: dbPool,
		spaces:   queries,
		students: queries,
	}

	return e.handler()
}
