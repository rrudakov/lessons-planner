package web

import (
	"net/http"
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
