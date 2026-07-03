# rate-limiter

A distributed HTTP rate limiter in Go, backed by Redis. Implements a sliding window
algorithm via an atomic Lua script, exposed as composable HTTP middleware.

## Why this exists

Rate limiting is a deceptively simple-sounding problem that gets interesting fast
once you think about distributed correctness: how do you count requests atomically
across multiple service instances without a distributed lock? This project implements
one answer to that question clearly and tests it at the seams that matter.

## Why sliding window

Three common algorithms, and why this project chose sliding window:

| Algorithm | How it works | Problem |
|---|---|---|
| **Fixed window** | Counter resets at clock boundaries (every minute on the minute) | Burst vulnerability: a client can send `limit` requests at :59 and `limit` more at :00, doubling the effective rate at the boundary |
| **Token bucket** | A bucket fills at a fixed rate; each request consumes a token | Allows bursting up to bucket capacity; harder to reason about in a distributed context without careful implementation |
| **Sliding window** | Counts requests in a rolling window anchored to now, not the clock | Slightly higher Redis memory usage (one sorted set entry per request vs one counter), but eliminates the boundary burst entirely |

The sliding window is the right default for an auth or API gateway context where
the attack surface for rate limit evasion is worth closing. The fixed window's burst
window is a real exploit pattern used in credential stuffing.

## Architecture

```
main.go                    — wires config, Redis client, limiter, middleware, server
├── config/                — environment-based configuration
├── redis/                 — Redis client constructor with startup health check
├── limiter/
│   ├── limiter.go         — Limiter interface + Result type
│   └── sliding_window.go  — Redis sorted set + Lua script implementation
├── middleware/
│   └── ratelimit.go       — HTTP middleware, key extraction, X-RateLimit-* headers
├── handler/               — demo handlers (the limiter protects these)
├── testutil/              — FakeLimiter for middleware unit tests without Redis
└── scripts/               — load test script
```

## Why a Lua script

The core correctness problem: without atomicity, two concurrent requests from the
same key can both read a count of `limit - 1`, both conclude they're within the
limit, and both increment — allowing `limit + 1` requests through.

The naive fix is a distributed lock (SETNX-based or via Redlock), but a lock per
request is expensive and still has failure modes. Redis Lua scripts execute as a
single atomic unit on the Redis server: no locking, no round trips between the
check and the write. This is the standard solution for this class of problem and
is what production rate limiters (including parts of Okta and AWS API Gateway)
use under the hood.

## Fail-open design

When Redis is unavailable, the middleware logs the error and allows the request
through rather than returning 503. This is a deliberate tradeoff: a Redis outage
should degrade rate limiting, not take down the service. The alternative (fail
closed) means your Redis health directly gates your entire API, a single-point
dependency that's hard to justify for a best-effort protection mechanism.

This tradeoff should be a documented configuration option in a production version.

## Running locally

Requires Docker and Docker Compose.

```bash
docker compose up
```

Service available at `http://localhost:8080`. Default config: 10 requests per 60
seconds per IP.

**Test the limiter:**
```bash
./scripts/loadtest.sh
```

You'll see the first 10 requests succeed with decrementing `X-RateLimit-Remaining`
headers, then `429 Too Many Requests` for the rest.

**Run the unit tests** (no Redis needed):
```bash
go test ./...
```

## Response headers

Every response carries standard rate limit headers:

| Header | Meaning |
|---|---|
| `X-RateLimit-Limit` | Configured maximum requests per window |
| `X-RateLimit-Remaining` | Requests left in the current window |
| `X-RateLimit-Reset` | Unix timestamp when the window resets |
| `Retry-After` | Seconds to wait before retrying (429 responses only) |

## Configuration

| Env var | Default | Description |
|---|---|---|
| `REDIS_ADDR` | `localhost:6379` | Redis connection string |
| `RATE_LIMIT` | `10` | Max requests per window |
| `WINDOW_SIZE_SECONDS` | `60` | Sliding window duration in seconds |
| `SERVER_PORT` | `8080` | HTTP server port |

## Roadmap (natural extensions)

- Per-route limits (stricter limits on `/login` than `/api/data`, which is the
  real-world IAM use case; auth endpoints are the primary credential stuffing target)
- Key extraction by API key header or JWT subject in addition to IP
- Testcontainers-based integration tests for the Lua script against a real Redis
- Prometheus metrics endpoint (`/metrics`) exposing request counts and rejection rate
