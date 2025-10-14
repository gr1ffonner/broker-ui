// models.js - Data models for requests and responses

// Broker Connection Models
export const BrokerTypes = {
    RABBITMQ: 'rabbitmq',
    KAFKA: 'kafka',
    NATS: 'nats'
};

export class ConnectionRequest {
    constructor(brokerType, dsn) {
        this.broker = brokerType;
        this.dsn = dsn;
    }
    
    toJSON() {
        return {
            dsn: this.dsn
        };
    }
}

export class ConnectionResponse {
    constructor(success, message, data = null) {
        this.success = success;
        this.message = message;
        this.data = data;
    }
    
    static fromAPIResponse(response) {
        return new ConnectionResponse(
            response.ok,
            response.message || (response.ok ? 'Connected successfully' : 'Connection failed'),
            response.data
        );
    }
}

// Consumer Models
export class CreateConsumerRequest {
    constructor(broker, config) {
        this.broker = broker;
        this.config = config;
    }
    
    toJSON() {
        const json = {};
        
        switch(this.broker) {
            case BrokerTypes.RABBITMQ:
                json.rabbitmq_config = this.config;
                break;
            case BrokerTypes.KAFKA:
                json.kafka_config = this.config;
                break;
            case BrokerTypes.NATS:
                json.nats_config = this.config;
                break;
        }
        
        return json;
    }
}

export class RabbitMQConsumerConfig {
    constructor(queueName, exchange, routingKey, isDLQNeeded = false) {
        this.queue_name = queueName;
        this.exchange = exchange;
        this.routing_key = routingKey;
        this.is_dlq_needed = isDLQNeeded;
    }
}

export class KafkaConsumerConfig {
    constructor(topic, brokers, consumerGroup) {
        this.topic = topic;
        this.brokers = Array.isArray(brokers) ? brokers : brokers.split(',').map(b => b.trim());
        this.consumer_group = consumerGroup;
    }
}

export class NATSConsumerConfig {
    constructor(subject) {
        this.subject = subject;
    }
}

export class CreateConsumerResponse {
    constructor(consumerId) {
        this.consumer_id = consumerId;
    }
    
    static fromAPIResponse(response) {
        return new CreateConsumerResponse(response.consumer_id);
    }
}

// Producer Models
export class PublishMessageRequest {
    constructor(broker, identifier, message, routingKey = null) {
        this.broker = broker;
        this.identifier = identifier;
        this.message = message;
        if (routingKey) {
            this.routing_key = routingKey;
        }
    }
    
    toJSON() {
        const json = {
            identifier: this.identifier,
            message: this.message
        };
        
        if (this.routing_key) {
            json.routing_key = this.routing_key;
        }
        
        return json;
    }
}

export class PublishMessageResponse {
    constructor(success, message, data = null) {
        this.success = success;
        this.message = message;
        this.data = data;
    }
    
    static fromAPIResponse(response) {
        return new PublishMessageResponse(
            response.ok,
            response.message || (response.ok ? 'Message published' : 'Failed to publish'),
            response.data
        );
    }
}

// Consumer Status Models
export class ConsumerStatus {
    constructor(id, brokerType, isRunning, createdAt) {
        this.id = id;
        this.broker_type = brokerType;
        this.is_running = isRunning;
        this.created_at = createdAt;
    }
    
    static fromAPIResponse(data) {
        return new ConsumerStatus(
            data.id,
            data.broker_type,
            data.is_running,
            data.created_at
        );
    }
}

export class ActiveConsumersResponse {
    constructor(consumerIds, count) {
        this.consumer_ids = consumerIds;
        this.count = count;
    }
    
    static fromAPIResponse(response) {
        return new ActiveConsumersResponse(
            response.consumer_ids,
            response.count
        );
    }
}

// Error Models
export class APIError {
    constructor(message, code = null, details = null) {
        this.message = message;
        this.code = code;
        this.details = details;
    }
    
    static fromResponse(response) {
        return new APIError(
            response.message || 'Unknown error',
            response.code,
            response.details
        );
    }
}
