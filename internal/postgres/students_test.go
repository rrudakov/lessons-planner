package postgres_test

import (
	"testing"

	"github.com/rrudakov/lessons-planner/internal/postgres"
	"github.com/rrudakov/lessons-planner/internal/student"
)

func TestStudentCreate(t *testing.T) {
	t.Run("created", func(t *testing.T) {
		tx := rollbackOnlyTx(t)
		r := postgres.NewStudentRepository(tx)
		spc := addSpace(t, tx, "oldest")
		output := student.Output{
			FirstName: "John",
			LastName:  "Doe",
		}
		s, err := r.Create(t.Context(), spc.ID, output)
		if err != nil {
			t.Fatalf("got error %v, want none", err)
		}

		if s.ID <= 0 {
			t.Errorf("got student ID %d, want a positive integer", s.ID)
		}

		if s.FirstName != output.FirstName {
			t.Errorf("got first name %q, want %q", s.FirstName, output.FirstName)
		}

		if s.LastName != output.LastName {
			t.Errorf("got last name %q, want %q", s.LastName, output.LastName)
		}

		if s.CreatedAt.IsZero() {
			t.Errorf("got created at %v, want it to be non-zero", s.CreatedAt)
		}

		if s.UpdatedAt.IsZero() {
			t.Errorf("got updated at %v, want it to be non-zero", s.UpdatedAt)
		}

		if !s.CreatedAt.Equal(s.UpdatedAt) {
			t.Error("expect created at and updated at to be the same")
		}
	})

	t.Run("non-existing space", func(t *testing.T) {
		r := postgres.NewStudentRepository(rollbackOnlyTx(t))
		_, err := r.Create(t.Context(), -1, student.Output{
			FirstName: "John",
			LastName:  "Doe",
		})

		if err == nil {
			t.Error("got no error, want some")
		}
	})
}

func TestStudentList(t *testing.T) {
	t.Run("empty database", func(t *testing.T) {
		tx := rollbackOnlyTx(t)
		r := postgres.NewStudentRepository(tx)
		spc := addSpace(t, tx, "oldest")
		s, err := r.List(t.Context(), spc.ID)
		if err != nil {
			t.Fatalf("got error %v, want none", err)
		}

		if len(s) > 0 {
			t.Errorf("got students %+v, want an empty slice", s)
		}
	})

	t.Run("non-empty database", func(t *testing.T) {
		tx := rollbackOnlyTx(t)
		r := postgres.NewStudentRepository(tx)
		spc1 := addSpace(t, tx, "oldest")
		s1 := addStudent(t, tx, spc1.ID, "Varg", "Vikernes")
		s2 := addStudent(t, tx, spc1.ID, "Peter", "Steel")
		s3 := addStudent(t, tx, spc1.ID, "Peter", "Kvarforth")

		spc2 := addSpace(t, tx, "newer")
		_ = addStudent(t, tx, spc2.ID, "Justin", "Bieber")

		l, err := r.List(t.Context(), spc1.ID)
		if err != nil {
			t.Fatalf("got error %v, want none", err)
		}

		if len(l) != 3 {
			t.Fatalf("got slice of length %d, want 3", len(l))
		}

		wantSlice := []student.Student{s3, s2, s1}

		for i, got := range l {
			want := wantSlice[i]

			if got.ID != want.ID {
				t.Errorf("got id %d, want %d", got.ID, want.ID)
			}

			if got.FirstName != want.FirstName {
				t.Errorf("got first name %q, want %q", got.FirstName, want.FirstName)
			}

			if got.LastName != want.LastName {
				t.Errorf("got last name %q, want %q", got.LastName, want.LastName)
			}
		}
	})
}
