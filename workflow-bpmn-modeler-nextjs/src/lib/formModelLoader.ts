// Form model source loader - similar to BPMN but for form visualization

import { flowableServiceApiClient } from './api';
import { FormField, FormMetadata } from '@/app/form-builder/types';

export interface FormModelSource {
  id: string;
  name: string;
  key: string;
  category?: string;
  version: number;
  description?: string;
  source: string; // JSON form definition
  lastUpdated?: string;
  createdBy?: string;
  tenantId?: string;
}

export interface ParsedFormModel {
  metadata: FormMetadata;
  fields: FormField[];
  rawSource: string;
  modelInfo: FormModelSource;
}

/**
 * Gets form model source from repository (similar to BPMN)
 */
export const getFormModelSource = async (modelId: string): Promise<FormModelSource | null> => {
  try {
    console.log(`Loading form model source for ID: ${modelId}`);
    
    // Get model metadata first
    const modelInfo = await flowableServiceApiClient.get(`/repository/models/${modelId}`);
    console.log('Form model info:', modelInfo);
    
    // Get model source
    const source = await flowableServiceApiClient.getText(`/repository/models/${modelId}/source`);
    console.log('Form model source length:', source.length);
    
    const formModelSource: FormModelSource = {
      id: modelInfo.id,
      name: modelInfo.name,
      key: modelInfo.key,
      category: modelInfo.category,
      version: modelInfo.version,
      description: modelInfo.metaInfo || modelInfo.description,
      source: source,
      lastUpdated: modelInfo.lastUpdated,
      createdBy: modelInfo.createdBy,
      tenantId: modelInfo.tenantId,
    };
    
    return formModelSource;
  } catch (error) {
    console.error('Error loading form model source:', error);
    return null;
  }
};

/**
 * Parses form model source into form builder format
 */
export const parseFormModelSource = (modelSource: FormModelSource): ParsedFormModel | null => {
  try {
    console.log('Parsing form model source...');
    
    // Try to parse as JSON form definition
    let formDefinition;
    try {
      formDefinition = JSON.parse(modelSource.source);
    } catch (parseError) {
      console.warn('Failed to parse as JSON, trying to extract form data from XML/other format');
      // Handle other formats if needed (e.g., XML form definitions)
      return null;
    }
    
    // Extract metadata
    const metadata: FormMetadata = {
      id: modelSource.id,
      name: modelSource.name,
      key: modelSource.key,
      version: modelSource.version,
      description: modelSource.description || formDefinition.description,
      lastUpdated: modelSource.lastUpdated ? new Date(modelSource.lastUpdated) : new Date(),
    };
    
    // Extract fields
    const fields: FormField[] = formDefinition.fields || [];
    
    // Validate and sanitize fields
    const validatedFields = fields.map((field, index) => ({
      id: field.id || `field_${index + 1}`,
      type: field.type || 'text',
      name: field.name || `field_${index + 1}`,
      label: field.label || `Field ${index + 1}`,
      required: Boolean(field.required),
      placeholder: field.placeholder || '',
      helpText: field.helpText || '',
      defaultValue: field.defaultValue,
      options: field.options || undefined,
      validation: field.validation || undefined,
    }));
    
    const parsedModel: ParsedFormModel = {
      metadata,
      fields: validatedFields,
      rawSource: modelSource.source,
      modelInfo: modelSource,
    };
    
    console.log('Parsed form model:', {
      metadata,
      fieldsCount: validatedFields.length,
      sourceLength: modelSource.source.length
    });
    
    return parsedModel;
  } catch (error) {
    console.error('Error parsing form model source:', error);
    return null;
  }
};

/**
 * Gets all form models from repository
 */
export const getFormModels = async (params?: {
  category?: string;
  nameLike?: string;
  keyLike?: string;
  tenantId?: string;
  latest?: boolean;
  size?: number;
  start?: number;
}): Promise<FormModelSource[]> => {
  try {
    console.log('Loading form models with params:', params);
    
    const queryParams = {
      ...params,
      // Filter for form models (you might need to adjust based on your categorization)
      category: params?.category || 'form',
      latest: params?.latest !== false, // Default to latest versions
    };
    
    const response = await flowableServiceApiClient.get('/repository/models', queryParams);
    const models = response.data || [];
    
    console.log(`Found ${models.length} form models`);
    
    // Map to FormModelSource objects
    const formModels: FormModelSource[] = models.map((model: any) => ({
      id: model.id,
      name: model.name,
      key: model.key,
      category: model.category,
      version: model.version,
      description: model.metaInfo || model.description,
      source: '', // Source not included in list response
      lastUpdated: model.lastUpdated,
      createdBy: model.createdBy,
      tenantId: model.tenantId,
    }));
    
    return formModels;
  } catch (error) {
    console.error('Error loading form models:', error);
    return [];
  }
};

/**
 * Creates a new form model in repository
 */
export const createFormModel = async (params: {
  name: string;
  key: string;
  description?: string;
  category?: string;
}): Promise<FormModelSource | null> => {
  try {
    console.log('Creating new form model:', params);
    
    const modelData = {
      name: params.name,
      key: params.key,
      metaInfo: params.description || '',
      category: params.category || 'form',
    };
    
    const createdModel = await flowableServiceApiClient.post('/repository/models', modelData);
    
    const formModel: FormModelSource = {
      id: createdModel.id,
      name: createdModel.name,
      key: createdModel.key,
      category: createdModel.category,
      version: createdModel.version || 1,
      description: createdModel.metaInfo,
      source: '',
      lastUpdated: createdModel.lastUpdated,
      createdBy: createdModel.createdBy,
      tenantId: createdModel.tenantId,
    };
    
    console.log('Created form model:', formModel);
    return formModel;
  } catch (error) {
    console.error('Error creating form model:', error);
    return null;
  }
};

/**
 * Updates form model metadata
 */
export const updateFormModel = async (
  modelId: string, 
  updates: {
    name?: string;
    description?: string;
    category?: string;
  }
): Promise<FormModelSource | null> => {
  try {
    console.log('Updating form model metadata:', modelId, updates);
    
    const updateData = {
      name: updates.name,
      metaInfo: updates.description,
      category: updates.category,
    };
    
    const updatedModel = await flowableServiceApiClient.put(`/repository/models/${modelId}`, updateData);
    
    const formModel: FormModelSource = {
      id: updatedModel.id,
      name: updatedModel.name,
      key: updatedModel.key,
      category: updatedModel.category,
      version: updatedModel.version,
      description: updatedModel.metaInfo,
      source: '',
      lastUpdated: updatedModel.lastUpdated,
      createdBy: updatedModel.createdBy,
      tenantId: updatedModel.tenantId,
    };
    
    console.log('Updated form model:', formModel);
    return formModel;
  } catch (error) {
    console.error('Error updating form model:', error);
    return null;
  }
};

/**
 * Deletes a form model
 */
export const deleteFormModel = async (modelId: string): Promise<boolean> => {
  try {
    console.log('Deleting form model:', modelId);
    
    await flowableServiceApiClient.delete(`/repository/models/${modelId}`);
    
    console.log('Form model deleted successfully');
    return true;
  } catch (error) {
    console.error('Error deleting form model:', error);
    return false;
  }
};

/**
 * Converts form builder data to repository model format
 */
export const convertToRepositoryFormat = (
  fields: FormField[], 
  metadata: FormMetadata
): string => {
  const formDefinition = {
    id: metadata.id,
    name: metadata.name,
    key: metadata.key,
    version: metadata.version,
    description: metadata.description,
    type: 'form', // Identify as form model
    fields: fields.map(field => ({
      id: field.id,
      type: field.type,
      name: field.name,
      label: field.label,
      required: field.required,
      placeholder: field.placeholder,
      helpText: field.helpText,
      defaultValue: field.defaultValue,
      options: field.options,
      validation: field.validation,
    })),
    metadata: {
      ...metadata,
      lastUpdated: new Date().toISOString(),
    },
  };
  
  return JSON.stringify(formDefinition, null, 2);
};