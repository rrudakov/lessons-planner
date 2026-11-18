package web

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/a-h/templ"
)

type wrappedResponseRecorder struct {
	*httptest.ResponseRecorder
	err error
}

func (w *wrappedResponseRecorder) Write(p []byte) (int, error) {
	if w.err != nil {
		return 0, w.err
	}
	return w.ResponseRecorder.Write(p)
}

func TestRender(t *testing.T) {
	errStub := errors.New("boom")
	testCases := []struct {
		name            string
		component       templ.Component
		code            int
		wantErr         bool
		wantBody        string
		wantContentType string
		wantCode        int
		writeErr        error
		wantLog         string
		wantLogLevel    string
	}{
		{
			name: "successful rendering",
			component: templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
				_, _ = w.Write([]byte("hello"))
				return nil
			}),
			wantBody:        "hello",
			wantContentType: textHTMLContentType,
			code:            http.StatusOK,
			wantCode:        http.StatusOK,
		},
		{
			name: "render error",
			component: templ.ComponentFunc(func(_ context.Context, _ io.Writer) error {
				return errStub
			}),
			wantErr:  true,
			code:     http.StatusServiceUnavailable,
			wantCode: http.StatusOK,
		},
		{
			name: "write error",
			component: templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
				_, _ = w.Write([]byte("hello"))
				return nil
			}),
			wantContentType: textHTMLContentType,
			writeErr:        errStub,
			wantLog:         "Unable to write response",
			wantLogLevel:    slog.LevelWarn.String(),
			code:            http.StatusNotFound,
			wantCode:        http.StatusNotFound,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			w := &wrappedResponseRecorder{
				ResponseRecorder: httptest.NewRecorder(),
				err:              tc.writeErr,
			}
			ctx := context.Background()
			buf := &bytes.Buffer{}
			logger := newLogger(buf)
			e := &env{logger: logger}
			err := e.render(ctx, w, tc.component, tc.code)

			if w.Body.String() != tc.wantBody {
				t.Errorf("got body %q, want %q", w.Body.String(), tc.wantBody)
			}

			if w.Code != tc.wantCode {
				t.Errorf("got code %d, want %d", w.Code, tc.wantCode)
			}

			gotContentType := w.Header().Get("Content-Type")
			if gotContentType != tc.wantContentType {
				t.Errorf("got content type %q, want %q", gotContentType, tc.wantContentType)
			}

			if tc.wantErr {
				if err == nil {
					t.Fatal("got no error, want some")
				}
				appErr, ok := errors.AsType[*appError](err)
				if !ok {
					t.Fatalf("got error %q, want appError", err)
				}
				if appErr.code != http.StatusInternalServerError {
					t.Errorf("got status %d, want %d", appErr.code, http.StatusInternalServerError)
				}
				if !errors.Is(err, errStub) {
					t.Errorf("got error %q, want %q", err, errStub)
				}
			} else if err != nil {
				t.Errorf("got error %q, want none", err)
			}

			gotLogStr := buf.String()
			if tc.wantLog != "" {
				gotLog := decodeLogLine(t, gotLogStr)
				if gotLog["msg"] != tc.wantLog {
					t.Errorf("got log message %q, want %q", gotLog["msg"], tc.wantLog)
				}
				if gotLog["level"] != tc.wantLogLevel {
					t.Errorf("got log level %q, want %q", gotLog["level"], tc.wantLogLevel)
				}
			} else if gotLogStr != "" {
				t.Errorf("got log %q, want none", gotLogStr)
			}
		})
	}
}
