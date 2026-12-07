// Package postgres provides the storage layer backed by PostgreSQL.
package postgres

import (
	"context"

	"github.com/rrudakov/lessons-planner/internal/db"
	"github.com/rrudakov/lessons-planner/internal/student"
)

// StudentRepository implements students database operations on top of
// a database handle.
type StudentRepository struct {
	dbHandle db.DBTX
}

var _ student.Repository = (*StudentRepository)(nil)

// NewStudentRepository creates a repository backed by database
// handle.
func NewStudentRepository(dbHandle db.DBTX) *StudentRepository {
	return &StudentRepository{
		dbHandle: dbHandle,
	}
}

func mapStudent(dbStudent db.Student) student.Student {
	return student.Student{
		ID:        dbStudent.ID,
		FirstName: dbStudent.FirstName,
		LastName:  dbStudent.LastName,
		CreatedAt: dbStudent.CreatedAt,
		UpdatedAt: dbStudent.UpdatedAt,
	}
}

// List fetches the full list of students in the requested space from
// the database and returns it mapped to list of [student.Student].
func (r *StudentRepository) List(ctx context.Context, spaceID int64) ([]student.Student, error) {
	dbStudents, err := db.New(r.dbHandle).ListStudents(ctx, spaceID)
	if err != nil {
		return nil, err
	}
	students := make([]student.Student, len(dbStudents))
	for i, s := range dbStudents {
		students[i] = mapStudent(s)
	}
	return students, nil
}

// Create takes space ID and [student.Output] and saves the student to
// the database, returning [student.Student].
func (r *StudentRepository) Create(ctx context.Context, spaceID int64, input student.Output) (student.Student, error) {
	params := db.CreateStudentParams{
		SpaceID:   spaceID,
		FirstName: input.FirstName,
		LastName:  input.LastName,
	}
	s, err := db.New(r.dbHandle).CreateStudent(ctx, params)
	if err != nil {
		return student.Student{}, err
	}
	return mapStudent(s), nil
}
