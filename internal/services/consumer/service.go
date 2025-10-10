package consumer

import (
	"context"
)

type ConsumerService struct {
	consumerClients []ConsumerClient
	activeConsumers map[string]ConsumerClient
}

func NewConsumerService(ConsumerClient ...ConsumerClient) *ConsumerService {
	for _, client := range ConsumerClient {
		s.consumerClients = append(s.consumerClients, client)
	}
	return &ConsumerService{consumerClients: ConsumerClient, activeConsumers: make(map[string]ConsumerClient)}
}

func (s *ConsumerService) CreateConsumer(ctx context.Context, brokerName string, createConsumerRequest any) error {
	return nil
}

func (s *ConsumerService) StartMsgConsuming(ctx context.Context, brokerID string) error {
	return nil
}

func (s *ConsumerService) StopConsuming(ctx context.Context, brokerID string) error {
	return nil
}

func (s *ConsumerService) RemoveConsumer(ctx context.Context, brokerID string) error {
	return nil
}

type ConsumerClient interface {
	StopConsuming(ctx context.Context) error
	StartConsuming(ctx context.Context) error
	Close() error
}
