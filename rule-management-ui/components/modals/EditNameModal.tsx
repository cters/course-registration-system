/**
 * Edit Name Modal
 * 
 * Modal for editing a decision's name
 * Includes focus trap and keyboard navigation for accessibility
 */

'use client';

import React, { useEffect, useRef, useState } from 'react';
import type { DecisionDraft } from '@/lib/store/decisionStore';

interface EditNameModalProps {
  isOpen: boolean;
  decision: DecisionDraft | null;
  isLoading?: boolean;
  onConfirm: (newName: string) => void;
  onCancel: () => void;
}

export const EditNameModal: React.FC<EditNameModalProps> = ({
  isOpen,
  decision,
  isLoading = false,
  onConfirm,
  onCancel,
}) => {
  const modalRef = useRef<HTMLDivElement>(null);
  const nameInputRef = useRef<HTMLInputElement>(null);
  const cancelButtonRef = useRef<HTMLButtonElement>(null);

  // Form state
  const [newName, setNewName] = useState('');
  const [error, setError] = useState<string | null>(null);

  // Initialize form when modal opens
  useEffect(() => {
    if (isOpen && decision) {
      setNewName(decision.metadata.name);
      setError(null);
    }
  }, [isOpen, decision]);

  // Focus trap and keyboard handling
  useEffect(() => {
    if (!isOpen) return;

    // Focus the name input on open
    setTimeout(() => {
      nameInputRef.current?.focus();
      nameInputRef.current?.select();
    }, 100);

    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !isLoading) {
        onCancel();
      }
      // Submit on Enter
      if (e.key === 'Enter' && !isLoading) {
        e.preventDefault();
        handleSubmit();
      }
      // Focus trap
      if (e.key === 'Tab' && modalRef.current) {
        const focusableElements = modalRef.current.querySelectorAll(
          'button:not([disabled]), [href], input:not([disabled]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'
        );
        const firstElement = focusableElements[0] as HTMLElement;
        const lastElement = focusableElements[focusableElements.length - 1] as HTMLElement;

        if (e.shiftKey && document.activeElement === firstElement) {
          e.preventDefault();
          lastElement?.focus();
        } else if (!e.shiftKey && document.activeElement === lastElement) {
          e.preventDefault();
          firstElement?.focus();
        }
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [isOpen, isLoading, onCancel]);

  const handleSubmit = () => {
    // Validate name
    const trimmedName = newName.trim();
    if (!trimmedName) {
      setError('Name cannot be empty');
      return;
    }
    if (trimmedName.length > 255) {
      setError('Name cannot exceed 255 characters');
      return;
    }

    // Check if name actually changed
    if (trimmedName === decision?.metadata.name) {
      onCancel();
      return;
    }

    onConfirm(trimmedName);
  };

  if (!isOpen) return null;

  return (
    <>
      {/* Backdrop */}
      <div
        className="fixed inset-0 bg-black/40 z-40 transition-opacity"
        onClick={onCancel}
        aria-hidden="true"
      />

      {/* Modal */}
      <div className="fixed inset-0 z-50 flex items-center justify-center p-4">
        <div
          ref={modalRef}
          className="bg-white rounded-lg shadow-lg max-w-md w-full"
          role="dialog"
          aria-modal="true"
          aria-labelledby="edit-name-title"
        >
          {/* Header */}
          <div className="px-6 py-4 border-b border-gray-200">
            <h2 id="edit-name-title" className="text-lg font-semibold text-gray-900">
              Edit Decision Name
            </h2>
            <p className="text-sm text-gray-600 mt-1">
              Current: <span className="font-medium">{decision?.metadata.name}</span>
            </p>
          </div>

          {/* Content */}
          <div className="px-6 py-4">
            <div className="space-y-3">
              <div>
                <label
                  htmlFor="decision-name-input"
                  className="block text-sm font-medium text-gray-700 mb-1"
                >
                  New Name
                  <span className="text-red-500 ml-1">*</span>
                </label>
                <input
                  ref={nameInputRef}
                  id="decision-name-input"
                  type="text"
                  value={newName}
                  onChange={(e) => {
                    setNewName(e.target.value);
                    setError(null);
                  }}
                  onKeyDown={(e) => {
                    if (e.key === 'Enter' && !isLoading) {
                      e.preventDefault();
                      handleSubmit();
                    }
                  }}
                  disabled={isLoading}
                  placeholder="Enter new name"
                  maxLength={255}
                  className={`w-full px-3 py-2 border rounded-md text-sm font-normal transition text-black ${
                    error
                      ? 'border-red-500 bg-red-50 focus:border-red-500 focus:ring-1 focus:ring-red-500'
                      : 'border-gray-300 hover:border-gray-400 focus:border-blue-500 focus:ring-1 focus:ring-blue-500'
                  } ${isLoading ? 'bg-gray-100 cursor-not-allowed' : ''}`}
                  aria-describedby={error ? 'name-error' : undefined}
                />
                {error && (
                  <p id="name-error" className="text-xs text-red-600 mt-1.5">
                    {error}
                  </p>
                )}
                <p className="text-xs text-gray-500 mt-1.5">
                  {newName.length}/255 characters
                </p>
              </div>
            </div>
          </div>

          {/* Footer */}
          <div className="px-6 py-4 border-t border-gray-200 flex gap-3 justify-end">
            <button
              ref={cancelButtonRef}
              onClick={onCancel}
              disabled={isLoading}
              className="px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-md hover:bg-gray-50 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
            >
              Cancel
            </button>
            <button
              onClick={handleSubmit}
              disabled={isLoading || !newName.trim()}
              className={`px-4 py-2 text-sm font-medium text-white rounded-md inline-flex items-center gap-2 transition-colors ${
                isLoading || !newName.trim()
                  ? 'bg-blue-400 cursor-not-allowed opacity-50'
                  : 'bg-blue-600 hover:bg-blue-700'
              }`}
            >
              {isLoading && (
                <svg className="animate-spin h-4 w-4" fill="none" viewBox="0 0 24 24">
                  <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
                  <path
                    className="opacity-75"
                    fill="currentColor"
                    d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"
                  />
                </svg>
              )}
              <span>{isLoading ? 'Saving...' : 'Save'}</span>
            </button>
          </div>
        </div>
      </div>
    </>
  );
};
