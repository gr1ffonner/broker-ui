// Home screen logic
import { api, showToast, $ } from './api.js';

let selectedBroker = null;

export function initHomeScreen() {
  console.log('[HOME] Initializing home screen');
  
  // Add click handlers to broker cards
  const brokerCards = document.querySelectorAll('.broker-card');
  brokerCards.forEach(card => {
    card.addEventListener('click', () => selectBroker(card.dataset.broker));
  });
  
  // Add click handlers to select buttons
  const selectButtons = document.querySelectorAll('.select-broker');
  selectButtons.forEach(button => {
    button.addEventListener('click', (e) => {
      e.stopPropagation();
      const card = button.closest('.broker-card');
      selectBroker(card.dataset.broker);
    });
  });
}

function selectBroker(broker) {
  selectedBroker = broker;
  console.log('[HOME] 🔘 Broker selected:', broker);
  console.log('[HOME] 📋 Available broker cards:', document.querySelectorAll('.broker-card').length);
  
  // Update UI to show selection
  document.querySelectorAll('.broker-card').forEach(card => {
    card.classList.remove('selected');
    console.log('[HOME] 🗑️ Removed selection from:', card.dataset.broker);
  });
  
  const selectedCard = document.querySelector(`[data-broker="${broker}"]`);
  if (selectedCard) {
    selectedCard.classList.add('selected');
    console.log('[HOME] ✅ Added selection to:', selectedCard.dataset.broker);
  } else {
    console.error('[HOME] ❌ Could not find card for broker:', broker);
  }
  
  // Navigate to connection screen
  console.log('[HOME] 🚀 Starting navigation to connection screen...');
  showConnectionScreen(broker);
}

async function showConnectionScreen(broker) {
  console.log('[HOME] 🔄 Starting showConnectionScreen for:', broker);
  
  try {
    // Navigate to connection screen using dynamic import to avoid circular dependency
    console.log('[HOME] 📦 Importing main.js...');
    const { showScreen } = await import('./main.js');
    console.log('[HOME] ✅ Main.js imported, calling showScreen...');
    
    await showScreen('connection');
    console.log('[HOME] ✅ showScreen completed');
    
    // Wait for DOM to be updated and connection screen to initialize
    console.log('[HOME] ⏱️ Setting timeout for DOM updates...');
    setTimeout(() => {
      console.log('[HOME] 🔍 Looking for connection screen elements...');
      
      // Update connection screen with selected broker
      const selectedBrokerEl = document.getElementById('selected-broker');
      const testBrokerEl = document.getElementById('test-broker');
      const dsnInput = document.getElementById('test-dsn');
      
      console.log('[HOME] 📝 Elements found:', {
        selectedBroker: !!selectedBrokerEl,
        testBroker: !!testBrokerEl,
        dsnInput: !!dsnInput
      });
      
      if (selectedBrokerEl) {
        selectedBrokerEl.textContent = broker.toUpperCase();
        console.log('[HOME] ✅ Updated selected-broker element');
      } else {
        console.error('[HOME] ❌ selected-broker element not found');
      }
      
      if (testBrokerEl) {
        testBrokerEl.value = broker;
        console.log('[HOME] ✅ Updated test-broker element');
      } else {
        console.error('[HOME] ❌ test-broker element not found');
      }
      
      // Set appropriate DSN placeholder
      const placeholders = {
        kafka: 'localhost:9093',
        rabbitmq: 'amqp://guest:guest@localhost:5672/',
        nats: 'localhost:4222'
      };
      
      if (dsnInput) {
        dsnInput.placeholder = `DSN (e.g., ${placeholders[broker]})`;
        console.log('[HOME] ✅ Updated DSN placeholder');
      } else {
        console.error('[HOME] ❌ test-dsn element not found');
      }
      
      console.log('[HOME] ✅ Connection screen updated for', broker);
    }, 150);
    
    console.log('[HOME] ✅ Navigated to connection screen for', broker);
  } catch (error) {
    console.error('[HOME] ❌ Error in showConnectionScreen:', error);
  }
}

// Export for use in main.js
export { selectedBroker };
