package web

import (
	"context"
	"net/http"
	"time"
)

const pingTimeout = 1 * time.Second

type pinger interface {
	Ping(ctx context.Context) error
}

func (e *env) getHealth(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func (e *env) getReady(w http.ResponseWriter, r *http.Request) error {
	ctx, cancel := context.WithTimeout(r.Context(), pingTimeout)
	defer cancel()
	err := e.dbPinger.Ping(ctx)
	if err != nil {
		return &appError{
			err:     err,
			message: "Database unavailable",
			code:    http.StatusServiceUnavailable,
		}
	}
	w.WriteHeader(http.StatusOK)
	return nil
}
