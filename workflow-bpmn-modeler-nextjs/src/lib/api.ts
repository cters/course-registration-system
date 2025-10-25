// Centralized API utilities for the workflow BPMN modeler

export const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8080';

// Flowable API configuration
export const FLOWABLE_API_BASE_URL = process.env.NEXT_PUBLIC_FLOWABLE_API_BASE_URL || 'http://localhost:8080';
export const FLOWABLE_APP_API_BASE_URL = `${FLOWABLE_API_BASE_URL}/flowable-rest/app-api`;

export const getAuthHeaders = () => {
  const token = localStorage.getItem('authToken');
  return {
    'Content-Type': 'application/json',
    ...(token && { 'Authorization': `Bearer ${token}` })
  };
};

export const getFlowableAuthHeaders = (includeContentType: boolean = true) => {
  // For Flowable API, you might need basic auth or token-based auth
  // This is a placeholder - adjust based on your authentication method
  const token = localStorage.getItem('authToken');
  const username = process.env.NEXT_PUBLIC_FLOWABLE_USERNAME;
  const password = process.env.NEXT_PUBLIC_FLOWABLE_PASSWORD;
  
  const headers: Record<string, string> = {};
  
  if (includeContentType) {
    headers['Content-Type'] = 'application/json';
  }
  
  if (username && password) {
    const basicAuth = btoa(`${username}:${password}`);
    headers['Authorization'] = `Basic ${basicAuth}`;
  } else if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }
  
  return headers;
};

export const handleApiError = (error: any) => {
  console.error('API Error:', error);
  
  if (error.name === 'TypeError' && error.message.includes('fetch')) {
    return {
      message: 'Network error. Please check your connection.',
      status: 'NETWORK_ERROR'
    };
  }
  
  if (error.status) {
    return {
      message: error.message || 'An error occurred',
      status: error.status
    };
  }
  
  return {
    message: error.message || 'An unexpected error occurred',
    status: 'UNKNOWN_ERROR'
  };
};
