/**
 * Decision Editor Container - Decision Service Integration
 * 
 * This is a practical example of how to integrate the DecisionEditorContainer
 * with your Decision Service API (POST /validate, PUT /{name}, POST /decisions).
 * 
 * This file shows the COMPLETE implementation with all API calls.
 */

'use client';

import React, { useCallback, useEffect, useRef, useState } from 'react';
import { useRouter } from 'next/navigation';
import type { DecisionGraphType } from '@/lib/types/jdm-editor.interface';
import { decisionApiClient } from '@/lib/api/decisionApiClient';
import { validationApiClient } from '@/lib/api/validationApiClient';
import { useDecisionStore } from '@/lib/store/decisionStore';
import { debounce } from '@/lib/utils/debounce';
import { cleanOrphanedEdges } from '@/lib/utils/decisionGraphUtils';

import { DecisionEditorPanel } from '@/components/decisions/DecisionEditorPanel';
import { PublishConfirmModal } from '@/components/modals/PublishConfirmModal';
import { ErrorModal } from '@/components/modals/ErrorModal';
import { SuccessToast } from '@/components/modals/SuccessToast';

interface DecisionEditorContainerProps {
  decisionId: string;
  readOnly?: boolean;
  userId?: string;
}

export function DecisionEditorContainer({ decisionId, readOnly = false, userId = 'system' }: DecisionEditorContainerProps) {
  const router = useRouter();

  // ─────────────────────────────────────────────────────────────────────────
  // Store Subscriptions
  // ─────────────────────────────────────────────────────────────────────────

  const draft = useDecisionStore((state: any) => state.draft);
  const isDirty = useDecisionStore((state: any) => state.isDirty);
  const originalDefinition = useDecisionStore((state: any) => state.originalDefinition);
  const validation = useDecisionStore((state: any) => state.validation);
  const publishState = useDecisionStore((state: any) => state.publishState);
  const saveState = useDecisionStore((state: any) => state.saveState);

  const initializeDraft = useDecisionStore((state: any) => state.initializeDraft);
  const setDraftDefinition = useDecisionStore((state: any) => state.setDraftDefinition);
  const setDraftMetadata = useDecisionStore((state: any) => state.setDraftMetadata);
  const resetDraft = useDecisionStore((state: any) => state.resetDraft);
  const startValidation = useDecisionStore((state: any) => state.startValidation);
  const setValidationErrors = useDecisionStore((state: any) => state.setValidationErrors);
  const setValidationWarnings = useDecisionStore((state: any) => state.setValidationWarnings);
  const endValidation = useDecisionStore((state: any) => state.endValidation);
  const startPublish = useDecisionStore((state: any) => state.startPublish);
  const setPublishError = useDecisionStore((state: any) => state.setPublishError);
  const endPublish = useDecisionStore((state: any) => state.endPublish);
  const startSave = useDecisionStore((state: any) => state.startSave);
  const setSaveError = useDecisionStore((state: any) => state.setSaveError);
  const endSave = useDecisionStore((state: any) => state.endSave);

  // ─────────────────────────────────────────────────────────────────────────
  // Local State
  // ─────────────────────────────────────────────────────────────────────────

  const [isLoading, setIsLoading] = useState(!!decisionId); // Only loading if editing existing decision
  const [loadError, setLoadError] = useState<string | null>(null);
  const [showPublishModal, setShowPublishModal] = useState(false);
  const [showErrorModal, setShowErrorModal] = useState(false);
  const [errorModalMessage, setErrorModalMessage] = useState('');
  const [showSuccessToast, setShowSuccessToast] = useState(false);

  const validateDebounced = useRef<ReturnType<typeof debounce>>(undefined);

  // ─────────────────────────────────────────────────────────────────────────
  // Effect: Load decision on mount
  // ─────────────────────────────────────────────────────────────────────────

  useEffect(() => {
    const loadDecision = async () => {
      try {
        setIsLoading(true);
        setLoadError(null);
        const decision = await decisionApiClient.getDecision(decisionId);
        initializeDraft({
          decisionId: decision.id,
          metadata: {
            name: decision.name,
            description: decision.description,
            status: decision.status as 'draft' | 'published' | 'archived' | undefined,
          },
          definition: decision.definition,
        });
      } catch (error) {
        const message =
          error instanceof Error ? error.message : 'Failed to load decision';
        setLoadError(message);
      } finally {
        setIsLoading(false);
      }
    };

    loadDecision();
  }, [decisionId, initializeDraft]);

  // ─────────────────────────────────────────────────────────────────────────
  // Effect: Setup debounced validation
  // ─────────────────────────────────────────────────────────────────────────

  useEffect(() => {
    validateDebounced.current = debounce(async () => {
      if (!draft?.definition) return;

      startValidation();

      try {
        // API Call: POST /api/decisions/validate
        const result = await validationApiClient.validateDecision({
          definition: draft.definition,
          metadata: draft.metadata,
        });

        // Transform API response to ValidationError format
        setValidationErrors(result.errors);
        setValidationWarnings(result.warnings);
      } catch (error) {
        // If validation API fails, show error
        const message =
          error instanceof Error ? error.message : 'Validation failed';
        setValidationErrors([
          {
            field: 'definition',
            message,
            code: 'VALIDATION_ERROR',
          },
        ]);
      } finally {
        endValidation();
      }
    }, 1000); // 1 second debounce

    return () => {
      validateDebounced.current?.cancel?.();
    };
  }, [draft, startValidation, setValidationErrors, setValidationWarnings, endValidation]);

  // ─────────────────────────────────────────────────────────────────────────
  // Handler: Editor definition change
  // ─────────────────────────────────────────────────────────────────────────

  const handleEditorChange = useCallback(
    (newDefinition: DecisionGraphType) => {
      // Ensure proper structure for delete operations
      // When a node is deleted, we need to:
      // 1. Remove the node from nodes array ✓ (JDM Editor handles this)
      // 2. Remove orphaned edges (edges pointing to/from deleted nodes)
      
      const cleanedDefinition = cleanOrphanedEdges(newDefinition);
      
      // Debug: Log edge cleanup if deletion detected
      if (typeof window !== 'undefined' && process.env.NODE_ENV === 'development') {
        const edgesRemoved = 
          (newDefinition.edges?.length ?? 0) - (cleanedDefinition.edges?.length ?? 0);
        if (edgesRemoved > 0) {
          console.debug('[DecisionEditorContainer] Cleaned orphaned edges after delete', {
            edgesRemoved,
            edgesRemaining: cleanedDefinition.edges?.length ?? 0,
          });
        }
      }
      
      // Update store with cleaned definition
      setDraftDefinition(cleanedDefinition);

      // Trigger debounced validation
      validateDebounced.current?.();
    },
    [setDraftDefinition]
  );

  // ─────────────────────────────────────────────────────────────────────────
  // Handler: Manual validation
  // ─────────────────────────────────────────────────────────────────────────

  const handleValidate = useCallback(async () => {
    if (!draft?.definition) return;

    startValidation();

    try {
      // API Call: POST /api/decisions/validate (immediate, no debounce)
      const result = await validationApiClient.validateDecision({
        definition: draft.definition,
        metadata: draft.metadata,
      });

      setValidationErrors(result.errors);
      setValidationWarnings(result.warnings);
    } catch (error) {
      const message =
        error instanceof Error ? error.message : 'Validation failed';
      setValidationErrors([
        {
          field: 'definition',
          message,
          code: 'VALIDATION_ERROR',
        },
      ]);
    } finally {
      endValidation();
    }
  }, [draft, startValidation, setValidationErrors, setValidationWarnings, endValidation]);

  // ─────────────────────────────────────────────────────────────────────────
  // Handler: Save draft
  // ─────────────────────────────────────────────────────────────────────────

  const handleSaveDraft = useCallback(async () => {
    if (!draft) return;

    // Validate before saving
    if (validation.errors.length > 0) {
      setSaveError('Cannot save decision with validation errors');
      setErrorModalMessage('Fix validation errors before saving');
      setShowErrorModal(true);
      return;
    }

    startSave();

    try {
      // API Call: PUT /api/decisions/{id} (update)
      const result = await decisionApiClient.updateDecision(decisionId, {
        metadata: draft.metadata,
        definition: draft.definition,
      }, userId);

      // Update store with saved decision (this resets isDirty)
      initializeDraft({
        decisionId: result.id,
        metadata: {
          name: result.name,
          description: result.description,
          status: (result.status || 'draft') as 'draft' | 'published' | 'archived',
        },
        definition: result.definition,
      });

      // Show success message
      setShowSuccessToast(true);

      // Auto-hide toast after 3 seconds
      setTimeout(() => {
        setShowSuccessToast(false);
      }, 3000);
    } catch (error) {
      const message =
        error instanceof Error ? error.message : 'Failed to save decision';
      setSaveError(message);
      setErrorModalMessage(message);
      setShowErrorModal(true);
    } finally {
      endSave();
    }
  }, [draft, validation, decisionId, startSave, setSaveError, endSave, initializeDraft]);

  // ─────────────────────────────────────────────────────────────────────────
  // Handler: Discard changes
  // ─────────────────────────────────────────────────────────────────────────

  const handleDiscardChanges = useCallback(() => {
    const confirmed = confirm('Are you sure you want to discard all changes?');
    if (confirmed && draft && originalDefinition) {
      setDraftDefinition(originalDefinition);
    }
  }, [draft, originalDefinition, setDraftDefinition]);

  // ─────────────────────────────────────────────────────────────────────────
  // Handler: Publish flow (with confirmation)
  // ─────────────────────────────────────────────────────────────────────────

  const handlePublish = useCallback(() => {
    if (isDirty) {
      setSaveError('Please save changes before publishing');
      setErrorModalMessage('Save your changes before publishing');
      setShowErrorModal(true);
      return;
    }

    if (validation.errors.length > 0) {
      setSaveError('Cannot publish decision with validation errors');
      setErrorModalMessage('Fix validation errors before publishing');
      setShowErrorModal(true);
      return;
    }

    // Show confirmation modal
    setShowPublishModal(true);
  }, [isDirty, validation.errors.length, setSaveError]);

  // ─────────────────────────────────────────────────────────────────────────
  // Handler: Confirm publish (from modal)
  // ─────────────────────────────────────────────────────────────────────────

  const handlePublishConfirm = useCallback(async () => {
    if (!draft) return;

    startPublish();
    setShowPublishModal(false);

    try {
      // Final validation before publishing
      const validationResult = await validationApiClient.validateDecision({
        definition: draft.definition,
        metadata: draft.metadata,
        context: 'publish',
      });

      if (validationResult.errors.length > 0) {
        throw new Error(`Cannot publish: ${validationResult.errors[0].message}`);
      }

      // API Call: POST /api/decisions/{id}/publish
      await decisionApiClient.publishDecision(decisionId, {
        metadata: draft.metadata,
        definition: draft.definition,
      });

      // Success
      setShowSuccessToast(true);

      // Auto-hide toast and navigate back after 2 seconds
      setTimeout(() => {
        setShowSuccessToast(false);
        router.push('/decisions');
      }, 2000);
    } catch (error) {
      const message =
        error instanceof Error ? error.message : 'Failed to publish decision';
      setPublishError(message);
      setErrorModalMessage(message);
      setShowErrorModal(true);
    } finally {
      endPublish();
    }
  }, [draft, decisionId, startPublish, setPublishError, endPublish, router]);

  // ─────────────────────────────────────────────────────────────────────────
  // Render: Loading state
  // ─────────────────────────────────────────────────────────────────────────

  if (isLoading) {
    return (
      <div className="flex items-center justify-center h-96">
        <div className="text-center">
          <div className="text-4xl mb-4">⟳</div>
          <p className="text-gray-600 font-medium">Loading decision...</p>
        </div>
      </div>
    );
  }

  // ─────────────────────────────────────────────────────────────────────────
  // Render: Load error state
  // ─────────────────────────────────────────────────────────────────────────

  if (loadError) {
    return (
      <div className="flex items-center justify-center h-96">
        <div className="text-center max-w-md">
          <div className="text-4xl mb-4">✕</div>
          <h2 className="text-lg font-bold text-gray-900 mb-2">Failed to load decision</h2>
          <p className="text-gray-600 mb-4">{loadError}</p>
          <button
            onClick={() => router.push('/')}
            className="px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700"
          >
            Back to Decisions
          </button>
        </div>
      </div>
    );
  }

  // ─────────────────────────────────────────────────────────────────────────
  // Render: Main editor
  // ─────────────────────────────────────────────────────────────────────────

  return (
    <div className="space-y-4">
      {/* Editor Panel */}
      <DecisionEditorPanel
        definition={draft?.definition}
        isDirty={isDirty}
        validationErrors={validation.errors}
        validationWarnings={validation.warnings}
        isValidating={validation.isValidating}
        isSaving={saveState.isSaving}
        isPublishing={publishState.isPublishing}
        disabled={isLoading || saveState.isSaving || publishState.isPublishing || readOnly}
        saveError={saveState.error}
        onChange={handleEditorChange}
        onValidate={handleValidate}
        onSave={handleSaveDraft}
        onPublish={handlePublish}
        onDiscard={handleDiscardChanges}
      />

      {/* Publish Confirmation Modal */}
      <PublishConfirmModal
        isOpen={showPublishModal}
        decision={
          draft
            ? {
                decisionId: draft.decisionId,
                metadata: draft.metadata,
                definition: draft.definition,
              }
            : null
        }
        onConfirm={handlePublishConfirm}
        onCancel={() => setShowPublishModal(false)}
      />

      {/* Error Modal */}
      <ErrorModal
        isOpen={showErrorModal}
        title="Error"
        message={errorModalMessage}
        error={new Error(errorModalMessage)}
        onDismiss={() => {
          setShowErrorModal(false);
        }}
        onRetry={() => {
          setShowErrorModal(false);
          handleSaveDraft();
        }}
        isRetrying={saveState.isSaving || publishState.isPublishing}
      />

      {/* Success Toast */}
      <SuccessToast
        isVisible={showSuccessToast}
        message="Decision saved successfully!"
        duration={3000}
        onDismiss={() => {
          setShowSuccessToast(false);
        }}
      />
    </div>
  );
}

export default DecisionEditorContainer;
