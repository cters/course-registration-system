/**
 * DMN Import Service
 * Handles the two-step DMN import process:
 * 1. Create a DMN model via POST /repository/models
 * 2. Upload the DMN XML source via PUT /repository/models/{modelId}/source
 */

import { flowableServiceApiClient } from './api';

// Basic auth helper for multipart requests
const getAuthHeaders = () => {
  const username = process.env.NEXT_PUBLIC_FLOWABLE_USERNAME || 'rest-admin';
  const password = process.env.NEXT_PUBLIC_FLOWABLE_PASSWORD || 'test';
  const credentials = btoa(`${username}:${password}`);
  return {
    'Authorization': `Basic ${credentials}`,
  };
};

/**
 * Validate if the content is valid XML and contains DMN elements
 */
export const validateDmnXml = (xmlContent: string): { isValid: boolean; error?: string } => {
  try {
    const parser = new DOMParser();
    const xmlDoc = parser.parseFromString(xmlContent, 'text/xml');
    
    // Check for XML parsing errors
    if (xmlDoc.getElementsByTagName('parsererror').length > 0) {
      return { isValid: false, error: 'Invalid XML format' };
    }
    
    // Check for DMN root element
    const rootElement = xmlDoc.documentElement.tagName;
    if (rootElement !== 'definitions') {
      return { isValid: false, error: 'Not a valid DMN file - missing <definitions> root element' };
    }
    
    // Check for xmlns attribute (DMN namespace)
    // Accept both shorthand "dmn" and full URLs like "https://www.omg.org/spec/DMN/..."
    const xmlns = xmlDoc.documentElement.getAttribute('xmlns');
    if (!xmlns) {
      return { isValid: false, error: 'Not a valid DMN file - missing xmlns attribute' };
    }
    
    // Check if it's a DMN namespace (either contains "dmn" or is an OMG DMN URL)
    const isDmnNamespace = xmlns.toLowerCase().includes('dmn') || 
                          xmlns.includes('omg.org/spec/DMN') ||
                          xmlns.includes('www.omg.org/spec/DMN');
    
    if (!isDmnNamespace) {
      return { isValid: false, error: `Not a valid DMN file - invalid xmlns: ${xmlns}` };
    }
    
    return { isValid: true };
  } catch (error) {
    return { isValid: false, error: 'Failed to parse XML: ' + (error instanceof Error ? error.message : 'Unknown error') };
  }
};

/**
 * Detect if the DMN XML contains a Decision Service
 * Returns 'decisionservice' if it contains <decisionService>, otherwise 'dmn'
 */
export const detectDmnCategory = (xmlContent: string): 'dmn' | 'decisionservice' => {
  try {
    const parser = new DOMParser();
    const xmlDoc = parser.parseFromString(xmlContent, 'text/xml');
    
    // Check for decisionService elements
    const decisionServices = xmlDoc.getElementsByTagName('decisionService');
    if (decisionServices && decisionServices.length > 0) {
      return 'decisionservice';
    }
    
    return 'dmn';
  } catch (error) {
    // If parsing fails, default to 'dmn'
    return 'dmn';
  }
};

/**
 * Parse error response from Flowable API
 */
export const parseFlowableError = (errorText: string, statusCode: number): string => {
  try {
    // Try to parse as JSON first
    const errorJson = JSON.parse(errorText);
    if (errorJson.message) {
      return errorJson.message;
    }
  } catch {
    // Not JSON, continue with text parsing
  }

  // Check for common Flowable error patterns
  if (errorText.includes('already exists')) {
    return errorText;
  }

  if (statusCode === 409) {
    // 409 Conflict - likely a duplicate key error
    return 'Model with this key already exists. Please use a different key.';
  }

  if (statusCode === 400) {
    return `Invalid request: ${errorText}`;
  }

  if (statusCode === 401) {
    return 'Unauthorized: Please check your credentials';
  }

  if (statusCode === 403) {
    return 'Forbidden: You do not have permission to create models';
  }

  if (statusCode === 500) {
    return 'Server error: Please try again later';
  }

  return errorText || 'Unknown error occurred';
};

/**
 * Check if error is a duplicate key error
 */
export const isDuplicateKeyError = (error: Error): boolean => {
  const message = error.message.toLowerCase();
  return message.includes('already exists') || 
         message.includes('duplicate') ||
         message.includes('409');
};

/**
 * Generate a unique model key by appending a timestamp or counter
 */
export const generateUniqueModelKey = (baseKey: string): string => {
  const timestamp = Date.now().toString().slice(-6);
  return `${baseKey}-${timestamp}`;
};

/**
 * Check if a DMN model key already exists in the repository
 */
export const checkModelKeyExists = async (modelKey: string): Promise<boolean> => {
  try {
    const response = await fetch(
      `${window.location.origin}/api/flowable/service/repository/models?key=${encodeURIComponent(modelKey)}`,
      {
        method: 'GET',
        headers: {
          ...getAuthHeaders(),
          'Content-Type': 'application/json',
        },
      }
    );

    if (!response.ok) {
      // If API call fails, we'll let the creation attempt and handle the error there
      console.warn('Failed to check model key existence:', response.status);
      return false;
    }

    const data = await response.json();
    // If data contains any models with this key, it exists
    return data.data && data.data.length > 0;
  } catch (error) {
    console.warn('Error checking model key:', error);
    return false;
  }
};

/**
 * Format the duplicate key error message
 */
export const formatDuplicateKeyMessage = (key: string): string => {
  return `DMN model with key ${key} already exists in the default workspace`;
};

/**
 * Extract model name from filename (without extension)
 */
export const extractModelNameFromFilename = (filename: string): string => {
  // Remove file extension
  return filename.replace(/\.[^/.]+$/, '');
};

/**
 * Generate model key from model name
 * Converts to lowercase and replaces spaces/special chars with hyphens
 */
export const generateModelKey = (modelName: string): string => {
  return modelName
    .toLowerCase()
    .trim()
    .replace(/\s+/g, '-')           // Replace spaces with hyphens
    .replace(/[^a-z0-9\-_]/g, '')   // Remove special characters except hyphens and underscores
    .replace(/^-+|-+$/g, '');        // Remove leading/trailing hyphens
};

/**
 * Interface for model creation payload
 */
export interface DmnModelCreatePayload {
  name: string;
  key: string;
  category?: string; // Set to 'dmn' for DMN models
  description?: string | null;
  tags?: string[];
  type: 'dmn';
}

/**
 * Interface for created model response
 */
export interface DmnModelResponse {
  id: string;
  name: string;
  key: string;
  category?: string;
  description?: string | null;
  type: string;
  createTime: string;
  lastUpdateTime: string;
  version: number;
  tenantId?: string;
}

/**
 * Step 1: Create a DMN model in Flowable repository
 * POST /repository/models
 */
export const createDmnModel = async (
  payload: DmnModelCreatePayload
): Promise<DmnModelResponse> => {
  try {
    const response = await fetch(`${window.location.origin}/api/flowable/service/repository/models`, {
      method: 'POST',
      headers: {
        ...getAuthHeaders(),
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(payload),
    });

    if (!response.ok) {
      const errorText = await response.text();
      const parsedError = parseFlowableError(errorText, response.status);
      const error = new Error(parsedError);
      (error as any).statusCode = response.status;
      (error as any).isDuplicateKey = response.status === 409 || errorText.includes('already exists');
      throw error;
    }

    const createdModel: DmnModelResponse = await response.json();
    return createdModel;
  } catch (error) {
    if (error instanceof Error) {
      throw error;
    }
    throw new Error(`Model creation failed: ${error instanceof Error ? error.message : 'Unknown error'}`);
  }
};

/**
 * Step 2: Upload DMN XML source to the created model
 * PUT /repository/models/{modelId}/source
 */
export const uploadDmnSource = async (
  modelId: string,
  xmlContent: string,
  filename?: string
): Promise<void> => {
  try {
    // Create FormData for multipart/form-data submission
    const formData = new FormData();
    
    // Create a Blob from the XML content
    const blob = new Blob([xmlContent], { type: 'application/xml' });
    formData.append('file', blob, filename || 'model.dmn');

    const response = await fetch(
      `${window.location.origin}/api/flowable/service/repository/models/${modelId}/source`,
      {
        method: 'PUT',
        headers: getAuthHeaders(),
        body: formData,
      }
    );

    if (!response.ok) {
      const errorText = await response.text();
      throw new Error(`Failed to upload source: ${response.status} - ${errorText}`);
    }
  } catch (error) {
    throw new Error(`Source upload failed: ${error instanceof Error ? error.message : 'Unknown error'}`);
  }
};

/**
 * Complete DMN import flow (2-step process)
 * 1. Check if key already exists
 * 2. Creates model via POST /repository/models
 * 3. Uploads XML via PUT /repository/models/{modelId}/source
 */
export const importDmnFile = async (options: {
  xmlContent: string;
  modelName: string;
  modelKey: string;
  description?: string;
  filename?: string;
}): Promise<DmnModelResponse> => {
  try {
    // Step 0: Check if model key already exists
    const keyExists = await checkModelKeyExists(options.modelKey);
    if (keyExists) {
      const error = new Error(formatDuplicateKeyMessage(options.modelKey));
      (error as any).isDuplicateKey = true;
      throw error;
    }

    // Detect if this is a Decision Service or regular DMN
    const category = detectDmnCategory(options.xmlContent);

    // Step 1: Create the model
    const modelPayload: DmnModelCreatePayload = {
      name: options.modelName,
      key: options.modelKey,
      category: category, // Auto-detect: 'dmn' or 'decisionservice'
      description: options.description || null,
      tags: [],
      type: 'dmn',
    };

    const createdModel = await createDmnModel(modelPayload);
    console.log('✅ DMN model created:', createdModel.id);

    // Step 2: Upload the XML source
    await uploadDmnSource(createdModel.id, options.xmlContent, options.filename);
    console.log('✅ DMN source uploaded');

    return createdModel;
  } catch (error) {
    if (error instanceof Error) {
      throw error;
    }
    throw new Error(`DMN import failed: ${error instanceof Error ? error.message : 'Unknown error'}`);
  }
};

/**
 * Read file as text from File object
 */
export const readFileAsText = (file: File): Promise<string> => {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = (e) => {
      const content = e.target?.result;
      if (typeof content === 'string') {
        resolve(content);
      } else {
        reject(new Error('Failed to read file'));
      }
    };
    reader.onerror = () => {
      reject(new Error('Failed to read file'));
    };
    reader.readAsText(file);
  });
};
