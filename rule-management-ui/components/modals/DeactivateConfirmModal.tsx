/**
 * Deactivate Confirmation Modal
 * 
 * Confirms decision deactivation before soft-disabling
 * Includes focus trap and keyboard navigation for accessibility
 */

'use client';

import React, { useEffect, useRef } from 'react';
import type { DecisionDraft } from '@/lib/store/decisionStore';

interface DeactivateConfirmModalProps {
  isOpen: boolean;
  decision: DecisionDraft | null;
  isLoading?: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}

export const DeactivateConfirmModal: React.FC<DeactivateConfirmModalProps> = ({
  isOpen,
  decision,
  isLoading = false,
  onConfirm,
  onCancel,
}) => {
  const modalRef = useRef<HTMLDivElement>(null);
  const cancelButtonRef = useRef<HTMLButtonElement>(null);

  // Focus trap and keyboard handling
  useEffect(() => {
    if (!isOpen) return;

    // Focus the cancel button on open (safest default action)
    cancelButtonRef.current?.focus();

    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !isLoading) {
        onCancel();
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

    document.addEventListener('keydown', handleKeyDown);
    // Prevent body scroll
    document.body.style.overflow = 'hidden';

    return () => {
      document.removeEventListener('keydown', handleKeyDown);
      document.body.style.overflow = '';
    };
  }, [isOpen, isLoading, onCancel]);

  if (!isOpen || !decision) {
    return null;
  }

  return (
    <div 
      className="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4"
      role="dialog"
      aria-modal="true"
      aria-labelledby="modal-title"
      aria-describedby="modal-description"
    >
      <div 
        ref={modalRef}
        className="bg-white rounded-xl shadow-2xl max-w-md w-full animate-in fade-in zoom-in-95 duration-200"
      >
        {/* Header */}
        <div className="bg-gradient-to-r from-amber-600 to-amber-700 px-6 py-4 rounded-t-xl">
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 bg-white/20 rounded-full flex items-center justify-center">
              <svg className="w-5 h-5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
              </svg>
            </div>
            <h2 id="modal-title" className="text-lg font-bold text-white">
              Deactivate Decision
            </h2>
          </div>
        </div>

        {/* Content */}
        <div className="px-6 py-5 space-y-4">
          <p id="modal-description" className="text-sm text-gray-600">
            You are about to deactivate this decision. It will immediately stop being used in production.
          </p>

          {/* Decision Info */}
          <div className="bg-gray-50 rounded-lg p-4 space-y-3">
            <div>
              <dt className="text-xs font-semibold text-gray-500 uppercase tracking-wide">Name</dt>
              <dd className="text-sm text-gray-900 mt-0.5 font-medium">{decision.metadata.name}</dd>
            </div>

            {decision.metadata.description && (
              <div>
                <dt className="text-xs font-semibold text-gray-500 uppercase tracking-wide">Description</dt>
                <dd className="text-sm text-gray-700 mt-0.5">{decision.metadata.description}</dd>
              </div>
            )}

            <div className="flex items-center justify-between pt-2 border-t border-gray-200">
              <dt className="text-xs font-semibold text-gray-500 uppercase tracking-wide">Current Status</dt>
              <dd>
                <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold bg-green-100 text-green-800">
                  Active
                </span>
              </dd>
            </div>
          </div>

          {/* Info */}
          <div className="flex items-start gap-3 text-sm text-blue-800 bg-blue-50 border border-blue-200 rounded-lg px-4 py-3">
            <svg className="w-5 h-5 text-blue-600 flex-shrink-0 mt-0.5" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
              <path fillRule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clipRule="evenodd" />
            </svg>
            <p>
              <strong>This is reversible.</strong> You can reactivate this decision later by publishing it again.
            </p>
          </div>

          {/* Warning */}
          <div className="flex items-start gap-3 text-sm text-amber-800 bg-amber-50 border border-amber-200 rounded-lg px-4 py-3">
            <svg className="w-5 h-5 text-amber-600 flex-shrink-0 mt-0.5" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
              <path fillRule="evenodd" d="M8.257 3.099c.765-1.36 2.722-1.36 3.486 0l5.58 9.92c.75 1.334-.213 2.98-1.742 2.98H4.42c-1.53 0-2.493-1.646-1.743-2.98l5.58-9.92zM11 13a1 1 0 11-2 0 1 1 0 012 0zm-1-8a1 1 0 00-1 1v3a1 1 0 002 0V6a1 1 0 00-1-1z" clipRule="evenodd" />
            </svg>
            <p>
              Any systems relying on this rule will stop receiving it immediately.
            </p>
          </div>
        </div>

        {/* Footer */}
        <div className="bg-gray-50 px-6 py-4 flex gap-3 justify-end rounded-b-xl border-t border-gray-200">
          <button
            ref={cancelButtonRef}
            onClick={onCancel}
            disabled={isLoading}
            className="px-4 py-2 rounded-lg text-gray-700 bg-white border border-gray-300 hover:bg-gray-50 disabled:opacity-50 font-medium text-sm transition-colors focus-visible:ring-2 focus-visible:ring-offset-2 focus-visible:ring-gray-500"
          >
            Cancel
          </button>
          <button
            onClick={onConfirm}
            disabled={isLoading}
            className="px-5 py-2 rounded-lg text-white bg-amber-600 hover:bg-amber-700 disabled:opacity-50 font-medium text-sm transition-colors flex items-center gap-2 focus-visible:ring-2 focus-visible:ring-offset-2 focus-visible:ring-amber-500 shadow-sm"
            aria-busy={isLoading}
          >
            {isLoading && <span className="spinner w-4 h-4" aria-hidden="true" />}
            {isLoading ? 'Deactivating...' : 'Confirm & Deactivate'}
          </button>
        </div>
      </div>
    </div>
  );
};

export default DeactivateConfirmModal;
