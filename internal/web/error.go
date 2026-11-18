package web

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
)

type appError struct {
	err     error
	message string
	code    int
}

func newServerError(err error, msg string) error {
	return &appError{
		err:     err,
		message: msg,
		code:    http.StatusInternalServerError,
	}
}

func newClientError(err error, code int, msg string) error {
	return &appError{
		err:     err,
		message: msg,
		code:    code,
	}
}

func (e *appError) Error() string {
	if e.err != nil {
		return fmt.Sprintf("%s: %s", e.message, e.err)
	}
	return e.message
}

func (e *appError) Unwrap() error {
	return e.err
}

type appHandler func(http.ResponseWriter, *http.Request) error

func (e *env) adaptHandler(h appHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		err := h(w, r)
		if appErr, ok := errors.AsType[*appError](err); ok {
			var logLevel slog.Level
			if appErr.code >= 500 {
				logLevel = slog.LevelError
			} else {
				logLevel = slog.LevelWarn
			}
			e.logger.LogAttrs(ctx, logLevel, appErr.message, slog.Any("error", appErr.err))
			e.renderError(ctx, w, appErr.code)
		} else if err != nil {
			e.logger.LogAttrs(ctx, slog.LevelError, "Unexpected app handler error", slog.Any("error", err))
			e.renderError(ctx, w, http.StatusInternalServerError)
		}
	}
}
