// Package web contains HTTP handlers and their dependencies.
package web

import (
	"log/slog"
	"net/http"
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
func NewHandler(
	logger *slog.Logger,
	pinger Pinger,
	students StudentService,
	spaces SpaceService,
) http.Handler {
	e := &env{
		logger:   logger,
		dbPinger: pinger,
		spaces:   spaces,
		students: students,
	}

	return e.handler()
}
