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
	var handler http.Handler
	handler = e.withCSRFProtection(mux)
	handler = e.recoverPanic(handler)
	handler = e.withLogging(handler)
	handler = withRequestID(handler)
	return handler
}

// NewHandler returns an HTTP handler that holds all the app routes.
func NewHandler(logger *slog.Logger, dbPool *pgxpool.Pool, students StudentService) http.Handler {
	queries := db.New(dbPool)
	e := &env{
		logger:   logger,
		dbPinger: dbPool,
		spaces:   queries,
		students: students,
	}

	return e.handler()
}
