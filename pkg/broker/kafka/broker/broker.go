package broker

import (
	"fmt"
	"log/slog"

	"github.com/segmentio/kafka-go"
)

// Broker handles Kafka infrastructure setup
type Broker struct {
	brokers []string
	conn    *kafka.Conn
}

// NewBroker creates a new broker
func NewBroker(brokers []string) (*Broker, error) {
	b := &Broker{
		brokers: brokers,
		conn:    nil,
	}

	// Initialize connection at struct level
	conn, err := kafka.Dial("tcp", brokers[0])
	if err != nil {
		slog.Warn("Failed to establish initial connection", "error", err)
		return nil, fmt.Errorf("failed to establish initial connection: %w", err)
	}
	b.conn = conn
	return b, nil
}

// ensureTopicExists creates a topic if it doesn't exist
func (b *Broker) EnsureTopicExists(topicName string) error {
	// Ensure we have a connection
	if b.conn == nil {
		conn, err := kafka.Dial("tcp", b.brokers[0])
		if err != nil {
			return fmt.Errorf("failed to connect to kafka: %w", err)
		}
		b.conn = conn
	}

	// Try to check if topic exists by reading partitions
	partitions, err := b.conn.ReadPartitions(topicName)
	if err != nil || len(partitions) == 0 {
		slog.Info("Topic does not exist, creating topic", "topic", topicName)

		// Create topic using existing connection
		topicConfig := kafka.TopicConfig{
			Topic:             topicName,
			NumPartitions:     1,
			ReplicationFactor: 1,
		}

		err = b.conn.CreateTopics(topicConfig)
		if err != nil {
			return fmt.Errorf("failed to create topic '%s': %w", topicName, err)
		}

		slog.Info("Topic created successfully", "topic", topicName)
	} else {
		slog.Info("Topic already exists", "topic", topicName)
	}

	return nil
}

func (b *Broker) TestConnection(dsn string) error {
	if b.conn == nil {
		slog.Warn("kafka connection is not established")
	}

	conn, err := kafka.Dial("tcp", dsn)
	if err != nil {
		slog.Warn("Failed to establish connection", "error", err)
		return fmt.Errorf("failed to establish connection: %w", err)
	}

	// Test the connection by trying to get metadata
	// This will fail if we're connected to a non-Kafka server
	_, err = conn.ReadPartitions()
	if err != nil {
		conn.Close()
		slog.Warn("Failed to validate Kafka connection - not a Kafka broker", "error", err)
		return fmt.Errorf("failed to validate Kafka connection: %w", err)
	}

	b.conn = conn
	slog.Info("kafka connection tested successfully")

	return nil
}

// Close closes the broker connection
func (b *Broker) Close() error {
	if b.conn != nil {
		return b.conn.Close()
	}
	return nil
}
