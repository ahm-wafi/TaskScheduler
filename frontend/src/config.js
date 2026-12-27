// API Configuration
const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080';

// Environment
const ENV = import.meta.env.VITE_ENV || 'development';

// Feature Flags
const ENABLE_GUEST_MODE = import.meta.env.VITE_ENABLE_GUEST_MODE === 'true';
const ENABLE_ANALYTICS = import.meta.env.VITE_ENABLE_ANALYTICS === 'true';

export {
  API_BASE_URL,
  ENV,
  ENABLE_GUEST_MODE,
  ENABLE_ANALYTICS
};
