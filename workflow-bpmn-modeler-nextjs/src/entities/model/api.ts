// Model entity API client
import { HttpClient, createHttpClient } from '@/shared/api/http';
import { getFlowableAuthConfig } from '@/shared/api/auth';
import { Model, ModelCreatePayload, ModelUpdatePayload } from './types';

const baseURL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8080';

let modelApiClient: HttpClient | null = null;

function getModelApiClient(): HttpClient {
  if (!modelApiClient) {
    const authConfig = getFlowableAuthConfig();
    modelApiClient = createHttpClient({
      baseURL,
      auth: authConfig,
    });
  }
  return modelApiClient;
}

export const modelApi = {
  list: async (params?: Record<string, any>): Promise<{ data: Model[] }> => {
    const client = getModelApiClient();
    return client.get('/api/repository/models', params);
  },

  get: async (modelId: string): Promise<Model> => {
    const client = getModelApiClient();
    return client.get(`/api/repository/models/${modelId}`);
  },

  create: async (payload: ModelCreatePayload): Promise<Model> => {
    const client = getModelApiClient();
    return client.post('/api/repository/models', payload);
  },

  update: async (modelId: string, payload: ModelUpdatePayload): Promise<Model> => {
    const client = getModelApiClient();
    return client.put(`/api/repository/models/${modelId}`, payload);
  },

  delete: async (modelId: string): Promise<void> => {
    const client = getModelApiClient();
    return client.delete(`/api/repository/models/${modelId}`);
  },

  getSource: async (modelId: string): Promise<string> => {
    const client = getModelApiClient();
    return client.get(`/api/repository/models/${modelId}/source`);
  },

  setSource: async (modelId: string, source: string): Promise<void> => {
    const client = getModelApiClient();
    return client.post(`/api/repository/models/${modelId}/source`, { source });
  },
};
