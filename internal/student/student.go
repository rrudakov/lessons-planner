// Package student provides types and helpers for the student domain.
package student

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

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
