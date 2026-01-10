/**
 * Publish Confirmation Modal
 * 
 * Confirms decision publication before final commit
 */

'use client';

import React from 'react';
import type { DecisionDraft } from '@/lib/store/decisionStore';

interface PublishConfirmModalProps {
  isOpen: boolean;
  decision: DecisionDraft | null;
  isLoading?: boolean;
  onConfirm: () => void;
  onCancel: () => void;
}

export const PublishConfirmModal: React.FC<PublishConfirmModalProps> = ({
  isOpen,
  decision,
  isLoading = false,
  onConfirm,
  onCancel,
}) => {
  if (!isOpen || !decision) {
    return null;
  }

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
      <div className="bg-white rounded-lg shadow-xl max-w-md w-full mx-4">
        {/* Header */}
        <div className="bg-gradient-to-r from-purple-600 to-purple-700 px-6 py-4">
          <h2 className="text-lg font-bold text-white">Publish Decision</h2>
        </div>

        {/* Content */}
        <div className="px-6 py-6 space-y-4">
          <div className="bg-blue-50 border-l-4 border-blue-500 px-4 py-3 rounded">
            <p className="text-sm text-blue-900">
              You are about to publish this decision. This action cannot be undone.
            </p>
          </div>

          {/* Decision Info */}
          <div className="space-y-3">
            <div>
              <label className="text-xs font-semibold text-gray-600 uppercase">
                Name
              </label>
              <p className="text-sm text-gray-900 mt-1">{decision.metadata.name}</p>
            </div>

            <div>
              <label className="text-xs font-semibold text-gray-600 uppercase">
                Description
              </label>
              <p className="text-sm text-gray-700 mt-1">
                {decision.metadata.description || '(No description)'}
              </p>
            </div>

            <div>
              <label className="text-xs font-semibold text-gray-600 uppercase">
                Current Status
              </label>
              <div className="mt-1 inline-flex items-center gap-2">
                <span
                  className={`text-xs font-semibold px-2 py-1 rounded ${
                    decision.metadata.status === 'draft'
                      ? 'bg-yellow-100 text-yellow-800'
                      : decision.metadata.status === 'published'
                        ? 'bg-green-100 text-green-800'
                        : 'bg-gray-100 text-gray-800'
                  }`}
                >
                  {decision.metadata.status.charAt(0).toUpperCase() +
                    decision.metadata.status.slice(1)}
                </span>
              </div>
            </div>
          </div>

          {/* Warning */}
          <div className="bg-yellow-50 border border-yellow-200 rounded px-4 py-3">
            <div className="flex gap-3">
              <span className="text-yellow-600 text-lg">⚠</span>
              <div className="text-sm text-yellow-800">
                <p className="font-semibold mb-1">Before publishing:</p>
                <ul className="list-disc list-inside space-y-1 text-xs">
                  <li>Ensure all decisions are correctly defined</li>
                  <li>Test the decision logic thoroughly</li>
                  <li>Verify all required fields are filled</li>
                </ul>
              </div>
            </div>
          </div>
        </div>

        {/* Footer */}
        <div className="bg-gray-50 px-6 py-4 flex gap-3 justify-end border-t border-gray-200">
          <button
            onClick={onCancel}
            disabled={isLoading}
            className="px-4 py-2 rounded-md text-gray-700 bg-gray-200 hover:bg-gray-300 disabled:opacity-50 font-medium text-sm transition"
          >
            Cancel
          </button>
          <button
            onClick={onConfirm}
            disabled={isLoading}
            className="px-4 py-2 rounded-md text-white bg-purple-600 hover:bg-purple-700 disabled:opacity-50 font-medium text-sm transition flex items-center gap-2"
          >
            {isLoading && <span className="inline-block animate-spin">⟳</span>}
            {isLoading ? 'Publishing...' : 'Confirm & Publish'}
          </button>
        </div>
      </div>
    </div>
  );
};

export default PublishConfirmModal;
