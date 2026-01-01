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

interface SaveModelSourceResult {
  success: boolean;
  message?: string;
  error?: string;
}

interface UseModelSourceReturn {
  saveModelSource: (modelId: string, xmlContent: string, filename?: string) => Promise<SaveModelSourceResult>;
  loading: boolean;
  error: string | null;
}

export const useModelSource = (): UseModelSourceReturn => {
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const saveModelSource = useCallback(async (
    modelId: string, 
    xmlContent: string, 
    filename: string = 'model.xml'
  ): Promise<SaveModelSourceResult> => {
    console.log('useModelSource: Starting save process');
    console.log('Model ID:', modelId);
    console.log('Filename:', filename);
    console.log('XML content length:', xmlContent.length);
    console.log('API Base URL:', API_BASE_URL);
    
    setLoading(true);
    setError(null);

    try {
      // Create a Blob from the XML content
      const blob = new Blob([xmlContent], { type: 'application/xml' });
      console.log('Blob created:', blob);
      
      // Create FormData for multipart/form-data request
      const formData = new FormData();
      formData.append('file', blob, filename);
      console.log('FormData created');

      const url = `${API_BASE_URL}/repository/models/${modelId}/source`;
      console.log('Request URL:', url);
      console.log('Request headers:', getAuthHeaders());
      
      const response = await fetch(url, {
        method: 'PUT',
        headers: getAuthHeaders(),
        body: formData,
      });
      
      console.log('Response status:', response.status);
      console.log('Response ok:', response.ok);

      if (response.ok) {
        console.log('✅ Save successful!');
        console.log('Response status:', response.status, response.status === 204 ? '(No Content - this is normal for successful saves)' : '');
        setLoading(false);
        return {
          success: true,
          message: 'Model source saved successfully'
        };
      } else {
        // Only try to read response text if there's content
        let errorText = '';
        if (response.status !== 204) {
          try {
            errorText = await response.text();
          } catch (e) {
            console.log('Could not read error response text:', e);
          }
        }
        console.log('❌ Save failed. Error response text:', errorText);
        console.log('Response headers:', response.headers);
        
        let errorMessage = 'Failed to save model source';
        
        switch (response.status) {
          case 400:
            errorMessage = 'Invalid file or request format';
            break;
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
        
        console.error('Error message:', errorMessage);
        console.error('Full error details:', {
          status: response.status,
          statusText: response.statusText,
          errorText: errorText,
          message: errorMessage
        });
        
        setError(errorMessage);
        setLoading(false);
        return {
          success: false,
          error: errorMessage
        };
      }
    } catch (err) {
      console.error('Network error:', err);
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
    saveModelSource,
    loading,
    error
  };
};

export default useModelSource;
