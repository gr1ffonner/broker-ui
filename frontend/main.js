// main.js - Main application controller

import { BrokerAPI, ConsumerAPI, ProducerAPI, ConfigFactory, BrokerTypes } from './api.js';
import { uiManager } from './ui.js';

// Application state
let currentBroker = null;

// Initialize application
document.addEventListener('DOMContentLoaded', function() {
    console.log('App initialized with layered architecture');
    
    initializeEventListeners();
    setupInitialState();
});

function initializeEventListeners() {
    // Broker selection events
    uiManager.brokerTypeSelect.addEventListener('change', function() {
        uiManager.setBrokerHostPlaceholder(this.value);
    });
    
    // Connection events
    uiManager.connectBtn.addEventListener('click', handleBrokerConnect);
    uiManager.brokerHostInput.addEventListener('keypress', function(e) {
        if (e.key === 'Enter') {
            handleBrokerConnect();
        }
    });
    
    // Consumer events
    document.getElementById('btn-create').addEventListener('click', handleCreateConsumer);
    document.getElementById('btn-refresh-active').addEventListener('click', handleRefreshActiveConsumers);
    uiManager.startBtn.addEventListener('click', handleStartConsumer);
    uiManager.stopBtn.addEventListener('click', handleStopConsumer);
    
    // Producer events
    uiManager.publishBtn.addEventListener('click', handlePublishMessage);
}

function setupInitialState() {
    // Show broker modal on startup
    uiManager.showBrokerModal();
    
    // Disable consumer/producer controls initially
    uiManager.setStartButtonEnabled(false);
    uiManager.setStopButtonEnabled(false);
    uiManager.setPublishButtonEnabled(false);
}

// Broker Connection Handler
async function handleBrokerConnect() {
    const brokerType = uiManager.brokerTypeSelect.value;
    const host = uiManager.brokerHostInput.value.trim();
    
    // Validation
    if (!brokerType) {
        uiManager.showConnectionError('Please select a broker type');
        return;
    }
    
    if (!host) {
        uiManager.showConnectionError('Please enter host address');
        return;
    }
    
    // Show loading state
    uiManager.setConnectButtonLoading(true);
    uiManager.hideConnectionError();
    
    try {
        // Call API using the API layer
        const response = await BrokerAPI.createConnection(brokerType, host);
        
        if (response.success) {
            // Success - hide modal and setup UI
            currentBroker = { type: brokerType, host: host };
            uiManager.hideBrokerModal();
            uiManager.setupBrokerSpecificForms(brokerType);
            uiManager.setPublishButtonEnabled(true);
            
            console.log('Connected to', brokerType, 'at', host);
            uiManager.showNotification(`Connected to ${brokerType} successfully`, 'success');
        } else {
            // Error - show error message
            uiManager.showConnectionError(response.message);
        }
    } catch (error) {
        console.error('Connection error:', error);
        uiManager.showConnectionError('Failed to connect: ' + error.message);
    } finally {
        // Reset button
        uiManager.setConnectButtonLoading(false);
    }
}

// Consumer Handlers
async function handleCreateConsumer() {
    if (!currentBroker) {
        uiManager.showNotification('Please connect to a broker first', 'error');
        return;
    }
    
    if (!uiManager.validateConsumerForm()) {
        return;
    }
    
    const formData = uiManager.getConsumerFormData();
    let config;
    
    try {
        // Create appropriate config based on broker type
        switch(currentBroker.type) {
            case BrokerTypes.RABBITMQ:
                config = ConfigFactory.createRabbitMQConfig(
                    formData.queueName,
                    formData.exchange,
                    formData.routingKey,
                    formData.isDLQNeeded
                );
                break;
            case BrokerTypes.KAFKA:
                config = ConfigFactory.createKafkaConfig(
                    formData.topic,
                    formData.brokers,
                    formData.consumerGroup
                );
                break;
            case BrokerTypes.NATS:
                config = ConfigFactory.createNATSConfig(formData.subject);
                break;
        }
        
        // Create consumer via API
        const response = await ConsumerAPI.createConsumer(currentBroker.type, config);
        
        uiManager.showNotification(`Consumer created: ${response.consumer_id}`, 'success');
        uiManager.setConsumerId(response.consumer_id);
        uiManager.setStartButtonEnabled(true);
        uiManager.clearConsumerForm();
        
        // Refresh active consumers list
        await handleRefreshActiveConsumers();
        
    } catch (error) {
        console.error('Create consumer error:', error);
        uiManager.showNotification(error.message, 'error');
    }
}

async function handleRefreshActiveConsumers() {
    try {
        const response = await ConsumerAPI.getActiveConsumers();
        uiManager.updateActiveConsumers(response.consumer_ids);
    } catch (error) {
        console.error('Refresh consumers error:', error);
        uiManager.showNotification('Failed to refresh consumers', 'error');
    }
}

async function handleStartConsumer() {
    const consumerId = uiManager.getConsumerId();
    
    if (!consumerId) {
        uiManager.showNotification('Please enter consumer ID', 'error');
        return;
    }
    
    try {
        await ConsumerAPI.startConsumer(consumerId);
        uiManager.showNotification('Consumer started', 'success');
        uiManager.setStartButtonEnabled(false);
        uiManager.setStopButtonEnabled(true);
        uiManager.clearMessages();
        
        // Simulate message receiving (in real app, this would be WebSocket/SSE)
        simulateMessageReceiving();
        
    } catch (error) {
        console.error('Start consumer error:', error);
        uiManager.showNotification(error.message, 'error');
    }
}

async function handleStopConsumer() {
    const consumerId = uiManager.getConsumerId();
    
    if (!consumerId) {
        uiManager.showNotification('Please enter consumer ID', 'error');
        return;
    }
    
    try {
        await ConsumerAPI.stopConsumer(consumerId);
        uiManager.showNotification('Consumer stopped', 'success');
        uiManager.setStartButtonEnabled(true);
        uiManager.setStopButtonEnabled(false);
        
    } catch (error) {
        console.error('Stop consumer error:', error);
        uiManager.showNotification(error.message, 'error');
    }
}

// Producer Handlers
async function handlePublishMessage() {
    if (!currentBroker) {
        uiManager.showNotification('Please connect to a broker first', 'error');
        return;
    }
    
    if (!uiManager.validateProducerForm()) {
        return;
    }
    
    const formData = uiManager.getProducerFormData();
    
    try {
        // Parse message as JSON
        let message;
        try {
            message = JSON.parse(formData.message);
        } catch (e) {
            // If not valid JSON, treat as string
            message = formData.message;
        }
        
        // Publish message via API
        const response = await ProducerAPI.publishMessage(
            currentBroker.type,
            formData.identifier,
            message,
            formData.routingKey
        );
        
        if (response.success) {
            uiManager.showNotification('Message published successfully', 'success');
            uiManager.clearProducerForm();
        } else {
            uiManager.showNotification(response.message, 'error');
        }
        
    } catch (error) {
        console.error('Publish message error:', error);
        uiManager.showNotification(error.message, 'error');
    }
}

// Utility Functions
function simulateMessageReceiving() {
    // Simulate receiving messages (replace with real WebSocket/SSE in production)
    const messages = [
        'Hello from broker!',
        'Message received successfully',
        'Data processing complete',
        'Consumer working normally'
    ];
    
    let messageIndex = 0;
    const interval = setInterval(() => {
        if (messageIndex < messages.length) {
            uiManager.addMessage(messages[messageIndex]);
            messageIndex++;
        } else {
            clearInterval(interval);
        }
    }, 2000);
}