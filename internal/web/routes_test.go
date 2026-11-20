package web

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/rrudakov/lessons-planner/internal/db"
	"github.com/rrudakov/lessons-planner/internal/view"
)

func TestFileServer(t *testing.T) {
	testCases := []struct {
		name            string
		path            string
		wantCode        int
		wantContentType string
	}{
		{
			name:            "htmx",
			path:            "/assets/js/htmx-2.0.11.min.js",
			wantCode:        http.StatusOK,
			wantContentType: "javascript",
		},
		{
			name:            "not found",
			path:            "/assets/js/not-found",
			wantCode:        http.StatusNotFound,
			wantContentType: "text/plain",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			e := &env{
				logger: slog.New(slog.DiscardHandler),
			}
			handler := e.handler()
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)

			if w.Code != tc.wantCode {
				t.Errorf("got code %d, want %d", w.Code, tc.wantCode)
			}

			if gotContentType := w.Header().Get("Content-Type"); !strings.Contains(gotContentType, tc.wantContentType) {
				t.Errorf("got content-type %q, want it to contain %q", gotContentType, tc.wantContentType)
			}

			if body := w.Body.String(); body == "" {
				t.Error("got empty body, want some")
			}
		})
	}
}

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

func findWarnLog(t *testing.T, logMsg string) (map[string]any, bool) {
	t.Helper()

	gotLogs := decodeLogLines(t, logMsg)

	for _, line := range gotLogs {
		if line["level"] == slog.LevelWarn.String() {
			return line, true
		}
	}
	return nil, false
}

func TestCSRFMiddlewareWiring(t *testing.T) {
	testCases := []struct {
		name               string
		path               string
		method             string
		secFetchSiteHeader string
		originHeader       string
		wantStatus         int
		wantCreateCalled   bool
		wantContentType    string
		wantWarnLogMsg     string
		wantWarnLogError   string
	}{
		{
			name:               "get request",
			path:               "/students",
			method:             http.MethodGet,
			secFetchSiteHeader: "cross-site",
			wantStatus:         http.StatusOK,
			wantContentType:    textHTMLContentType,
		},
		{
			name:               "sec-fetch-site: cross-site",
			path:               "/students",
			method:             http.MethodPost,
			secFetchSiteHeader: "cross-site",
			wantStatus:         http.StatusForbidden,
			wantContentType:    textHTMLContentType,
			wantWarnLogMsg:     "Cross-origin request rejected",
			wantWarnLogError:   "Sec-Fetch-Site",
		},
		{
			name:               "sec-fetch-site: same-site",
			path:               "/students",
			method:             http.MethodPost,
			secFetchSiteHeader: "same-site",
			wantStatus:         http.StatusForbidden,
			wantContentType:    textHTMLContentType,
			wantWarnLogMsg:     "Cross-origin request rejected",
			wantWarnLogError:   "Sec-Fetch-Site",
		},
		{
			name:               "sec-fetch-site: same-origin",
			path:               "/students",
			method:             http.MethodPost,
			secFetchSiteHeader: "same-origin",
			wantStatus:         http.StatusSeeOther,
			wantCreateCalled:   true,
		},
		{
			name:               "sec-fetch-site: none",
			path:               "/students",
			method:             http.MethodPost,
			secFetchSiteHeader: "none",
			wantStatus:         http.StatusSeeOther,
			wantCreateCalled:   true,
		},
		{
			name:             "origin: evil",
			path:             "/students",
			method:           http.MethodPost,
			originHeader:     "http://evil.example",
			wantStatus:       http.StatusForbidden,
			wantContentType:  textHTMLContentType,
			wantWarnLogMsg:   "Cross-origin request rejected",
			wantWarnLogError: "Origin",
		},
		{
			name:             "origin: good",
			path:             "/students",
			method:           http.MethodPost,
			originHeader:     "http://example.com",
			wantStatus:       http.StatusSeeOther,
			wantCreateCalled: true,
		},
		{
			name:             "no headers",
			path:             "/students",
			method:           http.MethodPost,
			wantStatus:       http.StatusSeeOther,
			wantCreateCalled: true,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			buf := &bytes.Buffer{}
			logger := newLogger(buf)
			studentsStore := &testStudents{}
			e := &env{
				logger:   logger,
				students: studentsStore,
				spaces: &testSpaces{
					currentSpace: db.Space{ID: currentSpaceIDStub},
				},
			}
			handler := e.handler()
			formData := url.Values{
				view.FieldStudentFirstName: {"John"},
				view.FieldStudentLastName:  {"Doe"},
			}
			body := strings.NewReader(formData.Encode())
			req := httptest.NewRequest(tc.method, tc.path, body)
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			if tc.secFetchSiteHeader != "" {
				req.Header.Set("Sec-Fetch-Site", tc.secFetchSiteHeader)
			}
			if tc.originHeader != "" {
				req.Header.Set("Origin", tc.originHeader)
			}
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Errorf("got code %d, want %d", w.Code, tc.wantStatus)
			}

			if studentsStore.createCalled != tc.wantCreateCalled {
				t.Errorf("got create called %t, want %t", studentsStore.createCalled, tc.wantCreateCalled)
			}

			if gotContentType := w.Header().Get("Content-Type"); gotContentType != tc.wantContentType {
				t.Errorf("got content type %q, want %q", gotContentType, tc.wantContentType)
			}

			warnLog, ok := findWarnLog(t, buf.String())
			if tc.wantWarnLogMsg != "" {
				if !ok {
					t.Fatal("got no warn log, want some")
				}
				if warnLog["msg"] != tc.wantWarnLogMsg {
					t.Errorf("got warn log message %q, want %q", warnLog["msg"], tc.wantWarnLogMsg)
				}

				errLog := warnLog["error"].(string)
				if tc.wantWarnLogError != "" && !strings.Contains(errLog, tc.wantWarnLogError) {
					t.Errorf("got warn log error %q, want it to contain %q", warnLog["error"], tc.wantWarnLogError)
				}
			} else if ok {
				t.Errorf("got warn log %v, want none", warnLog)
			}
		})
	}
}
