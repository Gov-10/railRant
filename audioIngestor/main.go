package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"

	//"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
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
	go outboxWorker(ctx, 500*time.Millisecond)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /dbhealth", middle(http.HandlerFunc(dbHandle)))
	mux.HandleFunc("GET /", middle(http.HandlerFunc(rootHandle)))
	mux.HandleFunc("POST /file", middle(http.HandlerFunc(psHandle)))
	mux.HandleFunc("POST /file/{id}/complete", middle(http.HandlerFunc(updateHandle)))
	mux.HandleFunc("POST /status/{id}", middle(http.HandlerFunc(checkStatusHandle)))
	mux.HandleFunc("POST /resolved/{id}", middle(http.HandlerFunc(resolveHandle)))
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
	ctx := r.Context()
	var fileDet UploadSchema
	if err := json.NewDecoder(r.Body).Decode(&fileDet); err != nil {
		slog.Error("file_upload_schema_mismatch", "error", err.Error())
		http.Error(w, "invalid upload schema", 400)
		return
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		slog.Error("failed_to_start_transaction", "error", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	defer tx.Rollback(ctx)
	event_id := uuid.New()
	file_key := event_id.String() + "-" + fileDet.FileName
	pnr := PnrHasher(fileDet.TrainPnr, []byte(os.Getenv("HASH_SECRET")))
	uniqueKey, genErr := generateKey()
	if genErr != nil {
		slog.Error("error_generating_key", "error", genErr.Error())
		http.Error(w, genErr.Error(), 500)
		return
	}
	var p *Params
	argKey, argErr := hashKey(uniqueKey, p)
	if argErr != nil {
		slog.Error("key_hashing_error", "error", argErr.Error())
		http.Error(w, argErr.Error(), 500)
		return
	}
	var fk string
	var id int
	err1 := tx.QueryRow(ctx, `INSERT INTO audio_file (event_id, ip_address, train_pnr, train_number, latitude, longitude, source, destination, file_key, travel_date, created_at, access_key) VALUES($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12) RETURNING id, file_key`, event_id, fileDet.IpAddress, pnr, fileDet.TrainNo, fileDet.Latitude, fileDet.Longitude, fileDet.Source, fileDet.Destination, file_key, fileDet.TravelDate, time.Now(), argKey).Scan(&id, &fk)
	if err1 != nil {
		slog.Error("failed_to_write_file_metadata", "error", err1.Error())
		http.Error(w, err1.Error(), 500)
		return
	}
	payload, marshalErr := json.Marshal(map[string]any{"audio_file_id": id, "audio_file_key": fk, "event_id": event_id, "ip_address": fileDet.IpAddress, "train_number": fileDet.TrainNo, "train_pnr": pnr, "latitude": fileDet.Latitude, "longitude": fileDet.Longitude, "source": fileDet.Source, "destination": fileDet.Destination, "travel_date": fileDet.TravelDate, "created_at": time.Now()})
	if marshalErr != nil {
		slog.Error("marshalling_error", "error", marshalErr.Error())
		http.Error(w, marshalErr.Error(), 500)
		return
	}
	_, err2 := tx.Exec(ctx, `INSERT INTO outbox_events (aggregate_type, aggregate_id, event_type, payload) VALUES($1, $2, $3, $4)`, "audio_file", event_id, "audio_file.created", payload)
	if err2 != nil {
		slog.Error("failed_to_write_to_outbox_table", "error", err2.Error())
		http.Error(w, err2.Error(), 500)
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
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"id": id, "file_key": fk, "file_url": psUrl, "event_id": event_id})
}
func updateHandle(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	if id == "" {
		slog.Error("id_not_provided")
		http.Error(w, "id not provided", 400)
		return
	}
	id2, convErr := strconv.ParseInt(id, 10, 64)
	if convErr != nil {
		http.Error(w, convErr.Error(), 500)
		return
	}
	var cs CompleteSchema
	if err := json.NewDecoder(r.Body).Decode(&cs); err != nil {
		slog.Error("json_decoding_error", "error", err.Error())
		http.Error(w, err.Error(), 400)
		return
	}
	event_id := cs.EventId
	file_name := cs.FileName
	file_key := event_id.String() + "-" + file_name
	uploadedOrNot, uploErr := UploadCheck(file_key)
	if uploErr != nil {
		http.Error(w, "bucket config error", 500)
		return
	}
	if uploadedOrNot == false {
		slog.Warn("file_not_found")
		http.Error(w, "file not found with given creds", 404)
		return
	}
	tx, err := db.Begin(ctx)
	defer tx.Rollback(ctx)
	if err != nil {
		slog.Error("failed_to_start_transaction", "error", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	_, updateErr := tx.Exec(ctx, `UPDATE audio_file SET status = 'uploaded_to_r2' WHERE id2=$1 AND event_id=$2 AND resolved=FALSE`, id2, event_id)
	if updateErr != nil {
		slog.Error("failed_to_update_status", "error", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	_, outboxErr := tx.Exec(ctx, `UPDATE outbox_events SET uploaded=TRUE WHERE aggregate_id = $1`, event_id)
	if outboxErr != nil {
		slog.Error("outbox_table_update_error", "error", outboxErr.Error())
		http.Error(w, outboxErr.Error(), 500)
		return
	}
	if er1 := tx.Commit(ctx); er1 != nil {
		slog.Error("failed_to_commit", "error", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"status": "upload complete"})
}
func outboxWorker(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := publishQ(ctx, 50); err != nil && !errors.Is(err, context.Canceled) {
				slog.Error("publishing_to_q_error", "error", err.Error())
			}
		}
	}
}
func resolveHandle(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	if id == "" {
		slog.Error("id_not_provided")
		http.Error(w, "id not provided", 400)
		return
	}
	var cus ComplainUpdateSchema
	if decErr := json.NewDecoder(r.Body).Decode(&cus); decErr != nil {
		slog.Error("decoding_error", "error", decErr.Error())
		http.Error(w, "error decoding schema", 400)
		return
	}
	var accessHash string
	tx, TranErr := db.Begin(ctx)
	defer tx.Rollback(ctx)
	if TranErr != nil {
		slog.Error("error_starting_transaction", "error", TranErr.Error())
		http.Error(w, "error starting db transaction", 500)
		return
	}
	e := tx.QueryRow(ctx, `SELECT access_key FROM audio_file WHERE event_id=$1 AND id=$2`, cus.EventID, id).Scan(&accessHash)
	if e != nil {
		if errors.Is(e, pgx.ErrNoRows) {
			slog.Error("no_record")
			http.Error(w, "no record found", 404)
			return
		} else {
			slog.Error("query_error", "error", e.Error())
			http.Error(w, "db error", 500)
			return
		}
	}
	c, checkErr := keyCheck(cus.Key, accessHash)
	if checkErr != nil {
		slog.Error("key_hash_compare_error", "error", checkErr.Error())
		http.Error(w, "failed to compare key", 500)
		return
	}
	if c == false {
		slog.Error("keys_mismatch", "ip_address", r.RemoteAddr)
		http.Error(w, "key does not match", 401)
		return
	}
	_, qErr := tx.Exec(ctx, `UPDATE audio_file SET resolved=TRUE, resolved_at=NOW() WHERE event_id=$1 AND id=$2`, cus.EventID, id)
	if qErr != nil {
		if errors.Is(qErr, pgx.ErrNoRows) {
			slog.Error("no_record")
			http.Error(w, "no record found", 404)
			return
		} else {
			slog.Error("db_update_error", "error", qErr.Error())
			http.Error(w, "failed to update", 500)
			return
		}
	}
	_, outbErr := tx.Exec(ctx, `UPDATE outbox_events SET resolved=TRUE WHERE aggregate_id=$1`, cus.EventID)
	if outbErr != nil {
		if errors.Is(outbErr, pgx.ErrNoRows) {
			slog.Error("no_record_in_outbox")
			http.Error(w, "no record found in outbox table", 404)
			return
		} else {
			slog.Error("outbox_update_error", "error", outbErr.Error())
			http.Error(w, "failed to update outbox table", 500)
			return
		}
	}
	if e := tx.Commit(ctx); e != nil {
		slog.Error("transaction_commit_error", "error", e.Error())
		http.Error(w, "failed to write", 500)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "Your complaint has been resolved, thank you for choosing RailRant"})
}
func checkStatusHandle(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	if id == "" {
		slog.Error("id_not_provided")
		http.Error(w, "id not provided", 400)
		return
	}
	var st StatusSchema
	if er := json.NewDecoder(r.Body).Decode(&st); er != nil {
		slog.Error("decoding_error", "error", er.Error())
		http.Error(w, "invalid schema", 400)
		return
	}
	tx, stErr := db.Begin(ctx)
	defer tx.Rollback(ctx)
	if stErr != nil {
		slog.Error("transaction_start_error", "error", stErr.Error())
		http.Error(w, "db error", 500)
		return
	}
	var status string
	var resolved bool
	var resolved_at time.Time
	stat := tx.QueryRow(ctx, `SELECT status,resolved, resolved_at FROM audio_file WHERE event_id=$1 AND id=$2 FOR UPDATE SKIP LOCKED`, st.EventID, id).Scan(&status, &resolved, &resolved_at)
	if stat != nil {
		slog.Error("query_error", "error", stat.Error())
		http.Error(w, "db error", 500)
		return
	}
	if e := tx.Commit(ctx); e != nil {
		slog.Error("commit_error", "error", e.Error())
		http.Error(w, "db error", 500)
		return
	}
	json.NewEncoder(w).Encode(map[string]any{"status": status, "resolved": resolved, "resolved_at": resolved_at})
}
