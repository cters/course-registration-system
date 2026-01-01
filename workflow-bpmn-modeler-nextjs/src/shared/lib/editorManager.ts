/**
 * EditorManager - Facade for the Decision Service Editor
 * Manages:
 * - Model state and serialization
 * - Selection
 * - Undo/Redo
 * - Navigation coordination
 */

import { eventBus, EditorEventType } from "./eventBus";
import {
  CommandHistory,
  ICommand,
  ChangePropertyCommand,
  AddNodeCommand,
  DeleteNodeCommand,
  AddConnectionCommand,
  DeleteConnectionCommand,
  MoveNodeCommand,
} from "./commands";
import {
  CanvasEditor,
  Node,
  Connection,
  CanvasConfig,
  Group,
} from "./canvasEditor";
import { generateDmnXmlV2, generateDmnXmlV2Async } from "./dmnSerializerV2";

export interface DecisionServiceModel {
  id: string;
  name: string;
  description?: string;
  version?: string;
  nodes: Node[];
  connections: Connection[];
  groups?: Group[];
  metadata?: Record<string, any>;
}

export interface StencilSet {
  nodeTypes: {
    type: string;
    icon?: string;
    label: string;
    width?: number;
    height?: number;
  }[];
}

/**
 * EditorManager - Main facade for editor operations
 */
export class EditorManager {
  private model: DecisionServiceModel;
  private originalModel: DecisionServiceModel;
  private canvasEditor: CanvasEditor | null = null;
  private commandHistory: CommandHistory = new CommandHistory();
  private selectedNodeId: string | null = null;
  private stencilSet: StencilSet | null = null;
  private hasUnsavedChanges = false;
  private isDirty = false;
  private lastGeneratedXml: string = ""; // Store last generated XML to avoid re-serialization

  private getModelSourceFn?: (modelId: string) => Promise<string>;

  constructor(
    model: DecisionServiceModel,
    getModelSourceFn?: (modelId: string) => Promise<string>
  ) {
    this.model = JSON.parse(JSON.stringify(model));
    this.originalModel = JSON.parse(JSON.stringify(model));
    this.getModelSourceFn = getModelSourceFn;

    // Setup undo/redo change callback
    this.commandHistory.setOnChangeCallback(() => this.notifyUndoRedoChanged());
  }

  /**
   * Initialize the editor with a canvas
   */
  async initialize(
    canvas: HTMLCanvasElement,
    stencilSet?: StencilSet,
    canvasConfig?: CanvasConfig
  ): Promise<void> {
    this.canvasEditor = new CanvasEditor(canvas, canvasConfig);
    if (stencilSet) {
      this.stencilSet = stencilSet;
    }

    // Setup event callbacks
    this.canvasEditor.setOnNodeClick((nodeId) =>
      this.selectNode(nodeId)
    );
    this.canvasEditor.setOnNodeDoubleClick((nodeId) =>
      eventBus.emit("CANVAS_DOUBLE_CLICK", { nodeId })
    );
    this.canvasEditor.setOnNodeDragEnd((nodeId, position) =>
      this.moveNode(nodeId, position)
    );
    this.canvasEditor.setOnConnectionCreated((connection) =>
      this.addConnection(connection)
    );
    // ✅ CRITICAL: Wire up connection deletion to be atomic with model
    this.canvasEditor.setOnConnectionDeleted((connectionId) =>
      this.deleteConnection(connectionId)
    );
    this.canvasEditor.setOnCanvasRightClick((position) =>
      eventBus.emit("CANVAS_RIGHT_CLICK", { position })
    );
    this.canvasEditor.setOnNodeDropped((nodeType, position) =>
      this.handleNodeDropped(nodeType, position)
    );

    // Create default decision container if model doesn't have one
    if (!this.model.groups || this.model.groups.length === 0) {
      // Calculate centered position based on canvas size
      const containerWidth = 800;
      const containerHeight = 400;
      
      if (this.canvasEditor) {
        const canvasWidth = this.canvasEditor.getCanvasWidth();
        const canvasHeight = this.canvasEditor.getCanvasHeight();
        
        const x = (canvasWidth - containerWidth) / 2;
        const y = (canvasHeight - containerHeight) / 2 - 40; // Slight offset up
        
        this.createDecisionContainer(x, y, containerWidth, containerHeight);
      }
    }

    // Load model to canvas (AFTER creating default container)
    this.loadModelToCanvas();

    // Emit ready event
    eventBus.emit("EDITOR_READY", { modelId: this.model.id });
  }

  /**
   * Load model nodes and connections to canvas
   */
  private loadModelToCanvas(): void {
    if (!this.canvasEditor) return;

    // Clear existing
    this.canvasEditor.importState({ nodes: [], connections: [] });

    // Add nodes
    for (const node of this.model.nodes) {
      this.canvasEditor.addNode(node);
    }

    // Add connections
    for (const connection of this.model.connections) {
      this.canvasEditor.addConnection(connection);
    }

    // Add groups
    if (this.model.groups) {
      for (const group of this.model.groups) {
        this.canvasEditor.addGroup(group);
      }
    }

    // Fit to view
    this.canvasEditor.fitToView();
  }

  /**
   * Select a node
   */
  selectNode(nodeId: string | null): void {
    this.selectedNodeId = nodeId;

    if (this.canvasEditor) {
      this.canvasEditor.selectNode(nodeId);
    }

    const selectedNode = nodeId
      ? this.model.nodes.find((n) => n.id === nodeId)
      : null;

    eventBus.emit("SELECTION_CHANGE", {
      nodeId,
      node: selectedNode,
    });
  }

  /**
   * Get selected node
   */
  getSelectedNode(): Node | null {
    if (!this.selectedNodeId) return null;
    return this.model.nodes.find((n) => n.id === this.selectedNodeId) || null;
  }

  /**
   * Get selected node ID
   */
  getSelectedNodeId(): string | null {
    return this.selectedNodeId;
  }

  /**
   * Add a node to the model
   * ✅ DMN SEMANTICS: Ensures decision nodes get their own decisionTableId
   */
  addNode(node: Node): void {
    // ✅ CRITICAL: Every decision must own its decision table
    if (node.type === "decision" && !node.decisionTableId) {
      node.decisionTableId = `dt_${node.id}`;
    }

    // ✅ Initialize requiredDecisionIds if not present
    if (node.type === "decision" && !node.requiredDecisionIds) {
      node.requiredDecisionIds = [];
    }

    const command = new AddNodeCommand(this.model.nodes, node);
    this.commandHistory.executeCommand(command);

    if (this.canvasEditor) {
      this.canvasEditor.addNode(node);
    }

    this.setDirty(true);
    eventBus.emit("MODEL_CHANGED");
  }

  /**
   * Delete a node
   */
  deleteNode(nodeId: string): void {
    const node = this.model.nodes.find((n) => n.id === nodeId);
    if (!node) return;

    const command = new DeleteNodeCommand(this.model.nodes, node);
    this.commandHistory.executeCommand(command);

    if (this.canvasEditor) {
      this.canvasEditor.removeNode(nodeId);
    }

    if (this.selectedNodeId === nodeId) {
      this.selectNode(null);
    }

    this.setDirty(true);
    eventBus.emit("MODEL_CHANGED");
  }

  /**
   * Update node property
   */
  updateNodeProperty(
    nodeId: string,
    propertyName: string,
    value: any
  ): void {
    const node = this.model.nodes.find((n) => n.id === nodeId);
    if (!node) return;

    const oldValue = (node as any)[propertyName];
    if (oldValue === value) return;

    const command = new ChangePropertyCommand(node, propertyName, value, oldValue);
    this.commandHistory.executeCommand(command);

    if (this.canvasEditor) {
      this.canvasEditor.updateNode(nodeId, { [propertyName]: value });
    }

    this.setDirty(true);
    eventBus.emit("MODEL_CHANGED");
  }

  /**
   * Move a node
   */
  moveNode(nodeId: string, newPosition: { x: number; y: number }): void {
    const node = this.model.nodes.find((n) => n.id === nodeId);
    if (!node) return;

    const oldPosition = { ...node.position };
    const command = new MoveNodeCommand(node, newPosition, oldPosition);
    this.commandHistory.executeCommand(command);

    this.setDirty(true);
    eventBus.emit("MODEL_CHANGED");
  }

  /**
   * Add a connection
   */
  /**
   * Add a connection to the model
   * ✅ DMN SEMANTICS: Connections represent dependencies (informationRequirement), NOT table references
   * Updates target node's requiredDecisionIds
   */
  addConnection(connection: Connection): void {
    // Check if connection already exists
    const exists = this.model.connections.some(
      (c) => c.source === connection.source && c.target === connection.target
    );
    if (exists) return;

    const command = new AddConnectionCommand(this.model.connections, connection);
    this.commandHistory.executeCommand(command);

    // ✅ CRITICAL: Update target node's requiredDecisionIds
    // This represents the dependency relationship, NOT a table reference
    const targetNode = this.model.nodes.find((n) => n.id === connection.target);
    if (targetNode && targetNode.type === "decision") {
      if (!targetNode.requiredDecisionIds) {
        targetNode.requiredDecisionIds = [];
      }
      if (!targetNode.requiredDecisionIds.includes(connection.source)) {
        targetNode.requiredDecisionIds.push(connection.source);
      }
    }

    if (this.canvasEditor) {
      this.canvasEditor.addConnection(connection);
    }

    this.setDirty(true);
    eventBus.emit("MODEL_CHANGED");
  }

  /**
   * Delete a connection
   * ✅ DMN SEMANTICS: Removes the dependency relationship from target node
   */
  deleteConnection(connectionId: string): void {
    const connection = this.model.connections.find((c) => c.id === connectionId);
    if (!connection) return;

    const command = new DeleteConnectionCommand(
      this.model.connections,
      connection
    );
    this.commandHistory.executeCommand(command);

    // ✅ CRITICAL: Remove source from target node's requiredDecisionIds
    const targetNode = this.model.nodes.find((n) => n.id === connection.target);
    if (targetNode && targetNode.requiredDecisionIds) {
      targetNode.requiredDecisionIds = targetNode.requiredDecisionIds.filter(
        (id) => id !== connection.source
      );
    }

    if (this.canvasEditor) {
      this.canvasEditor.removeConnection(connectionId);
    }

    this.setDirty(true);
    eventBus.emit("MODEL_CHANGED");
  }

  /**
   * Handle node dropped from palette
   */
  private handleNodeDropped(nodeType: string, position: { x: number; y: number }): void {
    // Handle container creation
    if (nodeType === "container") {
      this.createDecisionContainer(position.x, position.y, 800, 400);
      return;
    }

    // Check if position is within a container - if not, don't allow node creation
    if (this.canvasEditor) {
      const groupId = this.canvasEditor.isPositionInGroup(position);
      if (!groupId) {
        // Node can only be created inside a container
        return;
      }

      // Generate unique ID for new node
      const nodeId = `node-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`;
      
      // Create new node
      const newNode: Node = {
        id: nodeId,
        type: nodeType,
        label: this.getLabelForType(nodeType),
        position,
        width: 120,
        height: 60,
      };

      // Add node
      this.addNode(newNode);

      // Add to group
      this.addNodeToGroup(nodeId, groupId);

      // Select the newly added node
      this.selectNode(nodeId);
    }
  }

  /**
   * Get default label for node type
   */
  private getLabelForType(type: string): string {
    const labelMap: Record<string, string> = {
      decision: "Decision",
      "input-data": "Input Data",
      "knowledge-source": "Knowledge Source",
    };
    return labelMap[type] || type;
  }

  /**
   * Create a decision container with 4:6 split (Output Decision : Supporting Decision)
   */
  createDecisionContainer(x: number = 100, y: number = 100, width: number = 606, height: number = 541): Group {
    const containerId = `container-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`;

    const container: Group = {
      id: containerId,
      label: "Decision",
      type: "container",
      position: { x, y },
      width: 606,
      height: 541,
      children: [],
    };

    if (this.canvasEditor) {
      this.canvasEditor.addGroup(container);
    }

    // Add to model
    if (!this.model.groups) {
      this.model.groups = [];
    }
    this.model.groups.push(container);

    this.setDirty(true);
    eventBus.emit("MODEL_CHANGED");

    return container;
  }

  /**
   * Add node to a group
   */
  addNodeToGroup(nodeId: string, groupId: string): void {
    if (this.canvasEditor) {
      this.canvasEditor.addNodeToGroup(nodeId, groupId);
    }

    // Update model
    const group = this.model.groups?.find((g) => g.id === groupId);
    if (group && !group.children?.includes(nodeId)) {
      if (!group.children) {
        group.children = [];
      }
      group.children.push(nodeId);
    }

    this.setDirty(true);
  }

  /**
   * Execute undo
   */
  undo(): void {
    this.commandHistory.undo();
    this.loadModelToCanvas();
    this.setDirty(true);
    eventBus.emit("MODEL_CHANGED");
  }

  /**
   * Execute redo
   */
  redo(): void {
    this.commandHistory.redo();
    this.loadModelToCanvas();
    this.setDirty(true);
    eventBus.emit("MODEL_CHANGED");
  }

  /**
   * Check if undo is available
   */
  canUndo(): boolean {
    return this.commandHistory.getState().canUndo;
  }

  /**
   * Check if redo is available
   */
  canRedo(): boolean {
    return this.commandHistory.getState().canRedo;
  }

  /**
   * Notify undo/redo state changed
   */
  private notifyUndoRedoChanged(): void {
    eventBus.emit("UNDO_REDO_CHANGED", this.commandHistory.getState());
  }

  /**
   * Get model
   */
  getModel(): DecisionServiceModel {
    return JSON.parse(JSON.stringify(this.model));
  }

  /**
   * Export model as XML (synchronous)
   * Uses only local templates and properties - no API calls
   */
  exportAsXML(): string {
    // ✅ CRITICAL: Return cached XML from save() to avoid double-serialization
    // If save() was just called, lastGeneratedXml will have the XML with real decision tables
    // Only fall back to sync generation if save() hasn't been called yet
    if (this.lastGeneratedXml) {
      return this.lastGeneratedXml;
    }
    // Fallback: Generate DMN 1.3 XML compatible with Flowable DMN Modeler
    return generateDmnXmlV2(this.model);
  }

  /**
   * Export model as XML (asynchronous)
   * Fetches referenced decision tables from API for real data
   * Provides highest quality DMN with actual user-designed decision logic
   * 
   * @param getModelSourceFn Function to fetch DMN XML by model ID
   * @returns Promise<DMN XML string>
   */
  async exportAsXMLAsync(getModelSourceFn: (modelId: string) => Promise<string>): Promise<string> {
    // Generate DMN with fetched decision table data from API
    return generateDmnXmlV2Async(this.model, getModelSourceFn);
  }

  /**
   * Export model as JSON
   */
  exportAsJSON(): string {
    return JSON.stringify(this.model, null, 2);
  }

  /**
   * Validate model for DMN semantic correctness
   * ✅ CRITICAL: Ensures every decision has its own decisionTableId
   * ✅ Prevents non-DMN concepts like table references
   */
  private validateDmnSemantics(): { valid: boolean; errors: string[] } {
    const errors: string[] = [];

    for (const node of this.model.nodes) {
      // Every decision must own its decision table (never reference external)
      if (node.type === "decision") {
        if (!node.decisionTableId) {
          errors.push(
            `Decision '${node.label}' (${node.id}) missing owned decisionTableId`
          );
        }

        // Validate requiredDecisionIds only reference existing decisions
        if (node.requiredDecisionIds && node.requiredDecisionIds.length > 0) {
          for (const reqId of node.requiredDecisionIds) {
            const requiredNode = this.model.nodes.find((n) => n.id === reqId);
            if (!requiredNode) {
              errors.push(
                `Decision '${node.label}' references non-existent decision: ${reqId}`
              );
            }
          }
        }
      }
    }

    return {
      valid: errors.length === 0,
      errors,
    };
  }

  /**
   * Save model
   * 
   * IMPORTANT: Syncs canvas state to model BEFORE serializing
   * This ensures all user edits (nodes & connections) are captured in the XML
   * ✅ Validates DMN semantic correctness before saving
   */
  async save(): Promise<{ success: boolean; error?: string }> {
    try {
      // ✅ CRITICAL: Sync canvas state to model before serializing
      // Canvas has current state, but model needs to be updated for serialization
      if (this.canvasEditor) {
        // Sync nodes: canvas may have position/size changes
        this.model.nodes = this.canvasEditor.getNodes();
        
        // Sync connections: canvas has the current connections
        // These represent dependencies (informationRequirement), not table references
        this.model.connections = this.canvasEditor.getConnections();
        
        // Sync groups if needed
        const groups = this.canvasEditor.getGroups();
        if (groups && groups.length > 0) {
          this.model.groups = groups;
        }
      }

      // ✅ Validate DMN semantic correctness
      const validation = this.validateDmnSemantics();
      if (!validation.valid) {
        const errorMsg = `DMN Semantic Validation Failed:\n${validation.errors.join("\n")}`;
        console.error(errorMsg);
        return {
          success: false,
          error: errorMsg,
        };
      }

      // Detect if model has external DMN references that require async resolution
      const hasExternalReferences = this.model.nodes.some(
        (node) => node.properties?.decisionServiceRef
      );

      console.log("\n" + "=".repeat(80));
      console.log("🔍 EditorManager.save() - External References Check");
      console.log("=".repeat(80));
      console.log(`hasExternalReferences: ${hasExternalReferences ? "✅ YES" : "❌ NO"}`);
      console.log(`getModelSourceFn available: ${this.getModelSourceFn ? "✅ YES" : "❌ NO"}`);
      
      if (hasExternalReferences) {
        console.log("\nNodes with decisionServiceRef:");
        this.model.nodes.forEach(node => {
          if (node.properties?.decisionServiceRef) {
            console.log(`  - "${node.label}": ${node.properties.decisionServiceRef}`);
          }
        });
      }
      console.log("-".repeat(80) + "\n");

      // Generate DMN 1.3 XML with current data
      // Use async export if external references exist and fetch function available
      // Otherwise fall back to sync export
      let dmnXml: string;
      if (hasExternalReferences && this.getModelSourceFn) {
        try {
          console.log("📥 Using async export (fetching real decision tables from API)...\n");
          dmnXml = await this.exportAsXMLAsync(this.getModelSourceFn);
        } catch (asyncError) {
          // Fall back to sync export if async fails
          console.warn(
            "Async DMN export failed, falling back to sync export:",
            asyncError
          );
          dmnXml = generateDmnXmlV2(this.model);
        }
      } else {
        console.log(`📝 Using sync export (${hasExternalReferences && !this.getModelSourceFn ? "getModelSourceFn not available" : "no external references"})...\n`);
        dmnXml = generateDmnXmlV2(this.model);
      }

      // Update model with the latest state
      this.originalModel = JSON.parse(JSON.stringify(this.model));
      this.hasUnsavedChanges = false;
      this.isDirty = false;

      // ✅ CRITICAL: Store generated XML to prevent double-serialization
      // exportAsXML() will return this cached XML instead of regenerating
      this.lastGeneratedXml = dmnXml;

      // Emit save event with XML content
      eventBus.emit("MODEL_SAVED", {
        modelId: this.model.id,
        modelName: this.model.name,
        xml: dmnXml,
        timestamp: new Date().toISOString(),
      });

      return { success: true };
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : "Unknown error";
      return {
        success: false,
        error: errorMessage,
      };
    }
  }

  /**
   * Set dirty flag
   */
  setDirty(isDirty: boolean): void {
    this.isDirty = isDirty;
    if (isDirty) {
      this.hasUnsavedChanges = true;
    }
  }

  /**
   * Check if has unsaved changes
   */
  hasChanges(): boolean {
    return this.hasUnsavedChanges;
  }

  /**
   * Discard changes
   */
  discardChanges(): void {
    this.model = JSON.parse(JSON.stringify(this.originalModel));
    this.commandHistory.clear();
    this.hasUnsavedChanges = false;
    this.isDirty = false;
    this.loadModelToCanvas();
    eventBus.emit("MODEL_CHANGED");
  }

  /**
   * Get canvas editor
   */
  getCanvasEditor(): CanvasEditor | null {
    return this.canvasEditor;
  }

  /**
   * Start creating connection
   */
  startConnection(nodeId: string): void {
    if (this.canvasEditor) {
      this.canvasEditor.startConnection(nodeId);
    }
  }

  /**
   * Complete connection
   */
  completeConnection(targetNodeId: string): void {
    if (this.canvasEditor) {
      this.canvasEditor.completeConnection(targetNodeId);
    }
  }

  /**
   * Cancel connection
   */
  cancelConnection(): void {
    if (this.canvasEditor) {
      this.canvasEditor.cancelConnection();
    }
  }

  /**
   * Zoom in
   */
  zoomIn(): void {
    if (this.canvasEditor) {
      this.canvasEditor.setZoom(this.canvasEditor.getZoom() * 1.2);
    }
  }

  /**
   * Zoom out
   */
  zoomOut(): void {
    if (this.canvasEditor) {
      this.canvasEditor.setZoom(this.canvasEditor.getZoom() / 1.2);
    }
  }

  /**
   * Fit to view
   */
  fitToView(): void {
    if (this.canvasEditor) {
      this.canvasEditor.fitToView();
    }
  }

  /**
   * Center view on content
   */
  centerView(): void {
    if (this.canvasEditor) {
      this.canvasEditor.centerView();
    }
  }

  /**
   * Pan canvas
   */
  pan(dx: number, dy: number): void {
    if (this.canvasEditor) {
      this.canvasEditor.pan(dx, dy);
    }
  }

  /**
   * Get stencil set
   */
  getStencilSet(): StencilSet | null {
    return this.stencilSet;
  }

  /**
   * Destroy editor resources
   */
  destroy(): void {
    if (this.canvasEditor) {
      this.canvasEditor.destroy();
      this.canvasEditor = null;
    }
    this.commandHistory.clear();
  }

  /**
   * Execute a command
   */
  executeCommand(command: ICommand): void {
    this.commandHistory.executeCommand(command);
    this.setDirty(true);
    eventBus.emit("MODEL_CHANGED");
  }

  /**
   * Get all nodes
   */
  getNodes(): Node[] {
    return this.model.nodes;
  }

  /**
   * Get all connections
   */
  getConnections(): Connection[] {
    return this.model.connections;
  }

  /**
   * Create new node
   */
  createNode(type: string, label: string, x: number, y: number): Node {
    const nodeId = `node_${Date.now()}`;
    const node: Node = {
      id: nodeId,
      type,
      label,
      position: { x, y },
      width: 100,
      height: 60,
      properties: {},
    };
    this.addNode(node);
    return node;
  }
}

/**
 * Global editor instance
 */
let globalEditorManager: EditorManager | null = null;

export function setGlobalEditorManager(
  editor: EditorManager | null
): void {
  globalEditorManager = editor;
}

export function getGlobalEditorManager(): EditorManager | null {
  return globalEditorManager;
}
