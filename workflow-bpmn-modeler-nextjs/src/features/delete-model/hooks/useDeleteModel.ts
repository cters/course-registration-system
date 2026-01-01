// Delete model hook
'use client';

import { useState, useCallback } from 'react';
import { modelApi } from '@/entities/model';
import { DeleteModelState } from '../types';

export function useDeleteModel() {
  const [state, setState] = useState<DeleteModelState>({
    loading: false,
    success: false,
  });

  const deleteModel = useCallback(async (modelId: string) => {
    setState({ loading: true, success: false });
    try {
      await modelApi.delete(modelId);
      setState({
        loading: false,
        success: true,
      });
    } catch (error: any) {
      setState({
        loading: false,
        success: false,
        error: error.message || 'Failed to delete model',
      });
      throw error;
    }
  }, []);

  const reset = useCallback(() => {
    setState({ loading: false, success: false });
  }, []);

  return { ...state, deleteModel, reset };
}
