package consumer

import "fmt"

type CreateConsumerRequest struct {
	Broker         string         `json:"-"` // string nats, rabbitmq, kafka
	RabbitMQConfig RabbitMQConfig `json:"rabbitmq_config,omitempty"`
	KafkaConfig    KafkaConfig    `json:"kafka_config,omitempty"`
	NATSConfig     NATSConfig     `json:"nats_config,omitempty"`
}

type RabbitMQConfig struct {
	QueueName   string `json:"queue_name"`
	Exchange    string `json:"exchange"`
	RoutingKey  string `json:"routing_key"`
	IsDLQNeeded bool   `json:"is_dlq_needed"`
}

type KafkaConfig struct {
	Topic         string   `json:"topic"`
	Brokers       []string `json:"brokers"`
	ConsumerGroup string   `json:"consumer_group"`
}

type NATSConfig struct {
	Subject string `json:"subject"`
}

type ConsumerIDRequest struct {
	ConsumerID string `json:"consumer_id"`
}

type CreateConsumerResponse struct {
	ConsumerID string `json:"consumer_id"`
}

type ConsumerStatusResponse struct {
	ID         string `json:"id"`
	BrokerType string `json:"broker_type"`
	IsRunning  bool   `json:"is_running"`
	CreatedAt  string `json:"created_at"`
}

type ActiveConsumersResponse struct {
	ConsumerIDs []string `json:"consumer_ids"`
	Count       int      `json:"count"`
}

func (r *CreateConsumerRequest) Validate() error {
	if r.Broker == "" {
		return fmt.Errorf("broker is required")
	}

	validBrokers := map[string]bool{"nats": true, "rabbitmq": true, "kafka": true}
	if !validBrokers[r.Broker] {
		return fmt.Errorf("broker must be one of: nats, rabbitmq, kafka")
	}

	switch r.Broker {
	case "rabbitmq":
		if r.RabbitMQConfig.QueueName == "" {
			return fmt.Errorf("queue_name is required for rabbitmq")
		}
		if r.RabbitMQConfig.Exchange == "" {
			return fmt.Errorf("exchange is required for rabbitmq")
		}
		if r.RabbitMQConfig.RoutingKey == "" {
			return fmt.Errorf("routing_key is required for rabbitmq")
		}
	case "kafka":
		if r.KafkaConfig.Topic == "" {
			return fmt.Errorf("topic is required for kafka")
		}
		if r.KafkaConfig.Brokers == nil {
			return fmt.Errorf("brokers is required for kafka")
		}
		if r.KafkaConfig.ConsumerGroup == "" {
			return fmt.Errorf("consumer_group is required for kafka")
		}
	case "nats":
		if r.NATSConfig.Subject == "" {
			return fmt.Errorf("subject is required for nats")
		}
	}

	return nil
}
