package web

import (
	"context"
	"crypto/rand"
	"net/http"
	"regexp"
	"runtime/debug"
)

func (e *env) recoverPanic(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				e.logger.Error("Server panic",
					"panic", v,
					"requestMethod", r.Method,
					"requestPath", r.URL.Path,
					"stackTrace", string(debug.Stack()),
				)
				statusCode := http.StatusInternalServerError
				http.Error(w, http.StatusText(statusCode), statusCode)
			}
		}()
		h.ServeHTTP(w, r)
	})
}

type requestIDKey struct{}

const (
	xRequestIDHeader    = "X-Request-ID"
	xRequestIDLengthCap = 128
)

var xRequestIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

func isValidXRequestID(v string) bool {
	if len(v) > xRequestIDLengthCap || len(v) == 0 {
		return false
	}
	return xRequestIDPattern.MatchString(v)
}

func withRequestID(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var requestID string
		if reqIDHeader := r.Header.Get(xRequestIDHeader); isValidXRequestID(reqIDHeader) {
			requestID = reqIDHeader
		} else {
			requestID = rand.Text()
		}

		newCtx := context.WithValue(r.Context(), requestIDKey{}, requestID)
		w.Header().Set(xRequestIDHeader, requestID)
		h.ServeHTTP(w, r.WithContext(newCtx))
	})
}

func requestIDFromContext(ctx context.Context) (string, bool) {
	requestID, ok := ctx.Value(requestIDKey{}).(string)
	return requestID, ok
}
