// Edit model hook
'use client';

import { useState, useCallback } from 'react';
import { modelApi } from '@/entities/model';
import { ModelUpdatePayload } from '@/entities/model';
import { EditModelState } from '../types';

export function useEditModel() {
  const [state, setState] = useState<EditModelState>({
    loading: false,
    success: false,
  });

  const updateModel = useCallback(async (modelId: string, payload: ModelUpdatePayload) => {
    setState({ loading: true, success: false });
    try {
      const result = await modelApi.update(modelId, payload);
      setState({
        loading: false,
        success: true,
      });
      return result;
    } catch (error: any) {
      setState({
        loading: false,
        success: false,
        error: error.message || 'Failed to update model',
      });
      throw error;
    }
  }, []);

  const reset = useCallback(() => {
    setState({ loading: false, success: false });
  }, []);

  return { ...state, updateModel, reset };
}
