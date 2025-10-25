import { useState, useCallback, useEffect } from 'react';
import { App, AppCreateRequest, AppUpdateRequest, QueryAppsParams, AppsResponse } from '@/types/app';
import { API_BASE_URL, getAuthHeaders, handleApiError } from '@/lib/api';
import { mockAppApi } from '@/lib/mockApps';

interface UseAppsReturn {
  apps: App[];
  loading: boolean;
  error: any;
  total: number;
  refetch: () => void;
  createApp: (appData: AppCreateRequest) => Promise<App | null>;
  updateApp: (id: string, updates: AppUpdateRequest) => Promise<App | null>;
  deleteApp: (id: string) => Promise<boolean>;
  queryApps: (params?: QueryAppsParams) => Promise<void>;
  clearApps: () => void;
}

export const useApps = (): UseAppsReturn => {
  const [apps, setApps] = useState<App[]>([]);
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<any>(null);
  const [total, setTotal] = useState<number>(0);

  const queryApps = useCallback(async (params?: QueryAppsParams): Promise<void> => {
    setLoading(true);
    setError(null);
    
    try {
      // Use mock data for now
      if (params?.workspaceId) {
        const mockData = await mockAppApi.getApps(params.workspaceId);
        setApps(mockData);
        setTotal(mockData.length);
      } else {
        setApps([]);
        setTotal(0);
      }
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error fetching apps:', errorObj);
    } finally {
      setLoading(false);
    }
  }, []);

  const createApp = useCallback(async (appData: AppCreateRequest): Promise<App | null> => {
    setLoading(true);
    setError(null);
    
    try {
      // Use mock data for now
      const newApp = await mockAppApi.createApp(appData);
      setApps(prev => [newApp, ...prev]);
      setTotal(prev => prev + 1);
      
      return newApp;
      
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
      // Use mock data for now
      const updatedApp = await mockAppApi.updateApp(id, updates);
      setApps(prev => prev.map(app => app.id === id ? updatedApp : app));
      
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
      // Use mock data for now
      const success = await mockAppApi.deleteApp(id);
      if (success) {
        setApps(prev => prev.filter(app => app.id !== id));
        setTotal(prev => prev - 1);
      }
      
      return success;
      
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error deleting app:', errorObj);
      return false;
    } finally {
      setLoading(false);
    }
  }, []);

  const refetch = useCallback(() => {
    queryApps();
  }, [queryApps]);

  const clearApps = useCallback(() => {
    setApps([]);
    setError(null);
    setTotal(0);
  }, []);

  return {
    apps,
    loading,
    error,
    total,
    refetch,
    createApp,
    updateApp,
    deleteApp,
    queryApps,
    clearApps
  };
};
