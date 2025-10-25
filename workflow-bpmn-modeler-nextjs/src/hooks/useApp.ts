'use client';

import { useState, useEffect, useCallback } from 'react';
import { 
  App, 
  AppCreateRequest, 
  AppUpdateRequest,
  AppsResponse,
  QueryAppsParams
} from '../types/app';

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

export interface AppError {
  message: string;
  status?: number;
  code?: string;
}

interface UseAppReturn {
  app: App | null;
  apps: App[];
  loading: boolean;
  error: AppError | null;
  total: number;
  createApp: (app: AppCreateRequest) => Promise<App | null>;
  updateApp: (id: string, updates: AppUpdateRequest) => Promise<App | null>;
  deleteApp: (id: string) => Promise<boolean>;
  getApp: (id: string) => Promise<App | null>;
  getApps: (params?: QueryAppsParams) => Promise<AppsResponse | null>;
  clearApp: () => void;
  clearApps: () => void;
}

export const useApp = (appId?: string): UseAppReturn => {
  const [app, setApp] = useState<App | null>(null);
  const [apps, setApps] = useState<App[]>([]);
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<AppError | null>(null);
  const [total, setTotal] = useState<number>(0);

  const handleApiError = (err: any): AppError => {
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

  const createApp = useCallback(async (appData: AppCreateRequest): Promise<App | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`${API_BASE_URL}/api/apps`, {
        method: 'POST',
        headers: getAuthHeaders(),
        body: JSON.stringify(appData),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const createdApp: App = await response.json();
      setApp(createdApp);
      
      // Add to apps list if it exists
      setApps(prev => [createdApp, ...prev]);
      setTotal(prev => prev + 1);
      
      return createdApp;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error creating app:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const updateApp = useCallback(async (id: string, updates: AppUpdateRequest): Promise<App | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`${API_BASE_URL}/api/apps/${id}`, {
        method: 'PUT',
        headers: getAuthHeaders(),
        body: JSON.stringify(updates),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const updatedApp: App = await response.json();
      setApp(updatedApp);
      
      // Update in apps list if it exists
      setApps(prev => prev.map(a => a.id === id ? updatedApp : a));
      
      return updatedApp;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error updating app:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const deleteApp = useCallback(async (id: string): Promise<boolean> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`${API_BASE_URL}/api/apps/${id}`, {
        method: 'DELETE',
        headers: getAuthHeaders(),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      // Clear the app if it was the one being deleted
      if (app?.id === id) {
        setApp(null);
      }
      
      // Remove from apps list
      setApps(prev => prev.filter(a => a.id !== id));
      setTotal(prev => Math.max(0, prev - 1));
      
      return true;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error deleting app:', errorObj);
      return false;
    } finally {
      setLoading(false);
    }
  }, [app?.id]);

  const getApp = useCallback(async (id: string): Promise<App | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const response = await fetch(`${API_BASE_URL}/api/apps/${id}`, {
        method: 'GET',
        headers: getAuthHeaders(),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const appData: App = await response.json();
      setApp(appData);
      
      return appData;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error getting app:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const getApps = useCallback(async (params?: QueryAppsParams): Promise<AppsResponse | null> => {
    setLoading(true);
    setError(null);
    
    try {
      const url = new URL(`${API_BASE_URL}/api/apps`);
      
      if (params) {
        Object.entries(params).forEach(([key, value]) => {
          if (value !== undefined && value !== null) {
            url.searchParams.append(key, String(value));
          }
        });
      }

      const response = await fetch(url.toString(), {
        method: 'GET',
        headers: getAuthHeaders(),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data: AppsResponse = await response.json();
      setApps(data.content);
      setTotal(data.totalElements);
      
      return data;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error getting apps:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const clearApp = useCallback(() => {
    setApp(null);
    setError(null);
  }, []);

  const clearApps = useCallback(() => {
    setApps([]);
    setTotal(0);
    setError(null);
  }, []);

  // Load app if appId is provided
  useEffect(() => {
    if (appId) {
      getApp(appId);
    }
  }, [appId, getApp]);

  return {
    app,
    apps,
    loading,
    error,
    total,
    createApp,
    updateApp,
    deleteApp,
    getApp,
    getApps,
    clearApp,
    clearApps
  };
};