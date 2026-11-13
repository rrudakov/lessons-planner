package web

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/rrudakov/lessons-planner/internal/db"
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
		return newInternalServerError(err, "List students database error")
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
		return &appError{
			err:     sizeErr,
			message: "Request body is too large",
			code:    http.StatusRequestEntityTooLarge,
		}
	}
	if err != nil {
		return newBadRequestError(err, "Create student request parsing error")
	}

	firstName := r.PostForm.Get("firstName")
	lastName := r.PostForm.Get("lastName")

	studentParams := db.CreateStudentParams{
		SpaceID:   spaceID,
		FirstName: firstName,
		LastName:  lastName,
	}
	_, err = e.students.CreateStudent(ctx, studentParams)
	if err != nil {
		return newInternalServerError(err, "Create student database error")
	}
	http.Redirect(w, r, "/students", http.StatusSeeOther)
	return nil
}
