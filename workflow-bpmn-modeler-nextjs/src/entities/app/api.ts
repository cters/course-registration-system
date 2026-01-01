// App entity API client
import { HttpClient, createHttpClient } from '@/shared/api/http';
import { getDefaultAuthConfig } from '@/shared/api/auth';
import { App, AppCreatePayload, AppUpdatePayload } from './types';

const baseURL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8080';

let appApiClient: HttpClient | null = null;

function getAppApiClient(): HttpClient {
  if (!appApiClient) {
    const authConfig = getDefaultAuthConfig();
    appApiClient = createHttpClient({
      baseURL,
      auth: authConfig,
    });
  }
  return appApiClient;
}

export const appApi = {
  list: async (params?: Record<string, any>): Promise<{ data: App[] }> => {
    const client = getAppApiClient();
    return client.get('/api/apps', params);
  },

  get: async (appId: string): Promise<App> => {
    const client = getAppApiClient();
    return client.get(`/api/apps/${appId}`);
  },

  create: async (payload: AppCreatePayload): Promise<App> => {
    const client = getAppApiClient();
    return client.post('/api/apps', payload);
  },

  update: async (appId: string, payload: AppUpdatePayload): Promise<App> => {
    const client = getAppApiClient();
    return client.put(`/api/apps/${appId}`, payload);
  },

  delete: async (appId: string): Promise<void> => {
    const client = getAppApiClient();
    return client.delete(`/api/apps/${appId}`);
  },
};
