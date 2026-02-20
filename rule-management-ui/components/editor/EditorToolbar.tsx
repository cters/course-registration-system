/**
 * Editor Toolbar
 * 
 * Action buttons for validation, save, test, discard, and publish
 * Includes keyboard shortcuts for power users
 * Shows auto-save status indicator
 * 
 * Now includes inline editable title for direct manipulation UX
 */

'use client';

import React, { useEffect } from 'react';
import { InlineEditableTitle } from '@/components/decisions/InlineEditableTitle';
import { ChatToggleButton } from '@/components/chat/ChatToggleButton';

interface EditorToolbarProps {
  isDirty: boolean;
  isSaving: boolean;
  isPublishing: boolean;
  isDeactivating?: boolean;
  isCloning?: boolean;
  isEditingName?: boolean;
  isTesting?: boolean;
  canValidate: boolean;
  canSave: boolean;
  canPublish: boolean;
  canDeactivate?: boolean;
  canClone?: boolean;
  canTest?: boolean;
  publishDisabledReason?: string;
  saveError?: string | null;
  // Auto-save props
  isAutoSaveEnabled?: boolean;
  lastSavedAt?: string | null;
  onToggleAutoSave?: () => void;
  // Inline editable title props
  decisionName?: string;
  decisionStatus?: 'draft' | 'published' | 'archived';
  onTitleSave?: (newName: string) => Promise<void>;
  // Sidebar toggle props
  isFactSidebarVisible?: boolean;
  isValidationSidebarVisible?: boolean;
  onToggleFactSidebar?: () => void;
  onToggleValidationSidebar?: () => void;
  // Callbacks
  onValidate: () => Promise<void>;
  onSave: () => Promise<void>;
  onPublish: () => void;
  onDeactivate?: () => void;
  onClone?: () => void;
  onEditName?: () => void;
  onHistory?: () => void;
  onTest?: () => void;
  onDiscard?: () => void;
}

// Spinner component for consistent loading states
const Spinner: React.FC<{ className?: string }> = ({ className = '' }) => (
  <span 
    className={`spinner ${className}`} 
    aria-hidden="true"
  />
);

export const EditorToolbar: React.FC<EditorToolbarProps> = ({
  isDirty,
  isSaving,
  isPublishing,
  isDeactivating = false,
  isCloning = false,
  isEditingName = false,
  isTesting = false,
  canValidate,
  canSave,
  canPublish,
  canDeactivate = false,
  canClone = true,
  canTest = true,
  publishDisabledReason = 'Publish rule to production',
  saveError,
  isAutoSaveEnabled = true,
  lastSavedAt,
  onToggleAutoSave,
  // Inline title props
  decisionName,
  decisionStatus = 'draft',
  onTitleSave,
  // Sidebar toggles
  isFactSidebarVisible = true,
  isValidationSidebarVisible = true,
  onToggleFactSidebar,
  onToggleValidationSidebar,
  // Callbacks
  onValidate,
  onSave,
  onPublish,
  onDeactivate,
  onClone,
  onEditName,
  onHistory,
  onTest,
  onDiscard,
}) => {
  // Keyboard shortcuts
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      // Ctrl/Cmd + S = Save
      if ((e.ctrlKey || e.metaKey) && e.key === 's') {
        e.preventDefault();
        if (canSave && !isSaving) {
          onSave();
        }
      }
      // Ctrl/Cmd + Shift + V = Validate
      if ((e.ctrlKey || e.metaKey) && e.shiftKey && e.key === 'V') {
        e.preventDefault();
        if (canValidate) {
          onValidate();
        }
      }
      // Ctrl/Cmd + Shift + P = Publish
      if ((e.ctrlKey || e.metaKey) && e.shiftKey && e.key === 'P') {
        e.preventDefault();
        if (canPublish && !isPublishing) {
          onPublish();
        }
      }
      // Ctrl/Cmd + Shift + T = Test
      if ((e.ctrlKey || e.metaKey) && e.shiftKey && e.key === 'T') {
        e.preventDefault();
        if (canTest && onTest && !isTesting) {
          onTest();
        }
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [canSave, canValidate, canPublish, canTest, isSaving, isPublishing, isTesting, onSave, onValidate, onPublish, onTest]);

  return (
    <div className="bg-white border-b border-gray-200 px-6 py-3">
      {/* Top row: Inline Editable Title */}
      {decisionName !== undefined && onTitleSave && (
        <div className="mb-3 pb-3 border-b border-gray-100">
          <InlineEditableTitle
            value={decisionName}
            onSave={onTitleSave}
            status={decisionStatus}
            showStatus={true}
            disabled={decisionStatus === 'archived'}
            size="md"
            placeholder="Enter decision name..."
          />
        </div>
      )}
      
      <div className="flex items-center justify-between gap-4">
        {/* Left: Action buttons */}
        <div className="flex items-center gap-2" role="toolbar" aria-label="Editor actions">
          {/* Validate Button - Secondary action */}
          <button
            onClick={onValidate}
            disabled={!canValidate}
            className={`
              inline-flex items-center gap-2 px-4 py-2 rounded-md text-sm font-medium
              transition-colors duration-150 focus-visible:ring-2 focus-visible:ring-offset-2
              ${
                canValidate
                  ? 'bg-gray-100 text-gray-700 hover:bg-gray-200 focus-visible:ring-gray-500'
                  : 'bg-gray-50 text-gray-400 cursor-not-allowed'
              }
            `}
            aria-label="Validate decision (Ctrl+Shift+V)"
            title="Validate (Ctrl+Shift+V)"
          >
            <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            <span>Validate</span>
          </button>

          {/* Test Button - Execute decision with test data */}
          {onTest && (
            <button
              onClick={onTest}
              disabled={!canTest || isTesting}
              className={`
                inline-flex items-center gap-2 px-4 py-2 rounded-md text-sm font-medium
                transition-colors duration-150 focus-visible:ring-2 focus-visible:ring-offset-2
                ${
                  canTest && !isTesting
                    ? 'bg-purple-100 text-purple-700 hover:bg-purple-200 focus-visible:ring-purple-500'
                    : 'bg-gray-50 text-gray-400 cursor-not-allowed'
                }
              `}
              aria-label={isTesting ? 'Testing...' : 'Test decision'}
              title="Test"
              aria-busy={isTesting}
            >
              {isTesting ? (
                <>
                  <Spinner className="w-4 h-4" />
                  <span>Testing...</span>
                </>
              ) : (
                <>
                  <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z" />
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                  <span>Test</span>
                </>
              )}
            </button>
          )}

          {/* Save Draft Button - Primary action when dirty */}
          <button
            onClick={onSave}
            disabled={!canSave || isSaving}
            className={`
              inline-flex items-center gap-2 px-4 py-2 rounded-md text-sm font-medium
              transition-colors duration-150 focus-visible:ring-2 focus-visible:ring-offset-2
              ${
                canSave && !isSaving
                  ? 'bg-blue-600 text-white hover:bg-blue-700 focus-visible:ring-blue-500 shadow-sm'
                  : 'bg-gray-100 text-gray-400 cursor-not-allowed'
              }
            `}
            aria-label={isSaving ? 'Saving...' : 'Save draft'}
            title="Save"
            aria-busy={isSaving}
          >
            {isSaving ? (
              <>
                <Spinner className="w-4 h-4" />
                <span>Saving...</span>
              </>
            ) : (
              <>
                <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M8 7H5a2 2 0 00-2 2v9a2 2 0 002 2h14a2 2 0 002-2V9a2 2 0 00-2-2h-3m-1 4l-3 3m0 0l-3-3m3 3V4" />
                </svg>
                <span>Save Draft</span>
              </>
            )}
          </button>

          {/* Publish Button - Secondary until ready */}
          <button
            onClick={onPublish}
            disabled={!canPublish || isPublishing}
            className={`
              inline-flex items-center gap-2 px-4 py-2 rounded-md text-sm font-medium
              transition-colors duration-150 focus-visible:ring-2 focus-visible:ring-offset-2
              ${
                canPublish && !isPublishing
                  ? 'bg-emerald-600 text-white hover:bg-emerald-700 focus-visible:ring-emerald-500 shadow-sm'
                  : 'bg-gray-100 text-gray-400 cursor-not-allowed'
              }
            `}
            aria-label={isPublishing ? 'Publishing...' : 'Publish decision (Ctrl+Shift+P)'}
            title={canPublish ? 'Publish (Ctrl+Shift+P)' : publishDisabledReason}
            aria-busy={isPublishing}
          >
            {isPublishing ? (
              <>
                <Spinner className="w-4 h-4" />
                <span>Publishing...</span>
              </>
            ) : (
              <>
                <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M7 16a4 4 0 01-.88-7.903A5 5 0 1115.9 6L16 6a5 5 0 011 9.9M15 13l-3-3m0 0l-3 3m3-3v12" />
                </svg>
                <span>Publish</span>
              </>
            )}
          </button>

          {/* Deactivate Button - Only visible when decision is active */}
          {onDeactivate && canDeactivate && (
            <button
              onClick={onDeactivate}
              disabled={isDeactivating}
              className={`
                inline-flex items-center gap-2 px-4 py-2 rounded-md text-sm font-medium
                transition-colors duration-150 focus-visible:ring-2 focus-visible:ring-offset-2
                ${
                  !isDeactivating
                    ? 'bg-amber-100 text-amber-700 hover:bg-amber-200 focus-visible:ring-amber-500'
                    : 'bg-gray-100 text-gray-400 cursor-not-allowed'
                }
              `}
              aria-label={isDeactivating ? 'Deactivating...' : 'Deactivate decision'}
              title="Deactivate (soft-disable this rule)"
              aria-busy={isDeactivating}
            >
              {isDeactivating ? (
                <>
                  <Spinner className="w-4 h-4" />
                  <span>Deactivating...</span>
                </>
              ) : (
                <>
                  <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
                  </svg>
                  <span>Deactivate</span>
                </>
              )}
            </button>
          )}

          {/* Clone Button - Create a copy of the decision */}
          {onClone && canClone && (
            <button
              onClick={onClone}
              disabled={isCloning || isDirty}
              className={`
                inline-flex items-center gap-2 px-4 py-2 rounded-md text-sm font-medium
                transition-colors duration-150 focus-visible:ring-2 focus-visible:ring-offset-2
                ${
                  !isCloning && !isDirty
                    ? 'bg-blue-100 text-blue-700 hover:bg-blue-200 focus-visible:ring-blue-500'
                    : 'bg-gray-100 text-gray-400 cursor-not-allowed'
                }
              `}
              aria-label={isCloning ? 'Cloning...' : isDirty ? 'Save before cloning' : 'Clone decision'}
              title={isDirty ? 'Save changes before cloning' : 'Clone (create a copy)'}
              aria-busy={isCloning}
            >
              {isCloning ? (
                <>
                  <Spinner className="w-4 h-4" />
                  <span>Cloning...</span>
                </>
              ) : (
                <>
                  <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M8 16H6a2 2 0 01-2-2V6a2 2 0 012-2h8a2 2 0 012 2v2m-6 12h8a2 2 0 002-2v-8a2 2 0 00-2-2h-8a2 2 0 00-2 2v8a2 2 0 002 2z" />
                  </svg>
                  <span>Clone</span>
                </>
              )}
            </button>
          )}

          {/* History Button - View change history */}
          {onHistory && (
            <button
              onClick={onHistory}
              className="inline-flex items-center gap-2 px-4 py-2 rounded-md text-sm font-medium
                transition-colors duration-150 focus-visible:ring-2 focus-visible:ring-offset-2
                bg-gray-100 text-gray-700 hover:bg-gray-200 focus-visible:ring-gray-500"
              aria-label="View change history"
              title="View change history"
            >
              <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              <span>History</span>
            </button>
          )}

          {/* Divider */}
          <div className="w-px h-6 bg-gray-200 mx-1" aria-hidden="true" />

          {/* Discard Changes Button - Always visible for layout stability, disabled when not dirty */}
          <button
            onClick={onDiscard}
            disabled={!isDirty}
            className={`
              inline-flex items-center gap-2 px-3 py-2 rounded-md text-sm font-medium
              transition-colors duration-150 focus-visible:ring-2 focus-visible:ring-offset-2
              ${
                isDirty
                  ? 'text-red-600 hover:bg-red-50 focus-visible:ring-red-500'
                  : 'text-gray-300 cursor-not-allowed'
              }
            `}
            aria-label="Discard unsaved changes"
            title="Discard changes"
          >
            <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
            </svg>
            <span>Discard</span>
          </button>
        </div>

        {/* Right: Status indicators + Sidebar toggles */}
        <div className="flex items-center gap-3" role="status" aria-live="polite">
          {/* Auto-save status indicator */}
          {!isDirty && lastSavedAt && (
            <div className="flex items-center gap-2 text-sm text-green-700 bg-green-50 px-3 py-1.5 rounded-full">
              <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clipRule="evenodd" />
              </svg>
              <span>Saved {lastSavedAt}</span>
            </div>
          )}

          {/* Dirty indicator with auto-save hint */}
          {isDirty && (
            <div className="flex items-center gap-2 text-sm text-amber-700 bg-amber-50 px-3 py-1.5 rounded-full">
              <span className="h-2 w-2 bg-amber-500 rounded-full animate-pulse" aria-hidden="true" />
              <span>
                Unsaved changes
                {isAutoSaveEnabled && <span className="text-amber-600 ml-1">(auto-saving)</span>}
              </span>
            </div>
          )}

          {/* Saving indicator */}
          {isSaving && (
            <div className="flex items-center gap-2 text-sm text-blue-700 bg-blue-50 px-3 py-1.5 rounded-full">
              <Spinner className="w-3 h-3" />
              <span>Saving...</span>
            </div>
          )}

          {/* Save error - More prominent display */}
          {saveError && (
            <div className="flex items-center gap-2 text-sm text-red-700 bg-red-50 px-3 py-1.5 rounded-md max-w-xs" role="alert">
              <svg className="w-4 h-4 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                <path fillRule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7 4a1 1 0 11-2 0 1 1 0 012 0zm-1-9a1 1 0 00-1 1v4a1 1 0 102 0V6a1 1 0 00-1-1z" clipRule="evenodd" />
              </svg>
              <span className="truncate">{saveError}</span>
            </div>
          )}

          {/* Auto-save toggle */}
          {onToggleAutoSave && (
            <button
              onClick={onToggleAutoSave}
              className={`flex items-center gap-1.5 text-xs px-2 py-1 rounded transition-colors ${
                isAutoSaveEnabled
                  ? 'text-green-700 bg-green-50 hover:bg-green-100'
                  : 'text-gray-500 bg-gray-100 hover:bg-gray-200'
              }`}
              title={isAutoSaveEnabled ? 'Auto-save enabled (click to disable)' : 'Auto-save disabled (click to enable)'}
            >
              <svg className="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
              </svg>
              <span>{isAutoSaveEnabled ? 'Auto' : 'Manual'}</span>
            </button>
          )}

          {/* Sidebar Toggle Buttons */}
          {(onToggleFactSidebar || onToggleValidationSidebar) && (
            <>
              {/* Divider before sidebar toggles */}
              <div className="w-px h-6 bg-gray-200" aria-hidden="true" />
              
              {onToggleFactSidebar && (
                <button
                  onClick={onToggleFactSidebar}
                  className={`
                    inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-md text-sm font-medium
                    transition-colors duration-150 focus-visible:ring-2 focus-visible:ring-offset-2
                    ${
                      isFactSidebarVisible
                        ? 'bg-blue-100 text-blue-700 hover:bg-blue-200 focus-visible:ring-blue-500'
                        : 'bg-gray-100 text-gray-500 hover:bg-gray-200 focus-visible:ring-gray-500'
                    }
                  `}
                  aria-pressed={isFactSidebarVisible}
                  aria-label={isFactSidebarVisible ? 'Hide fact dictionary' : 'Show fact dictionary'}
                  title={isFactSidebarVisible ? 'Hide Facts Panel' : 'Show Facts Panel'}
                >
                  <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} 
                      d="M12 6.253v13m0-13C10.832 5.477 9.246 5 7.5 5S4.168 5.477 3 6.253v13C4.168 18.477 5.754 18 7.5 18s3.332.477 4.5 1.253m0-13C13.168 5.477 14.754 5 16.5 5c1.747 0 3.332.477 4.5 1.253v13C19.832 18.477 18.247 18 16.5 18c-1.746 0-3.332.477-4.5 1.253" />
                  </svg>
                  <span className="hidden sm:inline">Facts</span>
                </button>
              )}
              {onToggleValidationSidebar && (
                <button
                  onClick={onToggleValidationSidebar}
                  className={`
                    inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-md text-sm font-medium
                    transition-colors duration-150 focus-visible:ring-2 focus-visible:ring-offset-2
                    ${
                      isValidationSidebarVisible
                        ? 'bg-emerald-100 text-emerald-700 hover:bg-emerald-200 focus-visible:ring-emerald-500'
                        : 'bg-gray-100 text-gray-500 hover:bg-gray-200 focus-visible:ring-gray-500'
                    }
                  `}
                  aria-pressed={isValidationSidebarVisible}
                  aria-label={isValidationSidebarVisible ? 'Hide validation panel' : 'Show validation panel'}
                  title={isValidationSidebarVisible ? 'Hide Validation Panel' : 'Show Validation Panel'}
                >
                  <svg className="w-4 h-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} 
                      d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                  <span className="hidden sm:inline">Validation</span>
                </button>
              )}

              {/* AI Chat Toggle */}
              <div className="w-px h-6 bg-gray-200" aria-hidden="true" />
              <ChatToggleButton />
            </>
          )}
        </div>
      </div>
      
      {/* Publish disabled reason - Visible hint when publish is blocked */}
      {!canPublish && !isPublishing && publishDisabledReason && publishDisabledReason !== 'Publish rule to production' && (
        <div className="mt-2 text-xs text-gray-500 flex items-center gap-1.5">
          <svg className="w-3.5 h-3.5" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
            <path fillRule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clipRule="evenodd" />
          </svg>
          <span>{publishDisabledReason}</span>
        </div>
      )}
    </div>
  );
};
