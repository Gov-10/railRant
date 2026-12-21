package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"log/slog"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

type Message struct {
	EventID   uuid.UUID `json:"event_id"`
	EventType string    `json:"event_type"`
	Payload   []byte    `json:"payload"`
}
type Producer struct {
	js          jetstream.JetStream
	subject     string
	maxAttempts uint8
	baseBack    time.Duration
	maxBack     time.Duration
}

func PublisherConfig(nc *nats.Conn) (*Producer, error) {
	js, err := jetstream.New(nc)
	if err != nil {
		return nil, err
	}
	subject := "audio.topic"
	return &Producer{js: js, subject: subject, maxAttempts: 5, baseBack: 100 * time.Millisecond, maxBack: 5 * time.Second}, nil
}
func (p *Producer) producerStuff(ctx context.Context, event_type string, payload []byte, event_id uuid.UUID) error {
	message := Message{EventID: event_id, EventType: event_type, Payload: payload}
	marshalMsg, marshalErr := json.Marshal(message)
	if marshalErr != nil {
		slog.Error("json_marshalling_error", "error", marshalErr.Error())
		return marshalErr
	}
	opts := []jetstream.PublishOpt{jetstream.WithMsgID(event_id.String())}
	var lastErr error
	for attempt := 1; attempt <= int(p.maxAttempts); attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		ack, ackErr := p.js.Publish(ctx, p.subject, marshalMsg, opts...)
		if ackErr == nil {
			if ack.Duplicate {
				slog.Info("nats_dupe_ignored", "event_id", event_id, "stream", ack.Stream, "sequence", ack.Sequence)
			}
			return nil
		}
		lastErr = ackErr
		if !isRetryable(ackErr) || attempt == int(p.maxAttempts) {
			break
		}
		delay := backoffWithJitter(p.baseBack, p.maxBack, attempt)
		slog.Warn("nats_publish_retry", "attempt", attempt, "event_id", event_id, "delay", delay, "error", ackErr)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	slog.Error("nats_publish_error", "error", lastErr)
	return lastErr
}
func isRetryable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) {
		return false
	}
	return errors.Is(err, context.DeadlineExceeded) || errors.Is(err, nats.ErrTimeout) || errors.Is(err, nats.ErrNoResponders) || true
}
func backoffWithJitter(base time.Duration, maxDelay time.Duration, attempt int) time.Duration {
	exp := float64(base) * math.Pow(2, float64(attempt-1))
	if exp > float64(maxDelay) {
		exp = float64(maxDelay)
	}
	var b [1]byte
	_, _ = rand.Read(b[:])
	factor := 0.5 + (float64(b[0])/255.0)*0.5
	return time.Duration(exp * factor)
}
