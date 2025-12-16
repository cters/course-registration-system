import { useState, useCallback } from 'react';

interface DeploymentResult {
  success: boolean;
  message?: string;
  error?: string;
  deploymentId?: string;
  timestamp?: string;
}

interface UseDeployDecisionServiceReturn {
  deploy: (modelName: string, xmlContent: string) => Promise<DeploymentResult>;
  deploying: boolean;
  error: string | null;
}

const FLOWABLE_API_URL = process.env.NEXT_PUBLIC_FLOWABLE_API_URL || 'http://localhost:8080/flowable-rest/dmn-api/dmn-repository/deployments';
const FLOWABLE_USERNAME = process.env.NEXT_PUBLIC_FLOWABLE_USERNAME || 'admin';
const FLOWABLE_PASSWORD = process.env.NEXT_PUBLIC_FLOWABLE_PASSWORD || 'test';

const getAuthHeaders = (username: string, password: string) => {
  const credentials = btoa(`${username}:${password}`);
  return {
    'Authorization': `Basic ${credentials}`,
  };
};

/**
 * Hook for deploying decision service models to Flowable
 * Sends only XML file via FormData
 */
export const useDeployDecisionService = (): UseDeployDecisionServiceReturn => {
  const [deploying, setDeploying] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const deploy = useCallback(async (
    modelName: string,
    xmlContent: string
  ): Promise<DeploymentResult> => {
    console.log('🚀 [Flowable Deployment] Starting decision service deployment');
    console.log('Model Name:', modelName);
    console.log('XML content length:', xmlContent.length);

    setDeploying(true);
    setError(null);

    try {
      // Validate XML content
      if (!xmlContent || xmlContent.trim() === '') {
        throw new Error('XML content is empty');
      }

      // Create FormData with only XML file
      const blob = new Blob([xmlContent], { type: 'application/xml' });
      const file = new File([blob], `${modelName}.dmn`, { type: 'application/xml' });
      const formData = new FormData();
      formData.append('file', file);

      console.log('🔍 Deployment Debug:');
      console.log('URL:', FLOWABLE_API_URL);
      console.log('Username:', FLOWABLE_USERNAME);
      console.log('File name:', `${modelName}.dmn`);

      const response = await fetch(FLOWABLE_API_URL, {
        method: 'POST',
        headers: getAuthHeaders(FLOWABLE_USERNAME, FLOWABLE_PASSWORD),
        body: formData,
      });

      console.log('Response status:', response.status);

      if (!response.ok) {
        let errorText = '';
        try {
          const data = await response.json();
          errorText = data.message || JSON.stringify(data);
        } catch (e) {
          errorText = await response.text();
        }
        throw new Error(`HTTP error! status: ${response.status} - ${errorText}`);
      }

      const data = await response.json();
      console.log('✅ Deployment successful!', data);

      setDeploying(false);
      return {
        success: true,
        message: 'Decision service deployed successfully',
        deploymentId: data.id,
        timestamp: new Date().toISOString(),
      };
    } catch (err) {
      console.error('❌ Deployment error:', err);
      const errorMessage = err instanceof Error ? err.message : 'Deployment failed';
      setError(errorMessage);
      setDeploying(false);
      return {
        success: false,
        error: errorMessage,
      };
    }
  }, []);

  return {
    deploy,
    deploying,
    error,
  };
};

export default useDeployDecisionService;
