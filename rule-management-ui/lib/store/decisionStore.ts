/**
 * Decision Editor Store
 * 
 * Zustand store managing:
 * - Draft decision state (metadata + definition)
 * - Validation state (errors, warnings, isValidating)
 * - Publish state (isPublishing, error, success)
 * - Dirty tracking
 */

import { create } from 'zustand';
import { subscribeWithSelector } from 'zustand/middleware';
import type {
  DecisionGraphType,
  ValidationError,
} from '@/lib/types/jdm-editor.interface';

// Helper function to normalize definition for comparison (ignore node/edge order)
const normalizeDefinition = (def: DecisionGraphType | null): string => {
  if (!def) return '';
  const normalized = {
    ...def,
    nodes: Array.isArray(def.nodes) ? [...def.nodes].sort((a, b) => (a.id || '').localeCompare(b.id || '')) : [],
    edges: Array.isArray(def.edges) ? [...def.edges].sort((a, b) => (a.id || '').localeCompare(b.id || '')) : [],
  };
  return JSON.stringify(normalized);
};

export interface DecisionDraft {
  decisionId: string;
  metadata: {
    name: string;
    description: string;
    status: 'draft' | 'published' | 'archived';
  };
  definition: DecisionGraphType;
  inputSchema: Record<string, unknown>; // JSONB schema for input validation
  outputSchema: Record<string, unknown>; // JSONB schema for output validation
}

interface DecisionEditorState {
  // Draft state
  draft: DecisionDraft | null;
  originalDefinition: DecisionGraphType | null;

  // Validation state
  validation: {
    errors: ValidationError[];
    warnings: ValidationError[];
    isValidating: boolean;
    lastValidatedAt: number | null;
  };

  // Publish state
  publishState: {
    isPublishing: boolean;
    error: string | null;
    successMessage: string | null;
  };

  // Save state
  saveState: {
    isSaving: boolean;
    error: string | null;
    successMessage: string | null;
  };

  // Auto-save state
  autoSaveState: {
    enabled: boolean;
    lastSavedAt: Date | null;
    nextSaveAt: Date | null;
  };

  // Computed
  isDirty: boolean;
  hasErrors: boolean;

  // Actions - Draft management
  initializeDraft: (decision: DecisionDraft) => void;
  setDraftDefinition: (definition: DecisionGraphType) => void;
  setDraftMetadata: (metadata: DecisionDraft['metadata']) => void;
  setDraftInputSchema: (schema: Record<string, unknown>) => void;
  setDraftOutputSchema: (schema: Record<string, unknown>) => void;
  resetDraft: () => void;

  // Actions - Validation
  startValidation: () => void;
  setValidationErrors: (errors: ValidationError[]) => void;
  setValidationWarnings: (warnings: ValidationError[]) => void;
  endValidation: () => void;
  clearValidation: () => void;

  // Actions - Publishing
  startPublish: () => void;
  setPublishError: (error: string | null) => void;
  setPublishSuccess: (message: string | null) => void;
  endPublish: () => void;

  // Actions - Saving
  startSave: () => void;
  setSaveError: (error: string | null) => void;
  setSaveSuccess: (message: string | null) => void;
  endSave: () => void;

  // Actions - Auto-save
  setAutoSaveEnabled: (enabled: boolean) => void;
  setLastSavedAt: (date: Date | null) => void;
  setNextSaveAt: (date: Date | null) => void;
}

export const useDecisionStore = create<DecisionEditorState>()(
  subscribeWithSelector((set, get) => ({
    // Initial state
    draft: null,
    originalDefinition: null,

    validation: {
      errors: [],
      warnings: [],
      isValidating: false,
      lastValidatedAt: null,
    },

    publishState: {
      isPublishing: false,
      error: null,
      successMessage: null,
    },

    saveState: {
      isSaving: false,
      error: null,
      successMessage: null,
    },

    autoSaveState: {
      enabled: true, // Default to enabled
      lastSavedAt: null,
      nextSaveAt: null,
    },

    isDirty: false,
    hasErrors: false,

    // Draft actions
    initializeDraft: (decision: DecisionDraft) => {
      const state = get();
      set({
        draft: decision,
        originalDefinition: decision.definition,
        isDirty: false,
        validation: {
          errors: [],
          warnings: [],
          isValidating: false,
          lastValidatedAt: null,
        },
        publishState: {
          isPublishing: false,
          error: null,
          successMessage: null,
        },
        saveState: {
          isSaving: false,
          error: null,
          successMessage: null,
        },
        autoSaveState: {
          ...state.autoSaveState, // Preserve enabled preference
          lastSavedAt: new Date(), // Mark as just saved on load
          nextSaveAt: null,
        },
      });
    },

    setDraftDefinition: (definition: DecisionGraphType) => {
      const state = get();
      // Compare definitions normalized (sorted by node/edge ID) to avoid false "dirty" state
      const normalizedNew = normalizeDefinition(definition);
      const normalizedOriginal = normalizeDefinition(state.originalDefinition);
      const isDirty = normalizedNew !== normalizedOriginal;
      
      set({
        draft: state.draft
          ? {
              ...state.draft,
              definition,
            }
          : null,
        isDirty,
      });
    },

    setDraftMetadata: (metadata: DecisionDraft['metadata']) => {
      const state = get();
      set({
        draft: state.draft
          ? {
              ...state.draft,
              metadata,
            }
          : null,
      });
    },

    setDraftInputSchema: (schema: Record<string, unknown>) => {
      const state = get();
      set({
        draft: state.draft
          ? {
              ...state.draft,
              inputSchema: schema,
            }
          : null,
        isDirty: true,
      });
    },

    setDraftOutputSchema: (schema: Record<string, unknown>) => {
      const state = get();
      set({
        draft: state.draft
          ? {
              ...state.draft,
              outputSchema: schema,
            }
          : null,
        isDirty: true,
      });
    },

    resetDraft: () => {
      const state = get();
      if (state.originalDefinition && state.draft) {
        set({
          draft: {
            ...state.draft,
            definition: state.originalDefinition,
          },
          isDirty: false,
        });
      }
    },

    // Validation actions
    startValidation: () => {
      set((state) => ({
        validation: {
          ...state.validation,
          isValidating: true,
        },
      }));
    },

    setValidationErrors: (errors: ValidationError[]) => {
      set((state) => ({
        validation: {
          ...state.validation,
          errors,
          lastValidatedAt: Date.now(),
        },
        hasErrors: errors.length > 0,
      }));
    },

    setValidationWarnings: (warnings: ValidationError[]) => {
      set((state) => ({
        validation: {
          ...state.validation,
          warnings,
        },
      }));
    },

    endValidation: () => {
      set((state) => ({
        validation: {
          ...state.validation,
          isValidating: false,
        },
      }));
    },

    clearValidation: () => {
      set({
        validation: {
          errors: [],
          warnings: [],
          isValidating: false,
          lastValidatedAt: null,
        },
        hasErrors: false,
      });
    },

    // Publish actions
    startPublish: () => {
      set((state) => ({
        publishState: {
          ...state.publishState,
          isPublishing: true,
          error: null,
        },
      }));
    },

    setPublishError: (error: string | null) => {
      set((state) => ({
        publishState: {
          ...state.publishState,
          error,
        },
      }));
    },

    setPublishSuccess: (message: string | null) => {
      set((state) => ({
        publishState: {
          ...state.publishState,
          successMessage: message,
        },
      }));
    },

    endPublish: () => {
      set((state) => ({
        publishState: {
          ...state.publishState,
          isPublishing: false,
        },
      }));
    },

    // Save actions
    startSave: () => {
      set((state) => ({
        saveState: {
          ...state.saveState,
          isSaving: true,
          error: null,
        },
      }));
    },

    setSaveError: (error: string | null) => {
      set((state) => ({
        saveState: {
          ...state.saveState,
          error,
        },
      }));
    },

    setSaveSuccess: (message: string | null) => {
      set((state) => ({
        saveState: {
          ...state.saveState,
          successMessage: message,
        },
      }));
    },

    endSave: () => {
      set((state) => ({
        saveState: {
          ...state.saveState,
          isSaving: false,
        },
      }));
    },

    // Auto-save actions
    setAutoSaveEnabled: (enabled: boolean) => {
      set((state) => ({
        autoSaveState: {
          ...state.autoSaveState,
          enabled,
        },
      }));
    },

    setLastSavedAt: (date: Date | null) => {
      set((state) => ({
        autoSaveState: {
          ...state.autoSaveState,
          lastSavedAt: date,
        },
      }));
    },

    setNextSaveAt: (date: Date | null) => {
      set((state) => ({
        autoSaveState: {
          ...state.autoSaveState,
          nextSaveAt: date,
        },
      }));
    },
  }))
);

/**
 * Selectors for component subscriptions
 * Use these to avoid unnecessary re-renders
 */
export const useDraftSelector = () => useDecisionStore((state) => state.draft);
export const useValidationSelector = () =>
  useDecisionStore((state) => state.validation);
export const usePublishStateSelector = () =>
  useDecisionStore((state) => state.publishState);
export const useSaveStateSelector = () =>
  useDecisionStore((state) => state.saveState);
export const useAutoSaveStateSelector = () =>
  useDecisionStore((state) => state.autoSaveState);
export const useIsDirtySelector = () =>
  useDecisionStore((state) => state.isDirty);
export const useHasErrorsSelector = () =>
  useDecisionStore((state) => state.hasErrors);