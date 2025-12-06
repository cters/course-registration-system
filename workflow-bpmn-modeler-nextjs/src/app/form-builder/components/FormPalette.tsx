'use client';

import React from 'react';
import { useDraggable } from '@dnd-kit/core';
import * as Icons from 'lucide-react';
import { PaletteElement } from '../types';

interface DraggablePaletteItemProps {
  element: PaletteElement;
}

function DraggablePaletteItem({ element }: DraggablePaletteItemProps) {
  const { attributes, listeners, setNodeRef, transform, isDragging } =
    useDraggable({
      id: element.id,
      data: {
        type: 'palette',
        element,
      },
    });

  const style = transform
    ? {
        transform: `translate3d(${transform.x}px, ${transform.y}px, 0)`,
      }
    : undefined;

  const IconComponent =
    (Icons[element.icon as keyof typeof Icons] as React.ComponentType<{
      className?: string;
    }>) || Icons.Type;

  return (
    <div
      ref={setNodeRef}
      style={style}
      {...listeners}
      {...attributes}
      className={`
        flex items-center gap-3 p-3 rounded-md cursor-grab active:cursor-grabbing
        hover:bg-gray-50 border border-transparent hover:border-gray-200
        transition-colors
        ${isDragging ? 'opacity-50' : ''}
      `}
    >
      <IconComponent className="w-5 h-5 text-gray-500 flex-shrink-0" />
      <span className="text-sm text-gray-700 font-medium">{element.label}</span>
    </div>
  );
}

interface FormPaletteProps {
  elements: PaletteElement[];
}

export default function FormPalette({ elements }: FormPaletteProps) {
  const groupedElements = elements.reduce(
    (acc, element) => {
      if (!acc[element.group]) {
        acc[element.group] = [];
      }
      acc[element.group].push(element);
      return acc;
    },
    {} as Record<string, PaletteElement[]>
  );

  return (
    <div className="h-full bg-gray-50 border-r border-gray-200 overflow-y-auto">
      <div className="p-4">
        <h2 className="text-xs font-semibold text-gray-500 uppercase tracking-wider mb-4">
          Form Fields
        </h2>

        {Object.entries(groupedElements).map(([groupName, groupElements]) => (
          <div key={groupName} className="mb-6">
            <h3 className="text-xs font-semibold text-gray-600 mb-2 px-1">
              {groupName}
            </h3>
            <div className="space-y-1">
              {groupElements.map((element) => (
                <DraggablePaletteItem key={element.id} element={element} />
              ))}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

