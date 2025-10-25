import { useState, useCallback } from 'react';
import {
  PageDefinitionResponse,
  DataResponsePageDefinitionResponse,
  PageDefinitionsQuery
} from '@/types/flowable';
import { FLOWABLE_APP_FLOWABLE_APP_API_BASE_URL, getFlowableAuthHeaders, handleApiError } from '@/lib/api';

interface UseFlowablePageDefinitionsReturn {
  pageDefinitions: PageDefinitionResponse[];
  loading: boolean;
  error: any;
  total: number;
  fetchPageDefinitions: (query?: PageDefinitionsQuery) => Promise<void>;
  getPageDefinition: (pageDefinitionId: string) => Promise<PageDefinitionResponse | null>;
}

export const useFlowablePageDefinitions = (): UseFlowablePageDefinitionsReturn => {
  const [pageDefinitions, setPageDefinitions] = useState<PageDefinitionResponse[]>([]);
  const [loading, setLoading] = useState<boolean>(false);
  const [error, setError] = useState<any>(null);
  const [total, setTotal] = useState<number>(0);

  const fetchPageDefinitions = useCallback(async (query?: PageDefinitionsQuery): Promise<void> => {
    setLoading(true);
    setError(null);

    try {
      const url = new URL(`${FLOWABLE_APP_API_BASE_URL}/app-repository/page-definitions`);
      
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

      const data: DataResponsePageDefinitionResponse = await response.json();
      setPageDefinitions(data.data);
      setTotal(data.total || data.data.length);
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error fetching page definitions:', errorObj);
    } finally {
      setLoading(false);
    }
  }, []);

  const getPageDefinition = useCallback(async (pageDefinitionId: string): Promise<PageDefinitionResponse | null> => {
    setLoading(true);
    setError(null);

    try {
      const response = await fetch(`${FLOWABLE_APP_API_BASE_URL}/app-repository/page-definitions/${pageDefinitionId}`, {
        method: 'GET',
        headers: getFlowableAuthHeaders(),
      });

      if (!response.ok) {
        if (response.status === 404) {
          throw new Error('Page definition not found');
        }
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data: PageDefinitionResponse = await response.json();
      return data;
    } catch (err) {
      const errorObj = handleApiError(err);
      setError(errorObj);
      console.error('Error fetching page definition:', errorObj);
      return null;
    } finally {
      setLoading(false);
    }
  }, []);

  return {
    pageDefinitions,
    loading,
    error,
    total,
    fetchPageDefinitions,
    getPageDefinition,
  };
};
