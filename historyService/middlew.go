package main

import (
	"log/slog"
	"net/http"
	"time"
)

func hismidle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		start := time.Now()
		next(w, r)
		service := "history_service"
		slog.Info("http_request", "service", service, "path", r.URL.Path, "method", r.Method, "duration_ms", time.Since(start).Milliseconds(), "remote_addr", r.RemoteAddr)
	}
}
