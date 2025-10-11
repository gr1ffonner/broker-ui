package producer

import (
	"context"
	"errors"

	"broker-ui/internal/models/producer"
)

type ProducerService struct {
	natsClient     NATSClient
	rabbitmqClient RabbitMQClient
	kafkaClient    KafkaClient
}

func NewProducerService(
	natsClient NATSClient,
	rabbitmqClient RabbitMQClient,
	kafkaClient KafkaClient,
) *ProducerService {
	return &ProducerService{
		natsClient:     natsClient,
		rabbitmqClient: rabbitmqClient,
		kafkaClient:    kafkaClient,
	}
}

func (s *ProducerService) PublishMessage(
	ctx context.Context,
	messageRequest producer.PublishMessageRequest,
) error {
	switch messageRequest.Broker {
	case "nats":
		return s.natsClient.PublishMessage(messageRequest.Identifier, messageRequest.Message)
	case "rabbitmq":
		return s.rabbitmqClient.PublishMessage(
			ctx,
			messageRequest.Identifier,
			messageRequest.RoutingKey,
			messageRequest.Message,
		)
	case "kafka":
		return s.kafkaClient.PublishMessage(ctx, messageRequest.Identifier, messageRequest.Message)
	default:
		return errors.New("invalid broker")
	}
}

type NATSClient interface {
	PublishMessage(subject string, message interface{}) error
}

type RabbitMQClient interface {
	PublishMessage(
		ctx context.Context,
		exchange string,
		routingKey string,
		message interface{},
	) error
}

type KafkaClient interface {
	PublishMessage(ctx context.Context, topic string, message interface{}) error
}
