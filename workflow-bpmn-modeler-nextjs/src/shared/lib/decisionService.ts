/**
 * Decision Service - Utility Functions
 * Helper functions for reference management and validation
 */

import {
  DecisionTableInfo,
  DecisionElement,
  ReferenceValidation,
  ReferenceStatus,
  ReferenceError,
} from '@/shared/types/decisionService';

// ============================================================================
// Reference Format & Parsing
// ============================================================================

/**
 * Creates a DMN href reference from table information
 * Supports internal (#id) and external (modelId#id) formats
 */
export function createDMNReference(
  table: DecisionTableInfo,
  format: 'internal' | 'external' | 'full' = 'internal'
): string {
  switch (format) {
    case 'internal':
      return `#${table.id}`;
    case 'external':
      return `${table.modelId}#${table.id}`;
    case 'full':
      return table.deploymentId
        ? `${table.modelId}:${table.deploymentId}#${table.id}`
        : `${table.modelId}#${table.id}`;
    default:
      return `#${table.id}`;
  }
}

/**
 * Parses a DMN href reference into components
 */
export function parseDMNReference(href: string): {
  tableId: string;
  modelId?: string;
  deploymentId?: string;
} {
  // Format: [modelId[:deploymentId]#]tableId
  const match = href.match(/^(?:([^:#]+)(?::([^#]+))?#)?(.+)$/);

  return {
    tableId: match?.[3] || href,
    modelId: match?.[1],
    deploymentId: match?.[2],
  };
}

// ============================================================================
// Validation
// ============================================================================

/**
 * Validates reference compatibility with decision element
 */
export function validateReference(
  decision: DecisionElement,
  table: DecisionTableInfo,
  options: {
    requireDeployed?: boolean;
    checkTypes?: boolean;
  } = {}
): ReferenceValidation {
  const errors: string[] = [];
  const warnings: string[] = [];
  let status = ReferenceStatus.LINKED;
  let compatible = true;

  // Check if table exists
  if (!table.id) {
    errors.push('Decision table not found');
    status = ReferenceStatus.INVALID;
    compatible = false;
  }

  // Check deployment status
  if (options.requireDeployed && !table.isDeployed) {
    warnings.push('Decision table is not deployed (draft mode)');
    if (options.requireDeployed) {
      status = ReferenceStatus.INCOMPATIBLE;
      compatible = false;
    }
  }

  // Check type compatibility (if available)
  if (options.checkTypes && table.inputs && table.outputs) {
    if (table.inputs.length === 0) {
      warnings.push('Decision table has no inputs');
    }
    if (table.outputs.length === 0) {
      errors.push('Decision table must have at least one output');
      compatible = false;
    }
  }

  return {
    status,
    isValid: errors.length === 0,
    errors,
    warnings,
    compatible,
    suggestion: !compatible
      ? 'Please select a different decision table or fix the issues above'
      : undefined,
  };
}

/**
 * Checks for circular dependencies in decision references
 */
export function checkCircularDependency(
  decisionId: string,
  tableId: string,
  allDecisions: DecisionElement[],
  dependencyMap: Map<string, string[]>
): boolean {
  const visited = new Set<string>();
  const recursionStack = new Set<string>();

  const hasCycle = (nodeId: string): boolean => {
    visited.add(nodeId);
    recursionStack.add(nodeId);

    const dependencies = dependencyMap.get(nodeId) || [];
    for (const dep of dependencies) {
      if (!visited.has(dep)) {
        if (hasCycle(dep)) return true;
      } else if (recursionStack.has(dep)) {
        return true;
      }
    }

    recursionStack.delete(nodeId);
    return false;
  };

  return hasCycle(decisionId);
}

// ============================================================================
// Type Compatibility
// ============================================================================

export const DMN_TYPE_MAPPING = {
  string: ['string', 'text'],
  number: ['number', 'integer', 'decimal'],
  boolean: ['boolean'],
  date: ['date', 'dateTime', 'time'],
  collection: ['list', 'collection', 'array'],
} as const;

/**
 * Checks if two DMN types are compatible
 */
export function areTypesCompatible(type1: string, type2: string): boolean {
  const normalizedType1 = type1?.toLowerCase() || 'string';
  const normalizedType2 = type2?.toLowerCase() || 'string';

  if (normalizedType1 === normalizedType2) return true;

  // Check type mapping
  for (const [key, types] of Object.entries(DMN_TYPE_MAPPING)) {
    if (
      (types as readonly string[]).includes(normalizedType1) &&
      (types as readonly string[]).includes(normalizedType2)
    ) {
      return true;
    }
  }

  return false;
}

// ============================================================================
// Filtering & Sorting
// ============================================================================

/**
 * Filters decision tables by search criteria
 */
export function filterDecisionTables(
  tables: DecisionTableInfo[],
  criteria: {
    searchText?: string;
    workspace?: string;
    deployed?: boolean;
    excludeIds?: string[];
  }
): DecisionTableInfo[] {
  return tables.filter((table) => {
    // Search text
    if (criteria.searchText) {
      const searchLower = criteria.searchText.toLowerCase();
      const matches =
        table.name?.toLowerCase().includes(searchLower) ||
        table.key?.toLowerCase().includes(searchLower) ||
        table.id?.toLowerCase().includes(searchLower);
      if (!matches) return false;
    }

    // Workspace
    if (criteria.workspace && criteria.workspace !== 'all') {
      if (table.tenantId !== criteria.workspace) return false;
    }

    // Deployment status
    if (criteria.deployed !== undefined) {
      if (table.isDeployed !== criteria.deployed) return false;
    }

    // Exclude IDs
    if (criteria.excludeIds?.includes(table.id)) return false;

    return true;
  });
}

/**
 * Sorts decision tables by specified field
 */
export function sortDecisionTables(
  tables: DecisionTableInfo[],
  sortBy: 'name' | 'modified' | 'version' | 'deployed' = 'name',
  order: 'asc' | 'desc' = 'asc'
): DecisionTableInfo[] {
  const sorted = [...tables].sort((a, b) => {
    let aVal: any;
    let bVal: any;

    switch (sortBy) {
      case 'name':
        aVal = a.name?.toLowerCase() || '';
        bVal = b.name?.toLowerCase() || '';
        break;
      case 'modified':
        aVal = new Date(a.lastUpdateTime || 0).getTime();
        bVal = new Date(b.lastUpdateTime || 0).getTime();
        break;
      case 'version':
        aVal = a.version || 0;
        bVal = b.version || 0;
        break;
      case 'deployed':
        aVal = a.isDeployed ? 1 : 0;
        bVal = b.isDeployed ? 1 : 0;
        break;
      default:
        return 0;
    }

    if (aVal < bVal) return order === 'asc' ? -1 : 1;
    if (aVal > bVal) return order === 'asc' ? 1 : -1;
    return 0;
  });

  return sorted;
}

// ============================================================================
// Status & Display
// ============================================================================

/**
 * Gets human-readable status for a reference
 */
export function getReferenceStatusLabel(status: ReferenceStatus): string {
  const labels: Record<ReferenceStatus, string> = {
    [ReferenceStatus.LINKED]: 'Linked',
    [ReferenceStatus.NOT_LINKED]: 'Not Linked',
    [ReferenceStatus.INVALID]: 'Invalid Reference',
    [ReferenceStatus.INCOMPATIBLE]: 'Incompatible',
  };
  return labels[status];
}

/**
 * Gets color for status badge
 */
export function getStatusColor(status: ReferenceStatus): string {
  const colors: Record<ReferenceStatus, string> = {
    [ReferenceStatus.LINKED]: 'green',
    [ReferenceStatus.NOT_LINKED]: 'orange',
    [ReferenceStatus.INVALID]: 'red',
    [ReferenceStatus.INCOMPATIBLE]: 'red',
  };
  return colors[status];
}

/**
 * Formats table metadata for display
 */
export function formatTableMetadata(table: DecisionTableInfo): {
  modelInfo: string;
  versionInfo: string;
  dateInfo: string;
  statusInfo: string;
} {
  return {
    modelInfo: table.modelName || 'Unknown Model',
    versionInfo: `v${table.version || 1}`,
    dateInfo: table.lastUpdateTime
      ? new Date(table.lastUpdateTime).toLocaleDateString()
      : 'Never',
    statusInfo: table.isDeployed ? 'Deployed' : 'Draft',
  };
}

// ============================================================================
// Error Handling
// ============================================================================

/**
 * Maps error codes to user-friendly messages
 */
export function getErrorMessage(error: ReferenceError, context?: any): string {
  const messages: Record<ReferenceError, string> = {
    [ReferenceError.TABLE_NOT_FOUND]: 'The selected decision table could not be found.',
    [ReferenceError.INCOMPATIBLE_TYPES]:
      'The decision table has incompatible input/output types.',
    [ReferenceError.CIRCULAR_REFERENCE]:
      'This reference would create a circular dependency.',
    [ReferenceError.MODEL_NOT_DEPLOYED]:
      'The decision table model is not deployed.',
    [ReferenceError.PERMISSION_DENIED]:
      'You do not have permission to access this table.',
    [ReferenceError.NETWORK_ERROR]: 'Network error. Please try again.',
    [ReferenceError.INVALID_FORMAT]: 'Invalid reference format.',
    [ReferenceError.UNKNOWN]: 'An unknown error occurred.',
  };

  return messages[error] || 'An error occurred.';
}

/**
 * Suggests recovery actions for errors
 */
export function getSuggestedRecovery(error: ReferenceError): string | undefined {
  const recoveries: Record<ReferenceError, string | undefined> = {
    [ReferenceError.TABLE_NOT_FOUND]: 'Select a different decision table.',
    [ReferenceError.INCOMPATIBLE_TYPES]: 'Check input/output variable types.',
    [ReferenceError.CIRCULAR_REFERENCE]: 'Select a different table.',
    [ReferenceError.MODEL_NOT_DEPLOYED]: 'Deploy the table model first.',
    [ReferenceError.PERMISSION_DENIED]: 'Contact your administrator.',
    [ReferenceError.NETWORK_ERROR]: 'Check your connection and try again.',
    [ReferenceError.INVALID_FORMAT]: 'Verify the reference format.',
    [ReferenceError.UNKNOWN]: 'Try again or contact support.',
  };

  return recoveries[error];
}

// ============================================================================
// DMN XML Generation
// ============================================================================

/**
 * Generates DMN XML snippet for a decision with table reference
 */
export function generateDecisionXML(
  decision: DecisionElement,
  tableRef: string
): string {
  const doc = `<decision id="${decision.id}" name="${decision.name || ''}">
    ${
      decision.documentation
        ? `<description>${escapeXml(decision.documentation)}</description>`
        : ''
    }
    <decisionTable id="dt_${decision.id}" href="${tableRef}"/>
  </decision>`;

  return doc;
}

/**
 * Escapes XML special characters
 */
export function escapeXml(unsafe: string): string {
  return unsafe
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&apos;');
}

// ============================================================================
// Helper Functions
// ============================================================================

/**
 * Deep clones an object (for state management)
 */
export function deepClone<T>(obj: T): T {
  return JSON.parse(JSON.stringify(obj));
}

/**
 * Checks if a reference has changed
 */
export function hasReferenceChanged(
  oldRef: string | undefined,
  newRef: string | undefined
): boolean {
  return oldRef !== newRef;
}

/**
 * Generates a unique reference ID
 */
export function generateReferenceId(): string {
  return `ref_${Date.now()}_${Math.random().toString(36).substr(2, 9)}`;
}
