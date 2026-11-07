// Package currentspace provides functions to carry the current space
// ID to the context.
package currentspace

import "context"

type currentSpaceKey struct{}

// NewContext returns a new context with the current space ID set as a
// value.  To access the id use [FromContext] function.
func NewContext(ctx context.Context, spaceID int64) context.Context {
	return context.WithValue(ctx, currentSpaceKey{}, spaceID)
}

// FromContext tries to fetch the current space ID from the provided
// ctx and return it as an int64.  If value is missing the second
// returned values is false.
func FromContext(ctx context.Context) (int64, bool) {
	spaceID, ok := ctx.Value(currentSpaceKey{}).(int64)
	return spaceID, ok
}
