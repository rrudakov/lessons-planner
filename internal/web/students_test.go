package web

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rrudakov/lessons-planner/internal/db"
)

type testStudents struct {
	students      []db.Student
	err           error
	storedSpaceID int64
}

func (s *testStudents) ListStudents(_ context.Context, spaceID int64) ([]db.Student, error) {
	s.storedSpaceID = spaceID
	return s.students, s.err
}

func (s *testStudents) CreateStudent(_ context.Context, _ db.CreateStudentParams) (db.Student, error) {
	return db.Student{}, nil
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
