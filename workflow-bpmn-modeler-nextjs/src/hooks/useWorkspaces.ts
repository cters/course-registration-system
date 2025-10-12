'use client';

import { useState, useEffect, useCallback } from 'react';
import { 
  WorkspaceResponse, 
  WorkspaceCreateRequest, 
  DataResponseWorkspaceResponse, 
  QueryWorkspacesParams,
  WorkspaceError 
} from '../types/workspace';

// API Base URL - you may want to move this to environment variables
const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8080';

// Basic Auth credentials
const API_USERNAME = process.env.NEXT_PUBLIC_API_USERNAME || 'rest-admin';
const API_PASSWORD = process.env.NEXT_PUBLIC_API_PASSWORD || 'test';

// Create basic auth header
const getAuthHeaders = () => {
  const credentials = btoa(`${API_USERNAME}:${API_PASSWORD}`);
  return {
    'Authorization': `Basic ${credentials}`,
    'Content-Type': 'application/json',
  };
};

interface UseWorkspacesReturn {
  workspaces: WorkspaceResponse[];
  loading: boolean;
  error: WorkspaceError | null;
  total: number;
  start: number;
  size: number;
  sort?: string;
  order?: string;
  refetch: () => Promise<void>;
  createWorkspace: (workspace: WorkspaceCreateRequest) => Promise<WorkspaceResponse | null>;
  queryWorkspaces: (params?: QueryWorkspacesParams) => Promise<void>;
}

export const useWorkspaces = (initialParams?: QueryWorkspacesParams): UseWorkspacesReturn => {
  const [workspaces, setWorkspaces] = useState<WorkspaceResponse[]>([]);
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<WorkspaceError | null>(null);
  const [total, setTotal] = useState<number>(0);
  const [start, setStart] = useState<number>(0);
  const [size, setSize] = useState<number>(0);
  const [sort, setSort] = useState<string | undefined>();
  const [order, setOrder] = useState<string | undefined>();
  const [currentParams, setCurrentParams] = useState<QueryWorkspacesParams | undefined>(initialParams);

  const handleApiError = (err: any): WorkspaceError => {
    if (err.response) {
      return {
        message: err.response.data?.message || 'API request failed',
        status: err.response.status,
        code: err.response.data?.code
      };
    } else if (err.request) {
      return {
        message: 'Network error - unable to reach server',
        status: 0
      };
    } else {
      return {
        message: err.message || 'An unexpected error occurred'
      };
    }
  };

  const queryWorkspaces = useCallback(async (params?: QueryWorkspacesParams) => {
    setLoading(true);
    setError(null);
    
    try {
      const queryParams = new URLSearchParams();
      
      if (params?.allowedPackageType) {
        queryParams.append('allowedPackageType', params.allowedPackageType);
      }
      
      if (params?.searchText) {
        queryParams.append('searchText', params.searchText);
      }
      
      if (params?.tenantId) {
        queryParams.append('tenantId', params.tenantId);
      }
      
      if (params?.keyNotIn && params.keyNotIn.length > 0) {
        params.keyNotIn.forEach(key => {
          queryParams.append('keyNotIn', JSON.stringify(key));
        });
      }

      const url = `${API_BASE_URL}/workspaces${queryParams.toString() ? `?${queryParams.toString()}` : ''}`;
      
      const response = await fetch(url, {
        method: 'GET',
        headers: getAuthHeaders(),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data: DataResponseWorkspaceResponse = await response.json();
      
      setWorkspaces(data.data);
      setTotal(data.total);
      setStart(data.start);
      setSize(data.size);
      setSort(data.sort);
      setOrder(data.order);
      setCurrentParams(params);
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error querying workspaces:', errorObj);
    } finally {
      setLoading(false);
    }
  }, []);

  const createWorkspace = useCallback(async (workspace: WorkspaceCreateRequest): Promise<WorkspaceResponse | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`${API_BASE_URL}/workspaces`, {
        method: 'POST',
        headers: getAuthHeaders(),
        body: JSON.stringify(workspace),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const createdWorkspace: WorkspaceResponse = await response.json();
      
      // Add the new workspace to the current list
      setWorkspaces(prev => [createdWorkspace, ...prev]);
      setTotal(prev => prev + 1);
      
      return createdWorkspace;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error creating workspace:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const refetch = useCallback(async () => {
    await queryWorkspaces(currentParams);
  }, [queryWorkspaces, currentParams]);

  // Initial load
  useEffect(() => {
    queryWorkspaces(initialParams);
  }, []);

  return {
    workspaces,
    loading,
    error,
    total,
    start,
    size,
    sort,
    order,
    refetch,
    createWorkspace,
    queryWorkspaces
  };
};
