/**
 * Decision Editor Panel
 * 
 * Layout component combining:
 * - Fact Dictionary sidebar (left, collapsible)
 * - Editor toolbar with action buttons
 * - JDM Editor wrapper
 * - Validation sidebar (right, collapsible)
 */

'use client';

import React, { useState, useCallback } from 'react';
import JdmEditorWrapper from '@/components/editor/JdmEditorWrapper';
import { ValidationSidebar } from '@/components/editor/ValidationSidebar';
import { EditorToolbar } from '@/components/editor/EditorToolbar';
import { FactSidebar } from '@/components/facts/FactSidebar';
import { ChatPanel } from '@/components/chat/ChatPanel';
import type {
  DecisionGraphType,
  ValidationError,
  DecisionEditorPanelProps,
} from '@/lib/types/jdm-editor.interface';
import type { FactDictionary } from '@/lib/types/fact-dictionary.types';

interface DecisionEditorPanelOwnProps extends Omit<DecisionEditorPanelProps, 'onSave' | 'onPublish'> {
  decisionId: string;
  isDirty: boolean;
  saveError?: string | null;
  isTesting?: boolean;
  factDictionary?: FactDictionary | null; // Optional fact dictionary from API schemas
  // Auto-save props
  isAutoSaveEnabled?: boolean;
  lastSavedAt?: string | null;
  onToggleAutoSave?: () => void;
  // Deactivate props
  isDeactivating?: boolean;
  canDeactivate?: boolean;
  // Clone props
  isCloning?: boolean;
  canClone?: boolean;
  // Edit name props (legacy modal - deprecated)
  isEditingName?: boolean;
  onEditName?: () => void;
  // Inline editable title props
  decisionName?: string;
  decisionStatus?: 'draft' | 'published' | 'archived';
  onTitleSave?: (newName: string) => Promise<void>;
  // Callbacks
  onValidate: () => Promise<void>;
  onSave: () => Promise<void>;
  onPublish: () => void;
  onTest?: () => void;
  onDiscard?: () => void;
  onDeactivate?: () => void;
  onClone?: () => void;
  onHistory?: () => void;
}

export const DecisionEditorPanel: React.FC<DecisionEditorPanelOwnProps> = ({
  decisionId,
  definition,
  isDirty,
  validationErrors = [],
  validationWarnings = [],
  isValidating = false,
  isSaving = false,
  isPublishing = false,
  isTesting = false,
  isDeactivating = false,
  canDeactivate = false,
  isCloning = false,
  canClone = true,
  isEditingName = false,
  disabled = false,
  saveError,
  isAutoSaveEnabled,
  lastSavedAt,
  onToggleAutoSave,
  factDictionary,
  // Inline title props
  decisionName,
  decisionStatus = 'draft',
  onTitleSave,
  // Callbacks
  onChange,
  onValidate,
  onSave,
  onPublish,
  onTest,
  onDiscard,
  onDeactivate,
  onClone,
  onEditName,
  onHistory,
}) => {
  // Sidebar visibility state
  const [isFactSidebarVisible, setIsFactSidebarVisible] = useState(true);
  const [isValidationSidebarVisible, setIsValidationSidebarVisible] = useState(true);

  // Sidebar toggle handlers
  const handleToggleFactSidebar = useCallback(() => {
    setIsFactSidebarVisible(prev => !prev);
  }, []);

  const handleToggleValidationSidebar = useCallback(() => {
    setIsValidationSidebarVisible(prev => !prev);
  }, []);

  // Track last copied variable path (for potential future use)
  const [lastCopiedPath, setLastCopiedPath] = useState<string | null>(null);
  const handleVariableCopied = useCallback((path: string) => {
    setLastCopiedPath(path);
  }, []);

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
          isTesting={isTesting}
          isDeactivating={isDeactivating}
          isCloning={isCloning}
          isEditingName={isEditingName}
          canValidate={!disabled}
          canSave={isDirty && !disabled && !hasErrors}
          canPublish={!isDirty && !hasErrors && !disabled}
          canTest={!disabled}
          canDeactivate={canDeactivate}
          canClone={canClone && !disabled}
          publishDisabledReason={publishDisabledReason}
          saveError={saveError}
          isAutoSaveEnabled={isAutoSaveEnabled}
          lastSavedAt={lastSavedAt}
          onToggleAutoSave={onToggleAutoSave}
          // Inline editable title
          decisionName={decisionName}
          decisionStatus={decisionStatus}
          onTitleSave={onTitleSave}
          // Sidebar toggles
          isFactSidebarVisible={isFactSidebarVisible}
          isValidationSidebarVisible={isValidationSidebarVisible}
          onToggleFactSidebar={handleToggleFactSidebar}
          onToggleValidationSidebar={handleToggleValidationSidebar}
          // Callbacks
          onValidate={onValidate}
          onSave={onSave}
          onPublish={onPublish}
          onTest={onTest}
          onDiscard={onDiscard}
          onDeactivate={onDeactivate}
          onClone={onClone}
          onEditName={onEditName}
          onHistory={onHistory}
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
          Fact Dictionary sidebar (left):
          w-72: Fixed width (288px ~ 25% of typical editor width)
          overflow-auto: Scrolls if content exceeds height
          flex-shrink-0: Doesn't shrink below its width
          Collapsible via isFactSidebarVisible state
        */}
        {isFactSidebarVisible && factDictionary && (
          <div className="w-72 overflow-hidden bg-white border-r border-gray-200 flex-shrink-0 transition-all duration-200">
            <FactSidebar
              dictionary={factDictionary}
              onVariableCopied={handleVariableCopied}
              className="h-full"
            />
          </div>
        )}

        {/* 
          Editor container: 
          flex-1: Takes most of the space
          min-h-0: Allows children (DecisionGraph) to properly flex
          overflow-hidden: Prevents horizontal scroll
        */}
        <div className="flex-1 min-h-0 overflow-hidden">
          <JdmEditorWrapper
            value={definition}
            onChange={onChange}
            disabled={disabled || isSaving || isPublishing}
          />
        </div>

        {/* 
          Validation sidebar (right):
          w-80: Fixed width
          overflow-auto: Scrolls if content exceeds height
          flex-shrink-0: Doesn't shrink below its width
          Collapsible via isValidationSidebarVisible state
        */}
        {isValidationSidebarVisible && (
          <div className="w-80 overflow-auto bg-gray-50 border-l border-gray-200 flex-shrink-0 transition-all duration-200">
            <ValidationSidebar
              errors={validationErrors}
              warnings={validationWarnings}
              isValidating={isValidating}
              isDirty={isDirty}
            />
          </div>
        )}

        {/* AI Chat Panel (right, collapsible via Zustand) */}
        <ChatPanel decisionId={decisionId} />
      </div>
    </div>
  );
};
