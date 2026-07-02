package testutil

import (
	"context"
	"time"

	"github.com/mercurystarr/rate-limiter/limiter"
)

type FakeLimiter struct {
	AllowNext   bool
	ReturnError error
	Calls       []string
}

func NewFakeLimiter(allowNext bool) *FakeLimiter {
	return &FakeLimiter{
		AllowNext: allowNext,
	}
}

func (f *FakeLimiter) Allow(_ context.Context, key string) (limiter.Result, error) {
	f.Calls = append(f.Calls, key)

	if f.ReturnError != nil {
		return limiter.Result{}, f.ReturnError
	}

	if f.AllowNext {
		return limiter.Result{
			Allowed:   true,
			Remaining: 5,
			Limit:     10,
			ResetAt:   time.Now().Add(60 * time.Second),
		}, nil
	}
	return limiter.Result{
		Allowed:    false,
		Remaining:  0,
		Limit:      10,
		RetryAfter: 15 * time.Second,
		ResetAt:    time.Now().Add(15 * time.Second),
	}, nil
}

var _ limiter.Limiter = (*FakeLimiter)(nil)
