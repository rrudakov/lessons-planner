package student

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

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
