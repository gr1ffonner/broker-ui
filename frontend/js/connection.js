// Connection screen logic
import { api, showToast, $ } from './api.js';

let connectionState = {
  broker: null,
  dsn: null,
  connected: false
};

export function initConnectionScreen() {
  console.log('[CONNECTION] 🔗 Initializing connection screen');
  
  // Wait for DOM to be ready
  setTimeout(() => {
    console.log('[CONNECTION] 🔍 Looking for connection screen elements...');
    
    const btnTest = $('btn-test');
    const btnConnect = $('btn-connect');
    const testDsn = $('test-dsn');
    const testBroker = $('test-broker');
    
    console.log('[CONNECTION] 📝 Elements found:', {
      btnTest: !!btnTest,
      btnConnect: !!btnConnect,
      testDsn: !!testDsn,
      testBroker: !!testBroker
    });
    
    // Test connection button
    if (btnTest) {
      btnTest.addEventListener('click', testConnection);
      console.log('[CONNECTION] ✅ Test button listener attached');
    } else {
      console.error('[CONNECTION] ❌ Test button not found');
    }
    
    // Connect button
    if (btnConnect) {
      btnConnect.addEventListener('click', connectToBroker);
      console.log('[CONNECTION] ✅ Connect button listener attached');
    } else {
      console.error('[CONNECTION] ❌ Connect button not found');
    }
    
    // DSN input change
    if (testDsn) {
      testDsn.addEventListener('input', (e) => {
        connectionState.dsn = e.target.value.trim();
        updateConnectButton();
      });
      console.log('[CONNECTION] ✅ DSN input listener attached');
    } else {
      console.error('[CONNECTION] ❌ DSN input not found');
    }
    
    // Broker select change
    if (testBroker) {
      testBroker.addEventListener('change', (e) => {
        connectionState.broker = e.target.value;
        updateDSNPlaceholder();
      });
      console.log('[CONNECTION] ✅ Broker select listener attached');
    } else {
      console.error('[CONNECTION] ❌ Broker select not found');
    }
    
    console.log('[CONNECTION] ✅ Event listeners setup completed');
  }, 50);
}

async function testConnection() {
  console.log('[CONNECTION] 🧪 Test connection button clicked');
  
  const broker = $('test-broker').value;
  const dsn = $('test-dsn').value.trim();
  
  console.log('[CONNECTION] 📝 Test connection params:', { broker, dsn });
  
  if (!dsn) {
    console.log('[CONNECTION] ❌ DSN is empty');
    showToast('DSN is required', 'err');
    return;
  }
  
  try {
    console.log('[CONNECTION] 🔄 Starting connection test...');
    $('btn-test').disabled = true;
    $('btn-test').textContent = 'Testing...';
    
    const result = await api.testConnection(broker, dsn);
    console.log('[CONNECTION] ✅ Test connection result:', result);
    
    const message = result?.status || 'connection tested successfully';
    
    showToast(message, 'ok');
    
    // Update connection state
    connectionState.broker = broker;
    connectionState.dsn = dsn;
    connectionState.connected = true;
    
    console.log('[CONNECTION] 📊 Connection state updated:', connectionState);
    
    // Show connect button
    updateConnectButton();
    
  } catch (error) {
    console.error('[CONNECTION] ❌ Test connection error:', error);
    
    // Parse error message for better user experience
    let userMessage = error.message;
    const currentBroker = connectionState.broker || $('test-broker').value;
    
    // Check if we have structured error response
    if (error.response && typeof error.response === 'object') {
      const responseMessage = error.response.message || '';
      const details = error.response.details || [];
      
      // Check for specific broker connection errors and provide human-readable messages
      if (responseMessage.includes('failed to validate') || 
          responseMessage.includes('multiple Read calls return no data or error') ||
          responseMessage.includes('connection test failed')) {
        
        const examples = {
          kafka: 'localhost:9093',
          rabbitmq: 'amqp://guest:guest@localhost:5672/',
          nats: 'localhost:4222'
        };
        
        userMessage = `Invalid ${currentBroker.toUpperCase()} connection format. Please check your DSN (e.g., ${examples[currentBroker]})`;
      } else if (responseMessage.includes('connection refused') || 
                 responseMessage.includes('no such host')) {
        userMessage = `Cannot connect to ${currentBroker.toUpperCase()} broker. Check if the service is running and the address is correct`;
      } else if (responseMessage.includes('timeout')) {
        userMessage = `Connection timeout. Check if the ${currentBroker.toUpperCase()} broker is accessible`;
      } else if (responseMessage.includes('authentication') || responseMessage.includes('auth')) {
        userMessage = `Authentication failed for ${currentBroker.toUpperCase()}. Check your credentials`;
      } else if (responseMessage.includes('network') || responseMessage.includes('dial')) {
        userMessage = `Network error connecting to ${currentBroker.toUpperCase()}. Check your network connection and broker address`;
      }
    } else {
      // Fallback for non-structured errors
      if (error.message.includes('failed to validate') || 
          error.message.includes('multiple Read calls return no data or error') ||
          error.message.includes('connection test failed')) {
        
        const examples = {
          kafka: 'localhost:9093',
          rabbitmq: 'amqp://guest:guest@localhost:5672/',
          nats: 'localhost:4222'
        };
        
        userMessage = `Invalid ${currentBroker.toUpperCase()} connection format. Please check your DSN (e.g., ${examples[currentBroker]})`;
      }
    }
    
    showToast(userMessage, 'err');
    connectionState.connected = false;
    updateConnectButton();
  } finally {
    $('btn-test').disabled = false;
    $('btn-test').textContent = 'Test Connection';
    console.log('[CONNECTION] ✅ Test connection completed');
  }
}

function updateConnectButton() {
  console.log('[CONNECTION] 🔄 Updating connect button...');
  const connectBtn = $('btn-connect');
  
  if (connectionState.connected && connectionState.dsn) {
    console.log('[CONNECTION] ✅ Showing connect button');
    connectBtn.style.display = 'block';
    connectBtn.textContent = `Connect to ${connectionState.broker.toUpperCase()}`;
  } else {
    console.log('[CONNECTION] ❌ Hiding connect button');
    connectBtn.style.display = 'none';
  }
}

function updateDSNPlaceholder() {
  const broker = $('test-broker').value;
  const placeholders = {
    kafka: 'localhost:9093',
    rabbitmq: 'amqp://guest:guest@localhost:5672/',
    nats: 'localhost:4222'
  };
  
  $('test-dsn').placeholder = `DSN (e.g., ${placeholders[broker]})`;
}

async function connectToBroker() {
  console.log('[CONNECTION] 🚀 Connect to broker button clicked');
  console.log('[CONNECTION] 📊 Connection state:', connectionState);
  
  if (!connectionState.connected) {
    console.log('[CONNECTION] ❌ Connection not tested yet');
    showToast('Please test connection first', 'err');
    return;
  }
  
  try {
    console.log('[CONNECTION] 🔄 Starting broker connection...');
    showToast(`Connecting to ${connectionState.broker.toUpperCase()}...`, 'ok');
    
    // Navigate to broker screen using dynamic import to avoid circular dependency
    console.log('[CONNECTION] 📦 Importing main.js for broker screen...');
    const { showScreen } = await import('./main.js');
    console.log('[CONNECTION] ✅ Main.js imported, calling showScreen...');
    
    await showScreen('broker');
    console.log('[CONNECTION] ✅ Broker screen loaded');
    
    // Update broker screen with connection info
    const connectedBrokerEl = document.getElementById('connected-broker');
    if (connectedBrokerEl) {
      connectedBrokerEl.textContent = connectionState.broker.toUpperCase();
      console.log('[CONNECTION] ✅ Updated connected-broker element');
    } else {
      console.error('[CONNECTION] ❌ connected-broker element not found');
    }
    
    console.log('[CONNECTION] ✅ Broker connection completed');
    
  } catch (error) {
    console.error('[CONNECTION] ❌ Broker connection error:', error);
    showToast(error.message, 'err');
  }
}

// Export connection state for use in other modules
export { connectionState };
