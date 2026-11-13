package web

import (
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestHealth(t *testing.T) {
	testCases := []struct {
		method          string
		wantStatus      int
		wantAllowHeader string
	}{
		{
			method:     http.MethodGet,
			wantStatus: http.StatusOK,
		},
		{
			method:          http.MethodPost,
			wantStatus:      http.StatusMethodNotAllowed,
			wantAllowHeader: "GET, HEAD",
		},
		{
			method:     http.MethodHead,
			wantStatus: http.StatusOK,
		},
	}
	e := &env{
		logger: slog.New(slog.DiscardHandler),
	}
	handler := e.handler()
	for _, tc := range testCases {
		t.Run(tc.method, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, "/healthz", nil)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)

			allowHeader := w.Result().Header.Get("Allow")

			if w.Code != tc.wantStatus {
				t.Errorf("got status %d, want %d", w.Code, tc.wantStatus)
			}

			if allowHeader != tc.wantAllowHeader {
				t.Errorf("got allow header %q, want %q", allowHeader, tc.wantAllowHeader)
			}
		})
	}
}

func TestReady(t *testing.T) {
	testCases := []struct {
		name       string
		pingError  error
		wantStatus int
	}{
		{
			name:       "successful ping",
			pingError:  nil,
			wantStatus: http.StatusOK,
		},
		{
			name:       "ping failed",
			pingError:  errors.New("ping failed"),
			wantStatus: http.StatusServiceUnavailable,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			dbPinger := &testDBPinger{err: tc.pingError}
			e := &env{
				logger:   slog.New(slog.DiscardHandler),
				dbPinger: dbPinger,
			}
			req := httptest.NewRequest(http.MethodGet, "/readyz", nil)
			w := httptest.NewRecorder()
			timeBefore := time.Now()
			e.adaptHandler(e.getReady)(w, req)
			timeAfter := time.Now()

			if gotStatus := w.Code; gotStatus != tc.wantStatus {
				t.Errorf("got status %d, want %d", gotStatus, tc.wantStatus)
			}

			storedContext := dbPinger.storedContext
			if storedContext == nil {
				t.Fatal("got no ping context, want some")
			}

			deadline, ok := storedContext.Deadline()
			if !ok {
				t.Fatal("got no deadline for DB ping, want some")
			}

			wantDeadlineAfter := timeBefore.Add(pingTimeout)
			if deadline.Before(wantDeadlineAfter) {
				t.Errorf("got ping deadline %v, want it at or after %v", deadline, wantDeadlineAfter)
			}

			wantDeadlineBefore := timeAfter.Add(pingTimeout)
			if deadline.After(wantDeadlineBefore) {
				t.Errorf("got ping deadline %v, want it at or before %v", deadline, wantDeadlineBefore)
			}
		})
	}
}
