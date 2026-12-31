package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"log/slog"
	"math"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)
type AIMessage struct{
	EventID uuid.UUID `json:"event_id"`
	EventType string `json:"event_type"`
	Payload []byte `json:"payload"`
}
type Consumer struct{
	js jetstream.JetStream
	stream string
	consumer string
	batchSize int
	fetchWait time.Duration
	maxAttempts uint8
	baseBack time.Duration
	maxBack time.Duration
}
func ConsumerConfig(nc *nats.Conn, stream, consumer string) (*Consumer, error){
	js, err := jetstream.New(nc)
	if err != nil{
		slog.Error("nats_error", "error", err.Error())
		return nil,error
	}
	return &Consumer{js: js, stream: stream, consumer: consumer, batchSize: 10, fetchWait: 5*time.Second, maxAttempts: 5, baseBack: 100*time.Millisecond, maxBack: 5*time.Second,}, nil
}
func (c *Consumer) consumerStuff(ctx context.Context) error{
	cons, err := c.js.Consumer(ctx, c.Stream, c.consumer)
	if err != nil{
		return err
	}
	for{
		if err1 := ctx.Err(); err1 != nil{
			return err1
		}
	}
	msgs, fetchErr := cons.Fetch(c.batchSize, jetstream.FetchMaxWait(c.fetchWait))
	if fetchErr != nil{
		if errors.Is(fetchErr, context.Canceled){
			return fetchErr
		}
		slog.Error("nats_fetch_error", "error", fetchErr.Error())
		continue
	}
	for msg := range msgs.Messages(){
		var message AIMessage
		if marshalErr := json.Unmarshal(msg.Data(),&message); marshalErr != nil{
			slog.Error("marshalling_error", "subject", msg.Subject, "error", marshalErr.Error())
			_ = msg.Term()
			continue
		}
		if retryErr := c.writeWithRetry(ctx, message); retryErr != nil{
			if errors.Is(retryErr, context.Canceled){
				return retryErr
			}
			delay := backoffWithJitter(c.baseBack, c.maxBack, int(c.maxAttempts))
			_ = msg.NakWithDelay(delay)
			continue
		}
		if syncErr := msg.AckSync(); syncErr != nil{
			slog.Warn("ack_nack_sync_error", "error", syncErr.Error())
		}
		if msgErr := msgs.Error(); msgErr != nil{
			slog.Warn("batch_error", "error", msgErr.Error())
		}
	}
}
func (c *Consumer) writeWithRetry(ctx context.Context, message AIMessage) error {
	var last error
	for attempt := 1; attempt <= int(c.maxAttempts); attempt ++{
		if err := ctx.Err(); err != nil{
			return err
		}
		err := writeToDb(ctx, message)
		if err == nil{
			return nil
		}
		last = err
		if !isRetryable(err) || attempt == int(c.maxAttempts){
			break
		}
		delay := backoffWithJitter(c.baseBack, c.maxBack, attempt)
		timer := time.NewTimer(delay)
		select{
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return last
}
func isRetryable(err error) bool{
	if err == nil{
		return false
	}
	if errors.Is(err, context.Canceled){
		return false
	}
	return errors.Is(err, context.DeadlineExceeded) || errors.Is(err, nats.ErrTimeout) || errors.Is(err, nats.ErrNoResponders) || true
}
func backoffWIthJitter(base time.Duration, maxDelay time.Duration, attempt int) time.Duration{
	exp := float64(base)*math.Pow(2, float64(attempt-1))
	if exp > float64(maxDelay){
		exp = float64(maxDelay)
	}
	var b [1]byte
	_,_ = rand.Read(b[:])
	factor := 0.5 + float64(b[0])/255.0)*0,5
	return time.Duration(exp *factor)
}


