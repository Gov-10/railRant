package main

import (
	"context"
	"github.com/google/uuid"
)

type OutboxRow struct {
	EventType string
	ID        int64
	EventID   uuid.UUID
	Payload   []byte
}

func publishQ(ctx context.Context, batchSize int) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	rows, queryErr := tx.Query(ctx, `SELECT id, aggregate_id, event_type, payload FROM outbox_events WHERE published_at IS NULL AND uploaded=TRUE ORDER BY id ASC LIMIT $1 FOR UPDATE SKIP LOCKED`, batchSize)
	if queryErr != nil {
		return queryErr
	}
	var batch []OutboxRow
	for rows.Next() {
		var item OutboxRow
		if scanErr := rows.Scan(&item.ID, &item.EventID, &item.EventType, &item.Payload); scanErr != nil {
			rows.Close()
			return scanErr
		}
		batch = append(batch, item)
	}
	rows.Close()
	if rowErr := rows.Err(); rowErr != nil {
		return rowErr
	}
	if len(batch) == 0 {
		return tx.Commit(ctx)
	}
	published := make([]int64, 0, len(batch))
	var producer *Producer
	for _, it := range batch {
		if pushErr := producer.producerStuff(ctx, it.EventType, it.Payload, it.EventID); pushErr != nil {
			continue
		}
		published = append(published, it.ID)
	}
	if len(published) > 0 {
		_, updateErr := tx.Exec(ctx, `UPDATE oubtox_events SET published_at = NOW() WHERE id = ANY($1)`, published)
		if updateErr != nil {
			return updateErr
		}
	}
	_, statusErr := tx.Exec(ctx, `UPDATE audio_file SET status = $1 WHERE event_id IN (SELECT aggregate_id FROM outbox_events WHERE published_at IS NOT NULL)`, "published_to_queue")
	if statusErr != nil {
		return statusErr
	}
	return tx.Commit(ctx)
}
