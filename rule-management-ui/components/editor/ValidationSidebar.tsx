/**
 * Validation Sidebar
 * 
 * Displays validation errors and warnings
 * Shows validation status in real-time with clear visual hierarchy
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

// Spinner component
const Spinner: React.FC<{ className?: string }> = ({ className = '' }) => (
  <span className={`spinner ${className}`} aria-hidden="true" />
);

export const ValidationSidebar: React.FC<ValidationSidebarProps> = ({
  errors,
  warnings = [],
  isValidating,
  isDirty,
}) => {
  const isValid = errors.length === 0;
  const totalIssues = errors.length + warnings.length;

  return (
    <aside 
      className="h-full flex flex-col overflow-hidden bg-gray-50"
      aria-label="Validation panel"
    >
      {/* Header */}
      <div className="sticky top-0 bg-white px-4 py-3 border-b border-gray-200 shadow-sm z-10">
        <div className="flex items-center justify-between">
          <h3 className="text-sm font-semibold text-gray-900">Validation Status</h3>
          {/* Status badge */}
          {!isValidating && (
            <span 
              className={`inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-medium ${
                isValid 
                  ? 'bg-green-100 text-green-800' 
                  : 'bg-red-100 text-red-800'
              }`}
              role="status"
            >
              {isValid ? (
                <>
                  <svg className="w-3 h-3" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                    <path fillRule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clipRule="evenodd" />
                  </svg>
                  Valid
                </>
              ) : (
                <>
                  <span>{totalIssues}</span>
                  <span>{totalIssues === 1 ? 'issue' : 'issues'}</span>
                </>
              )}
            </span>
          )}
        </div>
      </div>

      {/* Content */}
      <div className="flex-1 overflow-auto px-4 py-4 space-y-4">
        {/* Validating state */}
        {isValidating && (
          <div 
            className="flex items-center gap-3 text-blue-700 bg-blue-50 px-4 py-3 rounded-lg"
            role="status"
            aria-live="polite"
          >
            <Spinner className="w-5 h-5 border-blue-600" />
            <span className="text-sm font-medium">Validating...</span>
          </div>
        )}

        {/* Valid & Ready state */}
        {!isValidating && isValid && (
          <div className="space-y-3">
            <div 
              className="flex items-start gap-3 text-green-800 bg-green-50 border border-green-200 px-4 py-3 rounded-lg"
              role="status"
            >
              <svg className="w-5 h-5 text-green-600 flex-shrink-0 mt-0.5" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clipRule="evenodd" />
              </svg>
              <div>
                <p className="text-sm font-semibold">Ready to publish</p>
                <p className="text-xs text-green-700 mt-1">
                  Decision has a valid flow from Request to Response.
                </p>
              </div>
            </div>

            {isDirty && (
              <div className="flex items-center gap-2 text-xs text-amber-700 bg-amber-50 border border-amber-200 px-3 py-2 rounded-lg">
                <svg className="w-4 h-4 flex-shrink-0" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                  <path fillRule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clipRule="evenodd" />
                </svg>
                <span>Save your changes before publishing</span>
              </div>
            )}
          </div>
        )}

        {/* Errors Section */}
        {errors.length > 0 && (
          <section aria-labelledby="errors-heading">
            <h4 
              id="errors-heading" 
              className="flex items-center gap-2 mb-3 text-sm font-semibold text-red-800"
            >
              <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
              </svg>
              <span>Errors ({errors.length})</span>
            </h4>
            <ul className="space-y-2" role="list" aria-label="Validation errors">
              {errors.map((error, idx) => (
                <li
                  key={idx}
                  className="bg-white border-l-4 border-red-500 px-3 py-3 rounded-r-md shadow-sm"
                >
                  {error.message && error.message.includes('\n') ? (
                    <>
                      <p className="font-medium text-sm text-red-900">
                        {error.message.split('\n')[0]}
                      </p>
                      <p className="text-red-700 text-xs mt-1.5 leading-relaxed">
                        {error.message.split('\n').slice(1).join('\n')}
                      </p>
                    </>
                  ) : (
                    <p className="text-red-800 text-sm">{error.message}</p>
                  )}
                  {error.field && (
                    <p className="text-xs text-red-600 mt-1.5 font-mono bg-red-50 px-2 py-0.5 rounded inline-block">
                      {error.field}
                    </p>
                  )}
                </li>
              ))}
            </ul>
          </section>
        )}

        {/* Warnings Section */}
        {warnings.length > 0 && (
          <section aria-labelledby="warnings-heading">
            <h4 
              id="warnings-heading" 
              className="flex items-center gap-2 mb-3 text-sm font-semibold text-amber-800"
            >
              <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                <path fillRule="evenodd" d="M8.257 3.099c.765-1.36 2.722-1.36 3.486 0l5.58 9.92c.75 1.334-.213 2.98-1.742 2.98H4.42c-1.53 0-2.493-1.646-1.743-2.98l5.58-9.92zM11 13a1 1 0 11-2 0 1 1 0 012 0zm-1-8a1 1 0 00-1 1v3a1 1 0 002 0V6a1 1 0 00-1-1z" clipRule="evenodd" />
              </svg>
              <span>Warnings ({warnings.length})</span>
            </h4>
            <ul className="space-y-2" role="list" aria-label="Validation warnings">
              {warnings.map((warning, idx) => (
                <li
                  key={idx}
                  className="bg-white border-l-4 border-amber-400 px-3 py-3 rounded-r-md shadow-sm"
                >
                  {warning.field && (
                    <p className="font-medium text-sm text-amber-900 mb-1">{warning.field}</p>
                  )}
                  <p className="text-amber-700 text-xs">{warning.message}</p>
                </li>
              ))}
            </ul>
          </section>
        )}

        {/* Empty state - no issues */}
        {!isValidating && errors.length === 0 && warnings.length === 0 && (
          <div className="flex flex-col items-center justify-center py-8 text-center">
            <div className="w-12 h-12 bg-green-100 rounded-full flex items-center justify-center mb-3">
              <svg className="w-6 h-6 text-green-600" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                <path fillRule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clipRule="evenodd" />
              </svg>
            </div>
            <p className="text-sm font-medium text-gray-900">All checks passed</p>
            <p className="text-xs text-gray-500 mt-1">No validation issues found</p>
          </div>
        )}
      </div>

      {/* Footer */}
      <div className="sticky bottom-0 bg-white px-4 py-2.5 border-t border-gray-200 text-xs text-gray-500">
        <div className="flex items-center gap-1.5">
          <svg className="w-3.5 h-3.5" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
            <path fillRule="evenodd" d="M11.3 1.046A1 1 0 0112 2v5h4a1 1 0 01.82 1.573l-7 10A1 1 0 018 18v-5H4a1 1 0 01-.82-1.573l7-10a1 1 0 011.12-.38z" clipRule="evenodd" />
          </svg>
          <span>Auto-validates on change</span>
        </div>
      </div>
    </aside>
  );
};
