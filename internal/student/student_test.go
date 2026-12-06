package student

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

const testSpaceID = 12345

func TestValidate(t *testing.T) {
	testCases := []struct {
		name       string
		input      Input
		wantOutput Output
		wantErr    *ValidationError
	}{
		{
			name:       "valid input",
			input:      Input{FirstName: "  John ", LastName: "Doe"},
			wantOutput: Output{FirstName: "John", LastName: "Doe"},
		},
		{
			name:    "whitespace only",
			input:   Input{FirstName: " ", LastName: "\t\n"},
			wantErr: &ValidationError{FirstName: "Required", LastName: "Required"},
		},
		{
			name:    "only last name is invalid",
			input:   Input{FirstName: "John"},
			wantErr: &ValidationError{LastName: "Required"},
		},
		{
			name:    "only first name is invalid",
			input:   Input{LastName: "Doe"},
			wantErr: &ValidationError{FirstName: "Required"},
		},
		{
			name: "exactly maxLength",
			input: Input{
				FirstName: strings.Repeat("Ж", maxLength),
				LastName:  fmt.Sprintf(" %s \n", strings.Repeat("Ё", maxLength)),
			},
			wantOutput: Output{
				FirstName: strings.Repeat("Ж", maxLength),
				LastName:  strings.Repeat("Ё", maxLength),
			},
		},
		{
			name: "maxLength + 1 character",
			input: Input{
				FirstName: strings.Repeat("Ж", maxLength+1),
				LastName:  strings.Repeat("Ё", maxLength+1),
			},
			wantErr: &ValidationError{
				FirstName: fmt.Sprintf("Must be at most %d characters", maxLength),
				LastName:  fmt.Sprintf("Must be at most %d characters", maxLength),
			},
		},
		{
			name: "invalid UTF-8",
			input: Input{
				FirstName: "John",
				LastName:  "\xff",
			},
			wantErr: &ValidationError{
				LastName: "Invalid",
			},
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			output, err := Validate(tc.input)

			if output != tc.wantOutput {
				t.Errorf("got output %+v, want %+v", output, tc.wantOutput)
			}

			if tc.wantErr == nil && err != nil {
				t.Errorf("got err %+v, want nil", err)
			}

			if tc.wantErr != nil {
				validationErr, ok := errors.AsType[*ValidationError](err)

				if !ok {
					t.Fatalf("got err %+v, want ValidationError", err)
				}

				if *validationErr != *tc.wantErr {
					t.Errorf("got err %+v, want %+v", validationErr, tc.wantErr)
				}
			}
		})
	}
}

func TestValidationError_Error(t *testing.T) {
	testCases := []struct {
		name string
		err  *ValidationError
		want string
	}{
		{
			name: "empty struct",
			err:  &ValidationError{},
			want: "",
		},
		{
			name: "just first name",
			err:  &ValidationError{FirstName: "Required"},
			want: "first name: Required",
		},
		{
			name: "just last name",
			err:  &ValidationError{LastName: "Invalid"},
			want: "last name: Invalid",
		},
		{
			name: "both",
			err:  &ValidationError{FirstName: "Required", LastName: "Invalid"},
			want: "first name: Required; last name: Invalid",
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.err.Error()

			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

type testRepo struct {
	storedSpaceID int64
	createIn      Output
	createOut     Student
	createErr     error
	listOut       []Student
	listErr       error
}

func (r *testRepo) Create(_ context.Context, spaceID int64, student Output) (Student, error) {
	r.storedSpaceID = spaceID
	r.createIn = student
	return r.createOut, r.createErr
}

func (r *testRepo) List(_ context.Context, spaceID int64) ([]Student, error) {
	r.storedSpaceID = spaceID
	return r.listOut, r.listErr
}

func TestList(t *testing.T) {
	dbErr := errors.New("list students error")
	dbOut := []Student{
		{
			ID:        123,
			FirstName: "John",
			LastName:  "Doe",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        234,
			FirstName: "Nick",
			LastName:  "Holmes",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}
	testCases := []struct {
		name        string
		repo        *testRepo
		wantSpaceID int64
		wantResult  []Student
		wantErr     error
	}{
		{
			name: "database error",
			repo: &testRepo{
				listErr: dbErr,
			},
			wantSpaceID: testSpaceID,
			wantResult:  nil,
			wantErr:     dbErr,
		},
		{
			name: "successful result",
			repo: &testRepo{
				listOut: dbOut,
			},
			wantSpaceID: testSpaceID,
			wantResult:  dbOut,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := NewService(tc.repo)
			ctx := context.Background()
			res, err := s.List(ctx, testSpaceID)

			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Errorf("got err %v, want %v", err, tc.wantErr)
				}
			} else if err != nil {
				t.Errorf("got err %v, want none", err)
			}

			if !slices.Equal(res, tc.wantResult) {
				t.Errorf("got result %+v, want %+v", res, tc.wantResult)
			}

			if tc.repo.storedSpaceID != tc.wantSpaceID {
				t.Errorf("repo was called with spaceID %d, want %d", tc.repo.storedSpaceID, tc.wantSpaceID)
			}
		})
	}
}

func TestCreate(t *testing.T) {
	dbErr := errors.New("create student error")
	student := Student{
		ID:        123,
		FirstName: "John",
		LastName:  "Doe",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	validInput := Input{
		FirstName: "John",
		LastName:  "Doe",
	}
	validOutput := Output{
		FirstName: "John",
		LastName:  "Doe",
	}
	testCases := []struct {
		name              string
		repo              *testRepo
		input             Input
		wantResult        Student
		wantValidationErr *ValidationError
		wantErr           error
		wantSpaceID       int64
		wantInput         Output
	}{
		{
			name:       "invalid input",
			repo:       &testRepo{},
			input:      Input{},
			wantResult: Student{},
			wantValidationErr: &ValidationError{
				FirstName: "Required",
				LastName:  "Required",
			},
		},
		{
			name: "database error",
			repo: &testRepo{
				createErr: dbErr,
			},
			input:       validInput,
			wantErr:     dbErr,
			wantSpaceID: testSpaceID,
			wantInput:   validOutput,
		},
		{
			name: "successful result",
			repo: &testRepo{
				createOut: student,
			},
			input:       validInput,
			wantResult:  student,
			wantSpaceID: testSpaceID,
			wantInput:   validOutput,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			s := NewService(tc.repo)
			student, err := s.Create(ctx, testSpaceID, tc.input)

			if student != tc.wantResult {
				t.Errorf("got result %+v, want %+v", student, tc.wantResult)
			}

			if tc.wantValidationErr != nil {
				validationErr, ok := errors.AsType[*ValidationError](err)
				if !ok {
					t.Errorf("got err %v, want validation error", err)
				} else if *validationErr != *tc.wantValidationErr {
					t.Errorf("got validation error %v, want %v", *validationErr, *tc.wantValidationErr)
				}
			}

			if tc.wantErr != nil && !errors.Is(err, tc.wantErr) {
				t.Errorf("got err %v, want %v", err, tc.wantErr)
			}

			if tc.wantErr == nil && tc.wantValidationErr == nil && err != nil {
				t.Errorf("got err %v, want none", err)
			}

			if tc.repo.storedSpaceID != tc.wantSpaceID {
				t.Errorf("repo was called with spaceID %d, want %d", tc.repo.storedSpaceID, tc.wantSpaceID)
			}

			if tc.repo.createIn != tc.wantInput {
				t.Errorf("repo was called with input %+v, want %+v", tc.repo.createIn, tc.wantInput)
			}
		})
	}
}
