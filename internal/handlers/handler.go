package handlers

import (
	"broker-ui/internal/models/producer"
	"context"
)

type Handler struct {
	connectionService ConnectionService
	producerService   ProducerService
}

type ConnectionService interface {
	TestConnection(broker string, dsn string) error
}

type ProducerService interface {
	PublishMessage(ctx context.Context, messageRequest producer.PublishMessageRequest) error
}

func NewHandler(connectionService ConnectionService, producerService ProducerService) *Handler {
	return &Handler{connectionService: connectionService, producerService: producerService}
}
