package connection

import (
	httputils "broker-ui/pkg/utils/http-utils"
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
		err := s.natsClient.TestConnection(dsn)
		if err != nil {
			return httputils.NewBadRequestError(err.Error())
		}
	case "rabbitmq":
		err := s.rabbitmqClient.TestConnection(dsn)
		if err != nil {
			return httputils.NewBadRequestError(err.Error())
		}
	case "kafka":
		err := s.kafkaClient.TestConnection(dsn)
		if err != nil {
			return httputils.NewBadRequestError(err.Error())
		}
	default:
		return fmt.Errorf("unsupported broker: %s", broker)
	}

	return nil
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
