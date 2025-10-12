'use client';

import { useState, useEffect, useCallback } from 'react';
import { 
  WorkspaceResponse, 
  WorkspaceCreateRequest, 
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

interface UseWorkspaceReturn {
  workspace: WorkspaceResponse | null;
  loading: boolean;
  error: WorkspaceError | null;
  createWorkspace: (workspace: WorkspaceCreateRequest) => Promise<WorkspaceResponse | null>;
  updateWorkspace: (id: string, updates: Partial<WorkspaceCreateRequest>) => Promise<WorkspaceResponse | null>;
  deleteWorkspace: (id: string) => Promise<boolean>;
  clearWorkspace: () => void;
}

export const useWorkspace = (workspaceId?: string): UseWorkspaceReturn => {
  const [workspace, setWorkspace] = useState<WorkspaceResponse | null>(null);
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<WorkspaceError | null>(null);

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

  const createWorkspace = useCallback(async (workspaceData: WorkspaceCreateRequest): Promise<WorkspaceResponse | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`${API_BASE_URL}/workspaces`, {
        method: 'POST',
        headers: getAuthHeaders(),
        body: JSON.stringify(workspaceData),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const createdWorkspace: WorkspaceResponse = await response.json();
      setWorkspace(createdWorkspace);
      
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

  const updateWorkspace = useCallback(async (id: string, updates: Partial<WorkspaceCreateRequest>): Promise<WorkspaceResponse | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`${API_BASE_URL}/workspaces/${id}`, {
        method: 'PUT',
        headers: getAuthHeaders(),
        body: JSON.stringify(updates),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const updatedWorkspace: WorkspaceResponse = await response.json();
      setWorkspace(updatedWorkspace);
      
      return updatedWorkspace;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error updating workspace:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const deleteWorkspace = useCallback(async (id: string): Promise<boolean> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`${API_BASE_URL}/workspaces/${id}`, {
        method: 'DELETE',
        headers: getAuthHeaders(),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      // Clear the workspace if it was the one being deleted
      if (workspace?.id === id) {
        setWorkspace(null);
      }
      
      return true;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error deleting workspace:', errorObj);
      return false;
    } finally {
      setLoading(false);
    }
  }, [workspace?.id]);

  const clearWorkspace = useCallback(() => {
    setWorkspace(null);
    setError(null);
  }, []);

  // Load workspace if workspaceId is provided
  useEffect(() => {
    if (workspaceId) {
      const loadWorkspace = async () => {
        setLoading(true);
        setError(null);
        
        try {
          const response = await fetch(`${API_BASE_URL}/workspaces/${workspaceId}`, {
            method: 'GET',
            headers: getAuthHeaders(),
          });

          if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
          }

          const workspaceData: WorkspaceResponse = await response.json();
          setWorkspace(workspaceData);
          
        } catch (err) {
          const errorObj = handleApiError(err);
          setError(errorObj);
          console.error('Error loading workspace:', errorObj);
        } finally {
          setLoading(false);
        }
      };

      loadWorkspace();
    }
  }, [workspaceId]);

  return {
    workspace,
    loading,
    error,
    createWorkspace,
    updateWorkspace,
    deleteWorkspace,
    clearWorkspace
  };
};
