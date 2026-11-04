// Package web contains HTTP handlers and their dependencies.
package web

import (
	"log/slog"
	"net/http"
)

type env struct {
	logger *slog.Logger
}

func (e *env) getHealth(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

// NewHandler returns an HTTP handler that holds all the app routes.
func NewHandler(logger *slog.Logger) http.Handler {
	e := &env{logger: logger}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", e.getHealth)

	return withRequestID(e.withLogging(e.recoverPanic(mux)))
}
