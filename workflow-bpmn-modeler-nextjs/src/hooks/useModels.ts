'use client';

import { useState, useEffect, useCallback } from 'react';
import { 
  ModelResponse, 
  ModelRequest, 
  DataResponseModelResponse, 
  QueryModelsParams,
  ModelError 
} from '../types/model';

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

interface UseModelsReturn {
  models: ModelResponse[];
  loading: boolean;
  error: ModelError | null;
  total: number;
  start: number;
  size: number;
  sort?: string;
  order?: string;
  refetch: () => Promise<void>;
  createModel: (model: ModelRequest) => Promise<ModelResponse | null>;
  deleteModel: (id: string) => Promise<boolean>;
  queryModels: (params?: QueryModelsParams) => Promise<void>;
}

export const useModels = (initialParams?: QueryModelsParams): UseModelsReturn => {
  const [models, setModels] = useState<ModelResponse[]>([]);
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<ModelError | null>(null);
  const [total, setTotal] = useState<number>(0);
  const [start, setStart] = useState<number>(0);
  const [size, setSize] = useState<number>(0);
  const [sort, setSort] = useState<string | undefined>();
  const [order, setOrder] = useState<string | undefined>();
  const [currentParams, setCurrentParams] = useState<QueryModelsParams | undefined>(initialParams);

  const handleApiError = (err: any): ModelError => {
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

  const queryModels = useCallback(async (params?: QueryModelsParams) => {
    setLoading(true);
    setError(null);
    
    try {
      const queryParams = new URLSearchParams();
      
      if (params?.id) queryParams.append('id', params.id);
      if (params?.category) queryParams.append('category', params.category);
      if (params?.categoryLike) queryParams.append('categoryLike', params.categoryLike);
      if (params?.categoryNotEquals) queryParams.append('categoryNotEquals', params.categoryNotEquals);
      if (params?.name) queryParams.append('name', params.name);
      if (params?.nameLike) queryParams.append('nameLike', params.nameLike);
      if (params?.key) queryParams.append('key', params.key);
      if (params?.deploymentId) queryParams.append('deploymentId', params.deploymentId);
      if (params?.version !== undefined) queryParams.append('version', params.version.toString());
      if (params?.latestVersion !== undefined) queryParams.append('latestVersion', params.latestVersion.toString());
      if (params?.deployed !== undefined) queryParams.append('deployed', params.deployed.toString());
      if (params?.tenantId) queryParams.append('tenantId', params.tenantId);
      if (params?.tenantIdLike) queryParams.append('tenantIdLike', params.tenantIdLike);
      if (params?.withoutTenantId !== undefined) queryParams.append('withoutTenantId', params.withoutTenantId.toString());
      if (params?.sort) queryParams.append('sort', params.sort);

      const url = `${API_BASE_URL}/repository/models${queryParams.toString() ? `?${queryParams.toString()}` : ''}`;
      
      const response = await fetch(url, {
        method: 'GET',
        headers: getAuthHeaders(),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data: DataResponseModelResponse = await response.json();
      
      setModels(data.data);
      setTotal(data.total);
      setStart(data.start);
      setSize(data.size);
      setSort(data.sort);
      setOrder(data.order);
      setCurrentParams(params);
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error querying models:', errorObj);
    } finally {
      setLoading(false);
    }
  }, []);

  const createModel = useCallback(async (model: ModelRequest): Promise<ModelResponse | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`${API_BASE_URL}/repository/models`, {
        method: 'POST',
        headers: getAuthHeaders(),
        body: JSON.stringify(model),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const createdModel: ModelResponse = await response.json();
      
      // Add the new model to the current list
      setModels(prev => [createdModel, ...prev]);
      setTotal(prev => prev + 1);
      
      return createdModel;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error creating model:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const deleteModel = useCallback(async (id: string): Promise<boolean> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`${API_BASE_URL}/repository/models/${id}`, {
        method: 'DELETE',
        headers: getAuthHeaders(),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      // Remove the deleted model from the current list
      setModels(prev => prev.filter(model => model.id !== id));
      setTotal(prev => Math.max(0, prev - 1));
      
      return true;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error deleting model:', errorObj);
      return false;
    } finally {
      setLoading(false);
    }
  }, []);

  const refetch = useCallback(async () => {
    await queryModels(currentParams);
  }, [queryModels, currentParams]);

  // Initial load
  useEffect(() => {
    queryModels(initialParams);
  }, []);

  return {
    models,
    loading,
    error,
    total,
    start,
    size,
    sort,
    order,
    refetch,
    createModel,
    deleteModel,
    queryModels
  };
};
