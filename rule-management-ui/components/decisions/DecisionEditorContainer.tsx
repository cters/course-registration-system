/**
 * Decision Editor Container
 * 
 * Orchestrates:
 * - Decision loading and state management
 * - Auto-validation with debouncing
 * - Save/Publish workflows
 * - Error handling
 */

'use client';

import React, { useEffect, useState, useRef, useCallback } from 'react';
import { useDecisionStore } from '@/lib/store/decisionStore';
import { decisionApiClient } from '@/lib/api/decisionApiClient';
import { validationApiClient } from '@/lib/api/validationApiClient';
import { debounce } from '@/lib/utils/debounce';
import { cleanOrphanedEdges } from '@/lib/utils/decisionGraphUtils';
import { jsonSchemaToFactDictionary } from '@/lib/utils/schemaConverter';
import {
  enrichValidationWithStructuralCheck,
  isGraphReadyForPublish,
  validateGraphStructure,
} from '@/lib/utils/decisionGraphValidation';
import { useAutoSave } from '@/lib/hooks/useAutoSave';
import { DecisionEditorPanel } from './DecisionEditorPanel';
import { AuditHistoryPanel } from './AuditHistoryPanel';
import { useChatStore } from '@/lib/store/chatStore';
// import {DecisionEditorPanelDebug as DecisionEditorPanel} from './DecisionEditorPanel.debug';
import { PublishConfirmModal } from '@/components/modals/PublishConfirmModal';
import { DeactivateConfirmModal } from '@/components/modals/DeactivateConfirmModal';
import { CloneDecisionModal } from '@/components/modals/CloneDecisionModal';
import { EditNameModal } from '@/components/modals/EditNameModal';
import { ErrorModal } from '@/components/modals/ErrorModal';
import { SuccessToast } from '@/components/modals/SuccessToast';
import { TestExecutionModal } from '@/components/modals/TestExecutionModal';
import type {
  DecisionGraphType,
  ValidationError,
  ValidationResult,
} from '@/lib/types/jdm-editor.interface';
import type { FactDictionary } from '@/lib/types/fact-dictionary.types';
import type { TestDecisionResult } from '@/lib/api/decisionApiClient';

interface DecisionEditorContainerProps {
  decisionId: string;
  readOnly?: boolean;
  userId?: string;
}

export const DecisionEditorContainer: React.FC<DecisionEditorContainerProps> = ({
  decisionId,
  readOnly = false,
  userId = 'system',
}) => {
  // Store subscriptions
  const draft = useDecisionStore((state) => state.draft);
  const originalDefinition = useDecisionStore((state) => state.originalDefinition);
  const isDirty = useDecisionStore((state) => state.isDirty);
  const setDraftDefinition = useDecisionStore((state) => state.setDraftDefinition);
  const validation = useDecisionStore((state) => state.validation);
  const startValidation = useDecisionStore((state) => state.startValidation);
  const setValidationErrors = useDecisionStore((state) => state.setValidationErrors);
  const endValidation = useDecisionStore((state) => state.endValidation);
  const publishState = useDecisionStore((state) => state.publishState);
  const startPublish = useDecisionStore((state) => state.startPublish);
  const endPublish = useDecisionStore((state) => state.endPublish);
  const setPublishError = useDecisionStore((state) => state.setPublishError);
  const initializeDraft = useDecisionStore((state) => state.initializeDraft);
  const setDraftMetadata = useDecisionStore((state) => state.setDraftMetadata);
  const resetDraft = useDecisionStore((state) => state.resetDraft);
  // Local UI state
  const [isSaving, setIsSaving] = useState(false);
  const [saveError, setSaveError] = useState<string | null>(null);
  const [showPublishModal, setShowPublishModal] = useState(false);
  const [publishValidationErrors, setPublishValidationErrors] = useState<ValidationError[] | null>(
    null
  );
  const [successMessage, setSuccessMessage] = useState<string | null>(null);
  const [isLoadingDecision, setIsLoadingDecision] = useState(true);
  const [loadError, setLoadError] = useState<string | null>(null);
  const [factDictionary, setFactDictionary] = useState<FactDictionary | null>(null);

  // Test execution state
  const [showTestModal, setShowTestModal] = useState(false);
  const [isTesting, setIsTesting] = useState(false);
  const [testResult, setTestResult] = useState<TestDecisionResult | null>(null);
  const [testError, setTestError] = useState<string | null>(null);

  // Deactivate state
  const [showDeactivateModal, setShowDeactivateModal] = useState(false);
  const [isDeactivating, setIsDeactivating] = useState(false);

  // Clone state
  const [showCloneModal, setShowCloneModal] = useState(false);
  const [isCloning, setIsCloning] = useState(false);

  // Edit Name state
  const [showEditNameModal, setShowEditNameModal] = useState(false);
  const [isEditingName, setIsEditingName] = useState(false);

  // History state
  const [showHistoryPanel, setShowHistoryPanel] = useState(false);

  // Debounced validation ref
  const validateDebounced = useRef<ReturnType<typeof debounce> | undefined>(undefined);

  // Initialize debounced validation
  useEffect(() => {
    if (!validateDebounced.current) {
      validateDebounced.current = debounce(async () => {
        if (!draft) return;
        
        try {
          startValidation();
          const result = await validationApiClient.validateDecision({
            definition: draft.definition,
            metadata: draft.metadata,
            context: 'draft',
          });
          
          // Enrich validation errors with structural graph check
          const enrichedErrors = enrichValidationWithStructuralCheck(
            draft.definition,
            result.errors
          );
          setValidationErrors(enrichedErrors);
        } catch (error) {
          console.error('Validation error:', error);
        } finally {
          endValidation();
        }
      }, 1000);
    }

    return () => {
      validateDebounced.current?.cancel?.();
    };
  }, [draft, startValidation, setValidationErrors, endValidation]);

  // Load decision on mount
  useEffect(() => {
    const loadDecision = async () => {
      try {
        setIsLoadingDecision(true);
        setLoadError(null);
        const decision = await decisionApiClient.getDecision(decisionId);
        initializeDraft({
          decisionId: decision.id,
          metadata: {
            name: decision.name,
            description: decision.description,
            status: (decision.status || 'draft') as 'draft' | 'published' | 'archived',
          },
          definition: decision.definition,
          inputSchema: decision.inputSchema || {},
          outputSchema: decision.outputSchema || {},
        });
        
        // Convert schemas to fact dictionary
        const dictionary = jsonSchemaToFactDictionary(
          decision.inputSchema || {},
          decision.outputSchema || {},
          decision.name
        );
        setFactDictionary(dictionary);
      } catch (error) {
        setLoadError(
          error instanceof Error ? error.message : 'Failed to load decision'
        );
      } finally {
        setIsLoadingDecision(false);
      }
    };

    loadDecision();
  }, [decisionId, initializeDraft]);

  // Wire up chat store's onGraphUpdated callback
  // When the AI agent modifies the graph via SSE, reload the decision
  useEffect(() => {
    useChatStore.getState().setOnGraphUpdated(async () => {
      try {
        const decision = await decisionApiClient.getDecision(decisionId);
        initializeDraft({
          decisionId: decision.id,
          metadata: {
            name: decision.name,
            description: decision.description,
            status: (decision.status || 'draft') as 'draft' | 'published' | 'archived',
          },
          definition: decision.definition,
          inputSchema: decision.inputSchema || {},
          outputSchema: decision.outputSchema || {},
        });
        // Refresh fact dictionary
        const dictionary = jsonSchemaToFactDictionary(
          decision.inputSchema || {},
          decision.outputSchema || {},
          decision.name
        );
        setFactDictionary(dictionary);
        // Trigger re-validation
        validateDebounced.current?.();
      } catch (error) {
        console.error('Failed to reload decision after AI update:', error);
      }
    });

    return () => {
      useChatStore.getState().setOnGraphUpdated(null);
    };
  }, [decisionId, initializeDraft]);

  /**
   * Handle editor change
   * Updates definition and triggers debounced validation
   */
  const handleEditorChange = useCallback(
    (newDefinition: DecisionGraphType) => {
      // Step 2: Clean orphaned edges
      const cleanedDefinition = cleanOrphanedEdges(newDefinition);

      const nodesRemoved = (newDefinition?.nodes?.length ?? 0) - (cleanedDefinition?.nodes?.length ?? 0);
      const edgesRemoved = (newDefinition?.edges?.length ?? 0) - (cleanedDefinition?.edges?.length ?? 0);
      
      setDraftDefinition(cleanedDefinition);
      
      // Step 4: Trigger validation
      validateDebounced.current?.();
    },
    [setDraftDefinition]
  );

  /**
   * Handle manual validation
   * Called when user clicks "Validate" button
   */
  const handleManualValidate = useCallback(async () => {
    if (!draft) return;
    
    try {
      // Cancel pending debounced validation
      validateDebounced.current?.cancel?.();
      
      // Run validation immediately
      startValidation();
      const result = await validationApiClient.validateDecision({
        definition: draft.definition,
        metadata: draft.metadata,
        context: 'draft',
      });
      
      // Enrich validation errors with structural graph check
      const enrichedErrors = enrichValidationWithStructuralCheck(
        draft.definition,
        result.errors
      );
      setValidationErrors(enrichedErrors);
    } catch (error) {
      console.error('Validation error:', error);
    } finally {
      endValidation();
    }
  }, [draft, startValidation, setValidationErrors, endValidation]);

  /**
   * Handle save draft
   * Saves current definition to backend
   * Used by both manual save and auto-save
   */
  const handleSaveDraft = useCallback(async (isAutoSave: boolean = false) => {
    if (!draft) return;

    try {
      setIsSaving(true);
      if (!isAutoSave) {
        setSaveError(null);
      }

      // For manual save, validate before saving
      // Auto-save skips validation check since it saves silently
      if (!isAutoSave && validation.errors.length > 0) {
        setSaveError('Fix validation errors before saving');
        return;
      }

      // Call API
      const updated = await decisionApiClient.updateDecision(decisionId, {
        metadata: draft.metadata,
        definition: draft.definition,
      }, userId);

      // Update store
      initializeDraft({
        decisionId: updated.id,
        metadata: {
          name: updated.name,
          description: updated.description,
          status: (updated.status || 'draft') as 'draft' | 'published' | 'archived',
        },
        definition: updated.definition,
        inputSchema: updated.inputSchema || {},
        outputSchema: updated.outputSchema || {},
      });

      // Show success only for manual saves
      if (!isAutoSave) {
        setSuccessMessage('Decision saved successfully!');
        setTimeout(() => setSuccessMessage(null), 3000);
      }
    } catch (error) {
      // Only show error for manual saves; auto-save fails silently
      if (!isAutoSave) {
        setSaveError(
          error instanceof Error ? error.message : 'Failed to save decision'
        );
      } else {
        console.warn('Auto-save failed:', error);
      }
      throw error; // Re-throw for auto-save hook to handle
    } finally {
      setIsSaving(false);
    }
  }, [draft, validation, decisionId, userId, initializeDraft]);

  // Auto-save hook - saves automatically when dirty
  const {
    isAutoSaveEnabled,
    timeSinceLastSave,
    toggleAutoSave,
  } = useAutoSave({
    onSave: () => handleSaveDraft(true), // true = isAutoSave
    enabled: !validation.errors.length, // Only auto-save when no validation errors
  });

  // Manual save wrapper
  const handleManualSave = useCallback(async () => {
    await handleSaveDraft(false);
  }, [handleSaveDraft]);

  /**
   * Handle discard changes
   * Reverts draft to last saved version
   */
  const handleDiscardChanges = useCallback(() => {
    if (!draft || !originalDefinition) return;

    // Confirm before discarding
    if (
      !confirm(
        'Are you sure you want to discard all unsaved changes? This cannot be undone.'
      )
    ) {
      return;
    }

    // Revert to original
    setDraftDefinition(originalDefinition);

    setSaveError(null);
  }, [draft, originalDefinition, setDraftDefinition]);

  /**
   * Handle publish
   * Shows confirmation modal, then publishes
   */
  const handlePublish = useCallback(() => {
    if (!draft) return;

    // Check for structural graph validity (Request/Response/Path)
    if (!isGraphReadyForPublish(draft.definition)) {
      const graphValidity = validateGraphStructure(draft.definition);
      const errorMsg = graphValidity.blockingErrors
        .map((e: any) => e.message)
        .join(' ');
      setSaveError(errorMsg || 'Decision must contain a valid Request → Response flow');
      return;
    }

    // Precondition checks
    if (isDirty) {
      setSaveError('Save changes before publishing');
      return;
    }

    if (validation.errors.length > 0) {
      setSaveError('Fix validation errors before publishing');
      return;
    }

    // Show confirmation modal
    setShowPublishModal(true);
  }, [draft, isDirty, validation]);

  /**
   * Handle publish confirmation
   * Called when user confirms publish in modal
   */
  const handlePublishConfirm = useCallback(async () => {
    if (!draft) return;

    try {
      setShowPublishModal(false);
      setPublishValidationErrors(null);
      startPublish();

      // Final validation with 'publish' context
      const validateResult = await validationApiClient.validateBeforePublish(
        draft.definition
      );

      if (!validateResult.valid) {
        setPublishValidationErrors(validateResult.errors);
        endPublish();
        return;
      }

      // Publish via API
      await decisionApiClient.publishDecision(decisionId, {
        metadata: draft.metadata,
        definition: draft.definition,
      });

      endPublish();

      // Show success
      setSuccessMessage('Decision published successfully!');
      setTimeout(() => setSuccessMessage(null), 3000);
    } catch (error) {
      endPublish();
      setPublishValidationErrors([
        {
          field: 'publish',
          message:
            error instanceof Error ? error.message : 'Failed to publish decision',
          code: 'PUBLISH_ERROR',
          severity: 'error',
        },
      ]);
    }
  }, [draft, decisionId, startPublish, endPublish]);

  // Handle publish modal close
  const handlePublishCancel = useCallback(() => {
    setShowPublishModal(false);
    setPublishValidationErrors(null);
  }, []);

  /**
   * Handle deactivate button click
   * Shows confirmation modal
   */
  const handleDeactivate = useCallback(() => {
    if (!draft) return;

    // Only allow deactivation if decision is currently published (active)
    if (draft.metadata.status !== 'published') {
      setSaveError('Decision is not currently published/active');
      return;
    }

    // Show confirmation modal
    setShowDeactivateModal(true);
  }, [draft]);

  /**
   * Handle deactivate confirmation
   * Called when user confirms deactivation in modal
   */
  const handleDeactivateConfirm = useCallback(async () => {
    if (!draft) return;

    try {
      setShowDeactivateModal(false);
      setIsDeactivating(true);

      // Call deactivate API
      await decisionApiClient.deactivateDecision(decisionId);

      setIsDeactivating(false);

      // Update local state to reflect inactive status
      setDraftMetadata({
        ...draft.metadata,
        status: 'draft', // inactive maps to draft in frontend terminology
      });

      // Show success
      setSuccessMessage('Decision deactivated successfully');
      setTimeout(() => setSuccessMessage(null), 3000);
    } catch (error) {
      setIsDeactivating(false);
      setSaveError(
        error instanceof Error ? error.message : 'Failed to deactivate decision'
      );
    }
  }, [draft, decisionId, setDraftMetadata]);

  // Handle deactivate modal close
  const handleDeactivateCancel = useCallback(() => {
    setShowDeactivateModal(false);
  }, []);

  /**
   * Handle clone button click
   * Shows the clone modal
   */
  const handleClone = useCallback(() => {
    if (!draft) return;
    setShowCloneModal(true);
  }, [draft]);

  /**
   * Handle clone confirmation
   * Called when user confirms clone in modal
   */
  const handleCloneConfirm = useCallback(async (options: { name?: string; description?: string }) => {
    if (!draft) return;

    try {
      setIsCloning(true);

      // Call clone API
      const clonedDecision = await decisionApiClient.cloneDecision(decisionId, options);

      setIsCloning(false);
      setShowCloneModal(false);

      // Show success message
      setSuccessMessage(`Decision cloned successfully as "${clonedDecision.name}"`);

      // Navigate to the new cloned decision
      // Note: In a real app, you'd use router.push or similar
      window.location.href = `/decisions/${clonedDecision.id}`;
    } catch (error) {
      setIsCloning(false);
      setSaveError(
        error instanceof Error 
          ? error.message 
          : 'Failed to clone decision'
      );
    }
  }, [draft, decisionId]);

  // Handle clone modal close
  const handleCloneCancel = useCallback(() => {
    setShowCloneModal(false);
  }, []);

  /**
   * Handle edit name button click
   * Opens the edit name modal (legacy - kept for backward compatibility)
   */
  const handleOpenEditNameModal = useCallback(() => {
    setShowEditNameModal(true);
  }, []);

  /**
   * Handle inline title save
   * Saves the decision name directly without modal
   * Uses editDecisionName API endpoint dedicated for name updates
   */
  const handleInlineTitleSave = useCallback(
    async (newName: string) => {
      if (!draft) return;

      setIsEditingName(true);
      try {
        // Use dedicated edit-name endpoint which supports name-only updates
        const result = await decisionApiClient.editDecisionName(
          draft.decisionId, 
          newName,
          userId
        );
        
        // Update the draft with new name
        setDraftMetadata({
          name: result.name,
          description: draft.metadata.description,
          status: draft.metadata.status,
        });

        setSuccessMessage('Name updated');
        setTimeout(() => {
          setSuccessMessage(null);
        }, 2000);
      } catch (error) {
        console.error('Failed to edit name:', error);
        // Re-throw for the inline edit component to handle
        throw error;
      } finally {
        setIsEditingName(false);
      }
    },
    [draft, userId, setDraftMetadata]
  );

  /**
   * Handle edit name confirmation (legacy modal)
   */
  const handleEditNameConfirm = useCallback(
    async (newName: string) => {
      if (!draft) return;

      setIsEditingName(true);
      try {
        const result = await decisionApiClient.editDecisionName(draft.decisionId, newName);
        
        // Update the draft with new name
        setDraftMetadata({
          name: result.name,
          description: draft.metadata.description,
          status: draft.metadata.status,
        });

        setSuccessMessage('Decision name updated successfully');
        setShowEditNameModal(false);
        
        // Invalidate list cache by refreshing
        setTimeout(() => {
          setSuccessMessage(null);
        }, 3000);
      } catch (error) {
        console.error('Failed to edit name:', error);
        setSaveError(error instanceof Error ? error.message : 'Failed to edit decision name');
      } finally {
        setIsEditingName(false);
      }
    },
    [draft, setDraftMetadata]
  );

  /**
   * Handle edit name modal close
   */
  const handleEditNameCancel = useCallback(() => {
    setShowEditNameModal(false);
  }, []);

  /**
   * Handle history button click
   * Opens the audit history panel
   */
  const handleOpenHistory = useCallback(() => {
    setShowHistoryPanel(true);
  }, []);

  /**
   * Handle history panel close
   */
  const handleCloseHistory = useCallback(() => {
    setShowHistoryPanel(false);
  }, []);

  /**
   * Handle test button click
   * Opens the test execution modal
   */
  const handleOpenTestModal = useCallback(() => {
    setShowTestModal(true);
    setTestResult(null);
    setTestError(null);
  }, []);

  /**
   * Handle test modal close
   */
  const handleCloseTestModal = useCallback(() => {
    setShowTestModal(false);
  }, []);

  /**
   * Handle test execution
   * Executes the current draft definition with provided input
   */
  const handleTestExecute = useCallback(async (input: Record<string, unknown>, includeTrace: boolean) => {
    if (!draft) return;

    try {
      setIsTesting(true);
      setTestError(null);
      setTestResult(null);

      const result = await decisionApiClient.testDecision(
        draft.definition,
        input,
        includeTrace
      );

      setTestResult(result);

      // Show success message if valid
      if (result.valid) {
        setSuccessMessage('Test executed successfully!');
        setTimeout(() => setSuccessMessage(null), 2000);
      }
    } catch (error) {
      setTestError(
        error instanceof Error ? error.message : 'Test execution failed'
      );
    } finally {
      setIsTesting(false);
    }
  }, [draft]);

  // Loading state
  if (isLoadingDecision) {
    return (
      <div className="bg-white rounded-lg p-8 text-center">
        <div className="inline-flex items-center gap-2 text-gray-600">
          <div className="animate-spin">⟳</div>
          <span>Loading decision...</span>
        </div>
      </div>
    );
  }

  // Load error state
  if (loadError) {
    return (
      <div className="bg-white rounded-lg p-8 border border-red-200">
        <div className="text-red-600 font-semibold mb-2">Failed to Load Decision</div>
        <p className="text-red-500 text-sm">{loadError}</p>
      </div>
    );
  }

  // No draft state
  if (!draft) {
    return (
      <div className="bg-white rounded-lg p-8 border border-yellow-200">
        <div className="text-yellow-600 font-semibold">No decision loaded</div>
      </div>
    );
  }

  return (
    <div className="w-full h-full flex flex-col flex-1 min-h-0">
      {/* 
        Editor Panel: Flex item that takes remaining space
        flex-1: Takes all available space
        min-h-0: Allows proper flex shrinking for children
      */}
      <div className="flex-1 min-h-0 flex flex-col">
        <DecisionEditorPanel
          decisionId={decisionId}
          definition={draft.definition}
          isDirty={isDirty}
          validationErrors={validation.errors}
          validationWarnings={validation.warnings}
          isValidating={validation.isValidating}
          isSaving={isSaving}
          isPublishing={publishState.isPublishing}
          isTesting={isTesting}
          isDeactivating={isDeactivating}
          canDeactivate={draft.metadata.status === 'published'}
          isCloning={isCloning}
          canClone={true}
          isEditingName={isEditingName}
          disabled={readOnly}
          onChange={handleEditorChange}
          onValidate={handleManualValidate}
          onSave={handleManualSave}
          onPublish={handlePublish}
          onTest={handleOpenTestModal}
          onDiscard={handleDiscardChanges}
          onDeactivate={handleDeactivate}
          onClone={handleClone}
          onEditName={handleOpenEditNameModal}
          onHistory={handleOpenHistory}
          saveError={saveError}
          isAutoSaveEnabled={isAutoSaveEnabled}
          lastSavedAt={timeSinceLastSave}
          onToggleAutoSave={toggleAutoSave}
          factDictionary={factDictionary}
          // Inline editable title
          decisionName={draft.metadata.name}
          decisionStatus={draft.metadata.status}
          onTitleSave={handleInlineTitleSave}
        />
      </div>

      {/* 
        Modals & Toasts: Portal rendered outside flex chain
        These use fixed positioning and don't affect layout
      */}
      {/* Publish Confirmation Modal */}
      <PublishConfirmModal
        isOpen={showPublishModal}
        decision={draft}
        onConfirm={handlePublishConfirm}
        onCancel={handlePublishCancel}
        isLoading={publishState.isPublishing}
      />

      {/* Publish Error Modal */}
      {publishValidationErrors && publishValidationErrors.length > 0 && (
        <ErrorModal
          isOpen={true}
          title="Publish Failed"
          message={publishValidationErrors[0]?.message || 'Failed to publish decision'}
          error={new Error(publishValidationErrors[0]?.message || 'Publish failed')}
          onDismiss={handlePublishCancel}
          onRetry={handlePublishConfirm}
          isRetrying={publishState.isPublishing}
        />
      )}

      {/* Success Toast */}
      <SuccessToast
        isVisible={!!successMessage}
        message={successMessage || ''}
        duration={3000}
        onDismiss={() => setSuccessMessage(null)}
      />

      {/* Test Execution Modal */}
      <TestExecutionModal
        isOpen={showTestModal}
        isExecuting={isTesting}
        result={testResult}
        error={testError}
        onExecute={handleTestExecute}
        onClose={handleCloseTestModal}
      />

      {/* Deactivate Confirmation Modal */}
      <DeactivateConfirmModal
        isOpen={showDeactivateModal}
        decision={draft}
        isLoading={isDeactivating}
        onConfirm={handleDeactivateConfirm}
        onCancel={handleDeactivateCancel}
      />

      {/* Clone Decision Modal */}
      <CloneDecisionModal
        isOpen={showCloneModal}
        decision={draft}
        isLoading={isCloning}
        onConfirm={handleCloneConfirm}
        onCancel={handleCloneCancel}
      />

      {/* Edit Name Modal */}
      <EditNameModal
        isOpen={showEditNameModal}
        decision={draft}
        isLoading={isEditingName}
        onConfirm={handleEditNameConfirm}
        onCancel={handleEditNameCancel}
      />

      {/* Audit History Panel */}
      <AuditHistoryPanel
        isOpen={showHistoryPanel}
        decisionId={decisionId}
        decisionName={draft?.metadata?.name}
        onClose={handleCloseHistory}
        onFetchHistory={decisionApiClient.getDecisionHistory}
      />
    </div>
  );
};
