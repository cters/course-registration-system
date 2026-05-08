/**
 * JDM Editor Integration - Implementation Reference
 * 
 * Practical examples of how to implement the interface contract
 * between the UI and jdm-editor
 */

import React, { useCallback, useRef } from 'react';
import '@gorules/jdm-editor/dist/style.css';
import { DecisionGraph, JdmConfigProvider } from '@gorules/jdm-editor';
import {
  DecisionGraphType,
  JdmEditorWrapperProps,
  DecisionEditorPanelProps,
  ValidationError,
  ValidationResult,
} from './jdm-editor.interface';
import { useDecisionStore } from '../store/decisionStore';

/**
 * NOTE: The following are stubs that should be implemented in your actual app:
 * - decisionApiClient: API client for decision operations
 * - showSuccessToast, showErrorModal, showPublishConfirmModal: UI feedback utilities
 * - useDecisionStore: Zustand store
 */

const decisionApiClient = {
  updateDecision: async (decisionId: string, data: any) => data,
  validateDecision: async (data: any) => ({ valid: true, errors: [] }),
};

const showSuccessToast = (message: string) => console.log('✓', message);
const showErrorModal = (title: string, error?: any) => console.error('✗', title, error);
const showPublishConfirmModal = async (decision: any) => confirm('Publish decision?');
const initializeDraft = (decision: any) => {};
const publishDecision = async (decisionId: string) => {};

/**
 * ============================================================================
 * PART 1: JDM EDITOR WRAPPER
 * ============================================================================
 * 
 * The wrapper that encapsulates jdm-editor
 * - Pure controlled component
 * - No business logic
 * - Simple value/onChange interface
 */

/**
 * JdmEditorWrapper: Controlled editor component
 * 
 * Input:  value (DecisionGraphType)
 * Output: onChange(newDefinition: DecisionGraphType)
 * 
 * This is the ONLY component that imports from @gorules/jdm-editor
 * 
 * Usage:
 * <JdmConfigProvider>
 *   <DecisionGraph 
 *     value={graph} 
 *     onChange={setGraph}
 *     customNodes={[customNode1, customNode2]}
 *   />
 * </JdmConfigProvider>
 */
export const JdmEditorWrapper: React.FC<JdmEditorWrapperProps> = ({
  value,
  onChange,
  disabled = false,
  id = 'jdm-editor',
  onReady,
  onError,
}) => {
  return (
    <JdmConfigProvider>
      <div className="h-full w-full overflow-auto bg-white">
        <DecisionGraph
          id={id}
          value={value}
          onChange={onChange}
          disabled={disabled}
          // Optional: Add more props as needed
          // onReactFlowInit={onReady}
        />
      </div>
    </JdmConfigProvider>
  );
};

/**
 * ============================================================================
 * PART 2: DECISION EDITOR CONTAINER
 * ============================================================================
 * 
 * Orchestrates:
 * - Store integration
 * - Editor change handling
 * - Auto-validation (debounced)
 * - Save/Publish workflows
 */

interface DecisionEditorContainerProps {
  decisionId: string;
  readOnly?: boolean;
}

export const DecisionEditorContainer: React.FC<DecisionEditorContainerProps> = ({
  decisionId,
  readOnly = false,
}) => {
  // Store subscriptions (Zustand)
  const draft = useDecisionStore((state: any) => state.draft);
  const setDraftDefinition = useDecisionStore((state: any) => state.setDraftDefinition);
  const validation = useDecisionStore((state: any) => state.validation);
  const startValidation = useDecisionStore((state: any) => state.startValidation);
  const endValidation = useDecisionStore((state: any) => state.endValidation);
  const setValidationErrors = useDecisionStore((state: any) => state.setValidationErrors);
  const publishState = useDecisionStore((state: any) => state.publishState);

  // Debounced validation ref
  const validateDebounced = useRef<ReturnType<typeof debounce> | undefined>(undefined);

  // Initialize debounced validation on mount
  React.useEffect(() => {
    if (!validateDebounced.current) {
      validateDebounced.current = debounce(() => {
        // Trigger validation workflow using store actions
        startValidation?.();
        // In a real implementation, this would call the API to validate
        // For now, we'll just mark validation as complete
        endValidation?.();
      }, 1000); // 1 second delay
    }
  }, [startValidation, endValidation]);

  /**
   * Handler called when jdm-editor content changes
   * 
   * Flow:
   * 1. jdm-editor onChange fires → handler called
   * 2. Update store definition
   * 3. Trigger debounced validation
   * 4. Store updates validation state
   * 5. Components re-render
   */
  const handleEditorChange = useCallback(
    (newDefinition: DecisionGraphType) => {
      // 1. Update store immediately
      setDraftDefinition(newDefinition);

      // 2. Trigger debounced auto-validation
      //    Previous timers are cleared, new one scheduled for t+1000ms
      validateDebounced.current?.();
    },
    [setDraftDefinition]
  );

  /**
   * Handle save draft button click
   * 
   * Flow:
   * 1. Show loading state
   * 2. Call API: PUT /api/decisions/{id}
   * 3. Update store with response
   * 4. Show success toast
   */
  const handleSaveDraft = useCallback(async () => {
    if (!draft) return;

    try {
      // Validate before saving
      if (validation.errors.length > 0) {
        // Show toast: "Fix errors before saving"
        return;
      }

      // Call API
      const updated = await decisionApiClient.updateDecision(decisionId, {
        metadata: draft.metadata,
        definition: draft.definition,
      });

      // Update store with response
      initializeDraft(updated);

      // Show success
      showSuccessToast('Decision saved!');
    } catch (error) {
      showErrorModal('Failed to save decision', error);
    }
  }, [draft, validation, decisionId]);
  /**
   * Handle publish button click
   * 
   * Flow:
   * 1. Check preconditions (not dirty, no errors)
   * 2. Show confirmation modal
   * 3. Final validation
   * 4. Call API: POST /api/decisions/{id}/publish
   * 5. Lock decision (read-only)
   */
  const handlePublish = useCallback(async () => {
    if (!draft) return;

    // Precondition check
    if (draft.isDirty) {
      showErrorModal('Save changes before publishing');
      return;
    }

    if (validation.errors.length > 0) {
      showErrorModal('Fix validation errors before publishing');
      return;
    }

    // Show confirmation modal
    const confirmed = await showPublishConfirmModal(draft);
    if (!confirmed) return;

    // Final validation with 'publish' context
    const validateResult = await decisionApiClient.validateDecision({
      definition: draft.definition,
      metadata: draft.metadata,
      context: 'publish',
    });

    if (!validateResult.valid) {
      showErrorModal('Validation failed', validateResult.errors);
      return;
    }

    // Publish
    await publishDecision(decisionId);
  }, [draft, validation, decisionId]);

  // Render
  if (!draft) return <div>Loading...</div>;

  return (
    <DecisionEditorPanel
      definition={draft.definition}
      validationErrors={validation.errors}
      validationWarnings={validation.warnings}
      isValidating={validation.isValidating}
      isDirty={draft.isDirty}
      disabled={readOnly}
      onChange={handleEditorChange}
      onSave={handleSaveDraft}
      onPublish={handlePublish}
    />
  );
};

/**
 * ============================================================================
 * PART 3: DECISION EDITOR PANEL
 * ============================================================================
 * 
 * Layout component that combines:
 * - JdmEditorWrapper (editor)
 * - ValidationSidebar (errors)
 * - EditorToolbar (buttons)
 */

export const DecisionEditorPanel: React.FC<DecisionEditorPanelProps> = ({
  definition,
  validationErrors = [],
  validationWarnings = [],
  isValidating = false,
  isDirty = false,
  disabled = false,
  isSaving = false,
  isPublishing = false,
  onChange,
  onSave,
  onPublish,
  onDiscard,
}) => {
  return (
    <div className="h-screen flex flex-col bg-gray-50">
      {/* Toolbar with Save/Publish buttons */}
      <div className="border-b bg-white px-6 py-4 flex items-center gap-4">
        <button
          onClick={onSave}
          disabled={!isDirty || isSaving || disabled}
          className="btn-primary"
        >
          {isSaving ? 'Saving...' : 'Save Draft'}
        </button>

        <button
          onClick={onPublish}
          disabled={isDirty || validationErrors.length > 0 || isPublishing || disabled}
          className="btn-success"
        >
          {isPublishing ? 'Publishing...' : 'Publish'}
        </button>

        {isDirty && (
          <button
            onClick={onDiscard}
            className="btn-secondary"
          >
            Discard Changes
          </button>
        )}
      </div>

      {/* Main content: Editor + Validation sidebar */}
      <div className="flex flex-1 overflow-hidden">
        {/* JDM Editor wrapper */}
        <div className="flex-1 overflow-hidden">
          <JdmEditorWrapper
            value={definition}
            onChange={onChange}
            disabled={disabled || isSaving || isPublishing}
            id="decision-definition-editor"
          />
        </div>

        {/* Validation sidebar */}
        <div className="w-64 border-l bg-white overflow-auto p-4">
          <ValidationSidebar
            errors={validationErrors}
            warnings={validationWarnings}
            isValidating={isValidating}
          />
        </div>
      </div>
    </div>
  );
};

/**
 * ============================================================================
 * PART 4: VALIDATION SIDEBAR
 * ============================================================================
 * 
 * Displays validation results while user edits
 */

interface ValidationSidebarProps {
  errors: ValidationError[];
  warnings?: ValidationError[];
  isValidating: boolean;
}

export const ValidationSidebar: React.FC<ValidationSidebarProps> = ({
  errors,
  warnings = [],
  isValidating,
}) => {
  return (
    <div className="space-y-4">
      {isValidating && (
        <div className="text-blue-600 animate-spin">
          ⟳ Validating...
        </div>
      )}

      {!isValidating && errors.length === 0 && (
        <div className="text-green-600 font-semibold">
          ✓ Valid
        </div>
      )}

      {errors.length > 0 && (
        <div>
          <h3 className="font-bold text-red-600 mb-2">
            Errors ({errors.length})
          </h3>
          <div className="space-y-2">
            {errors.map((error, idx) => (
              <div
                key={idx}
                className="text-sm bg-red-50 p-2 rounded border-l-2 border-red-500"
              >
                <div className="font-semibold text-red-700">
                  {error.field}
                </div>
                <div className="text-red-600">{error.message}</div>
                {error.code && (
                  <div className="text-xs text-red-500 mt-1">
                    Code: {error.code}
                  </div>
                )}
              </div>
            ))}
          </div>
        </div>
      )}

      {warnings.length > 0 && (
        <div>
          <h3 className="font-bold text-yellow-600 mb-2">
            Warnings ({warnings.length})
          </h3>
          <div className="space-y-2">
            {warnings.map((warning, idx) => (
              <div
                key={idx}
                className="text-sm bg-yellow-50 p-2 rounded border-l-2 border-yellow-500"
              >
                <div className="font-semibold text-yellow-700">
                  {warning.field}
                </div>
                <div className="text-yellow-600">{warning.message}</div>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
};

/**
 * ============================================================================
 * PART 5: API CLIENT FOR VALIDATION
 * ============================================================================
 * 
 * How to call backend validation endpoints
 */

export const validationApiClient = {
  /**
   * Validate a decision definition
   * Called during editing (auto-validation)
   */
  async validateDecision(payload: {
    definition: DecisionGraphType;
    metadata?: { name: string; description: string };
    context?: 'draft' | 'publish';
  }): Promise<ValidationResult> {
    const response = await fetch('/api/decisions/validate', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });

    if (!response.ok) {
      throw new Error('Validation failed');
    }

    return response.json();
  },

  /**
   * Validate before publish
   * Same as validateDecision but with context: 'publish'
   */
  async validateBeforePublish(definition: DecisionGraphType): Promise<ValidationResult> {
    return this.validateDecision({
      definition,
      context: 'publish',
    });
  },
};

/**
 * ============================================================================
 * PART 6: ZUSTAND STORE VALIDATION SLICE
 * ============================================================================
 * 
 * How validation integrates with state management
 */

/**
 * In your decisionStore.ts file, implement validation slice:
 * 
 * export const useDecisionStore = create<DecisionStore>((set, get) => ({
 *   // ... other slices
 * 
 *   validation: {
 *     errors: [],
 *     warnings: [],
 *     isValidating: false,
 *     lastValidatedAt: undefined,
 *   },
 * 
 *   validateDecision: async () => {
 *     const { draft } = get();
 *     if (!draft) return;
 * 
 *     // Show loading state
 *     set(state => ({
 *       validation: { ...state.validation, isValidating: true }
 *     }));
 * 
 *     try {
 *       // Call API
 *       const result = await validationApiClient.validateDecision({
 *         definition: draft.definition,
 *         metadata: draft.metadata,
 *         context: 'draft'
 *       });
 * 
 *       // Update validation state
 *       set(state => ({
 *         validation: {
 *           errors: result.errors,
 *           warnings: result.warnings || [],
 *           isValidating: false,
 *           lastValidatedAt: new Date(result.validatedAt || new Date())
 *         }
 *       }));
 *     } catch (error) {
 *       // Handle error
 *       set(state => ({
 *         validation: { ...state.validation, isValidating: false }
 *       }));
 *     }
 *   },
 *
 *   setValidationErrors: (errors) =>
 *     set(state => ({
 *       validation: { ...state.validation, errors }
 *     })),
 * 
 *   clearValidationErrors: () =>
 *     set(state => ({
 *       validation: { ...state.validation, errors: [], warnings: [] }
 *     }))
 * }));
 */

/**
 * ============================================================================
 * PART 7: DEBOUNCE UTILITY
 * ============================================================================
 * 
 * Used for auto-validation after editing
 */

export function debounce<T extends (...args: any[]) => any>(
  func: T,
  delay: number
): ((...args: Parameters<T>) => void) & { cancel?: () => void } {
  let timeoutId: ReturnType<typeof setTimeout>;

  const debounced = (...args: Parameters<T>) => {
    clearTimeout(timeoutId);
    timeoutId = setTimeout(() => func(...args), delay);
  };

  debounced.cancel = () => clearTimeout(timeoutId);

  return debounced;
}

/**
 * ============================================================================
 * PART 8: PUBLISH CONFIRM MODAL
 * ============================================================================
 * 
 * Shows summary before publish
 */

interface PublishConfirmModalProps {
  isOpen: boolean;
  decision: {
    metadata: { name: string; description: string };
    definition: DecisionGraphType;
  };
  onConfirm: () => Promise<void>;
  onCancel: () => void;
  isLoading?: boolean;
}

export const PublishConfirmModal: React.FC<PublishConfirmModalProps> = ({
  isOpen,
  decision,
  onConfirm,
  onCancel,
  isLoading,
}) => {
  if (!isOpen) return null;

  return (
    <div className="fixed inset-0 bg-black/50 flex items-center justify-center z-50">
      <div className="bg-white rounded-lg p-8 max-w-md space-y-4">
        <h2 className="text-2xl font-bold">Publish Decision</h2>

        <div className="space-y-2 bg-gray-50 p-4 rounded">
          <div>
            <h3 className="font-semibold">{decision.metadata.name}</h3>
            <p className="text-gray-600 text-sm">{decision.metadata.description}</p>
          </div>

          <div className="text-xs text-gray-500 pt-2 border-t">
            {decision.definition.nodes?.length || 0} nodes in decision
          </div>
        </div>

        <div className="bg-yellow-50 border border-yellow-200 rounded p-3 text-sm">
          <p className="text-yellow-800">
            Publishing will make this decision active in production.
            Only you can edit after publishing.
          </p>
        </div>

        <div className="flex gap-2 justify-end pt-4 border-t">
          <button
            onClick={onCancel}
            disabled={isLoading}
            className="btn-secondary"
          >
            Cancel
          </button>
          <button
            onClick={onConfirm}
            disabled={isLoading}
            className="btn-success"
          >
            {isLoading ? 'Publishing...' : 'Confirm Publish'}
          </button>
        </div>
      </div>
    </div>
  );
};

/**
 * ============================================================================
 * COMPLETE INTEGRATION EXAMPLE
 * ============================================================================
 * 
 * How all parts work together:
 * 
 * User Flow:
 * 1. DecisionEditorContainer renders
 * 2. Loads draft from store (metadata + definition)
 * 3. Renders DecisionEditorPanel
 * 4. DecisionEditorPanel renders JdmEditorWrapper
 * 5. User edits in jdm-editor
 * 6. onChange fires → handleEditorChange()
 * 7. setDraftDefinition(newDef) updates store
 * 8. Debounced validateDecision() scheduled
 * 9. 1s later: POST /api/decisions/validate
 * 10. Response updates validation.errors in store
 * 11. ValidationSidebar re-renders with errors
 * 12. User clicks "Save Draft"
 * 13. handleSaveDraft() → PUT /api/decisions/{id}
 * 14. draft updates, isDirty = false
 * 15. User clicks "Publish"
 * 16. handlePublish() → PublishConfirmModal
 * 17. User confirms → Final validation
 * 18. POST /api/decisions/{id}/publish
 * 19. Decision published, locked (read-only)
 * 
 * Type Safety:
 * ✓ All JSON in/out is DecisionGraphType
 * ✓ All validation results are ValidationError[]
 * ✓ All API calls are typed
 * ✓ All store actions are typed
 * ✓ Zero implicit any
 */

/**
 * ============================================================================
 * TESTING THE INTERFACE
 * ============================================================================
 */

/**
 * Unit test example:
 * 
 * describe('JdmEditorWrapper', () => {
 *   it('should call onChange when definition changes', () => {
 *     const onChange = jest.fn();
 *     const definition: DecisionGraphType = {
 *       decisions: []
 *     };
 * 
 *     render(
 *       <JdmEditorWrapper
 *         value={definition}
 *         onChange={onChange}
 *       />
 *     );
 * 
 *     // Simulate editor change
 *     const newDef: DecisionGraphType = {
 *       decisions: [{ id: '1', name: 'node', type: 'decisionTable' }]
 *     };
 * 
 *     act(() => {
 *       // Trigger onChange
 *       // onChange(newDef);
 *     });
 * 
 *     expect(onChange).toHaveBeenCalledWith(newDef);
 *   });
 * });
 */

export {};
