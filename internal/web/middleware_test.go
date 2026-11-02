package web

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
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
