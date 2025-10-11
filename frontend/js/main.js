// Main application logic
import { initHomeScreen } from './home.js';
import { initConnectionScreen } from './connection.js';

// Application state
const app = {
  currentScreen: 'home',
  broker: null,
  dsn: null
};

// Load screen from file
async function loadScreen(screenName) {
  try {
    const response = await fetch(`screens/${screenName}.html`);
    const html = await response.text();
    return html;
  } catch (error) {
    console.error('[APP] Failed to load screen:', screenName, error);
    return null;
  }
}

// Initialize application
document.addEventListener('DOMContentLoaded', async () => {
  console.log('[APP] Initializing application');
  
  const appContainer = document.getElementById('app');
  
  // Initialize navigation
  initNavigation();
  
  // Load and show home screen
  const homeHtml = await loadScreen('home');
  if (homeHtml) {
    appContainer.innerHTML = homeHtml;
    initHomeScreen();
    updateNavigation('home');
  }
  
  console.log('[APP] Application ready');
});

// Screen management
export async function showScreen(screenName) {
  console.log('[APP] 🖥️ Showing screen:', screenName);
  
  const appContainer = document.getElementById('app');
  console.log('[APP] 📦 App container found:', !!appContainer);
  
  // Load screen HTML
  console.log('[APP] 📥 Loading screen HTML for:', screenName);
  const screenHtml = await loadScreen(screenName);
  if (!screenHtml) {
    console.error('[APP] ❌ Failed to load screen:', screenName);
    return;
  }
  console.log('[APP] ✅ Screen HTML loaded, length:', screenHtml.length);
  
  // Update container
  console.log('[APP] 🔄 Updating container innerHTML...');
  appContainer.innerHTML = screenHtml;
  console.log('[APP] ✅ Container updated');
  
  // Initialize screen logic
  console.log('[APP] 🔧 Initializing screen logic for:', screenName);
  switch (screenName) {
    case 'home':
      console.log('[APP] 🏠 Initializing home screen...');
      initHomeScreen();
      console.log('[APP] ✅ Home screen initialized');
      break;
    case 'connection':
      console.log('[APP] 🔗 Initializing connection screen...');
      initConnectionScreen();
      console.log('[APP] ✅ Connection screen initialized');
      break;
    case 'broker':
      console.log('[APP] 📊 Initializing broker screen...');
      // Import dynamically to avoid circular dependency
      const { initBrokerScreen } = await import('./broker.js');
      initBrokerScreen();
      console.log('[APP] ✅ Broker screen initialized');
      break;
  }
  
  app.currentScreen = screenName;
  updateNavigation(screenName);
  console.log('[APP] ✅ Screen change completed:', screenName);
}

// Navigation helpers
export function goHome() {
  showScreen('home');
}

export function goToConnection(broker) {
  app.broker = broker;
  showScreen('connection');
}

export function goToBroker(broker, dsn) {
  app.broker = broker;
  app.dsn = dsn;
  showScreen('broker');
}

// Navigation functions
function initNavigation() {
  console.log('[APP] 🧭 Initializing navigation...');
  
  // Home button
  const navHome = document.getElementById('nav-home');
  if (navHome) {
    navHome.addEventListener('click', () => {
      console.log('[APP] 🏠 Home navigation clicked');
      showScreen('home');
    });
  }
  
  // Connection button
  const navConnection = document.getElementById('nav-connection');
  if (navConnection) {
    navConnection.addEventListener('click', () => {
      console.log('[APP] 🔗 Connection navigation clicked');
      showScreen('connection');
    });
  }
  
  // Broker button
  const navBroker = document.getElementById('nav-broker');
  if (navBroker) {
    navBroker.addEventListener('click', () => {
      console.log('[APP] 📊 Broker navigation clicked');
      showScreen('broker');
    });
  }
  
  console.log('[APP] ✅ Navigation initialized');
}

function updateNavigation(currentScreen) {
  console.log('[APP] 🧭 Updating navigation for:', currentScreen);
  
  // Reset all buttons
  document.querySelectorAll('.nav-button').forEach(btn => {
    btn.classList.remove('active');
    btn.style.display = 'none';
  });
  
  // Show relevant buttons based on current screen
  const navHome = document.getElementById('nav-home');
  const navConnection = document.getElementById('nav-connection');
  const navBroker = document.getElementById('nav-broker');
  
  if (navHome) {
    navHome.style.display = 'block';
    if (currentScreen === 'home') {
      navHome.classList.add('active');
    }
  }
  
  if (navConnection) {
    navConnection.style.display = 'block';
    if (currentScreen === 'connection') {
      navConnection.classList.add('active');
    }
  }
  
  if (navBroker) {
    navBroker.style.display = 'block';
    if (currentScreen === 'broker') {
      navBroker.classList.add('active');
    }
  }
  
  console.log('[APP] ✅ Navigation updated');
}

// Export app state
export { app };
