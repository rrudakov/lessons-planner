// Package space provides service layer for the space domain.
package space

import (
	"context"
	"errors"
	"fmt"
)

// ErrNotFound is returned when space is not found.
var ErrNotFound = errors.New("space not found")

// Service implements space use cases on top of a Repository.
type Service struct {
	repo Repository
}

// Repository defines available operations on spaces.
type Repository interface {
	Oldest(ctx context.Context) (Space, error)
}

// Space holds the space domain entity.
type Space struct {
	ID          int64
	DisplayName string
}

// NewService creates a service backed by repo.
func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

// Current returns the oldest space.
func (s *Service) Current(ctx context.Context) (Space, error) {
	space, err := s.repo.Oldest(ctx)
	if err != nil {
		return Space{}, fmt.Errorf("get current space: %w", err)
	}

	return space, nil
}
