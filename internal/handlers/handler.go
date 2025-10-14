package handlers

import (
	"context"

	models "broker-ui/internal/models/broker"
	consumerModels "broker-ui/internal/models/consumer"
	producerModels "broker-ui/internal/models/producer"
	consumerService "broker-ui/internal/services/consumer"
)

type Handler struct {
	brokerService BrokerService
}

type BrokerService interface {
	CreateBroker(ctx context.Context, req models.CreateBrokerRequest) (string, error)
	RemoveBroker(ctx context.Context, req models.RemoveBrokerRequest) error
	GetActiveBrokers(ctx context.Context) ([]Broker, error)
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
	brokerService BrokerService,

) *Handler {
	return &Handler{
		brokerService: brokerService,
	}
}
