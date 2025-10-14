// ui.js - UI rendering and DOM manipulation layer

import { BrokerTypes } from './models.js';

export class UIManager {
    constructor() {
        this.currentBroker = null;
        this.initializeElements();
    }
    
    initializeElements() {
        // Broker modal elements
        this.brokerModal = document.getElementById('broker-modal');
        this.brokerTypeSelect = document.getElementById('broker-type');
        this.brokerHostInput = document.getElementById('broker-host');
        this.connectBtn = document.getElementById('connect-broker');
        this.errorDiv = document.getElementById('broker-error');
        
        // Consumer form elements
        this.kafkaForm = document.getElementById('form-kafka');
        this.rabbitmqForm = document.getElementById('form-rabbitmq');
        this.natsForm = document.getElementById('form-nats');
        
        // Producer form elements
        this.pubRabbitmqForm = document.getElementById('pub-form-rabbitmq');
        
        // Consumer control elements
        this.consumerIdInput = document.getElementById('consumer-id');
        this.startBtn = document.getElementById('btn-start');
        this.stopBtn = document.getElementById('btn-stop');
        this.messagesPre = document.getElementById('messages');
        this.activeList = document.getElementById('active-list');
        
        // Producer elements
        this.pubIdentifierInput = document.getElementById('pub-identifier');
        this.pubMessageTextarea = document.getElementById('pub-message');
        this.pubRoutingKeyInput = document.getElementById('pub-routing-key');
        this.publishBtn = document.getElementById('btn-publish');
    }
    
    // Broker Modal Methods
    showBrokerModal() {
        this.brokerModal.classList.remove('hidden');
    }
    
    hideBrokerModal() {
        this.brokerModal.classList.add('hidden');
    }
    
    setBrokerHostPlaceholder(brokerType) {
        switch(brokerType) {
            case BrokerTypes.RABBITMQ:
                this.brokerHostInput.placeholder = 'localhost:5672';
                break;
            case BrokerTypes.KAFKA:
                this.brokerHostInput.placeholder = 'localhost:9092';
                break;
            case BrokerTypes.NATS:
                this.brokerHostInput.placeholder = 'localhost:4222';
                break;
            default:
                this.brokerHostInput.placeholder = 'Enter host...';
        }
    }
    
    showConnectionError(message) {
        this.errorDiv.textContent = message;
        this.errorDiv.style.display = 'block';
    }
    
    hideConnectionError() {
        this.errorDiv.style.display = 'none';
    }
    
    setConnectButtonLoading(loading) {
        this.connectBtn.disabled = loading;
        this.connectBtn.textContent = loading ? 'Connecting...' : 'Connect';
    }
    
    // Form Visibility Methods
    setupBrokerSpecificForms(brokerType) {
        console.log('Setting up forms for broker:', brokerType);
        
        // Hide all consumer forms first
        this.kafkaForm.style.display = 'none';
        this.rabbitmqForm.style.display = 'none';
        this.natsForm.style.display = 'none';
        
        // Show relevant consumer form
        switch(brokerType) {
            case BrokerTypes.KAFKA:
                this.kafkaForm.style.display = 'block';
                break;
            case BrokerTypes.RABBITMQ:
                this.rabbitmqForm.style.display = 'block';
                break;
            case BrokerTypes.NATS:
                this.natsForm.style.display = 'block';
                break;
        }
        
        // Setup producer form visibility
        if (brokerType === BrokerTypes.RABBITMQ) {
            this.pubRabbitmqForm.style.display = 'block';
        } else {
            this.pubRabbitmqForm.style.display = 'none';
        }
        
        this.currentBroker = brokerType;
    }
    
    // Consumer Form Methods
    getConsumerFormData() {
        const brokerType = this.currentBroker;
        
        switch(brokerType) {
            case BrokerTypes.KAFKA:
                return {
                    brokers: document.getElementById('kafka-brokers').value,
                    topic: document.getElementById('kafka-topic').value,
                    consumerGroup: document.getElementById('kafka-group').value
                };
            case BrokerTypes.RABBITMQ:
                return {
                    queueName: document.getElementById('rmq-queue').value,
                    exchange: document.getElementById('rmq-exchange').value,
                    routingKey: document.getElementById('rmq-routing').value,
                    isDLQNeeded: document.getElementById('rmq-dlq').checked
                };
            case BrokerTypes.NATS:
                return {
                    subject: document.getElementById('nats-subject').value
                };
            default:
                return {};
        }
    }
    
    clearConsumerForm() {
        // Clear all consumer form inputs
        const inputs = [
            'kafka-brokers', 'kafka-topic', 'kafka-group',
            'rmq-queue', 'rmq-exchange', 'rmq-routing',
            'nats-subject'
        ];
        
        inputs.forEach(id => {
            const element = document.getElementById(id);
            if (element) {
                element.value = '';
            }
        });
        
        // Clear checkbox
        const dlqCheckbox = document.getElementById('rmq-dlq');
        if (dlqCheckbox) {
            dlqCheckbox.checked = false;
        }
    }
    
    // Producer Form Methods
    getProducerFormData() {
        const data = {
            identifier: this.pubIdentifierInput.value,
            message: this.pubMessageTextarea.value
        };
        
        if (this.currentBroker === BrokerTypes.RABBITMQ) {
            data.routingKey = this.pubRoutingKeyInput.value;
        }
        
        return data;
    }
    
    clearProducerForm() {
        this.pubIdentifierInput.value = '';
        this.pubMessageTextarea.value = '';
        this.pubRoutingKeyInput.value = '';
    }
    
    // Consumer Control Methods
    getConsumerId() {
        return this.consumerIdInput.value.trim();
    }
    
    setConsumerId(id) {
        this.consumerIdInput.value = id;
    }
    
    addMessage(message) {
        const timestamp = new Date().toLocaleTimeString();
        const messageLine = `[${timestamp}] ${message}\n`;
        
        if (this.messagesPre.textContent === 'Messages will show here when consuming...') {
            this.messagesPre.textContent = messageLine;
        } else {
            this.messagesPre.textContent += messageLine;
        }
        
        // Auto-scroll to bottom
        this.messagesPre.scrollTop = this.messagesPre.scrollHeight;
    }
    
    clearMessages() {
        this.messagesPre.textContent = 'Messages will show here when consuming...';
    }
    
    // Active Consumers Methods
    updateActiveConsumers(consumers) {
        if (!consumers || consumers.length === 0) {
            this.activeList.innerHTML = '<div class="muted">No active consumers</div>';
            return;
        }
        
        this.activeList.innerHTML = consumers.map(consumer => `
            <div class="consumer-item">
                <span>${consumer.id}</span>
                <span class="${consumer.is_running ? 'ok' : 'err'}">
                    ${consumer.is_running ? 'Running' : 'Stopped'}
                </span>
            </div>
        `).join('');
    }
    
    // Button State Methods
    setStartButtonEnabled(enabled) {
        this.startBtn.disabled = !enabled;
    }
    
    setStopButtonEnabled(enabled) {
        this.stopBtn.disabled = !enabled;
    }
    
    setPublishButtonEnabled(enabled) {
        this.publishBtn.disabled = !enabled;
    }
    
    // Utility Methods
    showNotification(message, type = 'info') {
        // Simple notification system - can be enhanced later
        console.log(`[${type.toUpperCase()}] ${message}`);
        
        // For now, just use alert - can be replaced with toast notifications
        if (type === 'error') {
            alert(`Error: ${message}`);
        } else if (type === 'success') {
            alert(`Success: ${message}`);
        }
    }
    
    validateConsumerForm() {
        const data = this.getConsumerFormData();
        const brokerType = this.currentBroker;
        
        switch(brokerType) {
            case BrokerTypes.KAFKA:
                if (!data.brokers || !data.topic || !data.consumerGroup) {
                    this.showNotification('Please fill all Kafka fields', 'error');
                    return false;
                }
                break;
            case BrokerTypes.RABBITMQ:
                if (!data.queueName || !data.exchange || !data.routingKey) {
                    this.showNotification('Please fill all RabbitMQ fields', 'error');
                    return false;
                }
                break;
            case BrokerTypes.NATS:
                if (!data.subject) {
                    this.showNotification('Please enter NATS subject', 'error');
                    return false;
                }
                break;
        }
        
        return true;
    }
    
    validateProducerForm() {
        const data = this.getProducerFormData();
        
        if (!data.identifier) {
            this.showNotification('Please enter identifier', 'error');
            return false;
        }
        
        if (!data.message) {
            this.showNotification('Please enter message', 'error');
            return false;
        }
        
        if (this.currentBroker === BrokerTypes.RABBITMQ && !data.routingKey) {
            this.showNotification('Please enter routing key for RabbitMQ', 'error');
            return false;
        }
        
        return true;
    }
}

// Export singleton instance
export const uiManager = new UIManager();
