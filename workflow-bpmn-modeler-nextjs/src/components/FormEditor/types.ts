export interface FormComponent {
  id: string;
  name: string;
  type: string;
  category: 'data-entry' | 'selection' | 'display' | 'container' | 'flowable-work';
  icon: React.ReactNode;
  defaultProperties: Record<string, any>;
  defaultSize: { width: number; height: number };
  description: string;
}

export interface FormElement {
  id: string;
  type: string;
  name: string;
  properties: Record<string, any>;
  position: { x: number; y: number };
  size: { width: number; height: number };
}

export interface ComponentPaletteProps {
  onAddElement: (component: FormComponent, position?: { x: number; y: number }) => void;
}

export interface FormCanvasProps {
  elements: FormElement[];
  selectedElement: FormElement | null;
  onSelectElement: (element: FormElement | null) => void;
  onUpdateElement: (elementId: string, updates: Partial<FormElement>) => void;
  onDeleteElement: (elementId: string) => void;
  onAddElement: (element: FormElement) => void;
}

export interface PropertyPanelProps {
  selectedElement: FormElement | null;
  onUpdateElement: (elementId: string, updates: Partial<FormElement>) => void;
  modelId: string;
  modelName: string;
}
