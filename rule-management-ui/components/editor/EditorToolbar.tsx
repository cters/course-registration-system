/**
 * Editor Toolbar
 * 
 * Action buttons for validation, save, discard, and publish
 */

'use client';

import React from 'react';

interface EditorToolbarProps {
  isDirty: boolean;
  isSaving: boolean;
  isPublishing: boolean;
  canValidate: boolean;
  canSave: boolean;
  canPublish: boolean;
  publishDisabledReason?: string;
  saveError?: string | null;
  onValidate: () => Promise<void>;
  onSave: () => Promise<void>;
  onPublish: () => void;
  onDiscard?: () => void;
}

export const EditorToolbar: React.FC<EditorToolbarProps> = ({
  isDirty,
  isSaving,
  isPublishing,
  canValidate,
  canSave,
  canPublish,
  publishDisabledReason = 'Publish rule to production',
  saveError,
  onValidate,
  onSave,
  onPublish,
  onDiscard,
}) => {
  return (
    <div className="bg-white border-b border-gray-200 px-6 py-4">
      <div className="flex items-center justify-between gap-4">
        {/* Left: Action buttons */}
        <div className="flex items-center gap-2">
          {/* Validate Button */}
          <button
            onClick={onValidate}
            disabled={!canValidate}
            className={`
              px-4 py-2 rounded-md text-sm font-medium
              transition-colors duration-200
              ${
                canValidate
                  ? 'bg-blue-50 text-blue-700 hover:bg-blue-100 border border-blue-200'
                  : 'bg-gray-100 text-gray-400 border border-gray-200 cursor-not-allowed'
              }
            `}
            title="Validate rule definition"
          >
            <span className="flex items-center gap-2">
              <span>✓</span>
              <span>Validate</span>
            </span>
          </button>

          {/* Save Draft Button */}
          <button
            onClick={onSave}
            disabled={!canSave || isSaving}
            className={`
              px-4 py-2 rounded-md text-sm font-medium
              transition-colors duration-200
              ${
                canSave && !isSaving
                  ? 'bg-green-50 text-green-700 hover:bg-green-100 border border-green-200'
                  : 'bg-gray-100 text-gray-400 border border-gray-200 cursor-not-allowed'
              }
            `}
            title={
              !canSave
                ? isDirty
                  ? 'Fix validation errors before saving'
                  : 'No changes to save'
                : 'Save draft'
            }
          >
            <span className="flex items-center gap-2">
              {isSaving ? (
                <>
                  <span className="animate-spin">⟳</span>
                  <span>Saving...</span>
                </>
              ) : (
                <>
                  <span>💾</span>
                  <span>Save Draft</span>
                </>
              )}
            </span>
          </button>

          {/* Publish Button */}
          <button
            onClick={onPublish}
            disabled={!canPublish || isPublishing}
            className={`
              px-4 py-2 rounded-md text-sm font-medium
              transition-colors duration-200
              ${
                canPublish && !isPublishing
                  ? 'bg-purple-50 text-purple-700 hover:bg-purple-100 border border-purple-200'
                  : 'bg-gray-100 text-gray-400 border border-gray-200 cursor-not-allowed'
              }
            `}
            title={publishDisabledReason}
          >
            <span className="flex items-center gap-2">
              {isPublishing ? (
                <>
                  <span className="animate-spin">⟳</span>
                  <span>Publishing...</span>
                </>
              ) : (
                <>
                  <span>🚀</span>
                  <span>Publish</span>
                </>
              )}
            </span>
          </button>

          {/* Discard Changes Button */}
          {isDirty && (
            <button
              onClick={onDiscard}
              className={`
                px-4 py-2 rounded-md text-sm font-medium
                bg-red-50 text-red-700 hover:bg-red-100 border border-red-200
                transition-colors duration-200
              `}
              title="Discard all unsaved changes"
            >
              <span className="flex items-center gap-2">
                <span>✕</span>
                <span>Discard</span>
              </span>
            </button>
          )}
        </div>

        {/* Right: Status indicators */}
        <div className="flex items-center gap-4">
          {/* Dirty indicator */}
          {isDirty && (
            <div className="flex items-center gap-2 text-sm text-amber-600">
              <span className="h-2 w-2 bg-amber-500 rounded-full animate-pulse"></span>
              <span>Unsaved changes</span>
            </div>
          )}

          {/* Save error */}
          {saveError && (
            <div className="flex items-center gap-2 text-sm text-red-600 max-w-xs">
              <span>⚠</span>
              <span className="truncate">{saveError}</span>
            </div>
          )}

          {/* Saving indicator */}
          {isSaving && (
            <div className="flex items-center gap-2 text-sm text-blue-600">
              <span className="animate-spin">⟳</span>
              <span>Saving...</span>
            </div>
          )}

          {/* Publishing indicator */}
          {isPublishing && (
            <div className="flex items-center gap-2 text-sm text-purple-600">
              <span className="animate-spin">⟳</span>
              <span>Publishing...</span>
            </div>
          )}
        </div>
      </div>
    </div>
  );
};
