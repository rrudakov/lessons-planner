package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/rrudakov/lessons-planner/internal/db"
	"github.com/rrudakov/lessons-planner/internal/student"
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
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	for _, student := range students {
		_, err = fmt.Fprintf(
			w, "#%d: First name: %s, Last name: %s\n",
			student.ID,
			student.FirstName,
			student.LastName,
		)
		if err != nil {
			e.logger.WarnContext(ctx, "Unable to write response", "error", err)
			break
		}
	}
	return nil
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
		FirstName: r.PostForm.Get("firstName"),
		LastName:  r.PostForm.Get("lastName"),
	}
	out, err := student.Validate(input)
	if studentErr, ok := errors.AsType[*student.ValidationError](err); ok {
		return newClientError(studentErr, http.StatusUnprocessableEntity, "Student is invalid")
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
	http.Redirect(w, r, "/students", http.StatusSeeOther)
	return nil
}
