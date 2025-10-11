package handlers

import (
	"context"

	consumerModels "broker-ui/internal/models/consumer"
	producerModels "broker-ui/internal/models/producer"
	consumerService "broker-ui/internal/services/consumer"
)

type Handler struct {
	connectionService ConnectionService
	producerService   ProducerService
	consumerService   ConsumerService
}

type ConnectionService interface {
	TestConnection(broker string, dsn string) error
}

type ProducerService interface {
	PublishMessage(ctx context.Context, messageRequest producerModels.PublishMessageRequest) error
}

type ConsumerService interface {
	CreateConsumer(
		ctx context.Context,
		createConsumerRequest consumerModels.CreateConsumerRequest,
	) (string, error)
	StartMsgConsuming(ctx context.Context, brokerID string) error
	StopConsuming(ctx context.Context, brokerID string) error
	RemoveConsumer(ctx context.Context, brokerID string) error
	GetConsumerStatus(consumerID string) (*consumerService.ConsumerInstance, error)
	GetActiveConsumers() []string
}

func NewHandler(
	connectionService ConnectionService,
	producerService ProducerService,
	consumerService ConsumerService,
) *Handler {
	return &Handler{
		connectionService: connectionService,
		producerService:   producerService,
		consumerService:   consumerService,
	}
}
