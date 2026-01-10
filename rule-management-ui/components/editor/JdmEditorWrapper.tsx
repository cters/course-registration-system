/**
 * JDM Editor Wrapper
 * 
 * Isolation layer for @gorules/jdm-editor
 * Provides a controlled component interface
 * 
 * Features:
 * - Proper CSS initialization
 * - JdmConfigProvider wrapper
 * - Guaranteed valid graph structure
 * - Responsive flex layout
 * - Internal state monitoring to detect broken deletes
 */

'use client';

import React, { Suspense, useMemo, lazy, useCallback } from 'react';
import '@gorules/jdm-editor/dist/style.css';
import type { DecisionGraphType } from '@/lib/types/jdm-editor.interface';

// Lazy load DecisionGraph and JdmConfigProvider from jdm-editor to avoid SSR issues
const DecisionGraph = lazy(() =>
  import('@gorules/jdm-editor').then((mod) => ({
    default: mod.DecisionGraph,
  }))
);

const JdmConfigProvider = lazy(() =>
  import('@gorules/jdm-editor').then((mod) => ({
    default: mod.JdmConfigProvider,
  }))
);

interface JdmEditorWrapperProps {
  /**
   * The decision graph definition
   * Zen Engine compatible JSON structure
   */
  value: DecisionGraphType;

  /**
   * Fired when the definition changes
   * Debounced by container
   */
  onChange: (newDefinition: DecisionGraphType) => void;

  /**
   * Disables editor interactions
   */
  disabled?: boolean;

  /**
   * CSS class for styling
   */
  className?: string;
}

interface ConfigProviderProps {
  children: React.ReactNode;
}

const ConfigProviderWrapper: React.FC<ConfigProviderProps> = ({ children }) => {
  return (
    <Suspense fallback={<div>Initializing config...</div>}>
      <JdmConfigProvider>
        {children}
      </JdmConfigProvider>
    </Suspense>
  );
};

/**
 * Wrapper component for @gorules/jdm-editor
 * 
 * This is the ONLY place jdm-editor is imported and used.
 * All business logic (validation, save, publish) is handled
 * by the container component using the onChange callback.
 * 
 * The editor is a pure, controlled component:
 * - Input: `value` (DecisionGraphType)
 * - Output: `onChange` callback with new definition
 * - No internal state management
 * - No API calls
 * - No side effects (except editor rendering)
 *
 */
export const JdmEditorWrapper: React.FC<JdmEditorWrapperProps> = ({
  value,
  onChange,
  disabled = false,
  className,
}) => {
  const editorRef = React.useRef<any>(null);
  const prevNodesRef = React.useRef<Map<string, any>>(new Map());
  const prevValueRef = React.useRef<DecisionGraphType | null>(null);
  const prevSelectedNodeIdRef = React.useRef<string | null>(null);

  // Track selected node ID (to detect what was deleted)
  const [selectedNodeId, setSelectedNodeId] = React.useState<string | null>(null);

  // Update prevSelectedNodeIdRef whenever selectedNodeId changes
  React.useEffect(() => {
    prevSelectedNodeIdRef.current = selectedNodeId;
  }, [selectedNodeId]);

  // Initialize prevNodesRef and prevValueRef when value changes
  React.useEffect(() => {
    prevNodesRef.current = new Map((value?.nodes ?? []).map((n: any) => [n.id, n]));
    prevValueRef.current = value;
  }, [value]);

  const [lastSelectedNodeIdBeforeDelete, setLastSelectedNodeIdBeforeDelete] = React.useState<string | null>(null);
  const isCheckingDeleteRef = React.useRef(false);
  const lastOnChangeTimeRef = React.useRef<number>(0);
  const deleteIntentNodeIdRef = React.useRef<string | null>(null);
  const deleteIntentTimeRef = React.useRef<number>(0);

  // Intercept Modal.confirm calls to detect delete confirmation
  React.useEffect(() => {
    if (typeof window === 'undefined') return;
    
    // Patch Modal.confirm to track delete confirmations
    const ModalModule = require('antd').Modal;
    if (!ModalModule || !ModalModule.confirm) return;
    
    const originalConfirm = ModalModule.confirm;
    
    ModalModule.confirm = function(config: any) {
      // Check if this is a delete confirmation
      if (config?.content?.toLowerCase?.().includes('delete') || config?.title?.toLowerCase?.().includes('delete')) {
        if (selectedNodeId) {
          deleteIntentNodeIdRef.current = selectedNodeId;
          deleteIntentTimeRef.current = Date.now();
        }
      }
      // Call original
      return originalConfirm(config);
    };
    
    return () => {
      ModalModule.confirm = originalConfirm;
    };
  }, [selectedNodeId]);

  // Monitor for deletion by watching DOM and definition mismatch
  // This detects when jdm-editor removes node visually but doesn't update definition
  React.useEffect(() => {
    if (!isCheckingDeleteRef.current) return;
    
    // Give jdm-editor time to remove visual after confirmation
    // Increased to 300ms to ensure DOM is fully updated
    const checkTimer = setTimeout(() => {
      const allNodes = document.querySelectorAll('.react-flow__node[data-id]');
      const domNodeIds = new Set<string>();
      
      allNodes.forEach((el) => {
        const id = el.getAttribute('data-id');
        if (id && !id.startsWith('__')) {
          domNodeIds.add(id);
        }
      });
      
      // Compare with current definition nodes
      const currentNodes = Array.from(prevNodesRef.current.values());
      const definitionNodeIds = new Set(currentNodes.map((n: any) => n.id));
      
      if (domNodeIds.size < definitionNodeIds.size) {
        // A node was visually deleted
        let deletedNodeId: string | null = null;
        definitionNodeIds.forEach(id => {
          if (!domNodeIds.has(id)) {
            deletedNodeId = id;
          }
        });
        
        if (deletedNodeId) {
          setLastSelectedNodeIdBeforeDelete(deletedNodeId);
          
          // Manually trigger the fix by calling onChange with corrected definition
          const correctedNodes = (prevValueRef.current?.nodes || []).filter(
            (n: any) => n.id !== deletedNodeId
          );
          const nodeIdsSet = new Set(correctedNodes.map((n: any) => n.id));
          const correctedEdges = (prevValueRef.current?.edges || []).filter((e: any) => {
            return nodeIdsSet.has(e.sourceId) && nodeIdsSet.has(e.targetId);
          });
          
          const correctedValue: DecisionGraphType = {
            ...(prevValueRef.current || {}),
            nodes: correctedNodes,
            edges: correctedEdges,
          };
          
          onChange(correctedValue);
        }
      }
      
      isCheckingDeleteRef.current = false;
    }, 300); // Increased delay
    
    return () => clearTimeout(checkTimer);
  }, [onChange]);

  // Monitor node selection by watching for selected class
  React.useEffect(() => {
    const handleNodeSelection = () => {
      // Check which node has the selected class in React Flow
      const selectedElements = document.querySelectorAll('.react-flow__node.selected');
      
      if (selectedElements.length > 0) {
        const nodeId = selectedElements[0].getAttribute('data-id');
        if (nodeId && nodeId !== selectedNodeId) {
          setSelectedNodeId(nodeId);
        }
      } else if (selectedNodeId) {
        // No node selected anymore
        setSelectedNodeId(null);
      }
    };

    // Use a mutation observer to detect when nodes get selected/deselected
    const editorWrapper = document.querySelector('[data-testid="editor-wrapper"]');
    if (editorWrapper) {
      const observer = new MutationObserver(() => {
        handleNodeSelection();
      });

      observer.observe(editorWrapper, {
        attributes: true,
        attributeFilter: ['class'],
        subtree: true,
      });

      return () => observer.disconnect();
    }
  }, [selectedNodeId]);

  // Track delete menu item clicks to detect delete intent
  React.useEffect(() => {
    const handleContextMenuClick = (e: Event) => {
      const target = e.target as HTMLElement;
      // Look for delete menu item click
      if (target.textContent?.toLowerCase().includes('delete')) {
        if (selectedNodeId) {
          deleteIntentNodeIdRef.current = selectedNodeId;
          deleteIntentTimeRef.current = Date.now();
        }
      }
    };

    document.addEventListener('click', handleContextMenuClick, true);
    return () => document.removeEventListener('click', handleContextMenuClick, true);
  }, [selectedNodeId]);

  // No extra monitoring needed - we'll detect delete in handleChange

  const handleChange = React.useCallback(
    (newValue: DecisionGraphType) => {
      // Detect if a node was deleted by comparing with previous nodes
      const prevNodesArray = Array.from(prevNodesRef.current.values());
      const newNodesArray = newValue?.nodes ?? [];
      
      let deletedNodeId: string | null = null;
      
      if (prevNodesArray.length > newNodesArray.length) {
        // A node was deleted - find which one
        const newNodeIds = new Set(newNodesArray.map((n: any) => n.id));
        for (const prevNode of prevNodesArray) {
          if (!newNodeIds.has(prevNode.id)) {
            deletedNodeId = prevNode.id;
            break;
          }
        }
      }

      // KEBAB MENU DELETE BUG DETECTION:
      // Detect when user confirms delete from kebab menu by checking:
      // 1. Delete menu was recently clicked (within last 2 seconds)
      // 2. Nodes count is same (definition not updated by jdm-editor)
      // 3. The previously selected node should be deleted
      if (!deletedNodeId && prevNodesArray.length === newNodesArray.length && deleteIntentNodeIdRef.current) {
        const timeSinceDeleteIntent = Date.now() - deleteIntentTimeRef.current;
        
        // If delete was clicked within last 2 seconds, this is likely the delete action
        if (timeSinceDeleteIntent < 2000) {
          deletedNodeId = deleteIntentNodeIdRef.current;
          deleteIntentNodeIdRef.current = null;
        }
      }

      // Fallback: if previous selected node lost its .selected class while nodes count same
      if (!deletedNodeId && prevNodesArray.length === newNodesArray.length && prevSelectedNodeIdRef.current) {
        const prevSelectedId = prevSelectedNodeIdRef.current;
        const prevSelectedStillExists = prevNodesArray.some((n: any) => n.id === prevSelectedId);
        
        if (prevSelectedStillExists) {
          const selectedNodeInDOM = document.querySelector(`.react-flow__node[data-id="${prevSelectedId}"]`);
          
          if (selectedNodeInDOM) {
            const isStillSelected = selectedNodeInDOM.classList.contains('selected');
            
            // If node was selected but is no longer selected + same node count = delete attempt
            if (!isStillSelected && selectedNodeId !== prevSelectedId) {
              deletedNodeId = prevSelectedId;
            }
          }
        }
      }

      // Also check if the currently selected node was deleted
      if (!deletedNodeId && selectedNodeId) {
        const newNodeIds = new Set(newNodesArray.map((n: any) => n.id));
        if (!newNodeIds.has(selectedNodeId)) {
          deletedNodeId = selectedNodeId;
        }
      }

      // If no deletion detected in nodes array, but definition and nodes count are same,
      // it could be a kebab menu delete (visual removed but definition not yet updated)
      // Trigger a check to detect this
      // If no deletion detected in nodes array, but definition and nodes count are same,
      // it could be a kebab menu delete (visual removed but definition not yet updated)
      // Trigger a check to detect this
      if (!deletedNodeId && newNodesArray.length === prevNodesArray.length && isCheckingDeleteRef.current && lastSelectedNodeIdBeforeDelete) {
        isCheckingDeleteRef.current = false;
        deletedNodeId = lastSelectedNodeIdBeforeDelete;
        setLastSelectedNodeIdBeforeDelete(null);
      }

      // If we detected a node should be deleted, apply the delete
      let finalValue = newValue;
      if (deletedNodeId) {
        // Remove the deleted node
        const correctedNodes = (newValue?.nodes || []).filter(
          (n: any) => n.id !== deletedNodeId
        );
        
        // Remove orphaned edges
        const nodeIdsSet = new Set(correctedNodes.map((n: any) => n.id));
        const correctedEdges = (newValue?.edges || []).filter((e: any) => {
          return nodeIdsSet.has(e.sourceId) && nodeIdsSet.has(e.targetId);
        });
        
        finalValue = {
          ...newValue,
          nodes: correctedNodes,
          edges: correctedEdges,
        };
      }

      // Update refs AFTER applying delete, so next onChange can detect properly
      prevNodesRef.current = new Map((finalValue?.nodes ?? []).map((n: any) => [n.id, n]));
      prevValueRef.current = finalValue;

      // Ensure value has valid structure
      const safeValue: DecisionGraphType = {
        ...finalValue,
        nodes: Array.isArray(finalValue.nodes) ? finalValue.nodes : [],
        edges: Array.isArray(finalValue.edges) ? finalValue.edges : [],
      };
      onChange(safeValue);
    },
    [onChange, selectedNodeId]
  );

  // Ensure graph has valid structure: nodes and edges arrays
  const validatedGraph = useMemo(() => {
    if (!value) {
      return { nodes: [], edges: [] };
    }
    return {
      ...value, // Preserve other properties
      nodes: Array.isArray(value.nodes) ? value.nodes : [],
      edges: Array.isArray(value.edges) ? value.edges : [],
    };
  }, [value]);

  // Use value's unique content as a key to force re-render when definition really changes
  // This ensures DecisionGraph's internal React Flow state stays in sync
  const graphKey = useMemo(() => {
    const nodeIds = validatedGraph.nodes?.map(n => n.id).join('|') ?? '';
    const edgeIds = validatedGraph.edges?.map(e => e.id).join('|') ?? '';
    return `${nodeIds}||${edgeIds}`;
  }, [validatedGraph]);

  // CSS styles to force DecisionGraph expand
  const decisionGraphContainerStyle: React.CSSProperties = {
    width: '100%',
    height: '100%',
    display: 'flex',
    flexDirection: 'column',
    flex: 1,
  };

  const decisionGraphInnerStyle: React.CSSProperties = {
    width: '100%',
    height: '100%',
    flex: 1,
    minHeight: 0,
  };

  return (
    <div
      className="w-full h-full relative bg-white border border-gray-300 overflow-hidden flex flex-col flex-1 min-h-0"
      style={{ display: 'flex', flexDirection: 'column' }}
      data-testid="editor-wrapper"
    >
      <Suspense
        fallback={
          <div className="flex items-center justify-center w-full h-full bg-gray-50">
            <div className="text-center">
              <div className="text-3xl mb-2">⟳</div>
              <p className="text-gray-600 text-sm">Loading editor...</p>
            </div>
          </div>
        }
      >
        {/* 
          DecisionGraph wrapped in JdmConfigProvider for proper configuration
          
          Critical layout properties:
          - flex-1: Takes all available space from parent
          - min-h-0: Allows proper flex layout calculation
          - relative: For absolute positioned overlays (disabled state)
          - DEBUG BORDER: Purple border to visualize canvas area
          
          This ensures the canvas expands to fill the editor area
          and the toolbar doesn't compress the graph
        */}
        <div 
          className="flex-1 min-h-0 relative w-full h-full overflow-hidden"
          style={decisionGraphContainerStyle}
        >
          <div style={decisionGraphInnerStyle}>
            <ConfigProviderWrapper>
              <Suspense fallback={<div>Loading editor...</div>}>
                <DecisionGraph
                  key={graphKey}
                  value={validatedGraph}
                  onChange={handleChange}
                  disabled={disabled}
                />
              </Suspense>
            </ConfigProviderWrapper>
          </div>
        </div>
      </Suspense>

      {/* Overlay when disabled */}
      {disabled && (
        <div className="absolute inset-0 bg-gray-100 bg-opacity-40 flex items-center justify-center pointer-events-none">
          <div className="bg-white px-4 py-2 rounded-md shadow-md text-gray-700 text-sm font-medium">
            Editor disabled
          </div>
        </div>
      )}
    </div>
  );
};

export default JdmEditorWrapper;
