// Form save utilities similar to BPMN save functionality

import { FormField, FormMetadata } from '@/app/form-builder/types';
import { flowableFormApiClient } from './api';

export interface FormSaveResult {
  formDefinition: FormDefinition;
  json: string;
  metadata: FormMetadata;
}

export interface FormDefinition {
  id: string;
  name: string;
  key: string;
  version: number;
  description?: string;
  fields: FormField[];
  metadata: FormMetadata;
}

export interface FormValidationError {
  fieldId?: string;
  message: string;
  type: 'error' | 'warning';
}

/**
 * Validates form structure and fields
 */
export const validateForm = (fields: FormField[], metadata: FormMetadata): FormValidationError[] => {
  const errors: FormValidationError[] = [];

  // Validate metadata
  if (!metadata.name || metadata.name.trim().length === 0) {
    errors.push({
      message: 'Form name is required',
      type: 'error'
    });
  }

  if (!metadata.key || metadata.key.trim().length === 0) {
    errors.push({
      message: 'Form key is required',
      type: 'error'
    });
  }

  // Validate form key format (no spaces, special chars)
  if (metadata.key && !/^[a-zA-Z][a-zA-Z0-9_-]*$/.test(metadata.key)) {
    errors.push({
      message: 'Form key must start with a letter and contain only letters, numbers, hyphens, and underscores',
      type: 'error'
    });
  }

  // Validate fields
  if (fields.length === 0) {
    errors.push({
      message: 'Form must contain at least one field',
      type: 'warning'
    });
  }

  const fieldNames = new Set<string>();
  const fieldIds = new Set<string>();

  fields.forEach((field, index) => {
    // Check for duplicate field names
    if (fieldNames.has(field.name)) {
      errors.push({
        fieldId: field.id,
        message: `Duplicate field name: ${field.name}`,
        type: 'error'
      });
    }
    fieldNames.add(field.name);

    // Check for duplicate field IDs
    if (fieldIds.has(field.id)) {
      errors.push({
        fieldId: field.id,
        message: `Duplicate field ID: ${field.id}`,
        type: 'error'
      });
    }
    fieldIds.add(field.id);

    // Validate field properties
    if (!field.name || field.name.trim().length === 0) {
      errors.push({
        fieldId: field.id,
        message: `Field ${index + 1} must have a name`,
        type: 'error'
      });
    }

    if (!field.label || field.label.trim().length === 0) {
      errors.push({
        fieldId: field.id,
        message: `Field ${field.name || index + 1} must have a label`,
        type: 'error'
      });
    }

    // Validate field name format
    if (field.name && !/^[a-zA-Z][a-zA-Z0-9_]*$/.test(field.name)) {
      errors.push({
        fieldId: field.id,
        message: `Field name "${field.name}" must start with a letter and contain only letters, numbers, and underscores`,
        type: 'error'
      });
    }

    // Validate options for select fields
    if (['radio', 'checkbox', 'dropdown', 'multiselect'].includes(field.type)) {
      if (!field.options || field.options.length === 0) {
        errors.push({
          fieldId: field.id,
          message: `Field "${field.name}" must have at least one option`,
          type: 'error'
        });
      } else if (field.options.some(option => !option || option.trim().length === 0)) {
        errors.push({
          fieldId: field.id,
          message: `Field "${field.name}" has empty options`,
          type: 'warning'
        });
      }
    }
  });

  return errors;
};

/**
 * Generates form definition JSON
 */
export const generateFormJSON = (fields: FormField[], metadata: FormMetadata): string => {
  const formDefinition: FormDefinition = {
    id: metadata.id,
    name: metadata.name,
    key: metadata.key,
    version: metadata.version,
    description: metadata.description,
    fields: fields.map(field => ({
      ...field,
      // Ensure consistent field structure
      name: field.name.trim(),
      label: field.label.trim(),
      required: field.required || false,
      ...(field.placeholder && { placeholder: field.placeholder.trim() }),
      ...(field.helpText && { helpText: field.helpText.trim() }),
      ...(field.defaultValue && { defaultValue: field.defaultValue }),
      ...(field.options && { options: field.options.filter(opt => opt && opt.trim().length > 0) }),
      ...(field.validation && { validation: field.validation })
    })),
    metadata: {
      ...metadata,
      lastUpdated: new Date()
    }
  };

  return JSON.stringify(formDefinition, null, 2);
};

/**
 * Converts form to Flowable form definition format
 */
export const convertToFlowableFormat = (fields: FormField[], metadata: FormMetadata) => {
  return {
    id: metadata.id,
    name: metadata.name,
    key: metadata.key,
    version: metadata.version,
    description: metadata.description || '',
    fields: fields.map((field, index) => ({
      id: field.id,
      name: field.name,
      type: mapFieldTypeToFlowable(field.type),
      displayName: field.label,
      placeholder: field.placeholder || '',
      required: field.required || false,
      params: {
        field: {
          id: field.id,
          name: field.name,
          type: field.type,
          required: field.required || false,
          placeholder: field.placeholder || '',
          ...(field.helpText && { helpText: field.helpText }),
          ...(field.defaultValue && { defaultValue: field.defaultValue }),
          ...(field.options && { 
            options: field.options.map((option, optIndex) => ({
              id: `${field.id}_option_${optIndex}`,
              name: option
            }))
          }),
          ...(field.validation && { validation: field.validation })
        }
      },
      layout: {
        row: Math.floor(index / 2),
        column: index % 2
      }
    }))
  };
};

/**
 * Maps form builder field types to Flowable field types
 */
const mapFieldTypeToFlowable = (type: string): string => {
  const typeMap: Record<string, string> = {
    'text': 'text',
    'email': 'text',
    'number': 'integer',
    'password': 'text',
    'textarea': 'multi-line-text',
    'dropdown': 'dropdown',
    'radio': 'radio-buttons',
    'checkbox': 'checkbox',
    'multiselect': 'dropdown',
    'date': 'date',
    'datetime': 'date',
    'boolean': 'boolean',
    'file': 'upload'
  };

  return typeMap[type] || 'text';
};

/**
 * Saves form to the backend using PUT /repository/models/{modelId}/source
 */
export const saveFormToBackend = async (
  fields: FormField[], 
  metadata: FormMetadata,
  options?: {
    saveToRepository?: boolean;
    saveAsTemplate?: boolean;
  }
): Promise<FormSaveResult> => {
  // Validate form before saving
  const errors = validateForm(fields, metadata);
  const hasErrors = errors.some(error => error.type === 'error');

  if (hasErrors) {
    throw new Error(`Form validation failed: ${errors.map(e => e.message).join(', ')}`);
  }

  try {
    const json = generateFormJSON(fields, metadata);
    const formDefinition: FormDefinition = JSON.parse(json);

    // Save to local storage for persistence
    const savedForms = JSON.parse(localStorage.getItem('savedForms') || '[]');
    const existingIndex = savedForms.findIndex((form: any) => form.id === metadata.id);
    
    if (existingIndex >= 0) {
      savedForms[existingIndex] = formDefinition;
    } else {
      savedForms.push(formDefinition);
    }
    
    localStorage.setItem('savedForms', JSON.stringify(savedForms));

    // Save to repository using the same endpoint pattern as BPMN
    if (options?.saveToRepository !== false) { // Default to true
      try {
        // Use the flowable service API client for repository endpoints
        await flowableServiceApiClient.put(`/repository/models/${metadata.id}/source`, json, {
          includeContentType: false // Send as plain text/JSON
        });
        
        console.log('Successfully saved to repository');
      } catch (repositoryError) {
        console.warn('Failed to save to repository:', repositoryError);
        // Don't throw error here, local save was successful
      }
    }

    const result: FormSaveResult = {
      formDefinition,
      json,
      metadata: {
        ...metadata,
        lastUpdated: new Date()
      }
    };

    return result;

  } catch (error) {
    console.error('Error saving form:', error);
    throw new Error(`Failed to save form: ${error instanceof Error ? error.message : 'Unknown error'}`);
  }
};

/**
 * Loads form from backend by ID using GET /repository/models/{modelId}/source
 */
export const loadFormFromBackend = async (formId: string): Promise<FormDefinition | null> => {
  try {
    // Try to load from local storage first
    const savedForms = JSON.parse(localStorage.getItem('savedForms') || '[]');
    const localForm = savedForms.find((form: any) => form.id === formId);

    if (localForm) {
      return localForm;
    }

    // Try to load from repository API (similar to BPMN)
    try {
      const formJson = await flowableServiceApiClient.getText(`/repository/models/${formId}/source`);
      const formDefinition: FormDefinition = JSON.parse(formJson);
      return formDefinition;
    } catch (repositoryError) {
      console.warn('Failed to load from repository:', repositoryError);
    }

    return null;
  } catch (error) {
    console.error('Error loading form:', error);
    return null;
  }
};

/**
 * Converts Flowable form format to our form builder format
 */
const convertFromFlowableFormat = (flowableForm: any): FormDefinition => {
  return {
    id: flowableForm.id,
    name: flowableForm.name,
    key: flowableForm.key,
    version: flowableForm.version || 1,
    description: flowableForm.description,
    fields: flowableForm.fields?.map((field: any) => ({
      id: field.id,
      name: field.name,
      type: mapFlowableTypeToBuilder(field.type),
      label: field.displayName,
      required: field.required || false,
      placeholder: field.placeholder,
      helpText: field.params?.field?.helpText,
      defaultValue: field.params?.field?.defaultValue,
      options: field.params?.field?.options?.map((opt: any) => opt.name),
      validation: field.params?.field?.validation
    })) || [],
    metadata: {
      id: flowableForm.id,
      name: flowableForm.name,
      key: flowableForm.key,
      version: flowableForm.version || 1,
      description: flowableForm.description,
      lastUpdated: new Date()
    }
  };
};

/**
 * Maps Flowable field types back to form builder types
 */
const mapFlowableTypeToBuilder = (type: string): string => {
  const typeMap: Record<string, string> = {
    'text': 'text',
    'integer': 'number',
    'multi-line-text': 'textarea',
    'dropdown': 'dropdown',
    'radio-buttons': 'radio',
    'checkbox': 'checkbox',
    'date': 'date',
    'boolean': 'boolean',
    'upload': 'file'
  };

  return typeMap[type] || 'text';
};

/**
 * Gets list of all saved forms
 */
export const getSavedForms = (): FormDefinition[] => {
  try {
    const savedForms = JSON.parse(localStorage.getItem('savedForms') || '[]');
    return savedForms.sort((a: FormDefinition, b: FormDefinition) => 
      new Date(b.metadata.lastUpdated).getTime() - new Date(a.metadata.lastUpdated).getTime()
    );
  } catch (error) {
    console.error('Error loading saved forms:', error);
    return [];
  }
};

/**
 * Deletes a saved form
 */
export const deleteForm = (formId: string): boolean => {
  try {
    const savedForms = JSON.parse(localStorage.getItem('savedForms') || '[]');
    const filteredForms = savedForms.filter((form: any) => form.id !== formId);
    localStorage.setItem('savedForms', JSON.stringify(filteredForms));
    return true;
  } catch (error) {
    console.error('Error deleting form:', error);
    return false;
  }
};