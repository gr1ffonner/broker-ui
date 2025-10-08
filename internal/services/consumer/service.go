package consumer

import (
	"context"

	"github.com/nats-io/nats.go"
)

type ConsumerService struct {
	natsClient     NATSClient
	rabbitmqClient RabbitMQClient
	kafkaClient    KafkaClient
}

func NewConsumerService(natsClient NATSClient, rabbitmqClient RabbitMQClient, kafkaClient KafkaClient) *ConsumerService {
	return &ConsumerService{natsClient: natsClient, rabbitmqClient: rabbitmqClient, kafkaClient: kafkaClient}
}

func (s *ConsumerService) StartConsuming() error {
	return nil
}

func (s *ConsumerService) StopConsuming() error {
	return nil
}

type NATSClient interface {
	ListenToMessage(subject string) (*nats.Subscription, error)
}

type RabbitMQClient interface {
}

type KafkaClient interface {
	StartConsuming(ctx context.Context) error
	StopConsuming() error
}
