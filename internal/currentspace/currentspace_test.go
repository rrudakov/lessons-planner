package currentspace_test

import (
	"context"
	"testing"

	"github.com/rrudakov/lessons-planner/internal/currentspace"
)

func TestNewContext(t *testing.T) {
	ctx := context.Background()
	spaceID := int64(20)
	newCtx := currentspace.NewContext(ctx, spaceID)

	got, ok := currentspace.FromContext(newCtx)

	if got != spaceID {
		t.Errorf("got current space ID in new context %d, want %d", got, spaceID)
	}

	if !ok {
		t.Errorf("got ok %t, want true", ok)
	}
}

func TestFromContext(t *testing.T) {
	testCases := []struct {
		name      string
		ctx       context.Context
		wantOK    bool
		wantValue int64
	}{
		{
			name:      "empty context",
			ctx:       context.Background(),
			wantOK:    false,
			wantValue: 0,
		},
		{
			name:      "non-empty context",
			ctx:       currentspace.NewContext(context.Background(), 20),
			wantOK:    true,
			wantValue: 20,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := currentspace.FromContext(tc.ctx)

			if ok != tc.wantOK {
				t.Errorf("got ok %t, want %t", ok, tc.wantOK)
			}

			if got != tc.wantValue {
				t.Errorf("got current space in the context %d, want %d", got, tc.wantValue)
			}
		})
	}
}
