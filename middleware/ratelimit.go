package middleware

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/mercurystarr/rate-limiter/limiter"
)

type KeyExtractorFunc func(r *http.Request) string

// ByIP - Behind a load balancer, RemoteAddr is the proxy's IP, not the client's.
// For a production version we should read X-Forwarded-For instead
func ByIP(r *http.Request) string {
	host := r.RemoteAddr
	for i := len(host) - 1; i >= 0; i-- {
		if host[i] == ':' {
			return host[:i]
		}
	}
	return host
}

func RateLimit(l limiter.Limiter, extractKey KeyExtractorFunc) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := extractKey(r)

			result, err := l.Allow(r.Context(), key)

			if err != nil {
				slog.Error("rate limiter error, failing open", "err", err, "key", key)
				next.ServeHTTP(w, r)
				return
			}

			setRateLimitHeaders(w, result)

			if !result.Allowed {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Retry-After", strconv.Itoa(int(result.RetryAfter.Seconds())))
				w.WriteHeader(http.StatusTooManyRequests)
				_ = json.NewEncoder(w).Encode(map[string]string{
					"error":       "rate limit exceeded",
					"retry_after": fmt.Sprintf("%.1fs", result.RetryAfter.Seconds()),
				})
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func setRateLimitHeaders(w http.ResponseWriter, result limiter.Result) {
	w.Header().Set("X-RateLimit-Limit", strconv.Itoa(int(result.Limit)))
	w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(int(result.Remaining)))
	w.Header().Set("X-RateLimit-Reset", result.ResetAt.Format(http.TimeFormat))

	if !result.Allowed && result.RetryAfter > 0 {
		w.Header().Set("X-RateLimit-Retry-After", fmt.Sprintf("%.1f", result.RetryAfter.Seconds()))
	}

	_ = time.Now()
}
