// API endpoint configuration
export const API_ENDPOINTS = {
  MODELS: '/api/repository/models',
  MODEL_CATEGORIES: ['dmn', 'bpmn', 'cmmn', 'decision', 'decisionservice', 'process', 'case'],
} as const;

export const FLOWABLE_ENDPOINTS = {
  FLOWABLE_REST: '/api/flowable/service',
  DMN_REPOSITORY: '/api/flowable/service/dmn-api/dmn-repository',
  APP_REPOSITORY: '/api/flowable/service/app-repository',
} as const;

export const MODELS_PER_PAGE = 10;
export const DEFAULT_TENANT_ID = 'default';
