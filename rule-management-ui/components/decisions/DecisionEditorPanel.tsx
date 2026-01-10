/**
 * Decision Editor Panel
 * 
 * Layout component combining:
 * - Editor toolbar with action buttons
 * - JDM Editor wrapper
 * - Validation sidebar with error/warning display
 */

'use client';

import React from 'react';
import JdmEditorWrapper from '@/components/editor/JdmEditorWrapper';
import { ValidationSidebar } from '@/components/editor/ValidationSidebar';
import { EditorToolbar } from '@/components/editor/EditorToolbar';
import type {
  DecisionGraphType,
  ValidationError,
  DecisionEditorPanelProps,
} from '@/lib/types/jdm-editor.interface';

interface DecisionEditorPanelOwnProps extends Omit<DecisionEditorPanelProps, 'onSave' | 'onPublish'> {
  isDirty: boolean;
  saveError?: string | null;
  onValidate: () => Promise<void>;
  onSave: () => Promise<void>;
  onPublish: () => void;
  onDiscard?: () => void;
}

export const DecisionEditorPanel: React.FC<DecisionEditorPanelOwnProps> = ({
  definition,
  isDirty,
  validationErrors = [],
  validationWarnings = [],
  isValidating = false,
  isSaving = false,
  isPublishing = false,
  disabled = false,
  saveError,
  onChange,
  onValidate,
  onSave,
  onPublish,
  onDiscard,
}) => {
  const hasErrors = validationErrors.length > 0;
  
  // Determine publish button disable reason
  let publishDisabledReason = 'Publish decision to production';
  if (disabled) {
    publishDisabledReason = 'Cannot publish in read-only mode';
  } else if (isDirty) {
    publishDisabledReason = 'Save changes before publishing';
  } else if (hasErrors) {
    // Show specific error reason if available
    const firstError = validationErrors[0];
    if (firstError?.code === 'EMPTY_GRAPH') {
      publishDisabledReason = 
        'Decision has no decision flow.\n' +
        'Add at least one Request → Response path to publish.';
    } else if (firstError?.code === 'MISSING_REQUEST') {
      publishDisabledReason = 'Add a Request component to start the flow.';
    } else if (firstError?.code === 'MISSING_RESPONSE') {
      publishDisabledReason = 'Add a Response component to end the flow.';
    } else if (firstError?.code === 'NO_EXECUTABLE_PATH') {
      publishDisabledReason = 'Connect Request to Response with edges.';
    } else {
      publishDisabledReason = 'Fix validation errors before publishing';
    }
  }

  return (
    <div className="w-full h-full flex flex-col flex-1 min-h-0 bg-white rounded-lg shadow-sm border border-gray-200 overflow-hidden">
      {/* 
        Toolbar: Fixed height, doesn't participate in flex
        flex-shrink-0: Prevents compression even with min-h-0 on parent
      */}
      <div className="flex-shrink-0">
        <EditorToolbar
          isDirty={isDirty}
          isSaving={isSaving}
          isPublishing={isPublishing}
          canValidate={!disabled}
          canSave={isDirty && !disabled && !hasErrors}
          canPublish={!isDirty && !hasErrors && !disabled}
          publishDisabledReason={publishDisabledReason}
          saveError={saveError}
          onValidate={onValidate}
          onSave={onSave}
          onPublish={onPublish}
          onDiscard={onDiscard}
        />
      </div>

      {/* 
        Main content area: Takes remaining space after toolbar
        flex-1: Grows to fill available space
        min-h-0: Critical! Allows flex children to shrink below content height
        overflow-hidden: Prevents content from spilling
      */}
      <div className="flex flex-1 min-h-0 overflow-hidden">
        {/* 
          Editor container: 
          flex-1: Takes most of the space
          min-h-0: Allows children (DecisionGraph) to properly flex
          overflow-hidden: Prevents horizontal scroll
        */}
        <div className="w-full flex-1 min-h-0 overflow-hidden border-r border-gray-200">
          <JdmEditorWrapper
            value={definition}
            onChange={onChange}
            disabled={disabled || isSaving || isPublishing}
          />
        </div>

        {/* 
          Validation sidebar:
          w-80: Fixed width
          overflow-auto: Scrolls if content exceeds height
          flex-shrink-0: Doesn't shrink below its width
        */}
        <div className="w-80 overflow-auto bg-gray-50 border-l border-gray-200 flex-shrink-0">
          <ValidationSidebar
            errors={validationErrors}
            warnings={validationWarnings}
            isValidating={isValidating}
            isDirty={isDirty}
          />
        </div>
      </div>
    </div>
  );
};
