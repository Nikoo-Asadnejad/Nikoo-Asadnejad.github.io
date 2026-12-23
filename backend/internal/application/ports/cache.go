package ports

import (
	"context"
	"time"
)

type Cache interface {
	Generation(context.Context) (string, error)
	Get(context.Context, string) ([]byte, error)
	Set(context.Context, string, []byte, time.Duration) error
	Invalidate(context.Context) error
	Ping(context.Context) error
}
