//Updates the audio_file table and history table..Different databases
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)
var err error
var db *pgxpool.Pool
var db1 *pgxpool.Pool
var err1 error
var ctx = context.Background()
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level:slog.LevelInfo,}))
	slog.SetDefault(logger)
	if err := godotenv.Load(); err != nil{
		slog.Error("error_loading_vars", "error", err.Error())
		os.Exit(1)
	}
	conn := os.Getenv("HISTORY_DB_URL")
	db, err = pgxpool.New(ctx, conn)
	if err != nil{
		slog.Error("db_connection_error", "error", err.Error())
		os.Exit(1)
	}
	if pingErr := db.Ping(ctx); pingErr != nil{
		slog.Warn("failed_to_ping_error", "error", pingErr.Error())
		os.Exit(1)
	}
	audio_conn := os.Getenv("AUDIO_DB_URL")
	db1, err1 = pgxpool.New(ctx, audio_conn)
	if err1 != nil{
		slog.Error("audio_db_connection_error", "error", err1.Error())
		os.Exit(1)
	}
	if pin := db1.Ping(ctx); pin != nil{
		slog.Warn("audio_db_ping_error", "error", pin.Error())
	}
	var c *Consumer
	if err := c.consumerStuff(ctx); err != nil{
		slog.Error("nats_error", "error", err.Error())
		os.Exit(1)
	}
}
