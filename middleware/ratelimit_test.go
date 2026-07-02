package middleware_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mercurystarr/rate-limiter/middleware"
	"github.com/mercurystarr/rate-limiter/testutil"
)

func TestRateLimit_AllowedRequest(t *testing.T) {
	fake := testutil.NewFakeLimiter(true) // AllowNext = true
	mw := middleware.RateLimit(fake, middleware.ByIP)

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.RemoteAddr = "192.168.1.1:12345"
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
	if rec.Header().Get("X-RateLimit-Limit") == "" {
		t.Error("expected X-RateLimit-Limit header to be set")
	}
	if rec.Header().Get("X-RateLimit-Remaining") == "" {
		t.Error("expected X-RateLimit-Remaining header to be set")
	}
}

func TestRateLimit_DeniedRequest(t *testing.T) {
	fake := testutil.NewFakeLimiter(false) // AllowNext = false
	mw := middleware.RateLimit(fake, middleware.ByIP)

	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("handler should not be called when rate limited")
	}))

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.RemoteAddr = "10.0.0.1:9999"
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("expected 429, got %d", rec.Code)
	}
	if rec.Header().Get("Retry-After") == "" {
		t.Error("expected Retry-After header to be set")
	}

	var body map[string]string
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("could not decode response body: %v", err)
	}
	if body["error"] != "rate limit exceeded" {
		t.Errorf("unexpected error message: %s", body["error"])
	}
}

func TestRateLimit_FailOpen_OnLimiterError(t *testing.T) {
	fake := testutil.NewFakeLimiter(false)
	fake.ReturnError = errors.New("redis: connection refused")

	handlerCalled := false
	mw := middleware.RateLimit(fake, middleware.ByIP)
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlerCalled = true
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	req.RemoteAddr = "10.0.0.2:8888"
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !handlerCalled {
		t.Error("handler should be called when rate limiter returns an error")
	}
	if rec.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", rec.Code)
	}
}

func TestByIP_StripsPort(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "203.0.113.42:54321"

	key := middleware.ByIP(req)
	if key != "203.0.113.42" {
		t.Errorf("expected IP without port, got %q", key)
	}
}
