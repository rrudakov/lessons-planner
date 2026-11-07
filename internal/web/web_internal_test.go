package web

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type testDBPinger struct {
	err           error
	storedContext context.Context
}

func (p *testDBPinger) Ping(ctx context.Context) error {
	p.storedContext = ctx
	return p.err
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
			e.getReady(w, req)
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
