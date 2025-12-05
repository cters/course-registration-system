'use client';

import React from 'react';
import { useDroppable } from '@dnd-kit/core';
import {
  useSortable,
  SortableContext,
  verticalListSortingStrategy,
} from '@dnd-kit/sortable';
import { CSS } from '@dnd-kit/utilities';
import { GripVertical } from 'lucide-react';
import { FormField, FormMetadata } from '../types';
import FormFieldPreview from './FormFieldPreview';

interface SortableFieldItemProps {
  field: FormField;
  isSelected: boolean;
  onSelect: () => void;
}

function SortableFieldItem({
  field,
  isSelected,
  onSelect,
}: SortableFieldItemProps) {
  const {
    attributes,
    listeners,
    setNodeRef,
    transform,
    transition,
    isDragging,
  } = useSortable({ id: field.id });

  const style = {
    transform: CSS.Transform.toString(transform),
    transition,
    opacity: isDragging ? 0.5 : 1,
  };

  return (
    <div
      ref={setNodeRef}
      style={style}
      className="flex items-start gap-2 group"
    >
      <div
        {...attributes}
        {...listeners}
        className="mt-2 p-1 cursor-grab active:cursor-grabbing text-gray-400 hover:text-gray-600 opacity-0 group-hover:opacity-100 transition-opacity"
      >
        <GripVertical className="w-4 h-4" />
      </div>
      <div className="flex-1" onClick={onSelect}>
        <FormFieldPreview
          field={field}
          isSelected={isSelected}
          onClick={onSelect}
        />
      </div>
    </div>
  );
}

interface FormCanvasProps {
  metadata: FormMetadata;
  fields: FormField[];
  selectedFieldId: string | null;
  onFieldSelect: (fieldId: string | null) => void;
  onFieldsReorder?: (fields: FormField[]) => void;
}

export default function FormCanvas({
  metadata,
  fields,
  selectedFieldId,
  onFieldSelect,
}: FormCanvasProps) {
  const { setNodeRef, isOver } = useDroppable({
    id: 'form-canvas',
  });

  const fieldIds = fields.map((f) => f.id);

  return (
    <div className="h-full bg-gray-100 overflow-y-auto">
      <div className="p-6">
        {/* Form Header */}
        <div className="mb-6 bg-white rounded-lg shadow-sm border border-gray-200 p-6">
          <div className="flex items-start justify-between mb-4">
            <div>
              <h1 className="text-2xl font-semibold text-gray-900 mb-1">
                {metadata.name}
              </h1>
              <p className="text-sm text-gray-500">Key: {metadata.key}</p>
            </div>
            <div className="text-right">
              <div className="text-sm text-gray-500">Version</div>
              <div className="text-lg font-semibold text-gray-900">
                {metadata.version}
              </div>
            </div>
          </div>
          <div className="pt-4 border-t border-gray-200">
            <div className="text-xs text-gray-500">
              Last updated:{' '}
              {metadata.lastUpdated.toLocaleDateString('en-US', {
                year: 'numeric',
                month: 'long',
                day: 'numeric',
                hour: '2-digit',
                minute: '2-digit',
              })}
            </div>
            {metadata.description && (
              <div className="mt-2 text-sm text-gray-600">
                {metadata.description}
              </div>
            )}
          </div>
        </div>

        {/* Form Preview Card */}
        <div
          ref={setNodeRef}
          className={`
            bg-white rounded-lg shadow-sm border-2 border-dashed p-8 min-h-[400px]
            ${isOver ? 'border-blue-400 bg-blue-50' : 'border-gray-300'}
            transition-colors
          `}
        >
          {fields.length === 0 ? (
            <div className="flex flex-col items-center justify-center h-64 text-center">
              <div className="text-gray-400 mb-2">
                <svg
                  className="w-16 h-16 mx-auto"
                  fill="none"
                  stroke="currentColor"
                  viewBox="0 0 24 24"
                >
                  <path
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    strokeWidth={2}
                    d="M12 6v6m0 0v6m0-6h6m-6 0H6"
                  />
                </svg>
              </div>
              <p className="text-gray-500 font-medium mb-1">
                Drop form fields here
              </p>
              <p className="text-sm text-gray-400">
                Drag fields from the palette on the left
              </p>
            </div>
          ) : (
            <SortableContext
              items={fieldIds}
              strategy={verticalListSortingStrategy}
            >
              <div className="space-y-4">
                {fields.map((field) => (
                  <SortableFieldItem
                    key={field.id}
                    field={field}
                    isSelected={selectedFieldId === field.id}
                    onSelect={() =>
                      onFieldSelect(
                        selectedFieldId === field.id ? null : field.id
                      )
                    }
                  />
                ))}
              </div>
            </SortableContext>
          )}
        </div>
      </div>
    </div>
  );
}

