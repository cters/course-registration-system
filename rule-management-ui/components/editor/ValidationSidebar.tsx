/**
 * Validation Sidebar
 * 
 * Displays validation errors and warnings
 * Shows validation status in real-time
 */

'use client';

import React from 'react';
import type { ValidationError } from '@/lib/types/jdm-editor.interface';

interface ValidationSidebarProps {
  errors: ValidationError[];
  warnings?: ValidationError[];
  isValidating: boolean;
  isDirty: boolean;
}

export const ValidationSidebar: React.FC<ValidationSidebarProps> = ({
  errors,
  warnings = [],
  isValidating,
  isDirty,
}) => {
  const isValid = errors.length === 0;

  return (
    <div className="h-full flex flex-col overflow-hidden">
      {/* Header */}
      <div className="sticky top-0 bg-gray-100 px-4 py-3 border-b border-gray-300">
        <h3 className="text-sm font-semibold text-gray-900">Validation</h3>
      </div>

      {/* Content */}
      <div className="flex-1 overflow-auto px-4 py-4 space-y-4">
        {/* Validating spinner */}
        {isValidating && (
          <div className="flex items-center gap-2 text-blue-600">
            <div className="animate-spin text-lg">⟳</div>
            <span className="text-sm font-medium">Validating...</span>
          </div>
        )}

        {/* Valid status */}
        {!isValidating && isValid && (
          <div className="space-y-2">
            <div className="flex items-center gap-2 text-green-700 bg-green-50 px-3 py-2 rounded-md">
              <span className="text-lg">✓</span>
              <div>
                <div className="text-sm font-semibold">Ready to publish</div>
                <div className="text-xs text-green-600 mt-0.5">
                  This rule has a valid decision flow from Request to Response.
                </div>
              </div>
            </div>

            {isDirty && (
              <div className="text-xs text-gray-600 bg-gray-100 px-3 py-2 rounded-md">
                💡 <span className="ml-1">Save your changes before publishing</span>
              </div>
            )}
          </div>
        )}

        {/* Errors */}
        {errors.length > 0 && (
          <div>
            <div className="mb-2 flex items-center gap-2">
              <span className="text-red-600 font-semibold text-sm">
                ⚠ Errors ({errors.length})
              </span>
            </div>
            <div className="space-y-2">
              {errors.map((error, idx) => (
                <div
                  key={idx}
                  className="bg-red-50 border-l-4 border-red-500 px-3 py-3 rounded-md text-sm"
                >
                  {/* Error title if present */}
                  {error.message && error.message.includes('\n') ? (
                    <>
                      <div className="font-semibold text-red-900">
                        {error.message.split('\n')[0]}
                      </div>
                      <p className="text-red-700 text-xs mt-1">
                        {error.message.split('\n').slice(1).join('\n')}
                      </p>
                    </>
                  ) : (
                    <p className="text-red-700 text-sm">{error.message}</p>
                  )}
                </div>
              ))}
            </div>
          </div>
        )}

        {/* Warnings */}
        {warnings.length > 0 && (
          <div>
            <div className="mb-2 flex items-center gap-2">
              <span className="text-yellow-700 font-semibold text-sm">
                Warnings ({warnings.length})
              </span>
            </div>
            <div className="space-y-2">
              {warnings.map((warning, idx) => (
                <div
                  key={idx}
                  className="bg-yellow-50 border-l-3 border-yellow-500 px-3 py-2 rounded-md text-sm"
                >
                  <div className="font-semibold text-yellow-900 flex items-start gap-2">
                    <span className="text-yellow-600 mt-0.5">ℹ</span>
                    <span className="flex-1">{warning.field}</span>
                  </div>
                  <p className="text-yellow-700 text-xs mt-1">
                    {warning.message}
                  </p>
                </div>
              ))}
            </div>
          </div>
        )}

        {/* Empty state */}
        {!isValidating && errors.length === 0 && warnings.length === 0 && (
          <div className="flex flex-col items-center justify-center py-8 text-center text-gray-500">
            <div className="text-3xl mb-2">✓</div>
            <p className="text-sm">No validation issues</p>
          </div>
        )}
      </div>

      {/* Footer info */}
      <div className="sticky bottom-0 bg-gray-100 px-4 py-2 border-t border-gray-300 text-xs text-gray-600">
        <div className="flex items-center gap-1">
          <span>💡</span>
          <span>Validation runs automatically</span>
        </div>
      </div>
    </div>
  );
};
