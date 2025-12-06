// Mock data for the form builder

import { PaletteElement, FormField, FormMetadata } from './types';

export const paletteElements: PaletteElement[] = [
  // Data entry group
  {
    id: 'palette-text',
    type: 'text',
    label: 'Text',
    icon: 'Type',
    group: 'Data entry',
  },
  {
    id: 'palette-number',
    type: 'number',
    label: 'Number',
    icon: 'Hash',
    group: 'Data entry',
  },
  {
    id: 'palette-email',
    type: 'email',
    label: 'Email',
    icon: 'Mail',
    group: 'Data entry',
  },
  {
    id: 'palette-password',
    type: 'password',
    label: 'Password',
    icon: 'Lock',
    group: 'Data entry',
  },
  {
    id: 'palette-textarea',
    type: 'textarea',
    label: 'Textarea',
    icon: 'FileText',
    group: 'Data entry',
  },
  {
    id: 'palette-date',
    type: 'date',
    label: 'Date',
    icon: 'Calendar',
    group: 'Data entry',
  },
  {
    id: 'palette-datetime',
    type: 'datetime',
    label: 'Date & Time',
    icon: 'CalendarClock',
    group: 'Data entry',
  },
  // Selection group
  {
    id: 'palette-radio',
    type: 'radio',
    label: 'Radio buttons',
    icon: 'Circle',
    group: 'Selection',
  },
  {
    id: 'palette-checkbox',
    type: 'checkbox',
    label: 'Checkbox',
    icon: 'CheckSquare',
    group: 'Selection',
  },
  {
    id: 'palette-dropdown',
    type: 'dropdown',
    label: 'Dropdown',
    icon: 'ChevronDown',
    group: 'Selection',
  },
  {
    id: 'palette-multiselect',
    type: 'multiselect',
    label: 'Multi-select',
    icon: 'List',
    group: 'Selection',
  },
  {
    id: 'palette-boolean',
    type: 'boolean',
    label: 'Boolean',
    icon: 'ToggleLeft',
    group: 'Selection',
  },
  // Other group
  {
    id: 'palette-file',
    type: 'file',
    label: 'File upload',
    icon: 'Upload',
    group: 'Other',
  },
  {
    id: 'palette-rich-text',
    type: 'rich-text',
    label: 'Rich text',
    icon: 'AlignLeft',
    group: 'Other',
  },
];

export const initialFormFields: FormField[] = [
  {
    id: 'field-1',
    type: 'text',
    name: 'firstName',
    label: 'First Name',
    required: true,
    placeholder: 'Enter your first name',
  },
  {
    id: 'field-2',
    type: 'text',
    name: 'lastName',
    label: 'Last Name',
    required: true,
    placeholder: 'Enter your last name',
  },
  {
    id: 'field-3',
    type: 'email',
    name: 'email',
    label: 'Email Address',
    required: true,
    placeholder: 'example@email.com',
  },
];

export const initialFormMetadata: FormMetadata = {
  id: 'form-1',
  name: 'Sample Form',
  key: 'sample-form',
  version: 1,
  lastUpdated: new Date(),
  description: 'A sample form for demonstration',
};

