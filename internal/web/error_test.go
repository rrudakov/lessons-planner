package web

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdaptHandler(t *testing.T) {
	testCases := []struct {
		name               string
		handlerErr         error
		wantStatus         int
		wantBody           string
		wantContentType    string
		bodyMustNotContain []string
		wantLogLvl         string
		wantLogMsg         string
		wantLogErr         any
	}{
		{
			name:       "no error",
			wantStatus: http.StatusAccepted,
			wantBody:   "The default body",
		},
		{
			name: "client error",
			handlerErr: newClientError(
				errors.New("boom"),
				http.StatusBadRequest,
				"production is gone",
			),
			wantStatus:         http.StatusBadRequest,
			wantBody:           "Something is wrong with your request",
			wantContentType:    textHTMLContentType,
			bodyMustNotContain: []string{"boom", "production is gone"},
			wantLogLvl:         slog.LevelWarn.String(),
			wantLogMsg:         "production is gone",
			wantLogErr:         "boom",
		},
		{
			name: "server error",
			handlerErr: newServerError(
				errors.New("boom"),
				"critical issue",
			),
			wantStatus:         http.StatusInternalServerError,
			wantBody:           "Something went wrong",
			wantContentType:    textHTMLContentType,
			bodyMustNotContain: []string{"boom", "critical issue"},
			wantLogLvl:         slog.LevelError.String(),
			wantLogMsg:         "critical issue",
			wantLogErr:         "boom",
		},
		{
			name:               "plain error",
			handlerErr:         errors.New("boom"),
			wantStatus:         http.StatusInternalServerError,
			wantBody:           "Something went wrong",
			wantContentType:    textHTMLContentType,
			bodyMustNotContain: []string{"boom"},
			wantLogLvl:         slog.LevelError.String(),
			wantLogMsg:         "Unexpected app handler error",
			wantLogErr:         "boom",
		},
		{
			name: "wrapped appError",
			handlerErr: fmt.Errorf(
				"hello: %w",
				newServerError(errors.New("boom"), "bye"),
			),
			wantStatus:         http.StatusInternalServerError,
			bodyMustNotContain: []string{"boom", "bye"},
			wantBody:           "Something went wrong",
			wantContentType:    textHTMLContentType,
			wantLogLvl:         slog.LevelError.String(),
			wantLogMsg:         "bye",
			wantLogErr:         "boom",
		},
		{
			name:               "nil cause",
			handlerErr:         newClientError(nil, http.StatusBadRequest, "invalid"),
			wantStatus:         http.StatusBadRequest,
			wantBody:           "Something is wrong with your request",
			wantContentType:    textHTMLContentType,
			bodyMustNotContain: []string{"invalid"},
			wantLogLvl:         slog.LevelWarn.String(),
			wantLogMsg:         "invalid",
			wantLogErr:         nil,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			buf := bytes.Buffer{}
			logger := newLogger(&buf)
			e := &env{
				logger: logger,
			}
			h := func(w http.ResponseWriter, _ *http.Request) error {
				if tc.handlerErr != nil {
					return tc.handlerErr
				}
				w.WriteHeader(http.StatusAccepted)
				_, _ = fmt.Fprint(w, "The default body")
				return nil
			}
			a := e.adaptHandler(h)
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			w := httptest.NewRecorder()
			a.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Errorf("got status %d, want %d", w.Code, tc.wantStatus)
			}

			gotBody := w.Body.String()
			if !strings.Contains(gotBody, tc.wantBody) {
				t.Errorf("got body %q, want it to contain %q", gotBody, tc.wantBody)
			}

			for _, s := range tc.bodyMustNotContain {
				if strings.Contains(gotBody, s) {
					t.Errorf("got body %q, want it to not contain %q", gotBody, s)
				}
			}

			gotContentType := w.Header().Get("Content-Type")
			if gotContentType != tc.wantContentType {
				t.Errorf("got content type %q, want %q", gotContentType, tc.wantContentType)
			}

			gotLogStr := buf.String()

			if tc.wantLogMsg != "" {
				gotLog := decodeLogLine(t, gotLogStr)
				if gotLog["level"] != tc.wantLogLvl {
					t.Errorf("got log level %q, want %q", gotLog["level"], tc.wantLogLvl)
				}
				if gotLog["msg"] != tc.wantLogMsg {
					t.Errorf("got log message %q, want %q", gotLog["msg"], tc.wantLogMsg)
				}
				gotErr, ok := gotLog["error"]
				if !ok {
					t.Error("got no log error, want some")
				} else if gotErr != tc.wantLogErr {
					t.Errorf("got log error %v, want %v", gotErr, tc.wantLogErr)
				}
			} else if gotLogStr != "" {
				t.Errorf("got log %s, want no logs", gotLogStr)
			}
		})
	}
}

func TestAppError_Error(t *testing.T) {
	testCases := []struct {
		name    string
		cause   error
		msg     string
		wantStr string
	}{
		{
			name:    "with cause",
			cause:   errors.New("boom"),
			msg:     "bye",
			wantStr: "bye: boom",
		},
		{
			name:    "without cause",
			msg:     "hello",
			wantStr: "hello",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			e := &appError{
				err:     tc.cause,
				message: tc.msg,
			}

			if e.Error() != tc.wantStr {
				t.Errorf("got %q, want %q", e.Error(), tc.wantStr)
			}
		})
	}
}
