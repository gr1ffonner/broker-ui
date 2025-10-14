package broker

import (
	"broker-ui/internal/handlers"
	models "broker-ui/internal/models/broker"
	kafkaBroker "broker-ui/pkg/broker/kafka/broker"
	natsBroker "broker-ui/pkg/broker/nats"
	rabbitmqBroker "broker-ui/pkg/broker/rabbitmq"
	"broker-ui/pkg/config"
	httputils "broker-ui/pkg/utils/http-utils"
	"context"
	"fmt"
	"log/slog"
	"sync"

	"github.com/google/uuid"
)

type Broker struct {
	ID     string
	DSN    string
	Type   string
	Client Client
}

type Client interface {
	Close() error
}

type BrokerService struct {
	activeBrokers map[string]Broker
	mu            sync.RWMutex
}

func NewBrokerService() *BrokerService {
	return &BrokerService{
		activeBrokers: make(map[string]Broker),
		mu:            sync.RWMutex{},
	}
}

func (s *BrokerService) CreateBroker(ctx context.Context, req models.CreateBrokerRequest) (string, error) {
	slog.Info("creating broker", "broker", req.BrokerType)
	s.mu.Lock()
	defer s.mu.Unlock()
	brokerID := uuid.New().String()
	switch req.BrokerType {
	case "nats":
		client, err := natsBroker.NewNATS(ctx, config.NATSConfig{
			DSN:        req.BrokerConfig.NatsConfig.DSN,
			ClientName: req.BrokerConfig.NatsConfig.ClientName,
		})
		if err != nil {
			return "", httputils.NewBadRequestError(err.Error())
		}
		s.activeBrokers[brokerID] = Broker{
			ID:     brokerID,
			Type:   req.BrokerType,
			DSN:    req.BrokerConfig.NatsConfig.DSN,
			Client: client,
		}
	case "rabbitmq":
		client, err := rabbitmqBroker.NewRabbitMQClient(req.BrokerConfig.RabbitMQConfig.DSN)
		if err != nil {
			return "", httputils.NewBadRequestError(err.Error())
		}
		s.activeBrokers[brokerID] = Broker{
			ID:     brokerID,
			Type:   req.BrokerType,
			DSN:    req.BrokerConfig.RabbitMQConfig.DSN,
			Client: client,
		}
	case "kafka":
		client, err := kafkaBroker.NewBroker([]string{req.BrokerConfig.KafkaConfig.DSN})
		if err != nil {
			return "", httputils.NewBadRequestError(err.Error())
		}
		s.activeBrokers[brokerID] = Broker{
			ID:     brokerID,
			Type:   req.BrokerType,
			DSN:    req.BrokerConfig.KafkaConfig.DSN,
			Client: client,
		}
	default:
		return "", fmt.Errorf("unsupported broker: %s", req.BrokerType)
	}

	slog.Info("broker created successfully", "broker_id", brokerID)

	return brokerID, nil
}

func (s *BrokerService) RemoveBroker(ctx context.Context, req models.RemoveBrokerRequest) error {
	slog.Info("removing broker", "broker_id", req.BrokerID)
	s.mu.Lock()
	defer s.mu.Unlock()
	broker, ok := s.activeBrokers[req.BrokerID]
	if !ok {
		return httputils.NewBadRequestError(fmt.Sprintf("broker not found: %s", req.BrokerID))
	}
	err := broker.Client.Close()
	if err != nil {
		return err
	}
	delete(s.activeBrokers, req.BrokerID)
	slog.Info("broker removed successfully", "broker_id", req.BrokerID)
	return nil
}

func (s *BrokerService) GetActiveBrokers(ctx context.Context) ([]handlers.Broker, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	brokers := make([]handlers.Broker, 0, len(s.activeBrokers))
	for _, broker := range s.activeBrokers {
		brokers = append(brokers, handlers.Broker{
			ID:   broker.ID,
			DSN:  broker.DSN,
			Type: broker.Type,
		})
	}
	return brokers, nil
}
