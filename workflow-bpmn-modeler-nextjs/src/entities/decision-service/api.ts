// Decision Service entity API client
import { HttpClient, createHttpClient } from '@/shared/api/http';
import { getFlowableAuthConfig } from '@/shared/api/auth';
import {
  DecisionService,
  DecisionServiceCreatePayload,
  DecisionServiceUpdatePayload,
  DecisionServiceDeployPayload,
  DecisionServiceDeployResult,
} from './types';

const baseURL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8080';

let decisionServiceApiClient: HttpClient | null = null;

function getDecisionServiceApiClient(): HttpClient {
  if (!decisionServiceApiClient) {
    const authConfig = getFlowableAuthConfig();
    decisionServiceApiClient = createHttpClient({
      baseURL,
      auth: authConfig,
    });
  }
  return decisionServiceApiClient;
}

export const decisionServiceApi = {
  list: async (params?: Record<string, any>): Promise<{ data: DecisionService[] }> => {
    const client = getDecisionServiceApiClient();
    return client.get('/api/repository/models', { ...params, category: 'decisionservice' });
  },

  get: async (modelId: string): Promise<DecisionService> => {
    const client = getDecisionServiceApiClient();
    return client.get(`/api/repository/models/${modelId}`);
  },

  create: async (payload: DecisionServiceCreatePayload): Promise<DecisionService> => {
    const client = getDecisionServiceApiClient();
    return client.post('/api/repository/models', {
      ...payload,
      category: 'decisionservice',
    });
  },

  update: async (modelId: string, payload: DecisionServiceUpdatePayload): Promise<DecisionService> => {
    const client = getDecisionServiceApiClient();
    return client.put(`/api/repository/models/${modelId}`, payload);
  },

  delete: async (modelId: string): Promise<void> => {
    const client = getDecisionServiceApiClient();
    return client.delete(`/api/repository/models/${modelId}`);
  },

  deploy: async (payload: DecisionServiceDeployPayload): Promise<DecisionServiceDeployResult> => {
    const client = getDecisionServiceApiClient();
    const formData = new FormData();
    const blob = new Blob([payload.source], { type: 'application/xml' });
    formData.append('file', blob, `${payload.deploymentKey}.dmn`);
    formData.append('deploymentName', payload.deploymentName);
    formData.append('deploymentKey', payload.deploymentKey);
    if (payload.tenantId) formData.append('tenantId', payload.tenantId);

    return client.postFormData('/api/flowable/service/dmn-api/dmn-repository/deployments', formData);
  },

  getSource: async (modelId: string): Promise<string> => {
    const client = getDecisionServiceApiClient();
    return client.get(`/api/repository/models/${modelId}/source`);
  },

  setSource: async (modelId: string, source: string): Promise<void> => {
    const client = getDecisionServiceApiClient();
    return client.post(`/api/repository/models/${modelId}/source`, { source });
  },
};
