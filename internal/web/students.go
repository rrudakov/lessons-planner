package web

import (
	"context"
	"errors"
	"net/http"

	"github.com/rrudakov/lessons-planner/internal/db"
	"github.com/rrudakov/lessons-planner/internal/student"
	"github.com/rrudakov/lessons-planner/internal/view"
)

const maxStudentBodySize = 4096

type studentsStore interface {
	ListStudents(ctx context.Context, spaceID int64) ([]db.Student, error)
	CreateStudent(ctx context.Context, arg db.CreateStudentParams) (db.Student, error)
}

func (e *env) getStudentsList(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	spaceID := mustFetchCurrentSpaceID(ctx)
	students, err := e.students.ListStudents(ctx, spaceID)
	if err != nil {
		return newServerError(err, "List students database error")
	}
	viewStudents := make([]view.Student, len(students))
	for i, s := range students {
		viewStudents[i] = view.Student{
			FirstName: s.FirstName,
			LastName:  s.LastName,
		}
	}
	if isHTMX(w, r) {
		return e.render(ctx, w, view.HXStudentsList(viewStudents), http.StatusOK)
	}
	return e.render(ctx, w, view.StudentsListPage(viewStudents), http.StatusOK)
}

func (e *env) getCreateStudentForm(w http.ResponseWriter, r *http.Request) error {
	form := view.StudentForm{}
	return e.render(r.Context(), w, view.CreateStudentPage(form), http.StatusOK)
}

func (e *env) createStudent(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()
	spaceID := mustFetchCurrentSpaceID(ctx)
	r.Body = http.MaxBytesReader(w, r.Body, maxStudentBodySize)
	err := r.ParseForm()
	if sizeErr, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return newClientError(sizeErr, http.StatusRequestEntityTooLarge, "Request body is too large")
	}
	if err != nil {
		return newClientError(err, http.StatusBadRequest, "Create student request parsing error")
	}

	input := student.Input{
		FirstName: r.PostForm.Get(view.FieldStudentFirstName),
		LastName:  r.PostForm.Get(view.FieldStudentLastName),
	}
	out, err := student.Validate(input)
	if studentErr, ok := errors.AsType[*student.ValidationError](err); ok {
		form := view.StudentForm{
			FirstName: view.Field{Value: input.FirstName, ErrorMessage: studentErr.FirstName},
			LastName:  view.Field{Value: input.LastName, ErrorMessage: studentErr.LastName},
		}
		if isHTMX(w, r) {
			return e.render(ctx, w, view.HXCreateStudentForm(form), http.StatusUnprocessableEntity)
		}
		return e.render(ctx, w, view.CreateStudentPage(form), http.StatusUnprocessableEntity)
	}

	if err != nil {
		return newServerError(err, "Unexpected error during student input validation")
	}

	studentParams := db.CreateStudentParams{
		SpaceID:   spaceID,
		FirstName: out.FirstName,
		LastName:  out.LastName,
	}
	_, err = e.students.CreateStudent(ctx, studentParams)
	if err != nil {
		return newServerError(err, "Create student database error")
	}

	if isHTMX(w, r) {
		if err := setHXLocation(w, "/students", view.AppIDSelector); err != nil {
			return newServerError(err, "Unable to encode HX-Location as JSON")
		}
		w.WriteHeader(http.StatusCreated)
		return nil
	}
	http.Redirect(w, r, "/students", http.StatusSeeOther)
	return nil
}
