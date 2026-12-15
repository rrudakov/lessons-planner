package web

import (
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/rrudakov/lessons-planner/internal/space"
	"github.com/rrudakov/lessons-planner/internal/student"
	"github.com/rrudakov/lessons-planner/internal/view"
)

type testStudents struct {
	students      []student.Student
	err           error
	storedSpaceID int64
	storedInput   student.Input
	createCalled  bool
}

func (s *testStudents) List(_ context.Context, spaceID int64) ([]student.Student, error) {
	s.storedSpaceID = spaceID
	return s.students, s.err
}

func (s *testStudents) Create(_ context.Context, spaceID int64, input student.Input) (student.Student, error) {
	s.storedSpaceID = spaceID
	s.storedInput = input
	s.createCalled = true
	return student.Student{}, s.err
}

func TestGetCreateStudentForm(t *testing.T) {
	testCases := []struct {
		name               string
		reqHeaders         map[string]string
		wantStatus         int
		wantBodyToContain  []string
		wantContentType    string
		bodyMustNotContain []string
		wantVaryHeader     string
	}{
		{
			name:       "normal request",
			wantStatus: http.StatusOK,
			wantBodyToContain: []string{
				"doctype",
				fmt.Sprintf("name=%q", view.FieldStudentFirstName),
				fmt.Sprintf("name=%q", view.FieldStudentLastName),
				"action=\"/students\"",
			},
			wantContentType: textHTMLContentType,
			wantVaryHeader:  "HX-Request",
		},
		{
			name: "HTMX request",
			reqHeaders: map[string]string{
				"HX-Request": "true",
			},
			wantStatus: http.StatusOK,
			wantBodyToContain: []string{
				fmt.Sprintf("name=%q", view.FieldStudentFirstName),
				fmt.Sprintf("name=%q", view.FieldStudentLastName),
				"action=\"/students\"",
			},
			wantContentType: textHTMLContentType,
			bodyMustNotContain: []string{
				"doctype",
			},
			wantVaryHeader: "HX-Request",
		},
	}
	spaces := &testSpaces{currentSpace: space.Space{ID: currentSpaceIDStub}}
	e := &env{
		logger: slog.New(slog.DiscardHandler),
		spaces: spaces,
	}
	handler := e.handler()

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/students/new", nil)
			w := httptest.NewRecorder()

			for k, v := range tc.reqHeaders {
				req.Header.Set(k, v)
			}

			handler.ServeHTTP(w, req)

			if w.Code != tc.wantStatus {
				t.Errorf("got code %d, want %d", w.Code, tc.wantStatus)
			}

			gotContentType := w.Header().Get("Content-Type")
			if gotContentType != tc.wantContentType {
				t.Errorf("got content-type %q, want %q", gotContentType, tc.wantContentType)
			}

			gotVary := w.Header().Get("Vary")
			if gotVary != tc.wantVaryHeader {
				t.Errorf("got Vary %q, want %q", gotVary, tc.wantVaryHeader)
			}

			body := w.Body.String()

			for _, s := range tc.wantBodyToContain {
				if !strings.Contains(body, s) {
					t.Errorf("got body %q, want it to contain %q", body, s)
				}
			}

			for _, s := range tc.bodyMustNotContain {
				if strings.Contains(body, s) {
					t.Errorf("got body %q, want it to not contain %q", body, s)
				}
			}
		})
	}
}

func TestStudentsList(t *testing.T) {
	testCases := []struct {
		name               string
		students           *testStudents
		reqHeaders         map[string]string
		wantStatus         int
		wantBodyToContain  []string
		wantContentType    string
		bodyMustNotContain []string
		wantVaryHeader     string
	}{
		{
			name: "students found",
			students: &testStudents{
				students: []student.Student{
					{ID: 1, FirstName: "John", LastName: "Doe"},
					{ID: 2, FirstName: "Jane", LastName: "<script>"},
				},
			},
			wantStatus: http.StatusOK,
			wantBodyToContain: []string{
				"John",
				"Doe",
				"Jane",
				"&lt;script&gt;",
				"doctype",
				"href=\"/students/new\"",
			},
			wantContentType: textHTMLContentType,
			wantVaryHeader:  "HX-Request",
		},
		{
			name: "HTMX request",
			students: &testStudents{
				students: []student.Student{
					{ID: 1, FirstName: "John", LastName: "Doe"},
					{ID: 2, FirstName: "Jane", LastName: "<script>"},
				},
			},
			reqHeaders: map[string]string{
				"HX-Request": "true",
			},
			wantStatus: http.StatusOK,
			wantBodyToContain: []string{
				"<title>",
				"John",
				"Doe",
				"Jane",
				"&lt;script&gt;",
				"href=\"/students/new\"",
			},
			wantContentType: textHTMLContentType,
			bodyMustNotContain: []string{
				"doctype",
			},
			wantVaryHeader: "HX-Request",
		},
		{
			name: "empty list",
			students: &testStudents{
				students: nil,
			},
			wantStatus:      http.StatusOK,
			wantContentType: textHTMLContentType,
			wantVaryHeader:  "HX-Request",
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
			spaces := &testSpaces{currentSpace: space.Space{ID: currentSpaceIDStub}}
			e := &env{
				logger:   slog.New(slog.DiscardHandler),
				spaces:   spaces,
				students: tc.students,
			}
			handler := e.handler()
			req := httptest.NewRequest(http.MethodGet, "/students", nil)

			for key, value := range tc.reqHeaders {
				req.Header.Set(key, value)
			}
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

			gotVary := w.Header().Get("Vary")
			if gotVary != tc.wantVaryHeader {
				t.Errorf("got Vary %q, want %q", gotVary, tc.wantVaryHeader)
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
		reqHeaders           map[string]string
		wantCode             int
		wantLocationHeader   string
		wantHXLocationHeader map[string]string
		wantSpaceID          int64
		wantStudentInput     student.Input
		wantCreateCalled     bool
		wantBodyToContain    []string
		wantBodyToNotContain []string
		wantContentType      string
		wantVaryHeader       string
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
			wantSpaceID:        currentSpaceIDStub,
			wantStudentInput: student.Input{
				FirstName: " John",
				LastName:  "Doe ",
			},
			wantCreateCalled: true,
			wantVaryHeader:   "HX-Request",
		},
		{
			name:     "valid form htmx",
			students: &testStudents{},
			formData: url.Values{
				view.FieldStudentFirstName: {" John"},
				view.FieldStudentLastName:  {"Doe "},
			},
			wantCode: http.StatusCreated,
			wantHXLocationHeader: map[string]string{
				"path":   "/students",
				"target": view.AppIDSelector,
			},
			wantSpaceID: currentSpaceIDStub,
			wantStudentInput: student.Input{
				FirstName: " John",
				LastName:  "Doe ",
			},
			wantCreateCalled: true,
			reqHeaders: map[string]string{
				"HX-Request": "true",
			},
			wantVaryHeader: "HX-Request",
		},
		{
			name: "invalid form, HX-Request false",
			students: &testStudents{
				err: &student.ValidationError{
					FirstName: "Hello first name error",
					LastName:  "Foo last name",
				},
			},
			formData: url.Values{
				view.FieldStudentFirstName: {""},
				view.FieldStudentLastName:  {""},
			},
			wantCode: http.StatusUnprocessableEntity,
			wantBodyToContain: []string{
				"Hello first name error",
				"Foo last name",
				"doctype",
				"<head>",
				"href=\"/students\"",
			},
			wantContentType:  textHTMLContentType,
			wantCreateCalled: true,
			wantSpaceID:      currentSpaceIDStub,
			reqHeaders: map[string]string{
				"HX-Request": "false",
			},
			wantVaryHeader: "HX-Request",
		},
		{
			name: "invalid form htmx",
			students: &testStudents{
				err: &student.ValidationError{
					FirstName: "Unusual first name error",
					LastName:  "And last name error",
				},
			},
			formData: url.Values{
				view.FieldStudentFirstName: {""},
				view.FieldStudentLastName:  {""},
			},
			wantCode: http.StatusUnprocessableEntity,
			wantBodyToContain: []string{
				"Unusual first name error",
				"And last name error",
				"<title>",
				"href=\"/students\"",
			},
			wantBodyToNotContain: []string{"<head>", "doctype"},
			wantContentType:      textHTMLContentType,
			wantCreateCalled:     true,
			wantSpaceID:          currentSpaceIDStub,
			reqHeaders: map[string]string{
				"HX-Request": "true",
			},
			wantVaryHeader: "HX-Request",
		},
		{
			name: "invalid form with non empty input",
			students: &testStudents{
				err: &student.ValidationError{
					LastName: "Required",
				},
			},
			formData: url.Values{
				view.FieldStudentFirstName: {" John "},
				view.FieldStudentLastName:  {""},
			},
			wantCode: http.StatusUnprocessableEntity,
			wantBodyToContain: []string{
				"Required",
				fmt.Sprintf("value=%q", " John "),
				"aria-invalid",
				"href=\"/students\"",
			},
			wantContentType: textHTMLContentType,
			wantSpaceID:     currentSpaceIDStub,
			wantStudentInput: student.Input{
				FirstName: " John ",
				LastName:  "",
			},
			wantCreateCalled: true,
			wantVaryHeader:   "HX-Request",
		},
		{
			name: "escape input",
			students: &testStudents{
				err: &student.ValidationError{
					LastName: "Required",
				},
			},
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
			wantCreateCalled:     true,
			wantSpaceID:          currentSpaceIDStub,
			wantStudentInput: student.Input{
				FirstName: "<script>",
				LastName:  "",
			},
			wantVaryHeader: "HX-Request",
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
			wantCode:    http.StatusInternalServerError,
			wantSpaceID: currentSpaceIDStub,
			wantStudentInput: student.Input{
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
			spaces := &testSpaces{currentSpace: space.Space{ID: currentSpaceIDStub}}
			e := &env{
				logger:   slog.New(slog.DiscardHandler),
				spaces:   spaces,
				students: tc.students,
			}
			handler := e.handler()

			body := strings.NewReader(tc.formData.Encode())
			req := httptest.NewRequest(http.MethodPost, "/students", body)
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

			for key, value := range tc.reqHeaders {
				req.Header.Set(key, value)
			}

			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)

			if w.Code != tc.wantCode {
				t.Errorf("got code %d, want %d", w.Code, tc.wantCode)
			}

			if gotLocationHeader := w.Header().Get("Location"); gotLocationHeader != tc.wantLocationHeader {
				t.Errorf(
					"got location header %q, want %q",
					gotLocationHeader,
					tc.wantLocationHeader,
				)
			}

			gotHXLocationHeader := w.Header().Get("HX-Location")
			if tc.wantHXLocationHeader != nil {
				var gotHXLocation map[string]string
				if err := json.Unmarshal([]byte(gotHXLocationHeader), &gotHXLocation); err != nil {
					t.Errorf(
						"got HX-Location header %v, want it to be a valid JSON, err: %s",
						gotHXLocationHeader,
						err,
					)
				} else if !maps.Equal(gotHXLocation, tc.wantHXLocationHeader) {
					t.Errorf(
						"got HX-Location header %+v, want %+v",
						gotHXLocation,
						tc.wantHXLocationHeader,
					)
				}
			} else if gotHXLocationHeader != "" {
				t.Errorf("got HX-Location %q, want none", gotHXLocationHeader)
			}

			if vary := w.Header().Get("Vary"); vary != tc.wantVaryHeader {
				t.Errorf("got vary header %q, want %q", vary, tc.wantVaryHeader)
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

			if tc.students.storedSpaceID != tc.wantSpaceID {
				t.Errorf(
					"got spaceID %d, want %d",
					tc.students.storedSpaceID,
					tc.wantSpaceID,
				)
			}

			if tc.students.storedInput != tc.wantStudentInput {
				t.Errorf(
					"got student input %+v, want %+v",
					tc.students.storedInput,
					tc.wantStudentInput,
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
