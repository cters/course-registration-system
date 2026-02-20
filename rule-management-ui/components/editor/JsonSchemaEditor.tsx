/**
 * JSON Schema Editor Component
 * 
 * A code editor for editing JSON schemas with validation and formatting
 */

'use client';

import React, { useState, useCallback } from 'react';

interface JsonSchemaEditorProps {
  label: string;
  value: Record<string, unknown>;
  onChange: (value: Record<string, unknown>) => void;
  disabled?: boolean;
  placeholder?: string;
  error?: string;
  helpText?: string;
}

export const JsonSchemaEditor: React.FC<JsonSchemaEditorProps> = ({
  label,
  value,
  onChange,
  disabled = false,
  placeholder = '{}',
  error,
  helpText,
}) => {
  const [textValue, setTextValue] = useState<string>(
    JSON.stringify(value, null, 2)
  );
  const [validationError, setValidationError] = useState<string | null>(null);
  const [isExpanded, setIsExpanded] = useState(false);

  // Validate and parse JSON
  const handleChange = useCallback((newText: string) => {
    setTextValue(newText);
    
    // Clear validation error if empty
    if (!newText.trim()) {
      setValidationError(null);
      onChange({});
      return;
    }

    try {
      const parsed = JSON.parse(newText);
      setValidationError(null);
      onChange(parsed);
    } catch (err) {
      setValidationError(err instanceof Error ? err.message : 'Invalid JSON');
    }
  }, [onChange]);

  // Format JSON
  const handleFormat = useCallback(() => {
    try {
      const parsed = JSON.parse(textValue);
      const formatted = JSON.stringify(parsed, null, 2);
      setTextValue(formatted);
      setValidationError(null);
      onChange(parsed);
    } catch (err) {
      setValidationError(err instanceof Error ? err.message : 'Invalid JSON');
    }
  }, [textValue, onChange]);

  // Reset to empty object
  const handleClear = useCallback(() => {
    const emptyJson = '{}';
    setTextValue(emptyJson);
    setValidationError(null);
    onChange({});
  }, [onChange]);

  const currentError = error || validationError;

  return (
    <div className="space-y-2">
      {/* Label and controls */}
      <div className="flex items-center justify-between">
        <label className="block text-sm font-medium text-gray-700">
          {label}
        </label>
        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={() => setIsExpanded(!isExpanded)}
            className="text-xs text-blue-600 hover:text-blue-700 font-medium"
            disabled={disabled}
          >
            {isExpanded ? 'Collapse' : 'Expand'}
          </button>
          <button
            type="button"
            onClick={handleFormat}
            className="text-xs text-blue-600 hover:text-blue-700 font-medium"
            disabled={disabled || !textValue.trim()}
          >
            Format
          </button>
          <button
            type="button"
            onClick={handleClear}
            className="text-xs text-gray-600 hover:text-gray-700 font-medium"
            disabled={disabled}
          >
            Clear
          </button>
        </div>
      </div>

      {/* Editor */}
      <div className={`relative ${currentError ? 'border-red-500' : 'border-gray-300'}`}>
        <textarea
          value={textValue}
          onChange={(e) => handleChange(e.target.value)}
          disabled={disabled}
          placeholder={placeholder}
          rows={isExpanded ? 12 : 6}
          className={`w-full px-3 py-2 border rounded-md text-sm font-mono resize-none transition ${
            currentError
              ? 'border-red-500 bg-red-50'
              : 'border-gray-300'
          } ${disabled ? 'bg-gray-100 cursor-not-allowed text-gray-500' : 'hover:border-gray-400 focus:border-blue-500 focus:ring-1 focus:ring-blue-500'}`}
        />
        {textValue.trim() && (
          <div className="absolute bottom-2 right-2 text-xs text-gray-500 bg-white px-2 py-1 rounded border border-gray-200">
            {textValue.split('\n').length} lines
          </div>
        )}
      </div>

      {/* Error message */}
      {currentError && (
        <div className="flex items-start gap-2 bg-red-50 border border-red-200 rounded px-3 py-2">
          <svg className="w-4 h-4 text-red-600 flex-shrink-0 mt-0.5" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
            <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
          </svg>
          <p className="text-xs text-red-600">{currentError}</p>
        </div>
      )}

      {/* Help text */}
      {helpText && !currentError && (
        <p className="text-xs text-gray-500">{helpText}</p>
      )}

      {/* Example hint */}
      {!textValue.trim() && !disabled && (
        <div className="bg-blue-50 border border-blue-200 rounded px-3 py-2">
          <p className="text-xs text-blue-900 font-medium mb-1">💡 Example:</p>
          <pre className="text-xs text-blue-800 font-mono overflow-x-auto">
{`{
  "type": "object",
  "properties": {
    "studentId": { "type": "string" },
    "courseId": { "type": "string" }
  },
  "required": ["studentId", "courseId"]
}`}
          </pre>
        </div>
      )}
    </div>
  );
};

export default JsonSchemaEditor;
