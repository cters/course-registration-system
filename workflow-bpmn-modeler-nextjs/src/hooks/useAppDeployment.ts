'use client';

import { useState, useEffect, useCallback } from 'react';
import { 
  AppDeploymentResponse, 
  AppDeploymentResourceResponse,
  AppDeploymentsQuery
} from '../types/flowable';
import { FLOWABLE_APP_API_BASE_URL, getFlowableAuthHeaders, handleApiError } from '../lib/api';

// Types for app deployment operations
export interface AppDeploymentRequest {
  name: string;
  category?: string;
  tenantId?: string;
  creatorId?: string;
}

export interface AppDeploymentUpdateRequest {
  name?: string;
  category?: string;
}

export interface AppDeploymentError {
  message: string;
  status?: number;
  code?: string;
}

interface UseAppDeploymentReturn {
  appDeployment: AppDeploymentResponse | null;
  loading: boolean;
  error: AppDeploymentError | null;
  createAppDeployment: (file: File, deploymentData?: AppDeploymentRequest) => Promise<AppDeploymentResponse | null>;
  updateAppDeployment: (id: string, updates: AppDeploymentUpdateRequest) => Promise<AppDeploymentResponse | null>;
  deleteAppDeployment: (id: string) => Promise<boolean>;
  duplicateAppDeployment: (id: string, newName?: string) => Promise<AppDeploymentResponse | null>;
  getAppDeploymentResource: (id: string, resourceName: string) => Promise<string[] | null>;
  listDeploymentResources: (id: string) => Promise<AppDeploymentResourceResponse[] | null>;
  getDeploymentResourceContent: (id: string, resourceName: string) => Promise<string | null>;
  clearAppDeployment: () => void;
}

export const useAppDeployment = (deploymentId?: string): UseAppDeploymentReturn => {
  const [appDeployment, setAppDeployment] = useState<AppDeploymentResponse | null>(null);
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<AppDeploymentError | null>(null);

  const createAppDeployment = useCallback(async (
    file: File, 
    deploymentData?: AppDeploymentRequest
  ): Promise<AppDeploymentResponse | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const formData = new FormData();
      formData.append('file', file);

      const url = new URL(`${FLOWABLE_APP_API_BASE_URL}/app-repository/deployments`);
      if (deploymentData?.tenantId) url.searchParams.append('tenantId', deploymentData.tenantId);
      if (deploymentData?.creatorId) url.searchParams.append('creatorId', deploymentData.creatorId);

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

      const createdDeployment: AppDeploymentResponse = await response.json();
      setAppDeployment(createdDeployment);
      
      return createdDeployment;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error creating app deployment:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const updateAppDeployment = useCallback(async (
    id: string, 
    updates: AppDeploymentUpdateRequest
  ): Promise<AppDeploymentResponse | null> => {
    setLoading(true);
    setError(null);
    
    try {
      // Note: Flowable API might not support direct updates to deployments
      // This is a placeholder implementation - you might need to redeploy instead
      const response = await fetch(`${FLOWABLE_APP_API_BASE_URL}/app-repository/deployments/${id}`, {
        method: 'PUT',
        headers: getFlowableAuthHeaders(),
        body: JSON.stringify(updates),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const updatedDeployment: AppDeploymentResponse = await response.json();
      setAppDeployment(updatedDeployment);
      
      return updatedDeployment;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error updating app deployment:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const deleteAppDeployment = useCallback(async (id: string): Promise<boolean> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`${FLOWABLE_APP_API_BASE_URL}/app-repository/deployments/${id}`, {
        method: 'DELETE',
        headers: getFlowableAuthHeaders(),
      });

      if (!response.ok) {
        if (response.status === 404) {
          throw new Error('App deployment not found');
        }
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      // Clear the deployment if it was the one being deleted
      if (appDeployment?.id === id) {
        setAppDeployment(null);
      }
      
      return true;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error deleting app deployment:', errorObj);
      return false;
    } finally {
      setLoading(false);
    }
  }, [appDeployment?.id]);

  const duplicateAppDeployment = useCallback(async (
    id: string, 
    newName?: string
  ): Promise<AppDeploymentResponse | null> => {
    setLoading(true);
    setError(null);
    
    try {
      // First, get the original deployment
      const originalDeployment = await getAppDeployment(id);
      if (!originalDeployment) {
        throw new Error('Original deployment not found');
      }

      // Get the deployment resources
      const resources = await listDeploymentResources(id);
      if (!resources || resources.length === 0) {
        throw new Error('No resources found in the original deployment');
      }

      // Get the main resource content (assuming the first resource is the main one)
      const mainResource = resources[0];
      const resourceContent = await getDeploymentResourceContent(id, mainResource.id);
      if (!resourceContent) {
        throw new Error('Could not retrieve resource content for duplication');
      }

      // Create a new file with the content
      const blob = new Blob([resourceContent], { type: 'application/zip' });
      const fileName = newName ? `${newName}.zip` : `${originalDeployment.name}_copy.zip`;
      const file = new File([blob], fileName, { type: 'application/zip' });

      // Create new deployment with the duplicated content
      const deploymentData: AppDeploymentRequest = {
        name: newName || `${originalDeployment.name} (Copy)`,
        category: originalDeployment.category,
        tenantId: originalDeployment.tenantId
      };

      const duplicatedDeployment = await createAppDeployment(file, deploymentData);
      return duplicatedDeployment;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error duplicating app deployment:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const getAppDeploymentResource = useCallback(async (
    id: string,
    resourceName: string
  ): Promise<string[] | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(
        `${FLOWABLE_APP_API_BASE_URL}/app-repository/deployments/${id}/resourcedata/${resourceName}`,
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
      console.error('Error getting deployment resource:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const listDeploymentResources = useCallback(async (
    id: string
  ): Promise<AppDeploymentResourceResponse[] | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(
        `${FLOWABLE_APP_API_BASE_URL}/app-repository/deployments/${id}/resources`,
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

  const getDeploymentResourceContent = useCallback(async (
    id: string,
    resourceName: string
  ): Promise<string | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(
        `${FLOWABLE_APP_API_BASE_URL}/app-repository/deployments/${id}/resourcedata/${resourceName}`,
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

      const content = await response.text();
      return content;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error getting deployment resource content:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const getAppDeployment = useCallback(async (id: string): Promise<AppDeploymentResponse | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`${FLOWABLE_APP_API_BASE_URL}/app-repository/deployments/${id}`, {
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
      setAppDeployment(data);
      return data;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error getting app deployment:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const clearAppDeployment = useCallback(() => {
    setAppDeployment(null);
    setError(null);
  }, []);

  // Load deployment if deploymentId is provided
  useEffect(() => {
    if (deploymentId) {
      getAppDeployment(deploymentId);
    }
  }, [deploymentId, getAppDeployment]);

  return {
    appDeployment,
    loading,
    error,
    createAppDeployment,
    updateAppDeployment,
    deleteAppDeployment,
    duplicateAppDeployment,
    getAppDeploymentResource,
    listDeploymentResources,
    getDeploymentResourceContent,
    clearAppDeployment
  };
};
