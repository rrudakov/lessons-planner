package web_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rrudakov/lessons-planner/internal/web"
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
	handler := web.NewHandler(slog.New(slog.DiscardHandler), nil)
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
