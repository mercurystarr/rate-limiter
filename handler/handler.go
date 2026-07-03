package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"
)

func Ping(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(map[string]any{
		"message": "pong",
		"time":    time.Now().UTC(),
	})
	if err != nil {
		slog.Error("failed to encode response", "err", err)
	}
}

func Status(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(map[string]any{
		"status": "ok",
	})
	if err != nil {
		slog.Error("failed to encode response", "err", err)
	}
}
