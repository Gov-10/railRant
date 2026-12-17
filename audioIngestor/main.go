package main

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"log/slog"
	"net/http"
	"os"
	"time"
)

var ctx = context.Background()
var db *pgxpool.Pool
var err error

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)
	if err := godotenv.Load(); err != nil {
		slog.Error("failed_to_load_env", "error", err.Error())
		os.Exit(1)
	}
	conn := os.Getenv("AUDIO_DB_URL")
	db, err = pgxpool.New(ctx, conn)
	if err != nil {
		slog.Error("failed_to_connect_to_db", "error", err.Error())
		os.Exit(1)
	}
	if err := db.Ping(ctx); err != nil {
		slog.Warn("failed_to_ping", "error", err.Error())
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /dbhealth", middle(http.HandlerFunc(dbHandle)))
	mux.HandleFunc("GET /", middle(http.HandlerFunc(rootHandle)))
	mux.HandleFunc("POST /file", middle(http.HandlerFunc(psHandle)))
	slog.Info("server_start", "port", 8000)
	if err := http.ListenAndServe(":8000", mux); err != nil {
		slog.Error("server_failed_to_start", "error", err.Error())
		os.Exit(1)
	}
}
func dbHandle(w http.ResponseWriter, r *http.Request) {
	dbStatus := "up"
	if err := db.Ping(ctx); err != nil {
		dbStatus = "down"
		slog.Warn("db_test_fail", "error", err.Error())
	}
	json.NewEncoder(w).Encode(map[string]string{"db_status": dbStatus})
}
func rootHandle(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{"status": "Ok"})
}
func psHandle(w http.ResponseWriter, r *http.Request) {
	var fileDet UploadSchema
	if err := json.NewDecoder(r.Body).Decode(&fileDet); err != nil {
		slog.Error("file_upload_schema_mismatch", "error", err.Error())
		http.Error(w, "invalid upload schema", 400)
		return
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		slog.Error("failed_to_start_transaction", "error", err.Error())
	}
	defer tx.Rollback(ctx)
	event_id := uuid.New()
	file_key := event_id.String() + "-" + fileDet.FileName
	pnr := PnrHasher(fileDet.TrainPnr, []byte(os.Getenv("HASH_SECRET")))
	var fk string
	var id int
	err1 := tx.QueryRow(ctx, `INSERT INTO audio_file (event_id, ip_address, train_pnr, train_number, latitude, longitude, source, destination, file_key, travel_date, created_at) VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING id, file_key`, event_id, fileDet.IpAddress, pnr, fileDet.TrainNo, fileDet.Latitude, fileDet.Longitude, fileDet.Source, fileDet.Destination, file_key, fileDet.TravelDate, time.Now()).Scan(&id, &fk)
	if err1 != nil {
		slog.Error("failed_to_write_file_metadata", "error", err1.Error())
		http.Error(w, err1.Error(), 500)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		slog.Error("failed_to_commit_transaction", "error", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	psUrl, err := generateUrl(file_key)
	if err != nil {
		http.Error(w, "failed to generate ps url", 500)
	}
	json.NewEncoder(w).Encode(map[string]any{"id": id, "file_key": fk, "file_url": psUrl})
}
