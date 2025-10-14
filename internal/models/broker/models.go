package models

import httputils "broker-ui/pkg/utils/http-utils"

type CreateBrokerRequest struct {
	BrokerType   string        `json:"-"`
	BrokerConfig *BrokerConfig `json:"broker_config,omitempty"`
}

type BrokerConfig struct {
	NatsConfig     NatsConfig     `json:"nats_config"`
	RabbitMQConfig RabbitMQConfig `json:"rabbitmq_config"`
	KafkaConfig    KafkaConfig    `json:"kafka_config"`
}

type RabbitMQConfig struct {
	DSN string `json:"dsn"`
}

type KafkaConfig struct {
	DSN string `json:"dsn"`
}

type NatsConfig struct {
	DSN        string `json:"dsn"`
	ClientName string `json:"client_name"`
}

func (r *CreateBrokerRequest) Validate() error {
	if r.BrokerType == "" {
		return httputils.NewBadRequestError("broker type is required")
	}

	if r.BrokerConfig == nil {
		return httputils.NewBadRequestError("broker config is required")
	}

	switch r.BrokerType {
	case "nats":
		if r.BrokerConfig.NatsConfig.ClientName == "" {
			return httputils.NewBadRequestError("nats client name is required")
		}
		if r.BrokerConfig.NatsConfig.DSN == "" {
			return httputils.NewBadRequestError("nats dsn is required")
		}
	case "rabbitmq":
		if r.BrokerConfig.RabbitMQConfig.DSN == "" {
			return httputils.NewBadRequestError("rabbitmq dsn is required")
		}
	case "kafka":
		if r.BrokerConfig.KafkaConfig.DSN == "" {
			return httputils.NewBadRequestError("kafka dsn is required")
		}
	}

	return nil
}

type RemoveBrokerRequest struct {
	BrokerID string `json:"broker_id"`
}

func (r *RemoveBrokerRequest) Validate() error {
	if r.BrokerID == "" {
		return httputils.NewBadRequestError("broker id is required")
	}
	return nil
}
