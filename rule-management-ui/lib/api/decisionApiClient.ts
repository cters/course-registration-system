/**
 * Decision API Client
 * 
 * HTTP client for decision management endpoints
 */

import type {
  DecisionGraphType,
  ValidationError,
} from '@/lib/types/jdm-editor.interface';

// Get API base URL from environment variables
const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || '';

// Helper function to build API URLs
const buildUrl = (path: string) => {
  if (!API_BASE_URL) {
    // Fallback to relative path if no API_BASE_URL is configured
    return path;
  }
  return `${API_BASE_URL}${path}`;
};

// Helper function to decode base64 payload to object
const decodePayload = (base64Payload: string): DecisionGraphType => {
  try {
    // Check if it's a valid base64 string
    if (!base64Payload || typeof base64Payload !== 'string') {
      throw new Error('Payload must be a base64-encoded string');
    }
    
    const binaryString = atob(base64Payload);
    const bytes = new Uint8Array(binaryString.length);
    for (let i = 0; i < binaryString.length; i++) {
      bytes[i] = binaryString.charCodeAt(i);
    }
    const decoder = new TextDecoder();
    const jsonString = decoder.decode(bytes);
    return JSON.parse(jsonString) as DecisionGraphType;
  } catch (error) {
    console.error('Failed to decode payload:', error);
    throw new Error(`Invalid payload encoding: ${error instanceof Error ? error.message : String(error)}`);
  }
};

// Helper function to encode object to base64 payload
const encodePayload = (payload: DecisionGraphType): string => {
  try {
    const jsonString = JSON.stringify(payload);
    const encoder = new TextEncoder();
    const bytes = encoder.encode(jsonString);
    const binaryString = String.fromCharCode(...bytes);
    return btoa(binaryString);
  } catch (error) {
    console.error('Failed to encode payload:', error);
    throw new Error('Failed to encode payload');
  }
};

export interface DecisionApiResponse {
  id: string;
  name: string;
  description: string;
  payload: string; // Base64 encoded payload
  created_by: string;
  created_at: string;
  last_updated_by: string;
  last_updated_at: string;
  payload_hash: string;
  content_hash: string;
  payload_size: number;
  version_ts: string;
  etag: string;
  status?: string;
  cache_key: string;
}

// Response type with decoded payload
export interface DecisionApiResponseDecoded {
  id: string;
  name: string;
  description: string;
  definition: DecisionGraphType; // Decoded payload
  created_by: string;
  created_at: string;
  last_updated_by: string;
  last_updated_at: string;
  payload_hash: string;
  content_hash: string;
  payload_size: number;
  version_ts: string;
  etag: string;
  status?: string;
  cache_key: string;
}

export interface DecisionApiRequest {
  metadata: {
    name: string;
    description: string;
    status: 'draft' | 'published' | 'archived';
  };
  definition: DecisionGraphType;
}

export interface ValidationResponse {
  isValid: boolean;
  errors: ValidationError[];
  warnings: ValidationError[];
  validatedAt: string;
}

/**
 * Get decision by ID
 */
export async function getDecision(decisionId: string): Promise<DecisionApiResponseDecoded> {
  const response = await fetch(buildUrl(`/decisions/${decisionId}`), {
    method: 'GET',
    headers: {
      'Content-Type': 'application/json',
    },
  });

  if (!response.ok) {
    if (response.status === 404) {
      throw new Error('Decision not found');
    }
    throw new Error('Failed to fetch decision');
  }

  const wrappedData = await response.json() as { data: DecisionApiResponse };
  const data = wrappedData.data;
  
  // Decode base64 payload
  const definition = decodePayload(data.payload);
  
  return {
    id: data.id,
    name: data.name,
    description: data.description,
    definition,
    created_by: data.created_by,
    created_at: data.created_at,
    last_updated_by: data.last_updated_by,
    last_updated_at: data.last_updated_at,
    payload_hash: data.payload_hash,
    content_hash: data.content_hash,
    payload_size: data.payload_size,
    version_ts: data.version_ts,
    etag: data.etag,
    status: data.status,
    cache_key: data.cache_key,
  };
}

/**
 * Update decision (save draft)
 */
export async function updateDecision(
  decisionId: string,
  payload: DecisionApiRequest,
  updatedBy: string = 'system'
): Promise<DecisionApiResponseDecoded> {
  // Encode the definition to base64
  const encodedPayload = encodePayload(payload.definition);
  
  const response = await fetch(buildUrl(`/decisions/${decisionId}`), {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      description: payload.metadata.description,
      payload: encodedPayload,
      updated_by: updatedBy,
    }),
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(`Failed to update decision: ${error}`);
  }

  const wrappedData = await response.json() as { data: DecisionApiResponse };
  const data = wrappedData.data;
  
  // Decode base64 payload from response
  const definition = decodePayload(data.payload);
  
  return {
    id: data.id,
    name: data.name,
    description: data.description,
    definition,
    created_by: data.created_by,
    created_at: data.created_at,
    last_updated_by: data.last_updated_by,
    last_updated_at: data.last_updated_at,
    payload_hash: data.payload_hash,
    content_hash: data.content_hash,
    payload_size: data.payload_size,
    version_ts: data.version_ts,
    etag: data.etag,
    status: data.status,
    cache_key: data.cache_key,
  };
}

/**
 * Validate decision definition
 */
export async function validateDecision(
  definition: DecisionGraphType
): Promise<ValidationResponse> {
  const response = await fetch(buildUrl('/decisions/validate'), {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ definition }),
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(`Validation failed: ${error}`);
  }

  return response.json();
}

/**
 * Validate before publishing (final check)
 */
export async function validateBeforePublish(
  definition: DecisionGraphType
): Promise<ValidationResponse> {
  const response = await fetch(buildUrl('/decisions/validate-publish'), {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ definition }),
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(`Pre-publish validation failed: ${error}`);
  }

  return response.json();
}

/**
 * Publish decision
 */
export async function publishDecision(
  decisionId: string,
  payload: DecisionApiRequest
): Promise<DecisionApiResponseDecoded> {
  // Encode the definition to base64
  const encodedPayload = encodePayload(payload.definition);
  
  const response = await fetch(buildUrl(`/decisions/${decisionId}/publish`), {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      name: payload.metadata.name,
      description: payload.metadata.description,
      payload: encodedPayload,
    }),
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(`Failed to publish decision: ${error}`);
  }

  const wrappedData = await response.json() as { data: DecisionApiResponse };
  const data = wrappedData.data;
  
  // Decode base64 payload from response
  const definition = decodePayload(data.payload);
  
  return {
    id: data.id,
    name: data.name,
    description: data.description,
    definition,
    created_by: data.created_by,
    created_at: data.created_at,
    last_updated_by: data.last_updated_by,
    last_updated_at: data.last_updated_at,
    payload_hash: data.payload_hash,
    content_hash: data.content_hash,
    payload_size: data.payload_size,
    version_ts: data.version_ts,
    etag: data.etag,
    status: data.status,
    cache_key: data.cache_key,
  };
}

/**
 * Create a decision (new)
 */
export async function createDecision(
  payload: DecisionApiRequest
): Promise<DecisionApiResponseDecoded> {
  // Encode the definition to base64
  const encodedPayload = encodePayload(payload.definition);
  
  const response = await fetch(buildUrl('/decisions'), {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      name: payload.metadata.name,
      description: payload.metadata.description,
      payload: encodedPayload,
    }),
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(`Failed to create decision: ${error}`);
  }

  const wrappedData = await response.json() as { data: DecisionApiResponse };
  const data = wrappedData.data;
  
  // Decode base64 payload from response
  const definition = decodePayload(data.payload);
  
  return {
    id: data.id,
    name: data.name,
    description: data.description,
    definition,
    created_by: data.created_by,
    created_at: data.created_at,
    last_updated_by: data.last_updated_by,
    last_updated_at: data.last_updated_at,
    payload_hash: data.payload_hash,
    content_hash: data.content_hash,
    payload_size: data.payload_size,
    version_ts: data.version_ts,
    etag: data.etag,
    status: data.status,
    cache_key: data.cache_key,
  };
}

/**
 * Delete decision
 */
export async function deleteDecision(decisionId: string): Promise<void> {
  const response = await fetch(buildUrl(`/decisions/${decisionId}`), {
    method: 'DELETE',
    headers: {
      'Content-Type': 'application/json',
    },
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(`Failed to delete decision: ${error}`);
  }
}

/**
 * Export decision API client
 */
export const decisionApiClient = {
  getDecision,
  updateDecision,
  validateDecision,
  validateBeforePublish,
  publishDecision,
  createDecision,
  deleteDecision,
};
