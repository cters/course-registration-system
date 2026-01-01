// Import model hook
'use client';

import { useState, useCallback } from 'react';
import { modelApi } from '@/entities/model';
import { ModelCreatePayload } from '@/entities/model';
import { ImportModelState } from '../types';

export function useImportModel() {
  const [state, setState] = useState<ImportModelState>({
    loading: false,
    success: false,
  });

  const importModel = useCallback(async (file: File, metadata: Partial<ModelCreatePayload>) => {
    setState({ loading: true, success: false });
    try {
      // For now, create model with imported file data
      // In a real scenario, you'd have a dedicated import endpoint
      const reader = new FileReader();
      await new Promise<void>((resolve, reject) => {
        reader.onload = async () => {
          try {
            const payload: ModelCreatePayload = {
              name: metadata.name || file.name,
              key: metadata.key || file.name.replace(/\.[^/.]+$/, ''),
              category: metadata.category || 'bpmn',
              tenantId: metadata.tenantId,
            };
            const result = await modelApi.create(payload);
            setState({
              loading: false,
              success: true,
              modelId: result.id,
            });
            resolve();
          } catch (error) {
            reject(error);
          }
        };
        reader.onerror = () => reject(reader.error);
        reader.readAsText(file);
      });
    } catch (error: any) {
      setState({
        loading: false,
        success: false,
        error: error.message || 'Failed to import model',
      });
      throw error;
    }
  }, []);

  const reset = useCallback(() => {
    setState({ loading: false, success: false });
  }, []);

  return { ...state, importModel, reset };
}
