// Broker dashboard logic
import { api, showToast, $ } from './api.js';

// Notification System
class NotificationManager {
  constructor() {
    this.container = document.getElementById('notification-container');
    this.notifications = new Map();
  }

  show(type, title, message, duration = 5000) {
    const id = Date.now().toString();
    const notification = this.createNotification(id, type, title, message, duration);
    
    this.container.appendChild(notification);
    this.notifications.set(id, notification);

    // Auto remove after duration
    setTimeout(() => {
      this.remove(id);
    }, duration);

    return id;
  }

  createNotification(id, type, title, message, duration) {
    const notification = document.createElement('div');
    notification.className = `notification ${type}`;
    notification.dataset.id = id;

    const time = new Date().toLocaleTimeString();
    
    notification.innerHTML = `
      <div class="notification-header">
        <span class="notification-title">${title}</span>
        <button class="notification-close" onclick="notificationManager.remove('${id}')">&times;</button>
      </div>
      <div class="notification-message">${message}</div>
      <div class="notification-time">${time}</div>
      <div class="notification-progress"></div>
    `;

    return notification;
  }

  remove(id) {
    const notification = this.notifications.get(id);
    if (notification) {
      notification.classList.add('removing');
      setTimeout(() => {
        if (notification.parentNode) {
          notification.parentNode.removeChild(notification);
        }
        this.notifications.delete(id);
      }, 300);
    }
  }

  clear() {
    this.notifications.forEach((notification, id) => {
      this.remove(id);
    });
  }
}

const notificationManager = new NotificationManager();

let currentBroker = null;
let currentDSN = null;

export function showBrokerScreen(broker, dsn) {
  currentBroker = broker;
  currentDSN = dsn;
  
  console.log('[BROKER] Showing broker screen for', broker);
  
  // Hide connection screen
  document.getElementById('connection-screen').classList.remove('active');
  
  // Show broker screen
  const brokerScreen = document.getElementById('broker-screen');
  brokerScreen.classList.add('active');
  
  // Update header
  document.getElementById('connected-broker').textContent = broker.toUpperCase();
  
  // Show connection success notification
  notificationManager.show('success', 'Connected', `Successfully connected to ${broker.toUpperCase()}`, 5000);
  
  // Initialize broker-specific logic
  initBrokerScreen();
}

export function initBrokerScreen() {
  console.log('[BROKER] 🔧 Initializing broker screen');
  
  // Wait for DOM to be ready
  setTimeout(() => {
    console.log('[BROKER] 🔍 Looking for broker screen elements...');
    
    // Consumer section
    initConsumerSection();
    
    // Producer section  
    initProducerSection();
    
    // Load initial data
    loadActiveConsumers();
    
    console.log('[BROKER] ✅ Broker screen initialization completed');
  }, 50);
}

function initConsumerSection() {
  console.log('[BROKER] 🔧 Initializing consumer section...');
  
  // Create consumer form
  const btnCreate = $('btn-create');
  if (btnCreate) {
    btnCreate.addEventListener('click', createConsumer);
    console.log('[BROKER] ✅ Create button listener attached');
  } else {
    console.error('[BROKER] ❌ Create button not found');
  }
  
  // Consumer controls
  $('btn-start')?.addEventListener('click', startConsumer);
  $('btn-stop')?.addEventListener('click', stopConsumer);
  
  // Refresh active consumers
  $('btn-refresh-active')?.addEventListener('click', loadActiveConsumers);
  
  // Broker form toggle
  $('broker')?.addEventListener('change', toggleBrokerForm);
  toggleBrokerForm(); // Initial toggle
  
  console.log('[BROKER] ✅ Consumer section initialized');
}

function initProducerSection() {
  // Publish message
  $('btn-publish')?.addEventListener('click', publishMessage);
  
  // Producer broker form toggle
  $('pub-broker')?.addEventListener('change', toggleProducerForm);
  toggleProducerForm(); // Initial toggle
}

async function createConsumer() {
  const broker = $('broker').value;
  let body = {};
  
  if (broker === 'kafka') {
    body.kafka_config = {
      brokers: $('kafka-brokers').value.split(',').map(s => s.trim()).filter(Boolean),
      consumer_group: $('kafka-group').value,
      topic: $('kafka-topic').value
    };
  } else if (broker === 'rabbitmq') {
    body.rabbitmq_config = {
      exchange: $('rmq-exchange').value,
      routing_key: $('rmq-routing').value,
      queue_name: $('rmq-queue').value,
      is_dlq_needed: $('rmq-dlq').checked
    };
  } else if (broker === 'nats') {
    body.nats_config = { subject: $('nats-subject').value };
  }
  
  try {
    notificationManager.show('info', 'Creating Consumer', `Creating ${broker.toUpperCase()} consumer...`, 3000);
    
    const res = await api.createConsumer(broker, body);
    const id = res?.consumer_id || '';
    
    $('consumer-id').value = id;
    showToast(`Consumer created: ${id}`, 'ok');
    
    notificationManager.show('success', 'Consumer Created', `Consumer connected successfully to ${broker.toUpperCase()}`, 5000);
    
    await loadActiveConsumers();
    await getConsumerStatus(false); // Don't show notification, already shown above
    
  } catch (error) {
    showToast(error.message, 'err');
    notificationManager.show('error', 'Consumer Creation Failed', `Failed to create ${broker.toUpperCase()} consumer: ${error.message}`, 7000);
  }
}

async function loadActiveConsumers() {
  try {
    const res = await api.activeConsumers();
    const ids = res?.consumer_ids || [];
    
    const listEl = $('active-list');
    if (ids.length > 0) {
      listEl.innerHTML = ids.map(id => `
        <div class="consumer-item">
          <span class="consumer-id">${id}</span>
          <div class="consumer-buttons">
            <button class="use-button" data-id="${id}">Use</button>
            <button class="btn-status" data-id="${id}">Get Status</button>
            <button class="btn-remove" data-id="${id}">Remove</button>
          </div>
        </div>
      `).join('');
      
      // Add click handlers to use buttons
      listEl.querySelectorAll('.use-button').forEach(btn => {
        btn.addEventListener('click', () => {
          $('consumer-id').value = btn.dataset.id;
          getConsumerStatus(false); // Don't show notification for "Use" button
        });
      });
      
      // Add click handlers to get status buttons
      listEl.querySelectorAll('.btn-status').forEach(btn => {
        btn.addEventListener('click', () => {
          $('consumer-id').value = btn.dataset.id;
          getConsumerStatus(true); // Show notification for "Get Status" button
        });
      });
      
      // Add click handlers to remove buttons
      listEl.querySelectorAll('.btn-remove').forEach(btn => {
        btn.addEventListener('click', () => {
          removeSpecificConsumer(btn.dataset.id);
        });
      });
    } else {
      listEl.innerHTML = '<div class="muted">No active consumers</div>';
    }
    
  } catch (error) {
    $('active-list').innerHTML = `<div class="err">Error: ${error.message}</div>`;
  }
}

async function getConsumerStatus(showNotification = false) {
  const id = $('consumer-id').value.trim();
  if (!id) {
    $('status').textContent = 'status: —';
    return;
  }
  
  try {
    const res = await api.consumerStatus(id);
    const status = res?.is_running ? 'running' : 'stopped';
    const brokerType = res?.broker_type || '-';
    
    $('status').textContent = `status: ${status} (${brokerType})`;
    $('status').className = res?.is_running ? 'ok' : 'muted';
    
    // Only show notification if explicitly requested (like from button click)
    if (showNotification) {
      const statusMessage = res?.is_running ? 
        `Consumer ${id.substring(0, 8)} is running on ${brokerType.toUpperCase()}` :
        `Consumer ${id.substring(0, 8)} is stopped on ${brokerType.toUpperCase()}`;
      
      notificationManager.show(
        res?.is_running ? 'success' : 'info',
        'Consumer Status',
        statusMessage,
        4000
      );
    }
  } catch (error) {
    $('status').textContent = error.message;
    $('status').className = 'err';
    if (showNotification) {
      notificationManager.show('error', 'Status Check Failed', `Failed to get consumer status: ${error.message}`, 5000);
    }
  }
}

async function startConsumer() {
  const id = $('consumer-id').value.trim();
  if (!id) return showToast('Set consumer_id', 'err');
  
  try {
    notificationManager.show('info', 'Starting Consumer', `Starting consumer ${id.substring(0, 8)}...`, 3000);
    
    const result = await api.startConsumer(id);
    const message = result?.status || 'consumer started successfully';
    showToast(message, 'ok');
    
    notificationManager.show('success', 'Consumer Started', `Consumer ${id.substring(0, 8)} is now running`, 5000);
    
    // Update status without notification (already shown above)
    await getConsumerStatus(false);
    await loadActiveConsumers();
    
    // Start streaming messages
    startMessageStream(id);
  } catch (error) {
    showToast(error.message, 'err');
    notificationManager.show('error', 'Consumer Start Failed', `Failed to start consumer: ${error.message}`, 7000);
  }
}

async function stopConsumer() {
  const id = $('consumer-id').value.trim();
  if (!id) return showToast('Set consumer_id', 'err');
  
  try {
    notificationManager.show('warning', 'Stopping Consumer', `Stopping consumer ${id.substring(0, 8)}...`, 3000);
    
    const result = await api.stopConsumer(id);
    const message = result?.status || 'consumer stopped successfully';
    showToast(message, 'ok');
    
    notificationManager.show('info', 'Consumer Stopped', `Consumer ${id.substring(0, 8)} has been stopped`, 5000);
    
    // Update status without notification (already shown above)
    await getConsumerStatus(false);
    await loadActiveConsumers();
    
    // Stop streaming messages
    stopMessageStream();
  } catch (error) {
    showToast(error.message, 'err');
    notificationManager.show('error', 'Consumer Stop Failed', `Failed to stop consumer: ${error.message}`, 7000);
  }
}

async function removeConsumer() {
  const id = $('consumer-id').value.trim();
  if (!id) return showToast('Set consumer_id', 'err');
  
  try {
    notificationManager.show('warning', 'Removing Consumer', `Removing consumer ${id.substring(0, 8)}...`, 3000);
    
    const result = await api.removeConsumer(id);
    const message = result?.status || 'consumer removed successfully';
    showToast(message, 'ok');
    
    notificationManager.show('info', 'Consumer Removed', `Consumer ${id.substring(0, 8)} has been removed`, 5000);
    
    await loadActiveConsumers();
    // Clear the consumer ID field after removal
    $('consumer-id').value = '';
    $('status').textContent = 'status: —';
  } catch (error) {
    showToast(error.message, 'err');
    notificationManager.show('error', 'Consumer Removal Failed', `Failed to remove consumer: ${error.message}`, 7000);
  }
}

async function removeSpecificConsumer(id) {
  try {
    notificationManager.show('warning', 'Removing Consumer', `Removing consumer ${id.substring(0, 8)}...`, 3000);
    
    const result = await api.removeConsumer(id);
    const message = result?.status || 'consumer removed successfully';
    showToast(message, 'ok');
    
    notificationManager.show('info', 'Consumer Removed', `Consumer ${id.substring(0, 8)} has been removed`, 5000);
    
    await loadActiveConsumers();
    
    // Clear the consumer ID field if it matches the removed consumer
    if ($('consumer-id').value === id) {
      $('consumer-id').value = '';
      $('status').textContent = 'status: —';
    }
  } catch (error) {
    showToast(error.message, 'err');
    notificationManager.show('error', 'Consumer Removal Failed', `Failed to remove consumer: ${error.message}`, 7000);
  }
}

async function publishMessage() {
  const broker = $('pub-broker').value;
  const identifier = $('pub-identifier').value.trim();
  const messageText = $('pub-message').value.trim();
  
  if (!identifier) return showToast('identifier is required', 'err');
  if (!messageText) return showToast('message is required', 'err');
  
  let message;
  try {
    message = JSON.parse(messageText);
  } catch (e) {
    return showToast('invalid JSON in message', 'err');
  }
  
  let body = { identifier, message };
  if (broker === 'rabbitmq') {
    const routingKey = $('pub-routing-key').value.trim();
    if (!routingKey) return showToast('routing key is required for RabbitMQ', 'err');
    body.routing_key = routingKey;
  }
  
  try {
    notificationManager.show('info', 'Publishing Message', `Publishing to ${broker.toUpperCase()}...`, 3000);
    
    const result = await api.publishMessage(broker, body);
    const message = result?.status || 'message published successfully';
    showToast(message, 'ok');
    
    notificationManager.show('success', 'Message Published', `Message published successfully to ${broker.toUpperCase()}`, 5000);
  } catch (error) {
    showToast(error.message, 'err');
    notificationManager.show('error', 'Publish Failed', `Failed to publish message: ${error.message}`, 7000);
  }
}

function toggleBrokerForm() {
  const broker = $('broker').value;
  $('form-kafka').style.display = broker === 'kafka' ? '' : 'none';
  $('form-rabbitmq').style.display = broker === 'rabbitmq' ? '' : 'none';
  $('form-nats').style.display = broker === 'nats' ? '' : 'none';
}

function toggleProducerForm() {
  const broker = $('pub-broker').value;
  $('pub-form-rabbitmq').style.display = broker === 'rabbitmq' ? '' : 'none';
}

// Message streaming functionality
let messageStreamInterval = null;

function startMessageStream(consumerId) {
  stopMessageStream(); // Stop any existing stream
  
  const messagesEl = $('messages');
  messagesEl.textContent = 'Starting message stream...';
  
  // For now, this is a placeholder - you'll need to implement actual message streaming
  // This could be WebSocket connection, Server-Sent Events, or polling
  messageStreamInterval = setInterval(() => {
    // Placeholder: simulate receiving messages
    const timestamp = new Date().toISOString();
    messagesEl.textContent += `\n[${timestamp}] Message received from consumer ${consumerId}`;
  }, 2000);
  
  console.log('[BROKER] 📡 Message stream started for consumer:', consumerId);
}

function stopMessageStream() {
  if (messageStreamInterval) {
    clearInterval(messageStreamInterval);
    messageStreamInterval = null;
    
    const messagesEl = $('messages');
    messagesEl.textContent += '\n\n--- Message stream stopped ---';
    
    console.log('[BROKER] 📡 Message stream stopped');
  }
}
