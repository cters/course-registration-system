/**
 * Decision Graph Validation Utilities
 * 
 * Frontend-only semantic validation for decision graphs.
 * A valid rule requires: Request → Decision* → Response
 * where edges form a connected, executable path.
 * 
 * Returns structured errors with exact UX copy for user display.
 */

import type { DecisionGraphType, ValidationError } from '@/lib/types/jdm-editor.interface';

/**
 * Node type constants aligned with jdm-editor
 */
const NODE_TYPES = {
  REQUEST: 'request',
  RESPONSE: 'response',
  DECISION: 'decision',
  EXPRESSION: 'expression',
  DECISION_TABLE: 'decisionTable',
};

/**
 * Semantic graph validity result with structured errors
 */
export interface GraphValidityResult {
  isValid: boolean;              // Graph is executable (Request→Response with path)
  isEmpty: boolean;              // Graph has 0 nodes
  hasRequest: boolean;           // Has Request node
  hasResponse: boolean;          // Has Response node
  hasExecutablePath: boolean;    // Path exists Request→Response
  blockingErrors: ValidationError[]; // Errors that block publishing
  warnings: ValidationError[];       // Warnings (can save but should fix)
}

/**
 * Check if a decision graph is completely empty (no nodes)
 */
export function isEmptyDecisionGraph(
  definition: DecisionGraphType | null | undefined
): boolean {
  if (!definition) return true;
  if (!definition.nodes || !Array.isArray(definition.nodes)) return true;
  return definition.nodes.length === 0;
}

/**
 * Check if graph has a Request node (entry point for inputs)
 */
export function hasRequestNode(
  definition: DecisionGraphType | null | undefined
): boolean {
  if (!definition?.nodes || !Array.isArray(definition.nodes)) return false;
  return definition.nodes.some((node: any) =>
    node.type?.toLowerCase() === NODE_TYPES.REQUEST
  );
}

/**
 * Check if graph has a Response node (exit point for outputs)
 */
export function hasResponseNode(
  definition: DecisionGraphType | null | undefined
): boolean {
  if (!definition?.nodes || !Array.isArray(definition.nodes)) return false;
  return definition.nodes.some((node: any) =>
    node.type?.toLowerCase() === NODE_TYPES.RESPONSE
  );
}

/**
 * Check if there's an executable path from Request to Response using BFS
 * 
 * A path exists when:
 * - At least one Request node exists
 * - At least one Response node exists
 * - They are connected through edges (directly or via decision nodes)
 */
export function hasExecutablePath(
  definition: DecisionGraphType | null | undefined
): boolean {
  if (!definition) return false;
  if (!definition.nodes || !definition.edges) return false;
  if (definition.nodes.length === 0) return false;

  // Find all Request nodes
  const requestNodes = definition.nodes.filter(
    (node: any) => node.type?.toLowerCase() === NODE_TYPES.REQUEST
  );
  if (requestNodes.length === 0) return false;

  // Find all Response nodes
  const responseNodes = definition.nodes.filter(
    (node: any) => node.type?.toLowerCase() === NODE_TYPES.RESPONSE
  );
  if (responseNodes.length === 0) return false;

  // Build adjacency map from edges
  const adjacencyMap = new Map<string, string[]>();
  definition.nodes.forEach((node: any) => {
    if (!adjacencyMap.has(node.id)) {
      adjacencyMap.set(node.id, []);
    }
  });

  (definition.edges as any[]).forEach((edge: any) => {
    const targets = adjacencyMap.get(edge.source) || [];
    targets.push(edge.target);
    adjacencyMap.set(edge.source, targets);
  });

  // BFS: Check if any Response is reachable from any Request
  const responseIds = new Set(responseNodes.map((n: any) => n.id));

  for (const requestNode of requestNodes) {
    const queue = [requestNode.id];
    const visited = new Set<string>();

    while (queue.length > 0) {
      const current = queue.shift()!;
      if (visited.has(current)) continue;
      visited.add(current);

      // Found a path to Response
      if (responseIds.has(current)) {
        return true;
      }

      // Explore neighbors
      const neighbors = adjacencyMap.get(current) || [];
      for (const neighbor of neighbors) {
        if (!visited.has(neighbor)) {
          queue.push(neighbor);
        }
      }
    }
  }

  return false;
}

/**
 * Comprehensive semantic validation of decision graph structure
 * 
 * Returns blocking errors (must fix before publish) and warnings (should fix).
 * Uses exact UX copy from requirements.
 */
export function validateGraphStructure(
  definition: DecisionGraphType | null | undefined
): GraphValidityResult {
  const isEmpty = isEmptyDecisionGraph(definition);
  const hasRequest = hasRequestNode(definition);
  const hasResponse = hasResponseNode(definition);
  const hasPath = hasExecutablePath(definition);

  const blockingErrors: ValidationError[] = [];
  const warnings: ValidationError[] = [];

  // BLOCKING: Empty graph
  if (isEmpty) {
    blockingErrors.push({
      field: 'definition',
      code: 'EMPTY_GRAPH',
      message:
        'This rule has no components yet.\n' +
        'Add a Request and connect it to a Response to make it executable.',
      severity: 'error',
    });
  } else {
    // BLOCKING: Missing Request node
    if (!hasRequest) {
      blockingErrors.push({
        field: 'definition',
        code: 'MISSING_REQUEST',
        message: 'A rule must start with a Request node to define input data.',
        severity: 'error',
      });
    }

    // BLOCKING: Missing Response node
    if (!hasResponse) {
      blockingErrors.push({
        field: 'definition',
        code: 'MISSING_RESPONSE',
        message: 'Every rule must end with a Response node.',
        severity: 'error',
      });
    }

    // BLOCKING: No executable path (only if both nodes exist but not connected)
    if (!hasPath && hasRequest && hasResponse) {
      blockingErrors.push({
        field: 'definition',
        code: 'NO_EXECUTABLE_PATH',
        message: 'Connect Request to Response through one or more decision nodes.',
        severity: 'error',
      });
    }
  }

  const isValid = blockingErrors.length === 0;

  return {
    isValid,
    isEmpty,
    hasRequest,
    hasResponse,
    hasExecutablePath: hasPath,
    blockingErrors,
    warnings,
  };
}

/**
 * Enrich validation results with semantic graph structure checks
 * Prepends structural errors before API validation results
 * 
 * This ensures that structural issues (empty graph, missing nodes, etc.)
 * are displayed first and take precedence over backend validation messages.
 */
export function enrichValidationWithStructuralCheck(
  definition: DecisionGraphType | null | undefined,
  existingErrors: ValidationError[] = []
): ValidationError[] {
  const structuralValidation = validateGraphStructure(definition);

  // Return blocking errors first, then existing errors
  if (structuralValidation.blockingErrors.length > 0) {
    return [...structuralValidation.blockingErrors, ...existingErrors];
  }

  return existingErrors;
}

/**
 * Check if graph is ready for publishing
 * 
 * Simple boolean check: graph is valid if all structural requirements met
 */
export function isGraphReadyForPublish(
  definition: DecisionGraphType | null | undefined
): boolean {
  return validateGraphStructure(definition).isValid;
}

/**
 * Get empty graph UX text for canvas message
 * 
 * Displayed when graph has no nodes (0 components)
 */
export function getEmptyGraphCanvasText() {
  return {
    title: 'Start building your rule',
    description: 'Drag a Request component to define input data.',
  };
}

/**
 * Get empty graph UX text for validation sidebar
 * 
 * Displayed when graph has no nodes
 */
export function getEmptyGraphValidationText() {
  return {
    title: 'Rule not ready',
    message:
      'This rule has no components yet.\n' +
      'Add a Request and connect it to a Response to make it executable.',
  };
}

/**
 * Get UX text for valid, ready-to-publish rule
 */
export function getValidRuleText() {
  return {
    title: 'Ready to publish',
    description: 'This rule has a valid decision flow from Request to Response.',
  };
}