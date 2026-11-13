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

func newInternalServerError(err error, msg string) *appError {
	return &appError{
		err:     err,
		message: msg,
		code:    http.StatusInternalServerError,
	}
}

func newBadRequestError(err error, msg string) *appError {
	return &appError{
		err:     err,
		message: msg,
		code:    http.StatusBadRequest,
	}
}

func (e *appError) Error() string {
	if e.err != nil {
		return fmt.Sprintf("app: %s", e.err.Error())
	}
	return fmt.Sprintf("app: error code %d", e.code)
}

func (e *appError) Unwrap() error {
	return e.err
}

type appHandler func(http.ResponseWriter, *http.Request) error

func (e *env) adaptHandler(h appHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := h(w, r)
		if appErr, ok := errors.AsType[*appError](err); ok {
			var logLevel slog.Level
			if appErr.code >= 500 {
				logLevel = slog.LevelError
			} else {
				logLevel = slog.LevelWarn
			}
			e.logger.LogAttrs(
				r.Context(),
				logLevel,
				appErr.message,
				slog.String("error", appErr.Error()),
			)
			http.Error(w, http.StatusText(appErr.code), appErr.code)
			return
		}
		if err != nil {
			e.logger.LogAttrs(
				r.Context(),
				slog.LevelError,
				"Unexpected app handler error",
				slog.String("error", err.Error()),
			)
			code := http.StatusInternalServerError
			http.Error(w, http.StatusText(code), code)
			return
		}
	}
}
