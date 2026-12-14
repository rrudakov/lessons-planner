package postgres_test

import (
	"errors"
	"testing"

	"github.com/rrudakov/lessons-planner/internal/postgres"
	"github.com/rrudakov/lessons-planner/internal/space"
)

func TestSpaceOldest(t *testing.T) {
	t.Run("empty db", func(t *testing.T) {
		r := postgres.NewSpaceRepository(rollbackOnlyTx(t))

		_, err := r.Oldest(t.Context())

		if !errors.Is(err, space.ErrNotFound) {
			t.Errorf("got err %v, want %v", err, space.ErrNotFound)
		}
	})

	t.Run("multiple spaces", func(t *testing.T) {
		tx := rollbackOnlyTx(t)
		r := postgres.NewSpaceRepository(tx)
		oldest := addSpace(t, tx, "oldest")
		_ = addSpace(t, tx, "newer")

		got, err := r.Oldest(t.Context())
		if err != nil {
			t.Fatalf("got error %v, want none", err)
		}

		if got != oldest {
			t.Errorf("got oldest space %+v, want %+v", got, oldest)
		}
	})
}
