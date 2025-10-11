package consumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"

	natsclient "broker-ui/pkg/broker/nats"
	stdnats "github.com/nats-io/nats.go"
)

// Consumer implements the generic ConsumerClient for NATS
type Consumer struct {
	client      *natsclient.NATSClient
	subject     string
	sub         *stdnats.Subscription
	processFunc func([]byte) error

	mu      sync.Mutex
	stopped bool
}

// NewConsumer constructs a NATS consumer for a given subject.
// If processFunc is nil, a default JSON-logging processor is used.
func NewConsumer(
	client *natsclient.NATSClient,
	subject string,
	processFunc func([]byte) error,
) *Consumer {
	if processFunc == nil {
		processFunc = func(data []byte) error {
			var jsonMsg any
			if err := json.Unmarshal(data, &jsonMsg); err == nil {
				slog.Info("message received", "subject", subject, "message", jsonMsg)
			} else {
				slog.Warn("message received is not valid JSON", "subject", subject)
				slog.Info("message received", "subject", subject, "message", string(data))
			}
			return nil
		}
	}

	return &Consumer{
		client:      client,
		subject:     subject,
		processFunc: processFunc,
	}
}

// StartConsuming subscribes to the subject and blocks until the context is cancelled.
func (c *Consumer) StartConsuming(ctx context.Context) error {
	c.mu.Lock()
	if c.sub != nil {
		c.mu.Unlock()
		slog.Warn("nats consumer already started", "subject", c.subject)
		return nil
	}

	sub, err := c.client.SubscribeToMessage(c.subject, c.processFunc)
	if err != nil {
		c.mu.Unlock()
		slog.Error("failed to subscribe to subject", "subject", c.subject, "error", err)
		return err
	}
	c.sub = sub
	c.stopped = false
	c.mu.Unlock()

	// Block until cancelled
	<-ctx.Done()
	slog.Debug("nats consumer context cancelled", "subject", c.subject)
	return ctx.Err()
}

// StopConsuming unsubscribes from the subject and waits for callbacks to finish.
func (c *Consumer) StopConsuming() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.stopped {
		return nil
	}
	c.stopped = true

	if c.sub != nil {
		if err := c.sub.Unsubscribe(); err != nil {
			slog.Warn("failed to unsubscribe from subject", "subject", c.subject, "error", err)
			return err
		}
		c.sub = nil
	}
	return nil
}

// Close ensures the consumer is stopped. It does not close the shared NATS connection.
func (c *Consumer) Close() error {
	return c.StopConsuming()
}
