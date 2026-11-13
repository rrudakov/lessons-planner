package web

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestSpaceMiddlewareWiring(t *testing.T) {
	testCases := []struct {
		path               string
		wantStatus         int
		wantSpaceCallCount int
	}{
		{
			path:               "/healthz",
			wantStatus:         http.StatusOK,
			wantSpaceCallCount: 0,
		},
		{
			path:               "/readyz",
			wantStatus:         http.StatusOK,
			wantSpaceCallCount: 0,
		},
		{
			path:               "/students",
			wantStatus:         http.StatusInternalServerError,
			wantSpaceCallCount: 1,
		},
	}
	for _, tc := range testCases {
		t.Run(fmt.Sprintf("GET %s", tc.path), func(t *testing.T) {
			pinger := &testDBPinger{}
			spaces := &testSpaces{err: pgx.ErrNoRows}
			e := &env{
				logger:   slog.New(slog.DiscardHandler),
				dbPinger: pinger,
				spaces:   spaces,
			}
			handler := e.handler()
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Errorf("got status %d, want %d", w.Code, tc.wantStatus)
			}

			if spaces.callCount != tc.wantSpaceCallCount {
				t.Errorf(
					"got spaces middleware calls %d, want %d",
					spaces.callCount,
					tc.wantSpaceCallCount,
				)
			}
		})
	}
}
