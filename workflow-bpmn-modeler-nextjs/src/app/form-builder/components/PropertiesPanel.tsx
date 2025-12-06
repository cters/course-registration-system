'use client';

import React from 'react';
import { FormField, FormMetadata } from '../types';

interface PropertiesPanelProps {
  selectedField: FormField | null;
  metadata: FormMetadata;
  onFieldUpdate: (fieldId: string, updates: Partial<FormField>) => void;
  onMetadataUpdate: (updates: Partial<FormMetadata>) => void;
}

export default function PropertiesPanel({
  selectedField,
  metadata,
  onFieldUpdate,
  onMetadataUpdate,
}: PropertiesPanelProps) {
  if (selectedField) {
    return (
      <div className="h-full bg-white border-l border-gray-200 overflow-y-auto">
        <div className="p-4">
          <h2 className="text-sm font-semibold text-gray-900 mb-4">
            Field Properties
          </h2>

          {/* Common Section */}
          <div className="mb-6">
            <h3 className="text-xs font-semibold text-gray-500 uppercase tracking-wider mb-3">
              Common
            </h3>
            <div className="space-y-4">
              <div>
                <label className="block text-xs font-medium text-gray-700 mb-1">
                  Name
                </label>
                <input
                  type="text"
                  value={selectedField.name}
                  onChange={(e) =>
                    onFieldUpdate(selectedField.id, { name: e.target.value })
                  }
                  className="w-full px-3 py-2 text-sm border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                />
              </div>

              <div>
                <label className="block text-xs font-medium text-gray-700 mb-1">
                  Label
                </label>
                <input
                  type="text"
                  value={selectedField.label}
                  onChange={(e) =>
                    onFieldUpdate(selectedField.id, { label: e.target.value })
                  }
                  className="w-full px-3 py-2 text-sm border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                />
              </div>

              <div>
                <label className="block text-xs font-medium text-gray-700 mb-1">
                  Placeholder
                </label>
                <input
                  type="text"
                  value={selectedField.placeholder || ''}
                  onChange={(e) =>
                    onFieldUpdate(selectedField.id, {
                      placeholder: e.target.value,
                    })
                  }
                  className="w-full px-3 py-2 text-sm border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                />
              </div>

              <div>
                <label className="block text-xs font-medium text-gray-700 mb-1">
                  Help Text
                </label>
                <textarea
                  value={selectedField.helpText || ''}
                  onChange={(e) =>
                    onFieldUpdate(selectedField.id, {
                      helpText: e.target.value,
                    })
                  }
                  rows={2}
                  className="w-full px-3 py-2 text-sm border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                />
              </div>

              <div className="flex items-center gap-2">
                <input
                  type="checkbox"
                  id="required"
                  checked={selectedField.required || false}
                  onChange={(e) =>
                    onFieldUpdate(selectedField.id, {
                      required: e.target.checked,
                    })
                  }
                  className="w-4 h-4 text-blue-600 border-gray-300 rounded focus:ring-blue-500"
                />
                <label
                  htmlFor="required"
                  className="text-sm text-gray-700 cursor-pointer"
                >
                  Required
                </label>
              </div>

              <div className="flex items-center gap-2">
                <input
                  type="checkbox"
                  id="disabled"
                  checked={selectedField.disabled || false}
                  onChange={(e) =>
                    onFieldUpdate(selectedField.id, {
                      disabled: e.target.checked,
                    })
                  }
                  className="w-4 h-4 text-blue-600 border-gray-300 rounded focus:ring-blue-500"
                />
                <label
                  htmlFor="disabled"
                  className="text-sm text-gray-700 cursor-pointer"
                >
                  Disabled
                </label>
              </div>

              <div className="flex items-center gap-2">
                <input
                  type="checkbox"
                  id="readonly"
                  checked={selectedField.readonly || false}
                  onChange={(e) =>
                    onFieldUpdate(selectedField.id, {
                      readonly: e.target.checked,
                    })
                  }
                  className="w-4 h-4 text-blue-600 border-gray-300 rounded focus:ring-blue-500"
                />
                <label
                  htmlFor="readonly"
                  className="text-sm text-gray-700 cursor-pointer"
                >
                  Read-only
                </label>
              </div>
            </div>
          </div>

          {/* Options Section (for radio, checkbox, dropdown, multiselect) */}
          {(selectedField.type === 'radio' ||
            selectedField.type === 'checkbox' ||
            selectedField.type === 'dropdown' ||
            selectedField.type === 'multiselect') && (
            <div className="mb-6">
              <h3 className="text-xs font-semibold text-gray-500 uppercase tracking-wider mb-3">
                Options
              </h3>
              <div className="space-y-2">
                {selectedField.options?.map((option, idx) => (
                  <div key={idx} className="flex items-center gap-2">
                    <input
                      type="text"
                      value={option}
                      onChange={(e) => {
                        const newOptions = [...(selectedField.options || [])];
                        newOptions[idx] = e.target.value;
                        onFieldUpdate(selectedField.id, {
                          options: newOptions,
                        });
                      }}
                      className="flex-1 px-3 py-1.5 text-sm border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                    />
                    <button
                      onClick={() => {
                        const newOptions = selectedField.options?.filter(
                          (_, i) => i !== idx
                        );
                        onFieldUpdate(selectedField.id, {
                          options: newOptions,
                        });
                      }}
                      className="px-2 py-1 text-sm text-red-600 hover:bg-red-50 rounded"
                    >
                      Remove
                    </button>
                  </div>
                ))}
                <button
                  onClick={() => {
                    const newOptions = [
                      ...(selectedField.options || []),
                      'New option',
                    ];
                    onFieldUpdate(selectedField.id, { options: newOptions });
                  }}
                  className="w-full px-3 py-2 text-sm text-blue-600 border border-blue-300 rounded-md hover:bg-blue-50"
                >
                  + Add option
                </button>
              </div>
            </div>
          )}

          {/* Validation Section */}
          <div className="mb-6">
            <h3 className="text-xs font-semibold text-gray-500 uppercase tracking-wider mb-3">
              Validation
            </h3>
            <div className="space-y-4">
              {selectedField.type === 'number' && (
                <>
                  <div>
                    <label className="block text-xs font-medium text-gray-700 mb-1">
                      Min Value
                    </label>
                    <input
                      type="number"
                      value={selectedField.validation?.min || ''}
                      onChange={(e) =>
                        onFieldUpdate(selectedField.id, {
                          validation: {
                            ...selectedField.validation,
                            min: e.target.value
                              ? Number(e.target.value)
                              : undefined,
                          },
                        })
                      }
                      className="w-full px-3 py-2 text-sm border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                    />
                  </div>
                  <div>
                    <label className="block text-xs font-medium text-gray-700 mb-1">
                      Max Value
                    </label>
                    <input
                      type="number"
                      value={selectedField.validation?.max || ''}
                      onChange={(e) =>
                        onFieldUpdate(selectedField.id, {
                          validation: {
                            ...selectedField.validation,
                            max: e.target.value
                              ? Number(e.target.value)
                              : undefined,
                          },
                        })
                      }
                      className="w-full px-3 py-2 text-sm border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                    />
                  </div>
                </>
              )}

              {(selectedField.type === 'text' ||
                selectedField.type === 'textarea' ||
                selectedField.type === 'email') && (
                <>
                  <div>
                    <label className="block text-xs font-medium text-gray-700 mb-1">
                      Min Length
                    </label>
                    <input
                      type="number"
                      value={selectedField.validation?.minLength || ''}
                      onChange={(e) =>
                        onFieldUpdate(selectedField.id, {
                          validation: {
                            ...selectedField.validation,
                            minLength: e.target.value
                              ? Number(e.target.value)
                              : undefined,
                          },
                        })
                      }
                      className="w-full px-3 py-2 text-sm border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                    />
                  </div>
                  <div>
                    <label className="block text-xs font-medium text-gray-700 mb-1">
                      Max Length
                    </label>
                    <input
                      type="number"
                      value={selectedField.validation?.maxLength || ''}
                      onChange={(e) =>
                        onFieldUpdate(selectedField.id, {
                          validation: {
                            ...selectedField.validation,
                            maxLength: e.target.value
                              ? Number(e.target.value)
                              : undefined,
                          },
                        })
                      }
                      className="w-full px-3 py-2 text-sm border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                    />
                  </div>
                </>
              )}
            </div>
          </div>

          {/* Other Section */}
          <div>
            <h3 className="text-xs font-semibold text-gray-500 uppercase tracking-wider mb-3">
              Other
            </h3>
            <div className="space-y-4">
              <div>
                <label className="block text-xs font-medium text-gray-700 mb-1">
                  Default Value
                </label>
                <input
                  type="text"
                  value={String(selectedField.defaultValue || '')}
                  onChange={(e) =>
                    onFieldUpdate(selectedField.id, {
                      defaultValue: e.target.value,
                    })
                  }
                  className="w-full px-3 py-2 text-sm border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                />
              </div>
            </div>
          </div>
        </div>
      </div>
    );
  }

  // Show form metadata when no field is selected
  return (
    <div className="h-full bg-white border-l border-gray-200 overflow-y-auto">
      <div className="p-4">
        <h2 className="text-sm font-semibold text-gray-900 mb-4">
          Form Properties
        </h2>

        <div className="mb-6">
          <h3 className="text-xs font-semibold text-gray-500 uppercase tracking-wider mb-3">
            Common
          </h3>
          <div className="space-y-4">
            <div>
              <label className="block text-xs font-medium text-gray-700 mb-1">
                Name
              </label>
              <input
                type="text"
                value={metadata.name}
                onChange={(e) =>
                  onMetadataUpdate({ name: e.target.value })
                }
                className="w-full px-3 py-2 text-sm border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              />
            </div>

            <div>
              <label className="block text-xs font-medium text-gray-700 mb-1">
                Key
              </label>
              <input
                type="text"
                value={metadata.key}
                onChange={(e) =>
                  onMetadataUpdate({ key: e.target.value })
                }
                className="w-full px-3 py-2 text-sm border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              />
            </div>

            <div>
              <label className="block text-xs font-medium text-gray-700 mb-1">
                Description
              </label>
              <textarea
                value={metadata.description || ''}
                onChange={(e) =>
                  onMetadataUpdate({ description: e.target.value })
                }
                rows={3}
                className="w-full px-3 py-2 text-sm border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
              />
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

