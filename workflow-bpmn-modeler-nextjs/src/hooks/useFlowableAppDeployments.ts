import { useState, useCallback } from 'react';
import {
  AppDeploymentResponse,
  DataResponseAppDeploymentResponse,
  AppDeploymentResourceResponse,
  AppDeploymentsQuery
} from '@/types/flowable';
import { FLOWABLE_APP_API_BASE_URL, getFlowableAuthHeaders, handleApiError } from '@/lib/api';

interface UseFlowableAppDeploymentsReturn {
  appDeployments: AppDeploymentResponse[];
  loading: boolean;
  error: any;
  total: number;
  fetchAppDeployments: (query?: AppDeploymentsQuery) => Promise<void>;
  getAppDeployment: (deploymentId: string) => Promise<AppDeploymentResponse | null>;
  deleteAppDeployment: (deploymentId: string) => Promise<boolean>;
  getAppDeploymentResource: (deploymentId: string, resourceName: string) => Promise<string[] | null>;
  listDeploymentResources: (deploymentId: string) => Promise<AppDeploymentResourceResponse[] | null>;
  uploadDeployment: (file: File, tenantId?: string, creatorId?: string) => Promise<AppDeploymentResponse | null>;
}

export const useFlowableAppDeployments = (): UseFlowableAppDeploymentsReturn => {
  const [appDeployments, setAppDeployments] = useState<AppDeploymentResponse[]>([]);
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<any>(null);
  const [total, setTotal] = useState<number>(0);

  const fetchAppDeployments = useCallback(async (query?: AppDeploymentsQuery): Promise<void> => {
    setLoading(true);
    setError(null);

    try {
      const url = new URL(`${FLOWABLE_APP_API_BASE_URL}/app-repository/deployments`);
      
      if (query) {
        Object.entries(query).forEach(([key, value]) => {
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

      const data: DataResponseAppDeploymentResponse = await response.json();
      setAppDeployments(data.data);
      setTotal(data.total || data.data.length);
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error fetching app deployments:', errorObj);
    } finally {
      setLoading(false);
    }
  }, []);

  const getAppDeployment = useCallback(async (deploymentId: string): Promise<AppDeploymentResponse | null> => {
    setLoading(true);
    setError(null);

    try {
      const response = await fetch(`${FLOWABLE_APP_API_BASE_URL}/app-repository/deployments/${deploymentId}`, {
        method: 'GET',
        headers: getFlowableAuthHeaders(),
      });

      if (!response.ok) {
        if (response.status === 404) {
          throw new Error('App deployment not found');
        }
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data: AppDeploymentResponse = await response.json();
      return data;
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error fetching app deployment:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const deleteAppDeployment = useCallback(async (deploymentId: string): Promise<boolean> => {
    setLoading(true);
    setError(null);

    try {
      const response = await fetch(`${FLOWABLE_APP_API_BASE_URL}/app-repository/deployments/${deploymentId}`, {
        method: 'DELETE',
        headers: getFlowableAuthHeaders(),
      });

      if (response.status === 204) {
        // Successfully deleted
        setAppDeployments(prev => prev.filter(deployment => deployment.id !== deploymentId));
        setTotal(prev => prev - 1);
        return true;
      } else if (response.status === 404) {
        throw new Error('App deployment not found');
      } else {
        throw new Error(`HTTP error! status: ${response.status}`);
      }
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error deleting app deployment:', errorObj);
      return false;
    } finally {
      setLoading(false);
    }
  }, []);

  const getAppDeploymentResource = useCallback(async (
    deploymentId: string,
    resourceName: string
  ): Promise<string[] | null> => {
    setLoading(true);
    setError(null);

    try {
      const response = await fetch(
        `${FLOWABLE_APP_API_BASE_URL}/app-repository/deployments/${deploymentId}/resourcedata/${resourceName}`,
        {
          method: 'GET',
          headers: getFlowableAuthHeaders(),
        }
      );

      if (!response.ok) {
        if (response.status === 404) {
          throw new Error('Deployment resource not found');
        }
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data: string[] = await response.json();
      return data;
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error fetching deployment resource:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const listDeploymentResources = useCallback(async (
    deploymentId: string
  ): Promise<AppDeploymentResourceResponse[] | null> => {
    setLoading(true);
    setError(null);

    try {
      const response = await fetch(
        `${FLOWABLE_APP_API_BASE_URL}/app-repository/deployments/${deploymentId}/resources`,
        {
          method: 'GET',
          headers: getFlowableAuthHeaders(),
        }
      );

      if (!response.ok) {
        if (response.status === 404) {
          throw new Error('Deployment not found');
        }
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data: AppDeploymentResourceResponse[] = await response.json();
      return data;
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error listing deployment resources:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const uploadDeployment = useCallback(async (
    file: File,
    tenantId?: string,
    creatorId?: string
  ): Promise<AppDeploymentResponse | null> => {
    setLoading(true);
    setError(null);

    try {
      const formData = new FormData();
      formData.append('file', file);

      const url = new URL(`${FLOWABLE_APP_API_BASE_URL}/app-repository/deployments`);
      if (tenantId) url.searchParams.append('tenantId', tenantId);
      if (creatorId) url.searchParams.append('creatorId', creatorId);

      const headers = getFlowableAuthHeaders(false);

      const response = await fetch(url.toString(), {
        method: 'POST',
        headers,
        body: formData,
      });

      if (!response.ok) {
        if (response.status === 400) {
          throw new Error('Invalid deployment file or missing content');
        }
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data: AppDeploymentResponse = await response.json();
      // Add to the list if successful
      setAppDeployments(prev => [data, ...prev]);
      setTotal(prev => prev + 1);
      return data;
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error uploading deployment:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  return {
    appDeployments,
    loading,
    error,
    total,
    fetchAppDeployments,
    getAppDeployment,
    deleteAppDeployment,
    getAppDeploymentResource,
    listDeploymentResources,
    uploadDeployment,
  };
};
