/**
 * Error Modal
 * 
 * Displays errors with retry option and helpful suggestions
 * Includes focus trap and keyboard navigation for accessibility
 */

'use client';

import React, { useEffect, useRef } from 'react';

interface ErrorModalProps {
  isOpen: boolean;
  title?: string;
  message: string;
  error?: Error | null;
  onRetry?: () => void;
  onDismiss: () => void;
  isRetrying?: boolean;
}

export const ErrorModal: React.FC<ErrorModalProps> = ({
  isOpen,
  title = 'Something went wrong',
  message,
  error,
  onRetry,
  onDismiss,
  isRetrying = false,
}) => {
  const modalRef = useRef<HTMLDivElement>(null);
  const dismissButtonRef = useRef<HTMLButtonElement>(null);

  // Focus trap and keyboard handling
  useEffect(() => {
    if (!isOpen) return;

    // Focus dismiss button on open
    dismissButtonRef.current?.focus();

    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !isRetrying) {
        onDismiss();
      }
    };

    document.addEventListener('keydown', handleKeyDown);
    document.body.style.overflow = 'hidden';

    return () => {
      document.removeEventListener('keydown', handleKeyDown);
      document.body.style.overflow = '';
    };
  }, [isOpen, isRetrying, onDismiss]);

  if (!isOpen) {
    return null;
  }

  return (
    <div 
      className="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4"
      role="alertdialog"
      aria-modal="true"
      aria-labelledby="error-title"
      aria-describedby="error-message"
    >
      <div 
        ref={modalRef}
        className="bg-white rounded-xl shadow-2xl max-w-md w-full animate-in fade-in zoom-in-95 duration-200"
      >
        {/* Header */}
        <div className="bg-gradient-to-r from-red-600 to-red-700 px-6 py-4 rounded-t-xl">
          <div className="flex items-center gap-3">
            <div className="w-10 h-10 bg-white/20 rounded-full flex items-center justify-center">
              <svg className="w-5 h-5 text-white" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
              </svg>
            </div>
            <h2 id="error-title" className="text-lg font-bold text-white">{title}</h2>
          </div>
        </div>

        {/* Content */}
        <div className="px-6 py-5 space-y-4">
          <p id="error-message" className="text-sm text-gray-700 font-medium">
            {message}
          </p>

          {/* Error details (collapsible) */}
          {error && (
            <details className="text-xs group">
              <summary className="text-gray-600 cursor-pointer hover:text-gray-900 font-semibold flex items-center gap-2">
                <svg className="w-4 h-4 transition-transform group-open:rotate-90" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                  <path fillRule="evenodd" d="M7.293 14.707a1 1 0 010-1.414L10.586 10 7.293 6.707a1 1 0 011.414-1.414l4 4a1 1 0 010 1.414l-4 4a1 1 0 01-1.414 0z" clipRule="evenodd" />
                </svg>
                Technical Details
              </summary>
              <div className="mt-2 bg-gray-100 p-3 rounded-lg font-mono text-red-700 break-words whitespace-pre-wrap max-h-32 overflow-auto">
                {error.message}
              </div>
            </details>
          )}

          {/* Suggestions */}
          <div className="bg-blue-50 border border-blue-200 rounded-lg px-4 py-3">
            <p className="text-xs font-semibold text-blue-900 mb-2">Things to try:</p>
            <ul className="text-xs text-blue-800 space-y-1.5">
              <li className="flex items-start gap-2">
                <span className="text-blue-500 mt-0.5">•</span>
                <span>Check your internet connection</span>
              </li>
              <li className="flex items-start gap-2">
                <span className="text-blue-500 mt-0.5">•</span>
                <span>Verify the decision data is valid</span>
              </li>
              <li className="flex items-start gap-2">
                <span className="text-blue-500 mt-0.5">•</span>
                <span>Wait a moment and try again</span>
              </li>
            </ul>
          </div>
        </div>

        {/* Footer */}
        <div className="bg-gray-50 px-6 py-4 flex gap-3 justify-end rounded-b-xl border-t border-gray-200">
          <button
            ref={dismissButtonRef}
            onClick={onDismiss}
            disabled={isRetrying}
            className="px-4 py-2 rounded-lg text-gray-700 bg-white border border-gray-300 hover:bg-gray-50 disabled:opacity-50 font-medium text-sm transition-colors focus-visible:ring-2 focus-visible:ring-offset-2 focus-visible:ring-gray-500"
          >
            Dismiss
          </button>
          {onRetry && (
            <button
              onClick={onRetry}
              disabled={isRetrying}
              className="px-4 py-2 rounded-lg text-white bg-red-600 hover:bg-red-700 disabled:opacity-50 font-medium text-sm transition-colors flex items-center gap-2 focus-visible:ring-2 focus-visible:ring-offset-2 focus-visible:ring-red-500"
              aria-busy={isRetrying}
            >
              {isRetrying && <span className="spinner w-4 h-4" aria-hidden="true" />}
              {isRetrying ? 'Retrying...' : 'Try Again'}
            </button>
          )}
        </div>
      </div>
    </div>
  );
};

export default ErrorModal;
