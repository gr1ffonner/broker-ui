package consumer

import (
	"encoding/json"
	"log/slog"

	"github.com/nats-io/nats.go"
)

type Consumer struct {
	Subject string
}

// NewConsumer creates a new NATS consumer configuration
func NewConsumer(subject string) Consumer {
	return Consumer{
		Subject: subject,
	}
}

// ProcessMessage is the default message processing function for consumer
func (c *Consumer) ProcessMessage(msg *nats.Msg) error {
	var jsonMsg any
	if err := json.Unmarshal(msg.Data, &jsonMsg); err == nil {
		slog.Info("message received", "subject", msg.Subject, "message", jsonMsg)
	} else {
		slog.Warn("message received is not valid JSON", "subject", msg.Subject)
		slog.Info("message received", "subject", msg.Subject, "message", string(msg.Data))
	}

	return nil
}
