package web

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/rrudakov/lessons-planner/internal/currentspace"
	"github.com/rrudakov/lessons-planner/internal/db"
	"github.com/rrudakov/lessons-planner/internal/requestid"
)

const (
	panicMessage          = "This is a disaster!!!"
	requestPath           = "/"
	requestIDStub         = "dummy-request-id"
	httpRequestLogMessage = "HTTP request"
	requestPattern        = "GET /users/{id}"
	currentSpaceIDStub    = 20
)

func newLogger(buf *bytes.Buffer) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}

	handler := slog.NewJSONHandler(buf, opts)
	return slog.New(requestid.NewLogHandler(handler))
}

func TestRecoverPanic(t *testing.T) {
	testCases := []struct {
		name        string
		handler     http.HandlerFunc
		wantStatus  int
		wantBody    string
		wantLogs    map[string]any
		wantLogKeys []string
	}{
		{
			name: "panic",
			handler: func(_ http.ResponseWriter, _ *http.Request) {
				panic(panicMessage)
			},
			wantStatus: http.StatusInternalServerError,
			wantBody:   http.StatusText(http.StatusInternalServerError),
			wantLogs: map[string]any{
				"panic":         panicMessage,
				"requestMethod": http.MethodGet,
				"requestPath":   requestPath,
			},
			wantLogKeys: []string{
				"panic",
				"requestMethod",
				"requestPath",
				"stackTrace",
			},
		},
		{
			name: "passthrough",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
				_, _ = fmt.Fprint(w, "Success!")
			},
			wantStatus: http.StatusOK,
			wantBody:   "Success!",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			logger := newLogger(buf)
			e := &env{logger: logger}
			wrapped := e.recoverPanic(tc.handler)
			req := httptest.NewRequest(http.MethodGet, requestPath, nil)
			w := httptest.NewRecorder()
			wrapped.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Errorf("got status %d, want %d", w.Code, tc.wantStatus)
			}

			if !strings.Contains(w.Body.String(), tc.wantBody) {
				t.Errorf("got body %q, want it to contain %q", w.Body.String(), tc.wantBody)
			}

			logMsg := buf.String()

			if len(tc.wantLogs) > 0 || len(tc.wantLogKeys) > 0 {
				got := decodeLogLine(t, logMsg)
				for key, wantLog := range tc.wantLogs {
					if got[key] != wantLog {
						t.Errorf("got log %s %v, want %v", key, got[key], wantLog)
					}
				}

				for _, key := range tc.wantLogKeys {
					if _, ok := got[key]; !ok {
						t.Errorf("got log %q, want it to contain key %s", logMsg, key)
					}
				}
			} else if logMsg != "" {
				t.Errorf("got log %s, want it to be empty", logMsg)
			}
		})
	}
}

func recoverValue(f func()) (rec any) {
	defer func() {
		rec = recover()
	}()
	f()
	return
}

func TestRecoverPanicAbortHandler(t *testing.T) {
	buf := &bytes.Buffer{}
	logger := newLogger(buf)
	e := &env{logger: logger}
	handler := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		panic(http.ErrAbortHandler)
	})
	wrapped := e.recoverPanic(handler)
	req := httptest.NewRequest(http.MethodGet, requestPath, nil)
	w := httptest.NewRecorder()
	recovered := recoverValue(func() {
		wrapped.ServeHTTP(w, req)
	})

	if recovered != http.ErrAbortHandler {
		t.Errorf("got recover %v, want %q", recovered, http.ErrAbortHandler)
	}

	logMsg := buf.String()
	if logMsg != "" {
		t.Errorf("got log %s, want none", logMsg)
	}
}

var generatedRequestIDPattern = regexp.MustCompile(`^[A-Z2-7]{26}$`)

func TestWithRequestID(t *testing.T) {
	testCases := []struct {
		name            string
		requestIDHeader string
		wantGenerated   bool
	}{
		{
			name:            "valid is kept",
			requestIDHeader: "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz1234567890-_",
			wantGenerated:   false,
		},
		{
			name:            "with spaces is replaced",
			requestIDHeader: "this has spaces",
			wantGenerated:   true,
		},
		{
			name:            "with newline is replaced",
			requestIDHeader: "has\nnewline",
			wantGenerated:   true,
		},
		{
			name:            "longer than 128 bytes is replaced",
			requestIDHeader: strings.Repeat("a", xRequestIDLengthCap+1),
			wantGenerated:   true,
		},
		{
			name:            "128 bytes is kept",
			requestIDHeader: strings.Repeat("a", xRequestIDLengthCap),
			wantGenerated:   false,
		},
		{
			name:            "missing is generated",
			requestIDHeader: "",
			wantGenerated:   true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var requestIDInternal string
			var requestIDInternalOk bool

			handler := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
				requestIDInternal, requestIDInternalOk = requestid.FromContext(r.Context())
			})
			req := httptest.NewRequest(http.MethodGet, requestPath, nil)
			if tc.requestIDHeader != "" {
				req.Header.Set("X-Request-ID", tc.requestIDHeader)
			}

			w := httptest.NewRecorder()
			wrapped := withRequestID(handler)
			wrapped.ServeHTTP(w, req)
			gotRequestID := w.Header().Get("X-Request-ID")

			if gotRequestID != requestIDInternal {
				t.Fatalf(
					"got header %q and internal %q, want them to be the same",
					gotRequestID,
					requestIDInternal,
				)
			}

			if !requestIDInternalOk {
				t.Errorf("got requestID internal ok %t, want true", requestIDInternalOk)
			}

			if tc.wantGenerated {
				if gotRequestID == tc.requestIDHeader {
					t.Errorf("got response header %q, want replaced", gotRequestID)
				}
				if requestIDInternal == tc.requestIDHeader {
					t.Errorf("got internal %q, want replaced", requestIDInternal)
				}
				if !generatedRequestIDPattern.MatchString(gotRequestID) {
					t.Errorf("got requestID %q, want 26 characters of uppercase base32", gotRequestID)
				}
				if !isValidXRequestID(gotRequestID) {
					t.Errorf("got requestID %q, want it to pass internal validation", gotRequestID)
				}
			} else {
				if gotRequestID != tc.requestIDHeader {
					t.Errorf("got response header %q, want %q", gotRequestID, tc.requestIDHeader)
				}
				if requestIDInternal != tc.requestIDHeader {
					t.Errorf("got internal %q, want %q", requestIDInternal, tc.requestIDHeader)
				}
			}
		})
	}
}

func TestRequestIDFromPlainContext(t *testing.T) {
	ctx := context.Background()

	requestID, ok := requestid.FromContext(ctx)

	if requestID != "" {
		t.Errorf("got requestID %q, want a zero value", requestID)
	}

	if ok {
		t.Errorf("got ok %t, want false", ok)
	}
}

func TestResponseRecorder(t *testing.T) {
	testCases := []struct {
		name            string
		write           func(rr *responseRecorder)
		wantStatus      int
		wantWroteHeader bool
		wantBody        []byte
	}{
		{
			name: "explicit write header",
			write: func(rr *responseRecorder) {
				rr.WriteHeader(http.StatusBadRequest)
			},
			wantStatus:      http.StatusBadRequest,
			wantWroteHeader: true,
		},
		{
			name: "multiple write header calls",
			write: func(rr *responseRecorder) {
				rr.WriteHeader(http.StatusBadRequest)
				rr.WriteHeader(http.StatusInternalServerError)
			},
			wantStatus:      http.StatusBadRequest,
			wantWroteHeader: true,
		},
		{
			name:            "write header never called",
			write:           func(_ *responseRecorder) {},
			wantStatus:      http.StatusOK,
			wantWroteHeader: false,
		},
		{
			name: "write body",
			write: func(rr *responseRecorder) {
				_, _ = rr.Write([]byte("hello"))
			},
			wantStatus:      http.StatusOK,
			wantWroteHeader: true,
			wantBody:        []byte("hello"),
		},
		{
			name: "write then write header keeps status 200",
			write: func(rr *responseRecorder) {
				_, _ = rr.Write([]byte("hello"))
				rr.WriteHeader(http.StatusBadRequest)
			},
			wantStatus:      http.StatusOK,
			wantWroteHeader: true,
			wantBody:        []byte("hello"),
		},
		{
			name: "multiple writes",
			write: func(rr *responseRecorder) {
				_, _ = rr.Write([]byte("hello"))
				_, _ = rr.Write([]byte("hello"))
			},
			wantStatus:      http.StatusOK,
			wantWroteHeader: true,
			wantBody:        []byte("hellohello"),
		},
		{
			name: "write after set header",
			write: func(rr *responseRecorder) {
				rr.WriteHeader(http.StatusBadRequest)
				_, _ = rr.Write([]byte("hello"))
			},
			wantStatus:      http.StatusBadRequest,
			wantWroteHeader: true,
			wantBody:        []byte("hello"),
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			rw := httptest.NewRecorder()
			rr := newResponseRecorder(rw)
			tc.write(rr)

			if rr.storedStatus != tc.wantStatus {
				t.Errorf("got stored status %d, want %d", rr.storedStatus, tc.wantStatus)
			}

			if rr.wroteHeader != tc.wantWroteHeader {
				t.Errorf("got wrote header %t, want %t", rr.wroteHeader, tc.wantWroteHeader)
			}

			if rr.storedBodySize != len(tc.wantBody) {
				t.Errorf("got response body size %d, want %d", rr.storedBodySize, len(tc.wantBody))
			}

			if rw.Code != tc.wantStatus {
				t.Errorf("got wrapped status %d, want %d", rw.Code, tc.wantStatus)
			}

			gotBody := rw.Body.Bytes()
			if !slices.Equal(gotBody, tc.wantBody) {
				t.Errorf("got body %q, want %q", gotBody, tc.wantBody)
			}
		})
	}
}

func TestResponseRecorderUnwrap(t *testing.T) {
	rw := httptest.NewRecorder()
	rr := newResponseRecorder(rw)
	got := rr.Unwrap()

	if got != rw {
		t.Errorf("got unwrapped recorder %+v, want %+v", got, rw)
	}
}

func TestWithLogging(t *testing.T) {
	testCases := []struct {
		name              string
		handler           http.HandlerFunc
		setRequestID      bool
		reqBody           string
		wantLevel         slog.Level
		wantStatusCode    int
		wantBodySize      int
		wantContentLength int
	}{
		{
			name: "successful response",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("hello"))
			},
			setRequestID:      true,
			reqBody:           "foo",
			wantLevel:         slog.LevelInfo,
			wantStatusCode:    http.StatusOK,
			wantBodySize:      5,
			wantContentLength: 3,
		},
		{
			name: "missing requestID",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
			},
			setRequestID:   false,
			wantLevel:      slog.LevelInfo,
			wantStatusCode: http.StatusBadRequest,
		},
		{
			name: "internal server error",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
			wantLevel:      slog.LevelError,
			wantStatusCode: http.StatusInternalServerError,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			logger := newLogger(buf)
			e := &env{logger: logger}
			wrapped := e.withLogging(tc.handler)

			req := httptest.NewRequest(
				http.MethodGet,
				requestPath,
				strings.NewReader(tc.reqBody),
			)
			if tc.setRequestID {
				req = req.WithContext(requestid.NewContext(req.Context(), requestIDStub))
			}
			w := httptest.NewRecorder()
			wrapped.ServeHTTP(w, req)

			gotMsg := buf.String()
			got := decodeLogLine(t, gotMsg)

			if got["level"] != tc.wantLevel.String() {
				t.Errorf("got level %v, want %v", got["level"], tc.wantLevel.String())
			}

			if tc.setRequestID {
				if got["requestID"] != requestIDStub {
					t.Errorf("got requestID %v, want %v", got["requestID"], requestIDStub)
				}
			} else if gotRequestID, ok := got["requestID"]; ok {
				t.Errorf("got requestID %q, want it to be missing", gotRequestID)
			}

			if got["requestMethod"] != http.MethodGet {
				t.Errorf("got request method %v, want %v", got["requestMethod"], http.MethodGet)
			}

			if got["requestPath"] != requestPath {
				t.Errorf("got request path %v, want %v", got["requestPath"], requestPath)
			}

			if got["statusCode"] != float64(tc.wantStatusCode) {
				t.Errorf("got status code %v, want %v", got["statusCode"], float64(tc.wantStatusCode))
			}

			if got["responseBodySize"] != float64(tc.wantBodySize) {
				t.Errorf("got body size %v, want %v", got["responseBodySize"], tc.wantBodySize)
			}

			if got["requestBodySize"] != float64(tc.wantContentLength) {
				t.Errorf("got request body size %v, want %v", got["requestBodySize"], tc.wantContentLength)
			}

			if responseDuration, ok := got["responseDuration"].(float64); !ok {
				t.Errorf("got log %q, want it to contain response duration", gotMsg)
			} else if responseDuration < 0 {
				t.Errorf("got response duration %v, want it to be not negative", responseDuration)
			}

			if got["msg"] != httpRequestLogMessage {
				t.Errorf("got msg %v, want %v", got["msg"], httpRequestLogMessage)
			}
		})
	}
}

func TestWithLoggingRequestPattern(t *testing.T) {
	testCases := []struct {
		name        string
		reqPath     string
		wantPattern string
		wantStatus  int
	}{
		{
			name:        "pattern matches",
			reqPath:     "/users/123",
			wantPattern: requestPattern,
			wantStatus:  http.StatusOK,
		},
		{
			name:        "pattern doesn't match",
			reqPath:     "/unknown",
			wantPattern: "",
			wantStatus:  http.StatusNotFound,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			logger := newLogger(buf)
			e := &env{logger: logger}
			mux := http.NewServeMux()
			handler := func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			}
			mux.HandleFunc(requestPattern, handler)
			wrapped := e.withLogging(mux)

			req := httptest.NewRequest(http.MethodGet, tc.reqPath, nil)
			w := httptest.NewRecorder()
			wrapped.ServeHTTP(w, req)

			gotLog := buf.String()
			got := decodeLogLine(t, gotLog)

			if got["requestPattern"] != tc.wantPattern {
				t.Errorf("got logged request pattern %v, want %q", got["requestPattern"], tc.wantPattern)
			}

			if got["statusCode"] != float64(tc.wantStatus) {
				t.Errorf("got http status %v, want %v", got["statusCode"], tc.wantStatus)
			}

			if got["requestPath"] != tc.reqPath {
				t.Errorf("got logged request path %v, want %q", got["requestPath"], tc.reqPath)
			}
		})
	}
}

func decodeLogLine(t *testing.T, logMsg string) map[string]any {
	t.Helper()

	gotLines := strings.Split(strings.Trim(logMsg, "\n"), "\n")

	if len(logMsg) == 0 || len(gotLines) != 1 {
		t.Fatalf("got log %q, expect it to be exactly one line", logMsg)
	}

	var result map[string]any
	err := json.Unmarshal([]byte(logMsg), &result)
	if err != nil {
		t.Fatalf("got log %q, expect it to be a valid JSON", logMsg)
	}

	return result
}

type testSpaces struct {
	err          error
	currentSpace db.Space
	callCount    int
}

func (s *testSpaces) GetOldestSpace(_ context.Context) (db.Space, error) {
	s.callCount++
	return s.currentSpace, s.err
}

func TestWithCurrentSpace(t *testing.T) {
	testCases := []struct {
		name           string
		spaces         currentSpaceFetcher
		wantStatus     int
		wantLogMsg     string
		wantNextCalled bool
	}{
		{
			name: "space found",
			spaces: &testSpaces{
				currentSpace: db.Space{ID: currentSpaceIDStub},
			},
			wantStatus:     http.StatusOK,
			wantNextCalled: true,
		},
		{
			name: "no rows",
			spaces: &testSpaces{
				err: pgx.ErrNoRows,
			},
			wantStatus: http.StatusInternalServerError,
			wantLogMsg: "No space found, did you seed the database?",
		},
		{
			name: "unknown database error",
			spaces: &testSpaces{
				err: errors.New("boom"),
			},
			wantStatus: http.StatusInternalServerError,
			wantLogMsg: "Unable to perform database query to fetch current space",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			logger := newLogger(buf)
			e := &env{
				logger: logger,
				spaces: tc.spaces,
			}
			var called bool
			var gotSpaceID int64
			handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				called = true
				gotSpaceID, _ = currentspace.FromContext(r.Context())
			})
			wrapped := e.withCurrentSpace(handler)

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			w := httptest.NewRecorder()

			wrapped.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Errorf("got status %d, want %d", w.Code, tc.wantStatus)
			}

			if tc.wantLogMsg != "" {
				gotLog := decodeLogLine(t, buf.String())
				if gotLog["msg"] != tc.wantLogMsg {
					t.Errorf("got log msg %q, want %q", gotLog["msg"], tc.wantLogMsg)
				}
			} else if buf.Len() > 0 {
				t.Error("got non-empty log msg, expect none")
			}

			if called != tc.wantNextCalled {
				t.Fatalf("got next called %t, want %t", called, tc.wantNextCalled)
			}

			if tc.wantNextCalled && gotSpaceID != currentSpaceIDStub {
				t.Errorf("got space ID %d, want %d", gotSpaceID, currentSpaceIDStub)
			}
		})
	}
}
