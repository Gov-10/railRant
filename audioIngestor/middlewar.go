package main

import (
	"log/slog"
	"net/http"
	"time"
)

func middle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		start := time.Now()
		next(w, r)
		slog.Info("http_method", "service", "audio_ingestor", "path", r.URL.Path, "method", r.Method, "duration_ms", time.Since(start).Milliseconds(), "remote_addr", r.RemoteAddr)
	}
}
