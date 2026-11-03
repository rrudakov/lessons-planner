package web

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

const panicMessage = "This is a disaster!!!"
const requestPath = "/"

func newLogger(buf *bytes.Buffer) *slog.Logger {
	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}

	handler := slog.NewTextHandler(buf, opts)
	return slog.New(handler)
}

func TestRecoverPanic(t *testing.T) {
	testCases := []struct {
		name       string
		handler    http.HandlerFunc
		wantStatus int
		wantBody   string
		wantLogs   []string
	}{
		{
			name: "panic",
			handler: func(_ http.ResponseWriter, _ *http.Request) {
				panic(panicMessage)
			},
			wantStatus: http.StatusInternalServerError,
			wantBody:   http.StatusText(http.StatusInternalServerError),
			wantLogs: []string{
				fmt.Sprintf("panic=%q", panicMessage),
				fmt.Sprintf("requestMethod=%s", http.MethodGet),
				fmt.Sprintf("requestPath=%s", requestPath),
				"stackTrace=",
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
			wantLogs:   []string{},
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

			if len(tc.wantLogs) > 0 {
				for _, wantLog := range tc.wantLogs {
					if !strings.Contains(logMsg, wantLog) {
						t.Errorf("got log %s, want it to contain %s", logMsg, wantLog)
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
				requestIDInternal, requestIDInternalOk = requestIDFromContext(r.Context())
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
				t.Fatalf("got header %q and internal %q, want them to be the same",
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

	requestID, ok := requestIDFromContext(ctx)

	if requestID != "" {
		t.Errorf("got requestID %q, want a zero value", requestID)
	}

	if ok {
		t.Errorf("got ok %t, want false", ok)
	}
}
