'use client';

import { useState, useCallback } from 'react';
import {
  importDmnFile,
  validateDmnXml,
  extractModelNameFromFilename,
  generateModelKey,
  readFileAsText,
  DmnModelResponse,
} from '@/lib/dmnImportService';

interface UseImportDmnReturn {
  importing: boolean;
  error: string | null;
  success: boolean;
  createdModel: DmnModelResponse | null;
  importDmn: (options: {
    file: File;
    modelName?: string;
    modelKey?: string;
    description?: string;
  }) => Promise<DmnModelResponse | null>;
  reset: () => void;
}

/**
 * Hook for managing DMN import flow
 * Handles:
 * - File reading and validation
 * - Model name/key generation
 * - Two-step import process
 * - State management (loading, error, success)
 */
export const useImportDmn = (): UseImportDmnReturn => {
  const [importing, setImporting] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [success, setSuccess] = useState(false);
  const [createdModel, setCreatedModel] = useState<DmnModelResponse | null>(null);

  const reset = useCallback(() => {
    setImporting(false);
    setError(null);
    setSuccess(false);
    setCreatedModel(null);
  }, []);

  const importDmn = useCallback(
    async (options: {
      file: File;
      modelName?: string;
      modelKey?: string;
      description?: string;
    }): Promise<DmnModelResponse | null> => {
      setImporting(true);
      setError(null);
      setSuccess(false);
      setCreatedModel(null);

      try {
        // Read file content
        const xmlContent = await readFileAsText(options.file);

        // Validate XML
        const validation = validateDmnXml(xmlContent);
        if (!validation.isValid) {
          throw new Error(validation.error || 'Invalid DMN XML file');
        }

        // Generate model name and key if not provided
        const modelName =
          options.modelName ||
          extractModelNameFromFilename(options.file.name);
        const modelKey =
          options.modelKey || generateModelKey(modelName);

        // Import the DMN file
        const model = await importDmnFile({
          xmlContent,
          modelName,
          modelKey,
          description: options.description,
          filename: options.file.name,
        });

        setCreatedModel(model);
        setSuccess(true);

        return model;
      } catch (err) {
        const errorMsg =
          err instanceof Error ? err.message : 'Failed to import DMN file';
        setError(errorMsg);
        return null;
      } finally {
        setImporting(false);
      }
    },
    []
  );

  return {
    importing,
    error,
    success,
    createdModel,
    importDmn,
    reset,
  };
};
