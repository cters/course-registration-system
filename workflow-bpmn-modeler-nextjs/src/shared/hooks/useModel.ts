'use client';

import { useState, useEffect, useCallback } from 'react';
import { 
  ModelResponse, 
  ModelRequest, 
  ModelError,
  ModelSourceResponse 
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

interface UseModelReturn {
  model: ModelResponse | null;
  loading: boolean;
  error: ModelError | null;
  createModel: (model: ModelRequest) => Promise<ModelResponse | null>;
  updateModel: (id: string, updates: Partial<ModelRequest>) => Promise<ModelResponse | null>;
  deleteModel: (id: string) => Promise<boolean>;
  getModelSource: (id: string) => Promise<ModelSourceResponse | null>;
  setModelSource: (id: string, file: File) => Promise<boolean>;
  getModelSourceExtra: (id: string) => Promise<ModelSourceResponse | null>;
  setModelSourceExtra: (id: string, file: File) => Promise<boolean>;
  clearModel: () => void;
}

export const useModel = (modelId?: string): UseModelReturn => {
  const [model, setModel] = useState<ModelResponse | null>(null);
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<ModelError | null>(null);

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

  const createModel = useCallback(async (modelData: ModelRequest): Promise<ModelResponse | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`${API_BASE_URL}/repository/models`, {
        method: 'POST',
        headers: getAuthHeaders(),
        body: JSON.stringify(modelData),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const createdModel: ModelResponse = await response.json();
      setModel(createdModel);
      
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

  const updateModel = useCallback(async (id: string, updates: Partial<ModelRequest>): Promise<ModelResponse | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`${API_BASE_URL}/repository/models/${id}`, {
        method: 'PUT',
        headers: getAuthHeaders(),
        body: JSON.stringify(updates),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const updatedModel: ModelResponse = await response.json();
      setModel(updatedModel);
      
      return updatedModel;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error updating model:', errorObj);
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

      // Clear the model if it was the one being deleted
      if (model?.id === id) {
        setModel(null);
      }
      
      return true;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error deleting model:', errorObj);
      return false;
    } finally {
      setLoading(false);
    }
  }, [model?.id]);

  const getModelSource = useCallback(async (id: string): Promise<ModelSourceResponse | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`${API_BASE_URL}/repository/models/${id}/source`, {
        method: 'GET',
        headers: getAuthHeaders(),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const contentType = response.headers.get('content-type') || 'application/octet-stream';
      const data = await response.text();
      
      return {
        data,
        contentType
      };
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error getting model source:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const setModelSource = useCallback(async (id: string, file: File): Promise<boolean> => {
    setLoading(true);
    setError(null);
    
    try {
      const formData = new FormData();
      formData.append('file', file);

      const response = await fetch(`${API_BASE_URL}/repository/models/${id}/source`, {
        method: 'PUT',
        body: formData,
        headers: {
          'Authorization': getAuthHeaders().Authorization,
        },
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      return true;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error setting model source:', errorObj);
      return false;
    } finally {
      setLoading(false);
    }
  }, []);

  const getModelSourceExtra = useCallback(async (id: string): Promise<ModelSourceResponse | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`${API_BASE_URL}/repository/models/${id}/source-extra`, {
        method: 'GET',
        headers: getAuthHeaders(),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const contentType = response.headers.get('content-type') || 'application/octet-stream';
      const data = await response.text();
      
      return {
        data,
        contentType
      };
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error getting model source extra:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const setModelSourceExtra = useCallback(async (id: string, file: File): Promise<boolean> => {
    setLoading(true);
    setError(null);
    
    try {
      const formData = new FormData();
      formData.append('file', file);

      const response = await fetch(`${API_BASE_URL}/repository/models/${id}/source-extra`, {
        method: 'PUT',
        body: formData,
        headers: {
          'Authorization': getAuthHeaders().Authorization,
        },
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      return true;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error setting model source extra:', errorObj);
      return false;
    } finally {
      setLoading(false);
    }
  }, []);

  const clearModel = useCallback(() => {
    setModel(null);
    setError(null);
  }, []);

  // Load model if modelId is provided
  useEffect(() => {
    if (modelId) {
      const loadModel = async () => {
        setLoading(true);
        setError(null);
        
        try {
          const response = await fetch(`${API_BASE_URL}/repository/models/${modelId}`, {
            method: 'GET',
            headers: getAuthHeaders(),
          });

          if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
          }

          const modelData: ModelResponse = await response.json();
          setModel(modelData);
          
        } catch (err) {
          const errorObj = handleApiError(err);
          setError(errorObj);
          console.error('Error loading model:', errorObj);
        } finally {
          setLoading(false);
        }
      };

      loadModel();
    }
  }, [modelId]);

  return {
    model,
    loading,
    error,
    createModel,
    updateModel,
    deleteModel,
    getModelSource,
    setModelSource,
    getModelSourceExtra,
    setModelSourceExtra,
    clearModel
  };
};
