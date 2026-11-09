package web

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/rrudakov/lessons-planner/internal/db"
)

const (
	textPlainContentType = "text/plain; charset=utf-8"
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

type testStudents struct {
	students      []db.Student
	err           error
	storedSpaceID int64
}

func (s *testStudents) ListStudents(_ context.Context, spaceID int64) ([]db.Student, error) {
	s.storedSpaceID = spaceID
	return s.students, s.err
}

func TestStudentsList(t *testing.T) {
	testCases := []struct {
		name            string
		students        *testStudents
		wantStatus      int
		wantBody        string
		wantContentType string
	}{
		{
			name: "students found",
			students: &testStudents{
				students: []db.Student{
					{ID: 1, FirstName: "John", LastName: "Doe"},
					{ID: 2, FirstName: "Jane", LastName: "Doe"},
				},
			},
			wantStatus:      http.StatusOK,
			wantBody:        "#1: First name: John, Last name: Doe\n#2: First name: Jane, Last name: Doe\n",
			wantContentType: textPlainContentType,
		},
		{
			name: "empty list",
			students: &testStudents{
				students: nil,
			},
			wantStatus:      http.StatusOK,
			wantContentType: textPlainContentType,
		},
		{
			name: "database error",
			students: &testStudents{
				err: errors.New("boom"),
			},
			wantStatus:      http.StatusInternalServerError,
			wantBody:        fmt.Sprintf("%s\n", http.StatusText(http.StatusInternalServerError)),
			wantContentType: textPlainContentType,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			spaces := &testSpaces{currentSpace: db.Space{ID: currentSpaceIDStub}}
			e := &env{
				logger:   slog.New(slog.DiscardHandler),
				spaces:   spaces,
				students: tc.students,
			}
			handler := e.handler()
			req := httptest.NewRequest(http.MethodGet, "/students", nil)
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Errorf("got status %d, want %d", w.Code, tc.wantStatus)
			}

			if w.Body.String() != tc.wantBody {
				t.Errorf("got body %q, want %q", w.Body.String(), tc.wantBody)
			}

			gotContentType := w.Header().Get("Content-Type")
			if gotContentType != tc.wantContentType {
				t.Errorf("got content-type %q, want %q", gotContentType, tc.wantContentType)
			}

			if tc.students.storedSpaceID != currentSpaceIDStub {
				t.Errorf("got current space ID %d, want %d", tc.students.storedSpaceID, currentSpaceIDStub)
			}
		})
	}
}
