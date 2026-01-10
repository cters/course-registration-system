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
import {
  enrichValidationWithStructuralCheck,
  isGraphReadyForPublish,
  validateGraphStructure,
} from '@/lib/utils/decisionGraphValidation';
import { DecisionEditorPanel } from './DecisionEditorPanel';
// import {DecisionEditorPanelDebug as DecisionEditorPanel} from './DecisionEditorPanel.debug';
import { PublishConfirmModal } from '@/components/modals/PublishConfirmModal';
import { ErrorModal } from '@/components/modals/ErrorModal';
import { SuccessToast } from '@/components/modals/SuccessToast';
import type {
  DecisionGraphType,
  ValidationError,
  ValidationResult,
} from '@/lib/types/jdm-editor.interface';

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
        });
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
   */
  const handleSaveDraft = useCallback(async () => {
    if (!draft) return;

    try {
      setIsSaving(true);
      setSaveError(null);

      // Validate before saving
      if (validation.errors.length > 0) {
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
      });

      // Show success
      setSuccessMessage('Decision saved successfully!');
      setTimeout(() => setSuccessMessage(null), 3000);
    } catch (error) {
      setSaveError(
        error instanceof Error ? error.message : 'Failed to save decision'
      );
    } finally {
      setIsSaving(false);
    }
  }, [draft, validation, decisionId, userId, initializeDraft]);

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
          definition={draft.definition}
          isDirty={isDirty}
          validationErrors={validation.errors}
          validationWarnings={validation.warnings}
          isValidating={validation.isValidating}
          isSaving={isSaving}
          isPublishing={publishState.isPublishing}
          disabled={readOnly}
          onChange={handleEditorChange}
          onValidate={handleManualValidate}
          onSave={handleSaveDraft}
          onPublish={handlePublish}
          onDiscard={handleDiscardChanges}
          saveError={saveError}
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
    </div>
  );
};
