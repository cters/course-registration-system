// Create model hook
'use client';

import { useState, useCallback } from 'react';
import { modelApi } from '@/entities/model';
import { ModelCreatePayload } from '@/entities/model';
import { CreateModelState } from '../types';

export function useCreateModel() {
  const [state, setState] = useState<CreateModelState>({
    loading: false,
    success: false,
  });

  const createModel = useCallback(async (payload: ModelCreatePayload) => {
    setState({ loading: true, success: false });
    try {
      const result = await modelApi.create(payload);
      setState({
        loading: false,
        success: true,
        modelId: result.id,
      });
      return result;
    } catch (error: any) {
      setState({
        loading: false,
        success: false,
        error: error.message || 'Failed to create model',
      });
      throw error;
    }
  }, []);

  const reset = useCallback(() => {
    setState({ loading: false, success: false });
  }, []);

  return { ...state, createModel, reset };
}
