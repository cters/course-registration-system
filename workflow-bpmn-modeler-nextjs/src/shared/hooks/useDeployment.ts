import { useState, useCallback } from 'react';
import { 
  DeploymentResponse, 
  DeploymentCreatePayload, 
} from '@/entities/deployment/types';
import { DataResponse } from '@/shared/types/api';
import { API_ENDPOINTS, getFlowableAuthHeaders, handleApiError } from '@/shared/lib/api';

// Type aliases for deployment operations
type DeploymentCreateRequest = DeploymentCreatePayload;
type DeploymentQuery = Record<string, any>;
type DataResponseDeploymentResponse = DataResponse<DeploymentResponse>;

interface UseDeploymentReturn {
  deployments: DeploymentResponse[];
  loading: boolean;
  error: any;
  total: number;
  listDeployments: (params?: DeploymentQuery) => Promise<DataResponseDeploymentResponse | null>;
  createDeployment: (deploymentData: DeploymentCreateRequest) => Promise<DeploymentResponse | null>;
  clearDeployments: () => void;
}

export const useDeployment = (): UseDeploymentReturn => {
  const [deployments, setDeployments] = useState<DeploymentResponse[]>([]);
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<any>(null);
  const [total, setTotal] = useState<number>(0);

  const listDeployments = useCallback(async (params?: DeploymentQuery): Promise<DataResponseDeploymentResponse | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const url = new URL(`${API_ENDPOINTS.flowableService}/repository/deployments`);
      
      if (params) {
        Object.entries(params).forEach(([key, value]) => {
          if (value !== undefined && value !== null) {
            url.searchParams.append(key, String(value));
          }
        });
      }

      const response = await fetch(url.toString(), {
        method: 'GET',
        headers: getFlowableAuthHeaders(),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data: DataResponseDeploymentResponse = await response.json();
      setDeployments(data.data);
      setTotal(data.total);
      
      return data;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error listing deployments:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const createDeployment = useCallback(async (deploymentData: DeploymentCreateRequest): Promise<DeploymentResponse | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const formData = new FormData();
      formData.append('file', deploymentData.file);
      
      if (deploymentData.deploymentKey) {
        formData.append('deploymentKey', deploymentData.deploymentKey);
      }
      
      if (deploymentData.deploymentName) {
        formData.append('deploymentName', deploymentData.deploymentName);
      }
      
      if (deploymentData.tenantId) {
        formData.append('tenantId', deploymentData.tenantId);
      }

      const response = await fetch(`${API_ENDPOINTS.flowableService}/repository/deployments`, {
        method: 'POST',
        headers: getFlowableAuthHeaders(false), // Don't include Content-Type for FormData
        body: formData,
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const createdDeployment: DeploymentResponse = await response.json();
      
      // Add to deployments list
      setDeployments(prev => [createdDeployment, ...prev]);
      setTotal(prev => prev + 1);
      
      return createdDeployment;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error creating deployment:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const clearDeployments = useCallback(() => {
    setDeployments([]);
    setTotal(0);
    setError(null);
  }, []);

  return {
    deployments,
    loading,
    error,
    total,
    listDeployments,
    createDeployment,
    clearDeployments
  };
};
