import { useState, useCallback } from 'react';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8080';
const API_USERNAME = process.env.NEXT_PUBLIC_API_USERNAME || 'rest-admin';
const API_PASSWORD = process.env.NEXT_PUBLIC_API_PASSWORD || 'test';

const getAuthHeaders = () => {
  const credentials = btoa(`${API_USERNAME}:${API_PASSWORD}`);
  return {
    'Authorization': `Basic ${credentials}`,
  };
};

interface GetModelSourceResult {
  success: boolean;
  data?: string;
  error?: string;
}

interface UseGetModelSourceReturn {
  getModelSource: (modelId: string) => Promise<GetModelSourceResult>;
  loading: boolean;
  error: string | null;
}

export const useGetModelSource = (): UseGetModelSourceReturn => {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const getModelSource = useCallback(async (modelId: string): Promise<GetModelSourceResult> => {
    setLoading(true);
    setError(null);

    try {
      const url = `${API_BASE_URL}/repository/models/${modelId}/source`;
      
      const response = await fetch(url, {
        method: 'GET',
        headers: getAuthHeaders(),
      });

      if (response.ok) {
        const data = await response.text();
        setLoading(false);
        return {
          success: true,
          data
        };
      } else {
        let errorMessage = 'Failed to get model source';
        
        switch (response.status) {
          case 404:
            errorMessage = 'Model source not found';
            break;
          case 401:
            errorMessage = 'Unauthorized access';
            break;
          case 403:
            errorMessage = 'Access forbidden';
            break;
          default:
            errorMessage = `Server error: ${response.status}`;
        }
        
        setError(errorMessage);
        setLoading(false);
        return {
          success: false,
          error: errorMessage
        };
      }
    } catch (err) {
      const errorMessage = err instanceof Error ? err.message : 'Network error occurred';
      setError(errorMessage);
      setLoading(false);
      return {
        success: false,
        error: errorMessage
      };
    }
  }, []);

  return {
    getModelSource,
    loading,
    error
  };
};

export default useGetModelSource;
