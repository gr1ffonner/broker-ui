// api.js - Backend API communication layer

import { 
    ConnectionRequest, 
    ConnectionResponse,
    CreateConsumerRequest,
    RabbitMQConsumerConfig,
    KafkaConsumerConfig,
    NATSConsumerConfig,
    CreateConsumerResponse,
    PublishMessageRequest,
    PublishMessageResponse,
    ConsumerStatus,
    ActiveConsumersResponse,
    APIError,
    BrokerTypes
} from './models.js';

// Base API configuration
const API_BASE_URL = '/api/v1';

class APIClient {
    constructor() {
        this.baseURL = API_BASE_URL;
    }
    
    async request(endpoint, options = {}) {
        const url = `${this.baseURL}${endpoint}`;
        const config = {
            headers: {
                'Content-Type': 'application/json',
                ...options.headers
            },
            ...options
        };
        
        try {
            const response = await fetch(url, config);
            
            if (!response.ok) {
                const errorData = await response.json().catch(() => ({}));
                throw new APIError(
                    errorData.message || `HTTP ${response.status}: ${response.statusText}`,
                    response.status,
                    errorData
                );
            }
            
            return await response.json();
        } catch (error) {
            if (error instanceof APIError) {
                throw error;
            }
            throw new APIError(`Network error: ${error.message}`);
        }
    }
    
    async post(endpoint, data = null) {
        return this.request(endpoint, {
            method: 'POST',
            body: data ? JSON.stringify(data) : null
        });
    }
    
    async get(endpoint) {
        return this.request(endpoint, {
            method: 'GET'
        });
    }
}

// Create API client instance
const apiClient = new APIClient();

// Broker Connection API
export class BrokerAPI {
    static async createConnection(brokerType, dsn) {
        const request = new ConnectionRequest(brokerType, dsn);
        const queryParams = new URLSearchParams({ broker: brokerType });
        
        try {
            const response = await apiClient.post(`/create-connection?${queryParams}`, request.toJSON());
            return new ConnectionResponse(true, 'Connected successfully', response);
        } catch (error) {
            return new ConnectionResponse(false, error.message, null);
        }
    }
    
    static async testConnection(brokerType, dsn) {
        const request = new ConnectionRequest(brokerType, dsn);
        const queryParams = new URLSearchParams({ broker: brokerType });
        
        try {
            const response = await apiClient.post(`/broker/test-connection?${queryParams}`, request.toJSON());
            return new ConnectionResponse(true, 'Connection test successful', response);
        } catch (error) {
            return new ConnectionResponse(false, error.message, null);
        }
    }
}

// Consumer API
export class ConsumerAPI {
    static async createConsumer(brokerType, config) {
        const request = new CreateConsumerRequest(brokerType, config);
        
        try {
            const response = await apiClient.post('/consumer/create', request.toJSON());
            return CreateConsumerResponse.fromAPIResponse(response);
        } catch (error) {
            throw new APIError(`Failed to create consumer: ${error.message}`);
        }
    }
    
    static async getActiveConsumers() {
        try {
            const response = await apiClient.get('/consumer/active');
            return ActiveConsumersResponse.fromAPIResponse(response);
        } catch (error) {
            throw new APIError(`Failed to get active consumers: ${error.message}`);
        }
    }
    
    static async startConsumer(consumerId) {
        try {
            const response = await apiClient.post('/consumer/start', { consumer_id: consumerId });
            return response;
        } catch (error) {
            throw new APIError(`Failed to start consumer: ${error.message}`);
        }
    }
    
    static async stopConsumer(consumerId) {
        try {
            const response = await apiClient.post('/consumer/stop', { consumer_id: consumerId });
            return response;
        } catch (error) {
            throw new APIError(`Failed to stop consumer: ${error.message}`);
        }
    }
}

// Producer API
export class ProducerAPI {
    static async publishMessage(brokerType, identifier, message, routingKey = null) {
        const request = new PublishMessageRequest(brokerType, identifier, message, routingKey);
        
        try {
            const response = await apiClient.post('/producer/publish', request.toJSON());
            return PublishMessageResponse.fromAPIResponse(response);
        } catch (error) {
            throw new APIError(`Failed to publish message: ${error.message}`);
        }
    }
}

// Factory functions for creating config objects
export class ConfigFactory {
    static createRabbitMQConfig(queueName, exchange, routingKey, isDLQNeeded = false) {
        return new RabbitMQConsumerConfig(queueName, exchange, routingKey, isDLQNeeded);
    }
    
    static createKafkaConfig(topic, brokers, consumerGroup) {
        return new KafkaConsumerConfig(topic, brokers, consumerGroup);
    }
    
    static createNATSConfig(subject) {
        return new NATSConsumerConfig(subject);
    }
}

// Export broker types for convenience
export { BrokerTypes };
