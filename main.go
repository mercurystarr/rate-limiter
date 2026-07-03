package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mercurystarr/rate-limiter/config"
	"github.com/mercurystarr/rate-limiter/handler"
	"github.com/mercurystarr/rate-limiter/limiter"
	"github.com/mercurystarr/rate-limiter/middleware"
	redisclient "github.com/mercurystarr/rate-limiter/redis"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg := config.Load()

	redisClient, err := redisclient.New(cfg.RedisAddr)
	if err != nil {
		slog.Error("failed to connect to redis", "err", err)
		os.Exit(1)
	}
	defer redisClient.Close() // drains the connection pool on exit

	slog.Info("redis connected", "addr", cfg.RedisAddr)

	rateLimiter := limiter.NewSlidingWindowLimiter(redisClient, cfg.RateLimit, cfg.WindowSize)
	rateLimitMiddleware := middleware.RateLimit(rateLimiter, middleware.ByIP)

	mux := http.NewServeMux()
	mux.Handle("GET /ping", rateLimitMiddleware(http.HandlerFunc(handler.Ping)))
	mux.Handle("GET /status", rateLimitMiddleware(http.HandlerFunc(handler.Status)))

	server := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	// ListenAndServe blocks, so run it in a goroutine while main waits for a signal
	go func() {
		slog.Info("server starting", "port", cfg.ServerPort,
			"rate_limit", cfg.RateLimit,
			"window", cfg.WindowSize.String())
		// ErrServerClosed is expected on clean shutdown — not a real error
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	// blocks until SIGINT or SIGTERM arrives
	<-stop
	slog.Info("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		slog.Error("shutdown error", "err", err)
	}

	slog.Info("stopped")
}
