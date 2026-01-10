/**
 * Error Modal
 * 
 * Displays errors and allows retry/dismiss
 */

'use client';

import React from 'react';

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
  title = 'Error',
  message,
  error,
  onRetry,
  onDismiss,
  isRetrying = false,
}) => {
  if (!isOpen) {
    return null;
  }

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
      <div className="bg-white rounded-lg shadow-xl max-w-md w-full mx-4">
        {/* Header */}
        <div className="bg-gradient-to-r from-red-600 to-red-700 px-6 py-4">
          <div className="flex items-center gap-3">
            <span className="text-2xl">✕</span>
            <h2 className="text-lg font-bold text-white">{title}</h2>
          </div>
        </div>

        {/* Content */}
        <div className="px-6 py-6 space-y-4">
          <div className="bg-red-50 border-l-4 border-red-500 px-4 py-3 rounded">
            <p className="text-sm text-red-900 font-medium">{message}</p>
          </div>

          {/* Error details */}
          {error && (
            <details className="text-xs">
              <summary className="text-gray-600 cursor-pointer hover:text-gray-900 font-semibold mb-2">
                Error Details
              </summary>
              <div className="bg-gray-100 p-3 rounded font-mono text-red-700 break-words whitespace-pre-wrap max-h-40 overflow-auto">
                {error.message}
              </div>
            </details>
          )}

          {/* Suggestions */}
          <div className="bg-blue-50 border border-blue-200 rounded px-4 py-3 text-xs text-blue-900">
            <p className="font-semibold mb-1">What you can try:</p>
            <ul className="list-disc list-inside space-y-1">
              <li>Check your internet connection</li>
              <li>Verify the rule definition is valid</li>
              <li>Try again in a few moments</li>
              <li>Contact support if the problem persists</li>
            </ul>
          </div>
        </div>

        {/* Footer */}
        <div className="bg-gray-50 px-6 py-4 flex gap-3 justify-end border-t border-gray-200">
          <button
            onClick={onDismiss}
            disabled={isRetrying}
            className="px-4 py-2 rounded-md text-gray-700 bg-gray-200 hover:bg-gray-300 disabled:opacity-50 font-medium text-sm transition"
          >
            Dismiss
          </button>
          {onRetry && (
            <button
              onClick={onRetry}
              disabled={isRetrying}
              className="px-4 py-2 rounded-md text-white bg-red-600 hover:bg-red-700 disabled:opacity-50 font-medium text-sm transition flex items-center gap-2"
            >
              {isRetrying && <span className="inline-block animate-spin">⟳</span>}
              {isRetrying ? 'Retrying...' : 'Retry'}
            </button>
          )}
        </div>
      </div>
    </div>
  );
};

export default ErrorModal;
