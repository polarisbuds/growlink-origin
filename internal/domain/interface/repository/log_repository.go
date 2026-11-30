package repository_interface

import (
	"context"
	"io"
	"time"
)

type LogRepository interface {
	ListByFilter(ctx context.Context, prefixes []string, from, to time.Time) ([]string, error)
	Open(ctx context.Context, name string) (io.ReadCloser, error)
	Close() error
}
