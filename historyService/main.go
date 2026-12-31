package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

var db *pgxpool.Pool
var ctx = context.Background()
var err error

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)
	if loadErr := godotenv.Load(); loadErr != nil {
		slog.Error("load_env_vars", "error", loadErr.Error())
		os.Exit(1)
	}
	conn := os.Getenv("DB_URL")
	db, err = pgxpool.New(ctx, conn)
	if err != nil {
		slog.Error("db_connection_error", "error", err.Error())
		os.Exit(1)
	}
	if pingErr := db.Ping(ctx); pingErr != nil {
		slog.Warn("db_ping_error", "error", pingErr.Error())
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", hismidle(http.HandlerFunc(rootHandle)))
	if err := http.ListenAndServe(":8001", mux); err != nil {
		slog.Error("server_start_error", "error", err.Error())
		os.Exit(1)
	}
}
func rootHandle(w http.ResponseWriter, r *http.Request) {
	dbStatus := "up"
	if pinErr := db.Ping(r.Context()); pinErr != nil {
		slog.Warn("db_ping_error", "error", pinErr.Error())
		dbStatus = "down"
	}
	json.NewEncoder(w).Encode(map[string]string{"db_status": dbStatus, "status": "OK"})
}
