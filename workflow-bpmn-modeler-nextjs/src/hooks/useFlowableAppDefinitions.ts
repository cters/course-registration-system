import { useState, useCallback } from 'react';
import {
  AppDefinitionResponse,
  DataResponseAppDefinitionResponse,
  AppDefinitionActionRequest,
  AppDefinitionsQuery
} from '@/types/flowable';
import { FLOWABLE_APP_API_BASE_URL, getFlowableAuthHeaders, handleApiError } from '@/lib/api';

interface UseFlowableAppDefinitionsReturn {
  appDefinitions: AppDefinitionResponse[];
  loading: boolean;
  error: any;
  total: number;
  fetchAppDefinitions: (query?: AppDefinitionsQuery) => Promise<void>;
  getAppDefinition: (appDefinitionId: string) => Promise<AppDefinitionResponse | null>;
  executeAppDefinitionAction: (appDefinitionId: string, action: AppDefinitionActionRequest) => Promise<AppDefinitionResponse | null>;
  getAppModel: (appDefinitionId: string) => Promise<string | null>;
  getAppDefinitionContent: (appDefinitionId: string) => Promise<string[] | null>;
}

export const useFlowableAppDefinitions = (): UseFlowableAppDefinitionsReturn => {
  const [appDefinitions, setAppDefinitions] = useState<AppDefinitionResponse[]>([]);
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<any>(null);
  const [total, setTotal] = useState<number>(0);

  const fetchAppDefinitions = useCallback(async (query?: AppDefinitionsQuery): Promise<void> => {
    setLoading(true);
    setError(null);

    try {
      const url = new URL(`${FLOWABLE_APP_API_BASE_URL}/app-repository/app-definitions`);
      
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

      const data: DataResponseAppDefinitionResponse = await response.json();
      setAppDefinitions(data.data);
      setTotal(data.total || data.data.length);
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error fetching app definitions:', errorObj);
    } finally {
      setLoading(false);
    }
  }, []);

  const getAppDefinition = useCallback(async (appDefinitionId: string): Promise<AppDefinitionResponse | null> => {
    setLoading(true);
    setError(null);

    try {
      const response = await fetch(`${FLOWABLE_APP_API_BASE_URL}/app-repository/app-definitions/${appDefinitionId}`, {
        method: 'GET',
        headers: getFlowableAuthHeaders(),
      });

      if (!response.ok) {
        if (response.status === 404) {
          throw new Error('App definition not found');
        }
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data: AppDefinitionResponse = await response.json();
      return data;
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error fetching app definition:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const executeAppDefinitionAction = useCallback(async (
    appDefinitionId: string,
    action: AppDefinitionActionRequest
  ): Promise<AppDefinitionResponse | null> => {
    setLoading(true);
    setError(null);

    try {
      // First check if the app definition exists
      const checkResponse = await fetch(`${FLOWABLE_APP_API_BASE_URL}/app-repository/app-definitions/${appDefinitionId}`, {
        method: 'GET',
        headers: getFlowableAuthHeaders(),
      });

      if (!checkResponse.ok) {
        if (checkResponse.status === 404) {
          throw new Error(`App definition with ID '${appDefinitionId}' not found in Flowable`);
        }
        throw new Error(`Failed to check app definition: ${checkResponse.status}`);
      }

      // If it exists, proceed with the update
      const response = await fetch(`${FLOWABLE_APP_API_BASE_URL}/app-repository/app-definitions/${appDefinitionId}`, {
        method: 'PUT',
        headers: getFlowableAuthHeaders(),
        body: JSON.stringify(action),
      });

      if (!response.ok) {
        if (response.status === 404) {
          throw new Error(`App definition with ID '${appDefinitionId}' not found in Flowable`);
        }
        if (response.status === 400) {
          throw new Error('Invalid action request - check the request payload');
        }
        if (response.status === 401) {
          throw new Error('Unauthorized - check your Flowable credentials');
        }
        if (response.status === 403) {
          throw new Error('Forbidden - insufficient permissions');
        }
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data: AppDefinitionResponse = await response.json();
      return data;
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error executing app definition action:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const getAppModel = useCallback(async (appDefinitionId: string): Promise<string | null> => {
    setLoading(true);
    setError(null);

    try {
      const response = await fetch(`${FLOWABLE_APP_API_BASE_URL}/app-repository/app-definitions/${appDefinitionId}/model`, {
        method: 'GET',
        headers: getFlowableAuthHeaders(),
      });

      if (!response.ok) {
        if (response.status === 404) {
          throw new Error('App model not found');
        }
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data: string = await response.json();
      return data;
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error fetching app model:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const getAppDefinitionContent = useCallback(async (appDefinitionId: string): Promise<string[] | null> => {
    setLoading(true);
    setError(null);

    try {
      const response = await fetch(`${FLOWABLE_APP_API_BASE_URL}/app-repository/app-definitions/${appDefinitionId}/resourcedata`, {
        method: 'GET',
        headers: getFlowableAuthHeaders(),
      });

      if (!response.ok) {
        if (response.status === 404) {
          throw new Error('App definition content not found');
        }
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data: string[] = await response.json();
      return data;
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error fetching app definition content:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  return {
    appDefinitions,
    loading,
    error,
    total,
    fetchAppDefinitions,
    getAppDefinition,
    executeAppDefinitionAction,
    getAppModel,
    getAppDefinitionContent,
  };
};
