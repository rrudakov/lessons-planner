package web

import (
	"context"
	"crypto/rand"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/rrudakov/lessons-planner/internal/currentspace"
	"github.com/rrudakov/lessons-planner/internal/db"
	"github.com/rrudakov/lessons-planner/internal/requestid"
)

func (e *env) recoverPanic(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				e.logger.ErrorContext(
					r.Context(),
					"Server panic",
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

		newCtx := requestid.NewContext(r.Context(), requestID)
		w.Header().Set(xRequestIDHeader, requestID)
		h.ServeHTTP(w, r.WithContext(newCtx))
	})
}

type responseRecorder struct {
	http.ResponseWriter
	storedStatus   int
	wroteHeader    bool
	storedBodySize int
}

func (rr *responseRecorder) WriteHeader(statusCode int) {
	if !rr.wroteHeader {
		rr.storedStatus = statusCode
		rr.wroteHeader = true
	}
	rr.ResponseWriter.WriteHeader(statusCode)
}

func (rr *responseRecorder) Write(p []byte) (int, error) {
	size, err := rr.ResponseWriter.Write(p)
	rr.storedBodySize += size
	// A Write before WriteHeader sends an implicit 200; later
	// WriteHeader calls are ignored.
	if !rr.wroteHeader {
		rr.storedStatus = http.StatusOK
		rr.wroteHeader = true
	}
	return size, err
}

// Unwrap returns the original [http.ResponseWriter] so
// [http.ResponseController] can use it.
func (rr *responseRecorder) Unwrap() http.ResponseWriter {
	return rr.ResponseWriter
}

func newResponseRecorder(w http.ResponseWriter) *responseRecorder {
	return &responseRecorder{
		ResponseWriter: w,
		storedStatus:   http.StatusOK,
	}
}

func (e *env) withLogging(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rr := newResponseRecorder(w)
		before := time.Now()
		h.ServeHTTP(rr, r)
		elapsed := time.Since(before)

		var logLevel slog.Level
		if rr.storedStatus < http.StatusInternalServerError {
			logLevel = slog.LevelInfo
		} else {
			logLevel = slog.LevelError
		}

		e.logger.LogAttrs(
			r.Context(),
			logLevel,
			"HTTP request",
			slog.String("requestPattern", r.Pattern),
			slog.String("requestPath", r.URL.Path),
			slog.String("requestMethod", r.Method),
			slog.Int("statusCode", rr.storedStatus),
			slog.Int64("requestBodySize", r.ContentLength),
			slog.Int("responseBodySize", rr.storedBodySize),
			slog.Duration("responseDuration", elapsed),
		)
	})
}

func (e *env) withCSRFProtection(h http.Handler) http.Handler {
	csrf := http.NewCrossOriginProtection()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		if err := csrf.Check(r); err != nil {
			e.logger.WarnContext(ctx, "Cross-origin request rejected", "error", err)
			e.renderError(ctx, w, http.StatusForbidden)
			return
		}
		h.ServeHTTP(w, r)
	})
}

type spacesStore interface {
	GetOldestSpace(ctx context.Context) (db.Space, error)
}

func (e *env) withCurrentSpace(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		currentSpace, err := e.spaces.GetOldestSpace(r.Context())
		if errors.Is(err, pgx.ErrNoRows) {
			e.logger.ErrorContext(
				r.Context(),
				"No space found, did you seed the database?",
				"error", err,
			)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		if err != nil {
			e.logger.ErrorContext(
				r.Context(),
				"Unable to perform database query to fetch current space",
				"error", err,
			)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		newCtx := currentspace.NewContext(r.Context(), currentSpace.ID)
		h.ServeHTTP(w, r.WithContext(newCtx))
	})
}

func mustFetchCurrentSpaceID(ctx context.Context) int64 {
	spaceID, ok := currentspace.FromContext(ctx)
	if !ok {
		panic("no current spaceID in the request context")
	}
	return spaceID
}
