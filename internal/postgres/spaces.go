package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/rrudakov/lessons-planner/internal/db"
	"github.com/rrudakov/lessons-planner/internal/space"
)

// SpaceRepository implements spaces database operations on top of
// database queries.
type SpaceRepository struct {
	queries *db.Queries
}

var _ space.Repository = (*SpaceRepository)(nil)

// NewSpaceRepository creates a repository backed by database handle.
func NewSpaceRepository(dbHandle db.DBTX) *SpaceRepository {
	return &SpaceRepository{
		queries: db.New(dbHandle),
	}
}

// Oldest implements [space.Repository].
func (r *SpaceRepository) Oldest(ctx context.Context) (space.Space, error) {
	dbSpace, err := r.queries.GetOldestSpace(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return space.Space{}, fmt.Errorf("%w: %w", space.ErrNotFound, err)
	}
	if err != nil {
		return space.Space{}, err
	}
	return mapSpace(dbSpace), nil
}

func mapSpace(dbSpace db.Space) space.Space {
	return space.Space{
		ID:          dbSpace.ID,
		DisplayName: dbSpace.DisplayName,
	}
}
