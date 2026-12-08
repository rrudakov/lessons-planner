package space_test

import (
	"context"
	"errors"
	"testing"

	"github.com/rrudakov/lessons-planner/internal/space"
)

type testRepo struct {
	repoErr   error
	repoSpace space.Space
}

func (r *testRepo) Oldest(_ context.Context) (space.Space, error) {
	return r.repoSpace, r.repoErr
}

func TestCurrent(t *testing.T) {
	fakeSpace := space.Space{
		ID:          123,
		DisplayName: "cool schoool",
	}
	fakeErr := errors.New("foo")
	testCases := []struct {
		name      string
		repo      *testRepo
		wantSpace space.Space
		wantErr   error
	}{
		{
			name: "success",
			repo: &testRepo{
				repoSpace: fakeSpace,
			},
			wantSpace: fakeSpace,
		},
		{
			name: "error",
			repo: &testRepo{
				repoErr:   fakeErr,
				repoSpace: fakeSpace,
			},
			wantErr: fakeErr,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			s := space.NewService(tc.repo)
			got, err := s.Current(context.Background())

			if got != tc.wantSpace {
				t.Errorf("got space %+v, want %+v", got, tc.wantSpace)
			}

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("got err %v, want %v", err, tc.wantErr)
			}
		})
	}
}
