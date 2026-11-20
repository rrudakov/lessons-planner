package web

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/rrudakov/lessons-planner/internal/db"
	"github.com/rrudakov/lessons-planner/internal/view"
)

type testStudents struct {
	students            []db.Student
	err                 error
	storedSpaceID       int64
	storedStudentParams db.CreateStudentParams
	createCalled        bool
}

func (s *testStudents) ListStudents(_ context.Context, spaceID int64) ([]db.Student, error) {
	s.storedSpaceID = spaceID
	return s.students, s.err
}

func (s *testStudents) CreateStudent(_ context.Context, params db.CreateStudentParams) (db.Student, error) {
	s.storedStudentParams = params
	s.createCalled = true
	return db.Student{}, s.err
}

func TestGetCreateStudentForm(t *testing.T) {
	spaces := &testSpaces{currentSpace: db.Space{ID: currentSpaceIDStub}}
	e := &env{
		logger: slog.New(slog.DiscardHandler),
		spaces: spaces,
	}
	handler := e.handler()
	req := httptest.NewRequest(http.MethodGet, "/students/new", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("got code %d, want %d", w.Code, http.StatusOK)
	}

	if w.Header().Get("Content-Type") != textHTMLContentType {
		t.Errorf("got content-type %q, want %q", w.Header().Get("Content-Type"), textHTMLContentType)
	}

	body := w.Body.String()

	firstNameField := fmt.Sprintf("name=%q", view.FieldStudentFirstName)
	if !strings.Contains(body, firstNameField) {
		t.Errorf("got body %q, want it to contain %q", body, firstNameField)
	}

	lastNameField := fmt.Sprintf("name=%q", view.FieldStudentLastName)
	if !strings.Contains(body, lastNameField) {
		t.Errorf("got body %q, want it to contain %q", body, lastNameField)
	}

	postTarget := "action=\"/students\""
	if !strings.Contains(body, postTarget) {
		t.Errorf("got body %q, want it to contain %q", body, postTarget)
	}
}

func TestStudentsList(t *testing.T) {
	testCases := []struct {
		name               string
		students           *testStudents
		wantStatus         int
		wantBodyToContain  []string
		wantContentType    string
		bodyMustNotContain []string
	}{
		{
			name: "students found",
			students: &testStudents{
				students: []db.Student{
					{ID: 1, FirstName: "John", LastName: "Doe"},
					{ID: 2, FirstName: "Jane", LastName: "<script>"},
				},
			},
			wantStatus:        http.StatusOK,
			wantBodyToContain: []string{"John", "Doe", "Jane", "&lt;script&gt;"},
			wantContentType:   textHTMLContentType,
		},
		{
			name: "empty list",
			students: &testStudents{
				students: nil,
			},
			wantStatus:      http.StatusOK,
			wantContentType: textHTMLContentType,
		},
		{
			name: "database error",
			students: &testStudents{
				err: errors.New("boom"),
			},
			wantStatus:         http.StatusInternalServerError,
			wantBodyToContain:  []string{"Something went wrong"},
			wantContentType:    textHTMLContentType,
			bodyMustNotContain: []string{"boom"},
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

			for _, s := range tc.wantBodyToContain {
				if !strings.Contains(w.Body.String(), s) {
					t.Errorf("got body %q, want it to contain %q", w.Body.String(), s)
				}
			}

			for _, s := range tc.bodyMustNotContain {
				if strings.Contains(w.Body.String(), s) {
					t.Errorf("got body %q, want it to not contain %q", w.Body.String(), s)
				}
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

func TestCreateStudent(t *testing.T) {
	testCases := []struct {
		name                 string
		students             *testStudents
		formData             url.Values
		wantCode             int
		wantLocationHeader   string
		wantStudent          db.CreateStudentParams
		wantCreateCalled     bool
		wantBodyToContain    []string
		wantBodyToNotContain []string
		wantContentType      string
	}{
		{
			name:     "valid form",
			students: &testStudents{},
			formData: url.Values{
				view.FieldStudentFirstName: {" John"},
				view.FieldStudentLastName:  {"Doe "},
			},
			wantCode:           http.StatusSeeOther,
			wantLocationHeader: "/students",
			wantStudent: db.CreateStudentParams{
				SpaceID:   currentSpaceIDStub,
				FirstName: "John",
				LastName:  "Doe",
			},
			wantCreateCalled: true,
		},
		{
			name:     "invalid form",
			students: &testStudents{},
			formData: url.Values{
				view.FieldStudentFirstName: {""},
				view.FieldStudentLastName:  {""},
			},
			wantCode: http.StatusUnprocessableEntity,
			wantBodyToContain: []string{
				"Required",
			},
			wantContentType: textHTMLContentType,
		},
		{
			name:     "invalid form with non empty input",
			students: &testStudents{},
			formData: url.Values{
				view.FieldStudentFirstName: {" John "},
				view.FieldStudentLastName:  {""},
			},
			wantCode: http.StatusUnprocessableEntity,
			wantBodyToContain: []string{
				"Required",
				fmt.Sprintf("value=%q", " John "),
				"aria-invalid",
			},
			wantContentType: textHTMLContentType,
		},
		{
			name:     "escape input",
			students: &testStudents{},
			formData: url.Values{
				view.FieldStudentFirstName: {"<script>"},
				view.FieldStudentLastName:  {""},
			},
			wantCode: http.StatusUnprocessableEntity,
			wantBodyToContain: []string{
				"Required",
				fmt.Sprintf("value=%q", "&lt;script&gt;"),
				"aria-invalid",
			},
			wantBodyToNotContain: []string{"<script>"},
			wantContentType:      textHTMLContentType,
		},
		{
			name: "db error",
			students: &testStudents{
				err: errors.New("db error"),
			},
			formData: url.Values{
				view.FieldStudentFirstName: {"John"},
				view.FieldStudentLastName:  {"Doe"},
			},
			wantCode: http.StatusInternalServerError,
			wantStudent: db.CreateStudentParams{
				SpaceID:   currentSpaceIDStub,
				FirstName: "John",
				LastName:  "Doe",
			},
			wantCreateCalled: true,
			wantContentType:  textHTMLContentType,
		},
		{
			name:     "body too large",
			students: &testStudents{},
			formData: url.Values{
				view.FieldStudentFirstName: {strings.Repeat("A", maxStudentBodySize+1)},
			},
			wantCode:        http.StatusRequestEntityTooLarge,
			wantContentType: textHTMLContentType,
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

			body := strings.NewReader(tc.formData.Encode())
			req := httptest.NewRequest(http.MethodPost, "/students", body)
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)

			if w.Code != tc.wantCode {
				t.Errorf("got code %d, want %d", w.Code, tc.wantCode)
			}

			gotLocationHeader := w.Header().Get("Location")
			if gotLocationHeader != tc.wantLocationHeader {
				t.Errorf(
					"got location header %q, want %q",
					gotLocationHeader,
					tc.wantLocationHeader,
				)
			}

			if gotContentType := w.Header().Get("Content-Type"); gotContentType != tc.wantContentType {
				t.Errorf("got content-type %q, want %q", gotContentType, tc.wantContentType)
			}

			responseBody := w.Body.String()
			for _, s := range tc.wantBodyToContain {
				if !strings.Contains(responseBody, s) {
					t.Errorf("got body %q, want it to contain %q", responseBody, s)
				}
			}

			for _, s := range tc.wantBodyToNotContain {
				if strings.Contains(responseBody, s) {
					t.Errorf("got body %q, want it to not contain %q", responseBody, s)
				}
			}

			if tc.students.storedStudentParams != tc.wantStudent {
				t.Errorf(
					"got student params %+v, want %+v",
					tc.students.storedStudentParams,
					tc.wantStudent,
				)
			}

			if tc.students.createCalled != tc.wantCreateCalled {
				t.Errorf(
					"got create called %t, want %t",
					tc.students.createCalled,
					tc.wantCreateCalled,
				)
			}
		})
	}
}
