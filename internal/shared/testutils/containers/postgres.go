package containers

import (
	"context"
	"errors"
)

// ErrUnavailable indicates that the PostgreSQL test container is stubbed out
// (testcontainers-go dependency removed). Restore the real implementation when
// the dependency can be resolved again.
var ErrUnavailable = errors.New("postgres test container is unavailable: testcontainers-go is stubbed")

// ConnectionString returns the PostgreSQL connection string from the shared container.
// Currently stubbed; always returns ErrUnavailable.
func ConnectionString(ctx context.Context) (string, error) {
	_ = ctx
	return "", ErrUnavailable
}

// Terminate stops the shared PostgreSQL container.
// Currently stubbed; always succeeds as a no-op.
func Terminate(ctx context.Context) error {
	_ = ctx
	return nil
}
