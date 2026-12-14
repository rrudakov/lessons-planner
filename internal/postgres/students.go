// Package postgres provides the storage layer backed by PostgreSQL.
package postgres

import (
	"context"

	"github.com/rrudakov/lessons-planner/internal/db"
	"github.com/rrudakov/lessons-planner/internal/student"
)

// StudentRepository implements students database operations on top of
// database queries.
type StudentRepository struct {
	queries *db.Queries
}

var _ student.Repository = (*StudentRepository)(nil)

// NewStudentRepository creates a repository backed by database
// handle.
func NewStudentRepository(dbHandle db.DBTX) *StudentRepository {
	return &StudentRepository{
		queries: db.New(dbHandle),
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
// The results are ordered by first name, last name and ID.
func (r *StudentRepository) List(ctx context.Context, spaceID int64) ([]student.Student, error) {
	dbStudents, err := r.queries.ListStudents(ctx, spaceID)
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
	s, err := r.queries.CreateStudent(ctx, params)
	if err != nil {
		return student.Student{}, err
	}
	return mapStudent(s), nil
}
