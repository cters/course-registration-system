"use client";

import React, { useState } from "react";
import { useSearchParams } from "next/navigation";
import {
  DndContext,
  DragOverlay,
  closestCenter,
  KeyboardSensor,
  PointerSensor,
  useSensor,
  useSensors,
  DragEndEvent,
  DragStartEvent,
  DragOverEvent,
} from "@dnd-kit/core";
import { arrayMove, sortableKeyboardCoordinates } from "@dnd-kit/sortable";
import FormBuilderLayout from "@/app/form-builder/components/FormBuilderLayout";
import {
  FormField,
  FormMetadata,
  PaletteElement,
} from "@/app/form-builder/types";
import { paletteElements } from "@/app/form-builder/mockData";

export default function FormEditorPage() {
  const searchParams = useSearchParams();
  const modelId = searchParams.get("modelId") || "form-model-1";
  const modelName = searchParams.get("modelName") || "form1";

  // Initialize form state based on URL parameters
  const [fields, setFields] = useState<FormField[]>([]);
  const [metadata, setMetadata] = useState<FormMetadata>({
    id: modelId,
    name: modelName,
    key: modelName.toLowerCase().replace(/\s+/g, "-"),
    version: 1,
    lastUpdated: new Date(),
    description: `Form: ${modelName}`,
  });
  const [selectedFieldId, setSelectedFieldId] = useState<string | null>(null);
  const [activeId, setActiveId] = useState<string | null>(null);

  const sensors = useSensors(
    useSensor(PointerSensor),
    useSensor(KeyboardSensor, {
      coordinateGetter: sortableKeyboardCoordinates,
    })
  );

  // Counter for generating unique field names (to avoid hydration issues)
  const [fieldCounter, setFieldCounter] = useState(1);

  // Generate a unique ID for new fields (stable across SSR/client)
  const generateFieldId = () => {
    const counter = fieldCounter;
    setFieldCounter(prev => prev + 1);
    return `field_${counter}`;
  };

  // Generate a valid field name (starts with letter, only letters, numbers, underscores)
  const generateFieldName = (elementType: string): string => {
    const counter = fieldCounter;
    setFieldCounter(prev => prev + 1);
    
    // Ensure the name starts with a letter and contains only valid characters
    const typeName = elementType.replace(/[^a-zA-Z0-9]/g, ''); // Remove special chars
    const validTypeName = typeName.charAt(0).match(/[a-zA-Z]/) 
      ? typeName 
      : `field_${typeName}`;
    
    return `${validTypeName}_${counter}`;
  };

  // Create a new field from a palette element
  const createFieldFromPalette = (element: PaletteElement): FormField => {
    const baseField: FormField = {
      id: generateFieldId(),
      type: element.type,
      name: generateFieldName(element.type),
      label: element.label,
      required: false,
    };

    // Add default options for selection fields
    if (
      element.type === "radio" ||
      element.type === "checkbox" ||
      element.type === "dropdown" ||
      element.type === "multiselect"
    ) {
      baseField.options = ["Option 1", "Option 2", "Option 3"];
    }

    return baseField;
  };

  const handleDragStart = (event: DragStartEvent) => {
    setActiveId(event.active.id as string);
  };

  const handleDragOver = (_event: DragOverEvent) => {
    // Handle drag over logic if needed
  };

  const handleDragEnd = (event: DragEndEvent) => {
    const { active, over } = event;

    if (!over) {
      setActiveId(null);
      return;
    }

    // Check if dragging from palette
    const activeData = active.data.current;
    if (activeData?.type === "palette") {
      // Dropping a new field from palette
      if (over.id === "form-canvas") {
        const newField = createFieldFromPalette(activeData.element);
        setFields([...fields, newField]);
        setSelectedFieldId(newField.id);
      }
    } else {
      // Reordering existing fields
      if (active.id !== over.id) {
        const oldIndex = fields.findIndex((f) => f.id === active.id);
        const newIndex = fields.findIndex((f) => f.id === over.id);

        if (oldIndex !== -1 && newIndex !== -1) {
          setFields(arrayMove(fields, oldIndex, newIndex));
        }
      }
    }

    setActiveId(null);
  };

  const handleFieldSelect = (fieldId: string | null) => {
    setSelectedFieldId(fieldId);
  };

  const handleFieldUpdate = (fieldId: string, updates: Partial<FormField>) => {
    setFields(
      fields.map((field) =>
        field.id === fieldId ? { ...field, ...updates } : field
      )
    );
  };

  const handleFieldsReorder = (newFields: FormField[]) => {
    setFields(newFields);
  };

  const handleMetadataUpdate = (updates: Partial<FormMetadata>) => {
    setMetadata({ ...metadata, ...updates });
  };

  const handleFieldDelete = (fieldId: string) => {
    setFields(fields.filter((field) => field.id !== fieldId));
    // Clear selection if the deleted field was selected
    if (selectedFieldId === fieldId) {
      setSelectedFieldId(null);
    }
  };

  const getActiveElement = (): PaletteElement | null => {
    if (!activeId) return null;
    return paletteElements.find((el) => el.id === activeId) || null;
  };

  return (
    <DndContext
      sensors={sensors}
      collisionDetection={closestCenter}
      onDragStart={handleDragStart}
      onDragOver={handleDragOver}
      onDragEnd={handleDragEnd}
    >
      <FormBuilderLayout
        paletteElements={paletteElements}
        fields={fields}
        metadata={metadata}
        selectedFieldId={selectedFieldId}
        onFieldSelect={handleFieldSelect}
        onFieldUpdate={handleFieldUpdate}
        onFieldsReorder={handleFieldsReorder}
        onMetadataUpdate={handleMetadataUpdate}
        onFieldDelete={handleFieldDelete}
      />

      <DragOverlay>
        {activeId ? (
          <div className="bg-white p-3 rounded-md shadow-lg border border-gray-200 flex items-center gap-3">
            {getActiveElement() && (
              <>
                <span className="text-sm text-gray-700 font-medium">
                  {getActiveElement()?.label}
                </span>
              </>
            )}
          </div>
        ) : null}
      </DragOverlay>
    </DndContext>
  );
}
