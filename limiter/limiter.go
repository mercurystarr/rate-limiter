package limiter

import (
	"context"
	"time"
)

type Result struct {
	Allowed    bool
	Remaining  int
	RetryAfter time.Duration
	Limit      int
	ResetAt    time.Time
}

type Limiter interface {
	Allow(ctx context.Context, key string) (Result, error)
}
