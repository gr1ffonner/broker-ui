// API client for broker backend
const API_BASE = '';

// Debug flag
window.DEBUG = true;
const log = (...args) => { if (window.DEBUG) console.log('[API]', ...args); };
const logErr = (...args) => { if (window.DEBUG) console.error('[API]', ...args); };

// HTTP helper
async function http(method, path, body, query) {
  const qs = query ? '?' + new URLSearchParams(query).toString() : '';
  const url = API_BASE + path + qs;
  const init = { 
    method, 
    headers: body ? { 'Content-Type': 'application/json' } : undefined, 
    body: body ? JSON.stringify(body) : undefined 
  };
  
  log('HTTP', method, url, body || '');
  
  try {
    const res = await fetch(url, init);
    const text = await res.text();
    const ok = res.ok;
    let parsed;
    try { parsed = JSON.parse(text); } catch { parsed = text; }
    
    log('HTTP RESP', method, url, res.status, parsed);
    
    if (!ok) {
      // Create error with structured response data
      const error = new Error(typeof parsed === 'string' ? parsed : parsed.message || 'Request failed');
      error.status = res.status;
      error.response = parsed;
      throw error;
    }
    
    return parsed;
  } catch (error) {
    logErr('HTTP ERROR', method, url, error);
    throw error;
  }
}

// API methods
export const api = {
  // Test connection
  testConnection: (broker, dsn) => http('POST', '/api/v1/broker/test-connection', { dsn }, { broker }),
  
  // Consumer operations
  createConsumer: (broker, body) => http('POST', '/api/v1/consumer/create-consumer', body, { broker }),
  activeConsumers: () => http('GET', '/api/v1/consumer/get-active-consumers'),
  consumerStatus: (id) => http('GET', '/api/v1/consumer/get-consumer-status', undefined, { consumer_id: id }),
  startConsumer: (id) => http('POST', '/api/v1/consumer/start-consuming', { consumer_id: id }),
  stopConsumer: (id) => http('POST', '/api/v1/consumer/stop-consuming', { consumer_id: id }),
  removeConsumer: (id) => http('POST', '/api/v1/consumer/remove-consumer', { consumer_id: id }),
  
  // Producer operations
  publishMessage: (broker, body) => http('POST', '/api/v1/producer/publish-message', body, { broker }),
  
  // Health
  health: () => http('GET', '/live')
};

// Toast notification helper
export function showToast(message, type = 'info') {
  const toast = document.getElementById('toast');
  if (!toast) return;
  
  toast.textContent = message;
  toast.className = type;
  
  setTimeout(() => {
    toast.textContent = '';
    toast.className = '';
  }, 3000);
}

// Utility functions
export const $ = (id) => document.getElementById(id);
export const $$ = (selector) => document.querySelectorAll(selector);
