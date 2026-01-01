import { useState, useCallback } from 'react';

const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8080';
const API_USERNAME = process.env.NEXT_PUBLIC_API_USERNAME || 'rest-admin';
const API_PASSWORD = process.env.NEXT_PUBLIC_API_PASSWORD || 'test';

const getAuthHeaders = () => {
  const credentials = btoa(`${API_USERNAME}:${API_PASSWORD}`);
  return {
    'Authorization': `Basic ${credentials}`,
    'Content-Type': 'application/json',
  };
};

interface GetModelResult {
  success: boolean;
  data?: any;
  error?: string;
}

interface UseGetModelReturn {
  getModel: (modelId: string) => Promise<GetModelResult>;
  loading: boolean;
  error: string | null;
}

export const useGetModel = (): UseGetModelReturn => {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const getModel = useCallback(async (modelId: string): Promise<GetModelResult> => {
    setLoading(true);
    setError(null);

    try {
      const url = `${API_BASE_URL}/repository/models/${modelId}`;
      
      const response = await fetch(url, {
        method: 'GET',
        headers: getAuthHeaders(),
      });

      if (response.ok) {
        const data = await response.json();
        setLoading(false);
        return {
          success: true,
          data
        };
      } else {
        let errorMessage = 'Failed to get model';
        
        switch (response.status) {
          case 404:
            errorMessage = 'Model not found';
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
    getModel,
    loading,
    error
  };
};

export default useGetModel;
