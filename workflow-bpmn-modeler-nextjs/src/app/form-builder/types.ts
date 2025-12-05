// TypeScript data models for the form builder

export type FieldType = 
  | 'text'
  | 'number'
  | 'email'
  | 'password'
  | 'textarea'
  | 'date'
  | 'datetime'
  | 'boolean'
  | 'radio'
  | 'checkbox'
  | 'dropdown'
  | 'multiselect'
  | 'file'
  | 'rich-text';

export interface PaletteElement {
  id: string;
  type: FieldType;
  label: string;
  icon: string; // Icon name for lucide-react
  group: string; // Group name like "Data entry", "Selection", etc.
}

export interface FormField {
  id: string;
  type: FieldType;
  name: string;
  label: string;
  required?: boolean;
  placeholder?: string;
  defaultValue?: string | number | boolean;
  options?: string[]; // For radio, checkbox, dropdown, multiselect
  validation?: {
    min?: number;
    max?: number;
    minLength?: number;
    maxLength?: number;
    pattern?: string;
  };
  helpText?: string;
  disabled?: boolean;
  readonly?: boolean;
}

export interface FormOutcome {
  id: string;
  name: string;
  label: string;
}

export interface FormMetadata {
  id: string;
  name: string;
  key: string;
  version: number;
  lastUpdated: Date;
  description?: string;
}

