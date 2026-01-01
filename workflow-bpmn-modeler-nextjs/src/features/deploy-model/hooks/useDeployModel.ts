// Deploy model hook
'use client';

import { useState, useCallback } from 'react';
import { decisionServiceApi } from '@/entities/decision-service';
import { DeployPayload, DeployModelState } from '../types';

export function useDeployModel() {
  const [state, setState] = useState<DeployModelState>({
    loading: false,
    success: false,
  });

  const deploy = useCallback(async (payload: DeployPayload) => {
    setState({ loading: true, success: false });
    try {
      const result = await decisionServiceApi.deploy(payload);
      if (result.success && result.deploymentId) {
        setState({
          loading: false,
          success: true,
          deploymentId: result.deploymentId,
        });
      } else {
        setState({
          loading: false,
          success: false,
          error: result.error || 'Deployment failed',
        });
      }
      return result;
    } catch (error: any) {
      setState({
        loading: false,
        success: false,
        error: error.message || 'Failed to deploy model',
      });
      throw error;
    }
  }, []);

  const reset = useCallback(() => {
    setState({ loading: false, success: false });
  }, []);

  return { ...state, deploy, reset };
}
