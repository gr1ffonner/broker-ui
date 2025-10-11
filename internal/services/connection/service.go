package connection

import (
	"fmt"
	"log/slog"
)

type ConnectionService struct {
	natsClient     NATSClient
	rabbitmqClient RabbitMQClient
	kafkaClient    KafkaClient
}

func NewConnectionService(
	natsClient NATSClient,
	rabbitmqClient RabbitMQClient,
	kafkaClient KafkaClient,
) *ConnectionService {
	return &ConnectionService{
		natsClient:     natsClient,
		rabbitmqClient: rabbitmqClient,
		kafkaClient:    kafkaClient,
	}
}

func (s *ConnectionService) TestConnection(broker string, dsn string) error {
	slog.Info("testing connection for broker", "broker", broker)
	switch broker {
	case "nats":
		return s.natsClient.TestConnection(dsn)
	case "rabbitmq":
		return s.rabbitmqClient.TestConnection(dsn)
	case "kafka":
		return s.kafkaClient.TestConnection(dsn)
	default:
		return fmt.Errorf("unsupported broker: %s", broker)
	}
}

type NATSClient interface {
	TestConnection(dsn string) error
}

type RabbitMQClient interface {
	TestConnection(dsn string) error
}

type KafkaClient interface {
	TestConnection(dsn string) error
}
