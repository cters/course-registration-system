/**
 * Decision Graph Utility Functions
 * 
 * Provides safe operations on DecisionGraphType structures
 * especially for handling node deletion and edge cleanup
 */

import type { DecisionGraphType, DecisionNode, DecisionEdge } from '@/lib/types/jdm-editor.interface';

/**
 * Clean orphaned edges from a decision graph
 * 
 * When a node is deleted, edges pointing to/from that node become orphaned.
 * This function removes those orphaned edges to keep the graph consistent.
 * 
 * @param definition The decision graph definition
 * @returns Cleaned definition with orphaned edges removed
 */
export function cleanOrphanedEdges(definition: DecisionGraphType): DecisionGraphType {
  if (!definition.nodes || !definition.edges) {
    return definition;
  }

  // Build set of valid node IDs
  const validNodeIds = new Set(definition.nodes.map((n: DecisionNode) => n.id));

  // Filter edges to only include those connecting valid nodes
  const cleanedEdges = definition.edges.filter((edge: DecisionEdge) =>
    validNodeIds.has(edge.sourceId) && validNodeIds.has(edge.targetId)
  );

  return {
    ...definition,
    edges: cleanedEdges,
  };
}

/**
 * Remove a node and all its connected edges from a definition
 * 
 * This can be used to programmatically delete nodes
 * 
 * @param definition The decision graph definition
 * @param nodeId ID of the node to remove
 * @returns Updated definition without the node and its edges
 */
export function removeNode(definition: DecisionGraphType, nodeId: string): DecisionGraphType {
  if (!definition.nodes) return definition;

  const updatedNodes = definition.nodes.filter((n: DecisionNode) => n.id !== nodeId);
  const definition2 = { ...definition, nodes: updatedNodes };

  return cleanOrphanedEdges(definition2);
}

/**
 * Remove multiple nodes and all their connected edges from a definition
 * 
 * This can be used to programmatically delete multiple nodes at once
 * 
 * @param definition The decision graph definition
 * @param nodeIds IDs of nodes to remove
 * @returns Updated definition without the nodes and their edges
 */
export function removeNodes(definition: DecisionGraphType, nodeIds: string[]): DecisionGraphType {
  if (!definition.nodes) return definition;

  const nodeIdsSet = new Set(nodeIds);
  const updatedNodes = definition.nodes.filter((n: DecisionNode) => !nodeIdsSet.has(n.id));
  const definition2 = { ...definition, nodes: updatedNodes };

  return cleanOrphanedEdges(definition2);
}

/**
 * Find all edges connected to a node
 * 
 * @param definition The decision graph definition
 * @param nodeId ID of the node
 * @returns Array of edges connected to the node (source or target)
 */
export function getConnectedEdges(definition: DecisionGraphType, nodeId: string): DecisionEdge[] {
  if (!definition.edges) return [];

  return definition.edges.filter((edge: DecisionEdge) =>
    edge.sourceId === nodeId || edge.targetId === nodeId
  );
}

/**
 * Find all nodes that connect to a given node (dependencies)
 * 
 * @param definition The decision graph definition
 * @param nodeId ID of the node
 * @returns Array of node IDs that feed into this node
 */
export function getIncomingNodes(definition: DecisionGraphType, nodeId: string): string[] {
  if (!definition.edges) return [];

  return definition.edges
    .filter((edge: DecisionEdge) => edge.targetId === nodeId)
    .map((edge: DecisionEdge) => edge.sourceId);
}

/**
 * Find all nodes that depend on a given node
 * 
 * @param definition The decision graph definition
 * @param nodeId ID of the node
 * @returns Array of node IDs that this node feeds into
 */
export function getOutgoingNodes(definition: DecisionGraphType, nodeId: string): string[] {
  if (!definition.edges) return [];

  return definition.edges
    .filter((edge: DecisionEdge) => edge.sourceId === nodeId)
    .map((edge: DecisionEdge) => edge.targetId);
}

/**
 * Get all transitive dependencies of a node
 * (all nodes it depends on, directly or indirectly)
 * 
 * @param definition The decision graph definition
 * @param nodeId ID of the node
 * @returns Array of node IDs in the dependency chain
 */
export function getTransitiveDependencies(definition: DecisionGraphType, nodeId: string): string[] {
  const visited = new Set<string>();
  const stack = [nodeId];

  while (stack.length > 0) {
    const current = stack.pop()!;
    if (visited.has(current)) continue;
    visited.add(current);

    getIncomingNodes(definition, current).forEach(depId => {
      if (!visited.has(depId)) {
        stack.push(depId);
      }
    });
  }

  // Remove the original node from the result
  visited.delete(nodeId);
  return Array.from(visited);
}

/**
 * Check if there are circular dependencies in the graph
 * 
 * @param definition The decision graph definition
 * @returns true if a cycle is detected
 */
export function hasCircularDependencies(definition: DecisionGraphType): boolean {
  if (!definition.nodes || !definition.edges) return false;

  const nodes = definition.nodes;
  const adjacency = new Map<string, string[]>();

  // Build adjacency list
  nodes.forEach(node => {
    adjacency.set(node.id, []);
  });

  definition.edges.forEach(edge => {
    const deps = adjacency.get(edge.sourceId) || [];
    deps.push(edge.targetId);
    adjacency.set(edge.sourceId, deps);
  });

  // Check for cycles using DFS
  const visited = new Set<string>();
  const recursionStack = new Set<string>();

  function hasCycleDFS(nodeId: string): boolean {
    visited.add(nodeId);
    recursionStack.add(nodeId);

    const neighbors = adjacency.get(nodeId) || [];
    for (const neighbor of neighbors) {
      if (!visited.has(neighbor)) {
        if (hasCycleDFS(neighbor)) return true;
      } else if (recursionStack.has(neighbor)) {
        return true; // Cycle detected
      }
    }

    recursionStack.delete(nodeId);
    return false;
  }

  // Check all nodes for cycles
  for (const node of nodes) {
    if (!visited.has(node.id)) {
      if (hasCycleDFS(node.id)) {
        return true;
      }
    }
  }

  return false;
}

/**
 * Validate that a definition has consistent structure
 * 
 * Checks:
 * - All nodes have unique IDs
 * - All edges reference existing nodes
 * - Nodes and edges arrays are present
 * 
 * @param definition The decision graph definition
 * @returns Validation result with any errors found
 */
export function validateGraphConsistency(
  definition: DecisionGraphType
): { valid: boolean; errors: string[] } {
  const errors: string[] = [];

  if (!definition) {
    errors.push('Definition is null or undefined');
    return { valid: false, errors };
  }

  if (!Array.isArray(definition.nodes)) {
    errors.push('Definition must have nodes array');
  }

  if (!Array.isArray(definition.edges)) {
    errors.push('Definition must have edges array');
  }

  if (errors.length > 0) {
    return { valid: false, errors };
  }

  // Check for duplicate node IDs
  const nodeIds = new Set<string>();
  definition.nodes.forEach(node => {
    if (nodeIds.has(node.id)) {
      errors.push(`Duplicate node ID: ${node.id}`);
    }
    nodeIds.add(node.id);
  });

  // Check that all edges reference valid nodes
  definition.edges.forEach((edge, index) => {
    if (!nodeIds.has(edge.sourceId)) {
      errors.push(`Edge ${index} references non-existent source node: ${edge.sourceId}`);
    }
    if (!nodeIds.has(edge.targetId)) {
      errors.push(`Edge ${index} references non-existent target node: ${edge.targetId}`);
    }
  });

  return {
    valid: errors.length === 0,
    errors,
  };
}
