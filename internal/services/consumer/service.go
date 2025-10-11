package consumer

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	kafkaConsumer "broker-ui/internal/consumers/kafka"
	natsConsumer "broker-ui/internal/consumers/nats"
	rabbitmqConsumer "broker-ui/internal/consumers/rabbitmq"
	consumerModels "broker-ui/internal/models/consumer"
	natsBroker "broker-ui/pkg/broker/nats"
	rabbitmqBroker "broker-ui/pkg/broker/rabbitmq"
	"github.com/google/uuid"
)

const (
	KafkaBrokerType    = "kafka"
	RabbitMQBrokerType = "rabbitmq"
	NATSBrokerType     = "nats"
)

type ConsumerService struct {
	mu sync.RWMutex

	rabbitmqClient *rabbitmqBroker.RabbitMQClient
	natsClient     *natsBroker.NATSClient
	kafkaClient    KafkaClient
	// Map of consumer ID -> consumer instance
	consumers map[string]*ConsumerInstance
}

type ConsumerInstance struct {
	ID         string
	BrokerType string
	Config     any
	Client     ConsumerClient
	CancelFunc context.CancelFunc
	IsRunning  bool
	CreatedAt  time.Time
}

func NewConsumerService(
	rabbitmqClient *rabbitmqBroker.RabbitMQClient,
	natsClient *natsBroker.NATSClient,
	kafkaClient KafkaClient,
) *ConsumerService {
	return &ConsumerService{
		consumers:      make(map[string]*ConsumerInstance),
		rabbitmqClient: rabbitmqClient,
		natsClient:     natsClient,
		kafkaClient:    kafkaClient,
	}
}

func (s *ConsumerService) CreateConsumer(
	ctx context.Context,
	req consumerModels.CreateConsumerRequest,
) (string, error) {
	slog.Info("creating consumer", "broker", req.Broker)

	s.mu.Lock()
	defer s.mu.Unlock()

	consumerID := uuid.New().String()
	slog.Debug("generated consumer ID", "id", consumerID)

	var client ConsumerClient
	var err error

	// Create consumer based on broker type
	switch req.Broker {
	case "kafka":
		client = kafkaConsumer.NewConsumer(
			req.KafkaConfig.Topic,
			req.KafkaConfig.ConsumerGroup,
			req.KafkaConfig.Brokers,
		)
	case "rabbitmq":
		cnmsr := rabbitmqConsumer.NewConsumer(req.RabbitMQConfig.Exchange,
			req.RabbitMQConfig.QueueName,
			req.RabbitMQConfig.RoutingKey,
			req.RabbitMQConfig.IsDLQNeeded)
		client, err = rabbitmqBroker.NewConsumer(
			s.rabbitmqClient,
			cnmsr.Config,
			cnmsr.ProcessMessage,
		)
	case "nats":
		client = natsConsumer.NewConsumer(
			s.natsClient,
			req.NATSConfig.Subject,
			nil,
		)
	default:
		slog.Error("unsupported broker type", "broker", req.Broker, "id", consumerID)
		return "", fmt.Errorf("unsupported broker type: %s", req.Broker)
	}

	if err != nil {
		slog.Error(
			"failed to create consumer",
			"id",
			consumerID,
			"broker",
			req.Broker,
			"error",
			err,
		)
		return "", fmt.Errorf("failed to create consumer: %w", err)
	}

	// Store consumer instance
	s.consumers[consumerID] = &ConsumerInstance{
		ID:         consumerID,
		BrokerType: req.Broker,
		Config:     req,
		Client:     client,
		IsRunning:  false,
		CreatedAt:  time.Now(),
	}

	slog.Info("consumer created successfully", "consumer_id", consumerID, "broker", req.Broker)
	return consumerID, nil
}

func (s *ConsumerService) StartMsgConsuming(ctx context.Context, consumerID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	consumer, exists := s.consumers[consumerID]
	if !exists {
		slog.Error("consumer not found", "id", consumerID)
		return fmt.Errorf("consumer with ID %s not found", consumerID)
	}

	if consumer.IsRunning {
		slog.Warn("consumer already running", "id", consumerID, "broker", consumer.BrokerType)
		return fmt.Errorf("consumer with ID %s is already running", consumerID)
	}

	slog.Debug("creating cancellable context for consumer", "id", consumerID)
	// Create cancellable context from Background (not HTTP request context!)
	// This ensures the consumer runs independently of the HTTP request lifecycle
	consumerCtx, cancel := context.WithCancel(context.Background())
	consumer.CancelFunc = cancel

	// Start consuming in goroutine
	go func() {
		slog.Info("starting consumer goroutine", "id", consumerID, "broker", consumer.BrokerType)
		if err := consumer.Client.StartConsuming(consumerCtx); err != nil {
			if err != context.Canceled {
				slog.Error(
					"consumer error",
					"id",
					consumerID,
					"broker",
					consumer.BrokerType,
					"error",
					err,
				)
			} else {
				slog.Debug("consumer context cancelled", "id", consumerID)
			}
		}
		s.mu.Lock()
		consumer.IsRunning = false
		s.mu.Unlock()
		slog.Info("consumer goroutine stopped", "id", consumerID, "broker", consumer.BrokerType)
	}()

	consumer.IsRunning = true
	slog.Info("consumer started successfully", "id", consumerID, "broker", consumer.BrokerType)
	return nil
}

func (s *ConsumerService) StopConsuming(ctx context.Context, consumerID string) error {
	slog.Info("stop consuming requested", "id", consumerID)

	s.mu.Lock()
	defer s.mu.Unlock()

	consumer, exists := s.consumers[consumerID]
	if !exists {
		slog.Error("consumer not found", "id", consumerID)
		return fmt.Errorf("consumer with ID %s not found", consumerID)
	}

	if !consumer.IsRunning {
		slog.Warn("consumer not running", "id", consumerID, "broker", consumer.BrokerType)
		return fmt.Errorf("consumer with ID %s is not running", consumerID)
	}

	slog.Debug("cancelling consumer context", "id", consumerID, "broker", consumer.BrokerType)
	// Cancel the consumer context
	if consumer.CancelFunc != nil {
		consumer.CancelFunc()
	}

	if consumer.BrokerType != KafkaBrokerType {
		slog.Debug("calling client StopConsuming", "id", consumerID, "broker", consumer.BrokerType)
		// Call StopConsuming
		if err := consumer.Client.StopConsuming(); err != nil {
			slog.Warn(
				"error stopping consumer client",
				"id",
				consumerID,
				"broker",
				consumer.BrokerType,
				"error",
				err,
			)
		}
	}

	consumer.IsRunning = false
	slog.Info("consumer stopped successfully", "id", consumerID, "broker", consumer.BrokerType)
	return nil
}

func (s *ConsumerService) RemoveConsumer(ctx context.Context, consumerID string) error {
	slog.Info("remove consumer requested", "id", consumerID)

	s.mu.Lock()
	defer s.mu.Unlock()

	consumer, exists := s.consumers[consumerID]
	if !exists {
		slog.Error("consumer not found", "id", consumerID)
		return fmt.Errorf("consumer with ID %s not found", consumerID)
	}

	// Stop consumer if running
	if consumer.IsRunning {
		slog.Debug(
			"stopping running consumer before removal",
			"id",
			consumerID,
			"broker",
			consumer.BrokerType,
		)
		if consumer.CancelFunc != nil {
			slog.Debug("cancelling consumer context", "id", consumerID)
			consumer.CancelFunc()
		}
		if err := consumer.Client.StopConsuming(); err != nil {
			slog.Warn(
				"error stopping consumer during removal",
				"id",
				consumerID,
				"broker",
				consumer.BrokerType,
				"error",
				err,
			)
		}
	}

	slog.Debug("closing consumer client", "id", consumerID, "broker", consumer.BrokerType)
	if err := consumer.Client.Close(); err != nil {
		slog.Warn(
			"error closing consumer client",
			"id",
			consumerID,
			"broker",
			consumer.BrokerType,
			"error",
			err,
		)
	}

	// Remove from map
	delete(s.consumers, consumerID)

	slog.Info("consumer removed successfully", "id", consumerID, "broker", consumer.BrokerType)
	return nil
}

// GetActiveConsumers returns list of all consumer IDs
func (s *ConsumerService) GetActiveConsumers() []string {
	slog.Debug("fetching all active consumers")

	s.mu.RLock()
	defer s.mu.RUnlock()

	ids := make([]string, 0, len(s.consumers))
	for id := range s.consumers {
		ids = append(ids, id)
	}

	slog.Debug("active consumers retrieved", "count", len(ids))
	return ids
}

// GetConsumerStatus returns consumer info
func (s *ConsumerService) GetConsumerStatus(consumerID string) (*ConsumerInstance, error) {
	slog.Debug("fetching consumer status", "id", consumerID)

	s.mu.RLock()
	defer s.mu.RUnlock()

	consumer, exists := s.consumers[consumerID]
	if !exists {
		slog.Error("consumer not found", "id", consumerID)
		return nil, fmt.Errorf("consumer with ID %s not found", consumerID)
	}

	slog.Debug("consumer status retrieved",
		"id", consumerID,
		"broker", consumer.BrokerType,
		"is_running", consumer.IsRunning,
		"created_at", consumer.CreatedAt)
	return consumer, nil
}

// Generic consumer client interface
type ConsumerClient interface {
	Close() error
	StartConsuming(ctx context.Context) error
	StopConsuming() error
}

type KafkaClient interface {
	Close() error
}
