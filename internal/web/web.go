// Package web contains HTTP handlers and their dependencies.
package web

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rrudakov/lessons-planner/internal/currentspace"
	"github.com/rrudakov/lessons-planner/internal/db"
)

const pingTimeout = 1 * time.Second

type env struct {
	logger   *slog.Logger
	dbPool   *pgxpool.Pool
	queries  *db.Queries
	dbPinger pinger
	spaces   currentSpaceFetcher
	students studentsFetcher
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

type studentsFetcher interface {
	ListStudents(ctx context.Context, spaceID int64) ([]db.Student, error)
}

func mustFetchCurrentSpaceID(ctx context.Context) int64 {
	spaceID, ok := currentspace.FromContext(ctx)
	if !ok {
		panic("no current spaceID in the request context")
	}
	return spaceID
}

func (e *env) getStudentsList(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	spaceID := mustFetchCurrentSpaceID(ctx)
	students, err := e.students.ListStudents(ctx, spaceID)
	if err != nil {
		e.logger.ErrorContext(ctx, "List students database error", "error", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	for _, student := range students {
		_, err = fmt.Fprintf(
			w, "#%d: First name: %s, Last name: %s\n",
			student.ID,
			student.FirstName,
			student.LastName,
		)
		if err != nil {
			e.logger.WarnContext(ctx, "Unable to write response", "error", err)
			break
		}
	}
}

func (e *env) spaceRoute(mux *http.ServeMux, pattern string, handler http.HandlerFunc) {
	mux.Handle(pattern, e.withCurrentSpace(handler))
}

func (e *env) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", e.getHealth)
	mux.HandleFunc("GET /readyz", e.getReady)

	e.spaceRoute(mux, "GET /students", e.getStudentsList)

	return withRequestID(e.withLogging(e.recoverPanic(mux)))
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
		students: queries,
	}

	return e.handler()
}
