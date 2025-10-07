package producer

import (
	httputils "broker-ui/pkg/utils/http-utils"
)

type PublishMessageRequest struct {
	Broker     string `json:"-"`                     // string nats, rabbitmq, kafka
	Identifier string `json:"identifier"`            // string nats subject, rabbitmq exchange, kafka topic
	RoutingKey string `json:"routing_key,omitempty"` // rabbitmq routing key
	Message    any    `json:"message"`               // message to publish
}

func (r *PublishMessageRequest) Validate() *httputils.ErrorResponse {
	if r.Identifier == "" {
		return httputils.NewBadRequestError("identifier is required")
	}

	if r.Broker == "rabbitmq" && r.RoutingKey == "" {
		return httputils.NewBadRequestError("routing key for rabbitmq is required")
	}

	if r.Message == nil {
		return httputils.NewBadRequestError("message is required")
	}
	return nil
}
