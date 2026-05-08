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
  key: string;
  description: string;
  payload: string; // Base64 encoded payload
  input_schema: Record<string, unknown>; // JSONB schema for input validation
  output_schema: Record<string, unknown>; // JSONB schema for output validation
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
  key: string;
  description: string;
  definition: DecisionGraphType; // Decoded payload
  inputSchema: Record<string, unknown>; // JSONB schema for input validation
  outputSchema: Record<string, unknown>; // JSONB schema for output validation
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
  inputSchema?: Record<string, unknown>; // Optional JSONB schema for input validation
  outputSchema?: Record<string, unknown>; // Optional JSONB schema for output validation
}

export interface ValidationResponse {
  isValid: boolean;
  errors: ValidationError[];
  warnings: ValidationError[];
  validatedAt: string;
}

/**
 * List decisions query parameters
 */
export interface ListDecisionsParams {
  limit?: number;      // Default 20, max 100
  offset?: number;     // Default 0
  search?: string;     // Filter by name (partial match)
  status?: 'active' | 'inactive';
  sortBy?: 'name' | 'created_at' | 'updated_at';
  sortOrder?: 'asc' | 'desc';
}

/**
 * Pagination metadata
 */
export interface PaginationMeta {
  total: number;
  limit: number;
  offset: number;
  hasMore: boolean;
}

/**
 * Decision list item (without payload)
 */
export interface DecisionListItem {
  id: string;
  name: string;
  key: string;
  description: string;
  status?: string;
  created_by: string;
  created_at: string;
  last_updated_by: string;
  last_updated_at: string;
  payload_hash: string;
  payload_size: number;
}

/**
 * List decisions response
 */
export interface ListDecisionsResponse {
  decisions: DecisionListItem[];
  pagination: PaginationMeta;
}

/**
 * List decisions with pagination and sorting
 */
export async function listDecisions(
  params: ListDecisionsParams = {}
): Promise<ListDecisionsResponse> {
  const queryParams = new URLSearchParams();
  
  if (params.limit !== undefined) queryParams.set('limit', String(params.limit));
  if (params.offset !== undefined) queryParams.set('offset', String(params.offset));
  if (params.search) queryParams.set('search', params.search);
  if (params.status) queryParams.set('status', params.status);
  if (params.sortBy) queryParams.set('sort_by', params.sortBy);
  if (params.sortOrder) queryParams.set('sort_order', params.sortOrder);

  const url = buildUrl(`/decisions${queryParams.toString() ? `?${queryParams.toString()}` : ''}`);
  
  const response = await fetch(url, {
    method: 'GET',
    headers: {
      'Content-Type': 'application/json',
    },
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(`Failed to list decisions: ${error}`);
  }

  const data = await response.json() as {
    decisions: Array<{
      id: number;
      name: string;
      key: string;
      description: string;
      status?: string;
      created_by: string;
      created_at: string;
      last_updated_by: string;
      last_updated_at: string;
      payload_hash: string;
      payload_size: number;
    }>;
    total: number;
    limit: number;
    offset: number;
    has_more: boolean;
  };

  return {
    decisions: data.decisions.map((d) => ({
      id: String(d.id),
      name: d.name,
      key: d.key,
      description: d.description,
      status: d.status,
      created_by: d.created_by,
      created_at: d.created_at,
      last_updated_by: d.last_updated_by,
      last_updated_at: d.last_updated_at,
      payload_hash: d.payload_hash,
      payload_size: d.payload_size,
    })),
    pagination: {
      total: data.total,
      limit: data.limit,
      offset: data.offset,
      hasMore: data.has_more,
    },
  };
}

/**
 * Audit log entry
 */
export interface AuditLogEntry {
  id: string;
  decisionName: string;
  action: string;
  actor: string;
  beforeHash?: string;
  afterHash?: string;
  reason?: string;
  metadata?: Record<string, unknown>;
  createdAt: string;
}

/**
 * Decision history response
 */
export interface DecisionHistoryResponse {
  decisionName: string;
  history: AuditLogEntry[];
  pagination: PaginationMeta;
}

/**
 * Get decision audit history
 */
export async function getDecisionHistory(
  decisionId: string,
  params: { limit?: number; offset?: number } = {}
): Promise<DecisionHistoryResponse> {
  const queryParams = new URLSearchParams();
  if (params.limit !== undefined) queryParams.set('limit', String(params.limit));
  if (params.offset !== undefined) queryParams.set('offset', String(params.offset));

  const url = buildUrl(`/decisions/${decisionId}/history${queryParams.toString() ? `?${queryParams.toString()}` : ''}`);
  
  const response = await fetch(url, {
    method: 'GET',
    headers: {
      'Content-Type': 'application/json',
    },
  });

  if (!response.ok) {
    if (response.status === 404) {
      throw new Error('Decision not found');
    }
    const error = await response.text();
    throw new Error(`Failed to fetch decision history: ${error}`);
  }

  const data = await response.json() as {
    decision_name: string;
    history: Array<{
      id: string;
      decision_name: string;
      action: string;
      actor: string;
      before_hash?: string;
      after_hash?: string;
      reason?: string;
      metadata?: Record<string, unknown>;
      created_at: string;
    }>;
    total: number;
    limit: number;
    offset: number;
  };

  return {
    decisionName: data.decision_name,
    history: data.history.map((entry) => ({
      id: entry.id,
      decisionName: entry.decision_name,
      action: entry.action,
      actor: entry.actor,
      beforeHash: entry.before_hash,
      afterHash: entry.after_hash,
      reason: entry.reason,
      metadata: entry.metadata,
      createdAt: entry.created_at,
    })),
    pagination: {
      total: data.total,
      limit: data.limit,
      offset: data.offset,
      hasMore: data.total > data.offset + data.limit,
    },
  };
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
    key: data.key,
    description: data.description,
    definition,
    inputSchema: data.input_schema || {},
    outputSchema: data.output_schema || {},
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
      input_schema: payload.inputSchema || {},
      output_schema: payload.outputSchema || {},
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
    key: data.key,
    description: data.description,
    definition,
    inputSchema: data.input_schema || {},
    outputSchema: data.output_schema || {},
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
      input_schema: payload.inputSchema || {},
      output_schema: payload.outputSchema || {},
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
    key: data.key,
    description: data.description,
    definition,
    inputSchema: data.input_schema || {},
    outputSchema: data.output_schema || {},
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
      input_schema: payload.inputSchema || {},
      output_schema: payload.outputSchema || {},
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
    key: data.key,
    description: data.description,
    definition,
    inputSchema: data.input_schema || {},
    outputSchema: data.output_schema || {},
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

// ============================================================================
// Test Execution Types & Functions
// ============================================================================

/**
 * Trace entry for test execution
 */
export interface TestTraceEntry {
  node_id: string;
  node_type: string;
  input?: Record<string, unknown>;
  output?: Record<string, unknown>;
}

/**
 * Test execution result
 */
export interface TestDecisionResult {
  output: Record<string, unknown>;
  trace?: TestTraceEntry[];
  execution_time_ms: number;
  valid: boolean;
  error?: string;
}

/**
 * Test decision request
 */
export interface TestDecisionRequest {
  payload: string; // Base64 encoded payload
  input: Record<string, unknown>;
  trace?: boolean;
}

/**
 * Test/execute a decision payload without persisting it
 * Useful for testing decision logic before saving
 * 
 * @param definition - The decision graph definition to test
 * @param input - Test input data to evaluate
 * @param includeTrace - Whether to include execution trace (default: false)
 * @returns Test execution result with output and optional trace
 */
export async function testDecision(
  definition: DecisionGraphType,
  input: Record<string, unknown>,
  includeTrace: boolean = false
): Promise<TestDecisionResult> {
  // Encode the definition to base64
  const encodedPayload = encodePayload(definition);
  
  const response = await fetch(buildUrl('/decisions/test'), {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({
      payload: encodedPayload,
      input,
      trace: includeTrace,
    } satisfies TestDecisionRequest),
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(`Test execution failed: ${error}`);
  }

  const wrappedData = await response.json() as { data: TestDecisionResult };
  return wrappedData.data;
}

/**
 * Deactivate decision (soft-disable)
 * Sets the decision status to inactive without deleting it
 */
export async function deactivateDecision(
  decisionId: string
): Promise<DecisionApiResponseDecoded> {
  const response = await fetch(buildUrl(`/decisions/${decisionId}/deactivate`), {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({}),
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(`Failed to deactivate decision: ${error}`);
  }

  const wrappedData = await response.json() as { data: DecisionApiResponse };
  const data = wrappedData.data;
  
  // Response doesn't include payload, so return with empty definition
  return {
    id: data.id,
    name: data.name,
    key: data.key,
    description: data.description,
    definition: {} as DecisionGraphType, // Status-only response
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
    inputSchema: data.input_schema,
    outputSchema: data.output_schema
  };
}

/**
 * Clone decision options
 */
interface CloneDecisionOptions {
  name?: string;       // Optional custom name (defaults to "Original Name (Copy)")
  description?: string; // Optional custom description (defaults to original)
}

/**
 * Edit decision name
 * Updates the name of an existing decision
 */
export async function editDecisionName(
  decisionId: string,
  newName: string,
  editedBy: string = 'system'
): Promise<DecisionApiResponseDecoded> {
  const response = await fetch(buildUrl(`/decisions/${decisionId}/edit-name`), {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ 
      name: newName,
      edited_by: editedBy,
    }),
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(`Failed to edit decision name: ${error}`);
  }

  const wrappedData = await response.json() as { data: DecisionApiResponse };
  const data = wrappedData.data;
  
  // Decode base64 payload from response
  const definition = decodePayload(data.payload);
  
  return {
    id: data.id,
    name: data.name,
    key: data.key,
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
    inputSchema: data.input_schema,
    outputSchema: data.output_schema
  };
}

/**
 * Clone decision
 * Creates a copy of an existing decision with a new identity
 */
export async function cloneDecision(
  decisionId: string,
  options: CloneDecisionOptions = {}
): Promise<DecisionApiResponseDecoded> {
  const response = await fetch(buildUrl(`/decisions/${decisionId}/clone`), {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify(options),
  });

  if (!response.ok) {
    const error = await response.text();
    throw new Error(`Failed to clone decision: ${error}`);
  }

  const wrappedData = await response.json() as { data: DecisionApiResponse };
  const data = wrappedData.data;
  
  // Decode base64 payload from response
  const definition = decodePayload(data.payload);
  
  return {
    id: data.id,
    name: data.name,
    key: data.key,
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
    inputSchema: data.input_schema,
    outputSchema: data.output_schema
  };
}

/**
 * Export decision API client
 */
export const decisionApiClient = {
  getDecision,
  listDecisions,
  updateDecision,
  validateDecision,
  validateBeforePublish,
  publishDecision,
  createDecision,
  deleteDecision,
  testDecision,
  deactivateDecision,
  cloneDecision,
  editDecisionName,
  getDecisionHistory,
};
