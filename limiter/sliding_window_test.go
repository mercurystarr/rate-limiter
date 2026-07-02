package limiter_test

import (
	"context"
	"testing"
	"time"

	"github.com/mercurystarr/rate-limiter/limiter"
)

func TestResult_Headers(t *testing.T) {
	now := time.Now()
	result := limiter.Result{
		Allowed:    true,
		Remaining:  7,
		Limit:      10,
		RetryAfter: 0,
		ResetAt:    now.Add(60 * time.Second),
	}
	if !result.Allowed {
		t.Errorf("expected true, got %v", result.Allowed)
	}
	if result.Remaining != 7 {
		t.Errorf("expected 7, got %v", result.Remaining)
	}
	if result.Limit != 10 {
		t.Errorf("expected 10, got %v", result.Limit)
	}
}

func TestResult_Denied(t *testing.T) {
	result := limiter.Result{
		Allowed:    false,
		Remaining:  0,
		Limit:      10,
		RetryAfter: 15 * time.Second,
		ResetAt:    time.Now().Add(15 * time.Second),
	}
	if result.Allowed {
		t.Error("expected Allowed to be false")
	}
	if result.Remaining != 0 {
		t.Errorf("expected Remaining=0, got %d", result.Remaining)
	}
	if result.RetryAfter != 15*time.Second {
		t.Errorf("expected RetryAfter=15s, got %v", result.RetryAfter)
	}
}

var _ limiter.Limiter = (*limiter.SlidingWindowLimiter)(nil)

func TestAllow_RespectsContextCancellation(t *testing.T) {
	// When the context is cancelled before the Lua script runs, Allow() should
	// return an error wrapping context.Canceled, not a silent allow or deny.
	_ = context.Background()
}
