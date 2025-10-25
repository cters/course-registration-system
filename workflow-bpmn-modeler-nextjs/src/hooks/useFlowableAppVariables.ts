import { useState, useCallback } from 'react';
import {
  EngineRestVariable,
  DataResponseEngineRestVariable,
  AppVariableResource,
  AppVariableCollectionResource,
  AppVariablesQuery
} from '@/types/flowable';
import { FLOWABLE_APP_FLOWABLE_APP_API_BASE_URL, getFlowableAuthHeaders, handleApiError } from '@/lib/api';

interface UseFlowableAppVariablesReturn {
  appVariables: EngineRestVariable[];
  loading: boolean;
  error: any;
  total: number;
  fetchAppVariables: (query?: AppVariablesQuery) => Promise<void>;
  getAppVariable: (appVariableName: string, appDefinitionKey: string, tenantId?: string) => Promise<EngineRestVariable | null>;
  updateAppVariable: (
    appVariableName: string,
    appDefinitionKey: string,
    variable: AppVariableResource,
    tenantId?: string
  ) => Promise<EngineRestVariable | null>;
  deleteAppVariable: (appVariableName: string, appDefinitionKey: string, tenantId?: string) => Promise<boolean>;
  createAppVariables: (
    appDefinitionKey: string,
    variables: AppVariableResource[],
    tenantId?: string
  ) => Promise<EngineRestVariable[] | null>;
  updateAppVariables: (
    appDefinitionKey: string,
    variables: AppVariableResource[],
    tenantId?: string
  ) => Promise<EngineRestVariable[] | null>;
  deleteAllAppVariables: (appDefinitionKey: string, tenantId?: string) => Promise<boolean>;
}

export const useFlowableAppVariables = (): UseFlowableAppVariablesReturn => {
  const [appVariables, setAppVariables] = useState<EngineRestVariable[]>([]);
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<any>(null);
  const [total, setTotal] = useState<number>(0);

  const fetchAppVariables = useCallback(async (query?: AppVariablesQuery): Promise<void> => {
    setLoading(true);
    setError(null);

    try {
      const url = new URL(`${FLOWABLE_APP_API_BASE_URL}/app-repository/app-variables`);
      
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

      const data: DataResponseEngineRestVariable = await response.json();
      setAppVariables(data.data);
      setTotal(data.total || data.data.length);
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error fetching app variables:', errorObj);
    } finally {
      setLoading(false);
    }
  }, []);

  const getAppVariable = useCallback(async (
    appVariableName: string,
    appDefinitionKey: string,
    tenantId?: string
  ): Promise<EngineRestVariable | null> => {
    setLoading(true);
    setError(null);

    try {
      const url = new URL(`${FLOWABLE_APP_API_BASE_URL}/app-repository/app-variable/${appVariableName}`);
      url.searchParams.append('appDefinitionKey', appDefinitionKey);
      if (tenantId) {
        url.searchParams.append('tenantId', tenantId);
      }

      const response = await fetch(url.toString(), {
        method: 'GET',
        headers: getFlowableAuthHeaders(),
      });

      if (!response.ok) {
        if (response.status === 404) {
          throw new Error('App variable not found');
        }
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data: EngineRestVariable = await response.json();
      return data;
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error fetching app variable:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const updateAppVariable = useCallback(async (
    appVariableName: string,
    appDefinitionKey: string,
    variable: AppVariableResource,
    tenantId?: string
  ): Promise<EngineRestVariable | null> => {
    setLoading(true);
    setError(null);

    try {
      const url = new URL(`${FLOWABLE_APP_API_BASE_URL}/app-repository/app-variable/${appVariableName}`);
      url.searchParams.append('appDefinitionKey', appDefinitionKey);
      if (tenantId) {
        url.searchParams.append('tenantId', tenantId);
      }

      const response = await fetch(url.toString(), {
        method: 'PUT',
        headers: getFlowableAuthHeaders(),
        body: JSON.stringify(variable),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data: EngineRestVariable = await response.json();
      return data;
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error updating app variable:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const deleteAppVariable = useCallback(async (
    appVariableName: string,
    appDefinitionKey: string,
    tenantId?: string
  ): Promise<boolean> => {
    setLoading(true);
    setError(null);

    try {
      const url = new URL(`${FLOWABLE_APP_API_BASE_URL}/app-repository/app-variable/${appVariableName}`);
      url.searchParams.append('appDefinitionKey', appDefinitionKey);
      if (tenantId) {
        url.searchParams.append('tenantId', tenantId);
      }

      const response = await fetch(url.toString(), {
        method: 'DELETE',
        headers: getFlowableAuthHeaders(),
      });

      if (response.status === 204) {
        // Successfully deleted
        return true;
      } else if (response.status === 404) {
        throw new Error('App variable not found');
      } else {
        throw new Error(`HTTP error! status: ${response.status}`);
      }
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error deleting app variable:', errorObj);
      return false;
    } finally {
      setLoading(false);
    }
  }, []);

  const createAppVariables = useCallback(async (
    appDefinitionKey: string,
    variables: AppVariableResource[],
    tenantId?: string
  ): Promise<EngineRestVariable[] | null> => {
    setLoading(true);
    setError(null);

    try {
      const url = new URL(`${FLOWABLE_APP_API_BASE_URL}/app-repository/app-variables`);
      url.searchParams.append('appDefinitionKey', appDefinitionKey);
      if (tenantId) {
        url.searchParams.append('tenantId', tenantId);
      }

      const requestBody: AppVariableCollectionResource = {
        variables: variables
      };

      const response = await fetch(url.toString(), {
        method: 'POST',
        headers: getFlowableAuthHeaders(),
        body: JSON.stringify(requestBody),
      });

      if (!response.ok) {
        if (response.status === 400) {
          throw new Error('Invalid request body or illegal values');
        }
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data: EngineRestVariable[] = await response.json();
      return data;
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error creating app variables:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const updateAppVariables = useCallback(async (
    appDefinitionKey: string,
    variables: AppVariableResource[],
    tenantId?: string
  ): Promise<EngineRestVariable[] | null> => {
    setLoading(true);
    setError(null);

    try {
      const url = new URL(`${FLOWABLE_APP_API_BASE_URL}/app-repository/app-variables`);
      url.searchParams.append('appDefinitionKey', appDefinitionKey);
      if (tenantId) {
        url.searchParams.append('tenantId', tenantId);
      }

      const requestBody: AppVariableCollectionResource = {
        variables: variables
      };

      const response = await fetch(url.toString(), {
        method: 'PUT',
        headers: getFlowableAuthHeaders(),
        body: JSON.stringify(requestBody),
      });

      if (!response.ok) {
        if (response.status === 400) {
          throw new Error('Invalid request body or illegal values');
        }
        if (response.status === 415) {
          throw new Error('Serializable data contains an object for which no class is present');
        }
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data: EngineRestVariable[] = await response.json();
      return data;
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error updating app variables:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  const deleteAllAppVariables = useCallback(async (
    appDefinitionKey: string,
    tenantId?: string
  ): Promise<boolean> => {
    setLoading(true);
    setError(null);

    try {
      const url = new URL(`${FLOWABLE_APP_API_BASE_URL}/app-repository/app-variables`);
      url.searchParams.append('appDefinitionKey', appDefinitionKey);
      if (tenantId) {
        url.searchParams.append('tenantId', tenantId);
      }

      const response = await fetch(url.toString(), {
        method: 'DELETE',
        headers: getFlowableAuthHeaders(),
      });

      if (response.status === 204) {
        // Successfully deleted all variables
        setAppVariables([]);
        setTotal(0);
        return true;
      } else if (response.status === 404) {
        throw new Error('App variables not found');
      } else {
        throw new Error(`HTTP error! status: ${response.status}`);
      }
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error deleting all app variables:', errorObj);
      return false;
    } finally {
      setLoading(false);
    }
  }, []);

  return {
    appVariables,
    loading,
    error,
    total,
    fetchAppVariables,
    getAppVariable,
    updateAppVariable,
    deleteAppVariable,
    createAppVariables,
    updateAppVariables,
    deleteAllAppVariables,
  };
};
