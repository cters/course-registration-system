// Deployment entity API client
import { HttpClient, createHttpClient } from '@/shared/api/http';
import { getFlowableAuthConfig } from '@/shared/api/auth';
import { Deployment, DeploymentCreatePayload, DeploymentResponse, DeploymentResource } from './types';

const baseURL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8080';

let deploymentApiClient: HttpClient | null = null;

function getDeploymentApiClient(): HttpClient {
  if (!deploymentApiClient) {
    const authConfig = getFlowableAuthConfig();
    deploymentApiClient = createHttpClient({
      baseURL,
      auth: authConfig,
    });
  }
  return deploymentApiClient;
}

export const deploymentApi = {
  list: async (params?: Record<string, any>): Promise<{ data: Deployment[] }> => {
    const client = getDeploymentApiClient();
    return client.get('/api/flowable/service/repository/deployments', params);
  },

  get: async (deploymentId: string): Promise<DeploymentResponse> => {
    const client = getDeploymentApiClient();
    return client.get(`/api/flowable/service/repository/deployments/${deploymentId}`);
  },

  create: async (payload: DeploymentCreatePayload): Promise<DeploymentResponse> => {
    const client = getDeploymentApiClient();
    const formData = new FormData();
    formData.append('file', payload.file);
    if (payload.deploymentKey) formData.append('deploymentKey', payload.deploymentKey);
    if (payload.deploymentName) formData.append('deploymentName', payload.deploymentName);
    if (payload.tenantId) formData.append('tenantId', payload.tenantId);
    
    return client.postFormData('/api/flowable/service/repository/deployments', formData);
  },

  delete: async (deploymentId: string): Promise<void> => {
    const client = getDeploymentApiClient();
    return client.delete(`/api/flowable/service/repository/deployments/${deploymentId}`);
  },

  getResources: async (deploymentId: string): Promise<DeploymentResource[]> => {
    const client = getDeploymentApiClient();
    return client.get(`/api/flowable/service/repository/deployments/${deploymentId}/resources`);
  },
};
