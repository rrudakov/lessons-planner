// Package student provides service layer for the student domain.
package student

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"
)

// Service implements student use cases on top of a Repository.
type Service struct {
	repo Repository
}

// Repository defines available operations on students.
type Repository interface {
	List(ctx context.Context, spaceID int64) ([]Student, error)
	Create(ctx context.Context, spaceID int64, student Output) (Student, error)
}

// Student holds the student domain entity.
type Student struct {
	ID        int64
	FirstName string
	LastName  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewService creates a service baked by repo.
func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

const (
	maxLength = 200
)

// Input holds the unvalidated student fields.
type Input struct {
	FirstName string
	LastName  string
}

// Output holds the cleaned valid student fields.
type Output struct {
	FirstName string
	LastName  string
}

// ValidationError holds the validation error message per [Input]
// field.
type ValidationError struct {
	FirstName string
	LastName  string
}

func (e *ValidationError) Error() string {
	var errs []string

	if e.FirstName != "" {
		errs = append(errs, fmt.Sprintf("first name: %s", e.FirstName))
	}
	if e.LastName != "" {
		errs = append(errs, fmt.Sprintf("last name: %s", e.LastName))
	}

	return strings.Join(errs, "; ")
}

func validateString(s string) (result string, errMsg string) {
	result = strings.TrimSpace(s)

	if !utf8.ValidString(result) {
		return "", "Invalid"
	}
	if result == "" {
		return "", "Required"
	}
	if utf8.RuneCountInString(result) > maxLength {
		return "", fmt.Sprintf("Must be at most %d characters", maxLength)
	}
	return result, ""
}

// Validate returns the cleaned values with a nil error or a
// [ValidationError].
func Validate(i Input) (Output, error) {
	firstName, firstNameMsg := validateString(i.FirstName)
	lastName, lastNameMsg := validateString(i.LastName)

	if firstNameMsg != "" || lastNameMsg != "" {
		return Output{}, &ValidationError{
			FirstName: firstNameMsg,
			LastName:  lastNameMsg,
		}
	}
	return Output{FirstName: firstName, LastName: lastName}, nil
}

// Create validates the input and stores a new student on successful
// validation.
func (s *Service) Create(ctx context.Context, spaceID int64, i Input) (Student, error) {
	out, err := Validate(i)
	if err != nil {
		return Student{}, err
	}

	student, err := s.repo.Create(ctx, spaceID, out)
	if err != nil {
		return Student{}, fmt.Errorf("create student: %w", err)
	}
	return student, nil
}

// List returns all students from the repo.
func (s *Service) List(ctx context.Context, spaceID int64) ([]Student, error) {
	students, err := s.repo.List(ctx, spaceID)
	if err != nil {
		return nil, fmt.Errorf("list students: %w", err)
	}
	return students, nil
}
