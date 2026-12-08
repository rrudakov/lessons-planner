package web

import (
	"context"
	"net/http"
	"time"
)

const pingTimeout = 1 * time.Second

// Pinger defines functions to check the server readiness.
type Pinger interface {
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
