/**
 * Inline Editable Title Component
 * 
 * A click-to-edit title component that follows UX best practices:
 * - Click on title to edit inline (no modal)
 * - Visual affordance: hover effect + pencil icon
 * - Keyboard support: Enter to save, Escape to cancel, F2 to edit
 * - Validation with inline error messages
 * - Optimistic updates with rollback on error
 * 
 * Pattern inspired by: Notion, Figma, Google Docs, Confluence
 */

'use client';

import React, { useEffect, useCallback } from 'react';
import { useInlineEdit } from '@/lib/hooks/useInlineEdit';

interface InlineEditableTitleProps {
  /** Current title value */
  value: string;
  /** Callback when title is saved */
  onSave: (newValue: string) => Promise<void>;
  /** Placeholder text when empty */
  placeholder?: string;
  /** Whether the title is editable */
  disabled?: boolean;
  /** Decision status for conditional styling */
  status?: 'draft' | 'published' | 'archived';
  /** Show status badge next to title */
  showStatus?: boolean;
  /** Additional class names for the container */
  className?: string;
  /** Size variant */
  size?: 'sm' | 'md' | 'lg';
}

const sizeClasses = {
  sm: {
    text: 'text-lg font-semibold',
    input: 'text-lg font-semibold',
    icon: 'w-4 h-4',
    padding: 'px-2 py-1',
  },
  md: {
    text: 'text-xl font-bold',
    input: 'text-xl font-bold',
    icon: 'w-5 h-5',
    padding: 'px-3 py-1.5',
  },
  lg: {
    text: 'text-2xl font-bold',
    input: 'text-2xl font-bold',
    icon: 'w-5 h-5',
    padding: 'px-3 py-2',
  },
};

const statusBadgeClasses = {
  draft: 'bg-yellow-100 text-yellow-800 border-yellow-200',
  published: 'bg-green-100 text-green-800 border-green-200',
  archived: 'bg-gray-100 text-gray-600 border-gray-200',
};

const statusLabels = {
  draft: 'Draft',
  published: 'Published',
  archived: 'Archived',
};

export const InlineEditableTitle: React.FC<InlineEditableTitleProps> = ({
  value,
  onSave,
  placeholder = 'Enter decision name...',
  disabled = false,
  status = 'draft',
  showStatus = true,
  className = '',
  size = 'md',
}) => {
  const {
    editValue,
    isEditing,
    isSaving,
    error,
    inputRef,
    startEditing,
    cancelEditing,
    handleChange,
    handleKeyDown,
    handleBlur,
  } = useInlineEdit({
    initialValue: value,
    onSave,
    minLength: 3,
    maxLength: 255,
    selectOnEdit: true,
  });

  const sizeClass = sizeClasses[size];

  // Global keyboard shortcut: F2 to edit (when not already editing)
  useEffect(() => {
    if (disabled) return;

    const handleGlobalKeyDown = (e: KeyboardEvent) => {
      // F2 to start editing (like Excel/Finder)
      if (e.key === 'F2' && !isEditing) {
        e.preventDefault();
        startEditing();
      }
    };

    window.addEventListener('keydown', handleGlobalKeyDown);
    return () => window.removeEventListener('keydown', handleGlobalKeyDown);
  }, [isEditing, disabled, startEditing]);

  // Handle click to start editing
  const handleClick = useCallback(() => {
    if (!disabled && !isEditing) {
      startEditing();
    }
  }, [disabled, isEditing, startEditing]);

  // Render archived state (read-only)
  if (status === 'archived' || disabled) {
    return (
      <div className={`flex items-center gap-3 ${className}`}>
        <h1 className={`${sizeClass.text} text-gray-900`}>
          {value || placeholder}
        </h1>
        {showStatus && (
          <span className={`inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium border ${statusBadgeClasses[status]}`}>
            {statusLabels[status]}
          </span>
        )}
      </div>
    );
  }

  // Edit mode
  if (isEditing) {
    return (
      <div className={`flex flex-col gap-1 ${className}`}>
        <div className="flex items-center gap-3">
          <div className="relative flex-1 max-w-lg">
            <input
              ref={inputRef}
              type="text"
              value={editValue}
              onChange={handleChange}
              onKeyDown={handleKeyDown}
              onBlur={handleBlur}
              disabled={isSaving}
              placeholder={placeholder}
              className={`
                w-full ${sizeClass.input} ${sizeClass.padding}
                text-gray-900 bg-white
                border-2 rounded-lg
                transition-all duration-150
                focus:outline-none focus:ring-2 focus:ring-offset-1
                ${error 
                  ? 'border-red-400 focus:border-red-500 focus:ring-red-200' 
                  : 'border-blue-400 focus:border-blue-500 focus:ring-blue-200'
                }
                ${isSaving ? 'opacity-70 cursor-wait' : ''}
              `}
              aria-label="Decision name"
              aria-describedby={error ? 'title-error' : 'title-helper'}
              aria-invalid={!!error}
            />
            {isSaving && (
              <div className="absolute right-3 top-1/2 -translate-y-1/2">
                <div className="w-4 h-4 border-2 border-blue-500 border-t-transparent rounded-full animate-spin" />
              </div>
            )}
          </div>
          {showStatus && (
            <span className={`inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium border ${statusBadgeClasses[status]} flex-shrink-0`}>
              {statusLabels[status]}
            </span>
          )}
        </div>
        
        {/* Helper text or error message */}
        {error ? (
          <p id="title-error" className="text-sm text-red-600 flex items-center gap-1" role="alert">
            <svg className="w-4 h-4 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20">
              <path fillRule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7 4a1 1 0 11-2 0 1 1 0 012 0zm-1-9a1 1 0 00-1 1v4a1 1 0 102 0V6a1 1 0 00-1-1z" clipRule="evenodd" />
            </svg>
            {error}
          </p>
        ) : (
          <p id="title-helper" className="text-sm text-gray-500">
            Press <kbd className="px-1.5 py-0.5 bg-gray-100 rounded text-xs font-mono">Enter</kbd> to save 
            • <kbd className="px-1.5 py-0.5 bg-gray-100 rounded text-xs font-mono">Esc</kbd> to cancel
          </p>
        )}
      </div>
    );
  }

  // View mode (clickable)
  return (
    <div className={`flex items-center gap-3 ${className}`}>
      <div
        role="button"
        tabIndex={0}
        onClick={handleClick}
        onKeyDown={(e) => {
          if (e.key === 'Enter' || e.key === ' ') {
            e.preventDefault();
            handleClick();
          }
        }}
        className={`
          group flex items-center gap-2 ${sizeClass.padding} -mx-2
          rounded-lg cursor-text
          transition-all duration-150
          hover:bg-gray-50 hover:ring-1 hover:ring-gray-200
          focus:outline-none focus:bg-gray-50 focus:ring-2 focus:ring-blue-300
        `}
        aria-label={`Edit decision name: ${value}. Press Enter or click to edit.`}
        title="Click to edit name (F2)"
      >
        <h1 className={`${sizeClass.text} text-gray-900 truncate max-w-md`}>
          {value || <span className="text-gray-400 italic">{placeholder}</span>}
        </h1>
        
        {/* Pencil icon - visible on hover/focus */}
        <svg 
          className={`${sizeClass.icon} text-gray-400 opacity-0 group-hover:opacity-100 group-focus:opacity-100 transition-opacity duration-150 flex-shrink-0`}
          fill="none" 
          stroke="currentColor" 
          viewBox="0 0 24 24"
          aria-hidden="true"
        >
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
        </svg>
      </div>
      
      {showStatus && (
        <span className={`inline-flex items-center px-2 py-0.5 rounded-full text-xs font-medium border ${statusBadgeClasses[status]} flex-shrink-0`}>
          {statusLabels[status]}
        </span>
      )}
    </div>
  );
};

export default InlineEditableTitle;
