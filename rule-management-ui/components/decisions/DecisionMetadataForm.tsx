/**
 * Decision Metadata Form
 * 
 * Form for editing decision name, description, and status
 */

'use client';

import React from 'react';

export interface DecisionMetadata {
  name: string;
  description: string;
  status: 'draft' | 'published' | 'archived';
}

interface DecisionMetadataFormProps {
  metadata: DecisionMetadata;
  errors?: {
    name?: string;
    description?: string;
    status?: string;
  };
  disabled?: boolean;
  onNameChange: (name: string) => void;
  onDescriptionChange: (description: string) => void;
  onStatusChange: (status: DecisionMetadata['status']) => void;
}

export const DecisionMetadataForm: React.FC<DecisionMetadataFormProps> = ({
  metadata,
  errors = {},
  disabled = false,
  onNameChange,
  onDescriptionChange,
  onStatusChange,
}) => {
  return (
    <div className="bg-white border border-gray-300 rounded-lg p-6 space-y-4">
      {/* Form title */}
      <h3 className="text-lg font-semibold text-gray-900">Decision Information</h3>

      {/* Name field */}
      <div>
        <label
          htmlFor="decision-name"
          className="block text-sm font-medium text-gray-700 mb-1"
        >
          Decision Name
          <span className="text-red-500 ml-1">*</span>
        </label>
        <input
          id="decision-name"
          type="text"
          value={metadata.name}
          onChange={(e) => onNameChange(e.target.value)}
          disabled={disabled}
          placeholder="Enter decision name"
          className={`w-full px-3 py-2 border rounded-md text-sm font-normal transition ${
            errors.name
              ? 'border-red-500 bg-red-50 text-red-900'
              : 'border-gray-300 text-gray-900'
          } ${disabled ? 'bg-gray-100 cursor-not-allowed' : 'hover:border-gray-400 focus:border-blue-500 focus:ring-1 focus:ring-blue-500'}`}
        />
        {errors.name && (
          <p className="text-xs text-red-600 mt-1">{errors.name}</p>
        )}
        <p className="text-xs text-gray-500 mt-1">
          Use a descriptive name for easy identification
        </p>
      </div>

      {/* Description field */}
      <div>
        <label
          htmlFor="decision-description"
          className="block text-sm font-medium text-gray-700 mb-1"
        >
          Description
        </label>
        <textarea
          id="decision-description"
          value={metadata.description}
          onChange={(e) => onDescriptionChange(e.target.value)}
          disabled={disabled}
          placeholder="Enter decision description (optional)"
          rows={3}
          className={`w-full px-3 py-2 border rounded-md text-sm font-normal transition resize-none ${
            errors.description
              ? 'border-red-500 bg-red-50 text-red-900'
              : 'border-gray-300 text-gray-900'
          } ${disabled ? 'bg-gray-100 cursor-not-allowed' : 'hover:border-gray-400 focus:border-blue-500 focus:ring-1 focus:ring-blue-500'}`}
        />
        {errors.description && (
          <p className="text-xs text-red-600 mt-1">{errors.description}</p>
        )}
        <p className="text-xs text-gray-500 mt-1">
          Add context about what this decision does
        </p>
      </div>

      {/* Status field */}
      <div>
        <label
          htmlFor="decision-status"
          className="block text-sm font-medium text-gray-700 mb-1"
        >
          Status
        </label>
        <select
          id="decision-status"
          value={metadata.status}
          onChange={(e) =>
            onStatusChange(e.target.value as DecisionMetadata['status'])
          }
          disabled={disabled}
          className={`w-full px-3 py-2 border rounded-md text-sm font-normal transition ${
            errors.status
              ? 'border-red-500 bg-red-50 text-red-900'
              : 'border-gray-300 text-gray-900'
          } ${disabled ? 'bg-gray-100 cursor-not-allowed' : 'hover:border-gray-400 focus:border-blue-500 focus:ring-1 focus:ring-blue-500'}`}
        >
          <option value="draft">Draft - Work in progress</option>
          <option value="published">Published - Active decision</option>
          <option value="archived">Archived - No longer used</option>
        </select>
        {errors.status && (
          <p className="text-xs text-red-600 mt-1">{errors.status}</p>
        )}
        <div className="text-xs text-gray-500 mt-2 space-y-1">
          <p>
            <span className="font-semibold">Draft:</span> Decision is under
            development
          </p>
          <p>
            <span className="font-semibold">Published:</span> Decision is active
            and in use
          </p>
          <p>
            <span className="font-semibold">Archived:</span> Decision is no longer
            used
          </p>
        </div>
      </div>

      {/* Info box */}
      <div className="bg-blue-50 border border-blue-200 rounded px-4 py-3 text-xs text-blue-900">
        <p className="font-semibold mb-1">💡 Tip:</p>
        <p>
          You can update the decision name and description anytime, but changes
          only take effect after saving.
        </p>
      </div>
    </div>
  );
};

export default DecisionMetadataForm;
