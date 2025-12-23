/**
 * Canvas-based Graph Editor (BPMN-like)
 * Handles rendering and interaction with decision graphs
 */

export interface Position {
  x: number;
  y: number;
}

export interface Node {
  id: string;
  type: "decision" | "input-data" | "knowledge-source" | string;
  label: string;
  position: Position;
  width: number;
  height: number;
  properties?: Record<string, any>;
  data?: any;
  
  // ✅ DMN SEMANTICS FIX:
  // Every decision MUST own its decisionTableId (never reference external)
  decisionTableId?: string;
  
  // ✅ Dependencies from informationRequirement elements
  // Not table references, but logical dependencies
  requiredDecisionIds?: string[];
}

export interface Connection {
  id: string;
  source: string;
  target: string;
  label?: string;
  properties?: Record<string, any>;
}

export interface Group {
  id: string;
  label: string;
  type: "output-decision" | "supporting-decision" | "container" | string;
  position: Position;
  width: number;
  height: number;
  children?: string[]; // Node IDs contained in this group
  properties?: Record<string, any>;
}

export interface CanvasConfig {
  gridSize?: number;
  snapToGrid?: boolean;
  zoom?: number;
  minZoom?: number;
  maxZoom?: number;
}

const DEFAULT_CONFIG: CanvasConfig = {
  gridSize: 20,
  snapToGrid: false,
  zoom: 1,
  minZoom: 1,
  maxZoom: 1,
};

/**
 * Canvas Editor for managing BPMN-like decision graphs
 */
export class CanvasEditor {
  private canvas: HTMLCanvasElement;
  private ctx: CanvasRenderingContext2D;
  private nodes: Map<string, Node> = new Map();
  private connections: Map<string, Connection> = new Map();
  private groups: Map<string, Group> = new Map();
  private config: CanvasConfig;
  private offset: Position = { x: 0, y: 0 };
  private zoom: number = 1;
  private selectedNodeId: string | null = null;
  private selectedGroupId: string | null = null;
  private selectedConnectionId: string | null = null;
  private isDragging = false;
  private dragStart: Position = { x: 0, y: 0 };
  private draggedNodeId: string | null = null;
  private isPanning = false;
  private panStart: Position = { x: 0, y: 0 };
  private spaceKeyPressed = false;

  // Resize state
  private isResizing = false;
  private resizingGroupId: string | null = null;
  private resizeHandle: "tl" | "tr" | "bl" | "br" | null = null;
  private resizeStart: Position = { x: 0, y: 0 };
  private resizeSection: "top" | "bottom" | null = null;

  // Event callbacks
  private onNodeClick?: (nodeId: string) => void;
  private onNodeDoubleClick?: (nodeId: string) => void;
  private onNodeDragEnd?: (nodeId: string, position: Position) => void;
  private onConnectionCreated?: (connection: Connection) => void;
  private onConnectionSelected?: (connectionId: string) => void;
  private onConnectionDeleted?: (connectionId: string) => void;
  private onCanvasRightClick?: (position: Position) => void;
  private onNodeDropped?: (nodeType: string, position: Position) => void;
  private onGroupResized?: (groupId: string, group: Group) => void;

  // Connection drawing state
  private isDrawingConnection = false;
  private connectionFromNodeId: string | null = null;
  private connectionCurrentPos: Position = { x: 0, y: 0 };

  // Connection handle state
  private isConnecting = false;
  private sourceNodeId: string | null = null;

  constructor(
    canvas: HTMLCanvasElement,
    config: CanvasConfig = {}
  ) {
    this.canvas = canvas;
    this.config = { ...DEFAULT_CONFIG, ...config };
    
    const ctx = canvas.getContext("2d");
    if (!ctx) {
      throw new Error("Failed to get canvas context");
    }
    this.ctx = ctx;
    this.zoom = this.config.zoom || 1;

    this.setupEventListeners();
    this.startRenderLoop();
  }

  /**
   * Setup canvas event listeners
   */
  private setupEventListeners(): void {
    this.canvas.addEventListener("mousedown", this.handleMouseDown);
    this.canvas.addEventListener("mousemove", this.handleMouseMove);
    this.canvas.addEventListener("mouseup", this.handleMouseUp);
    this.canvas.addEventListener("dblclick", this.handleDoubleClick);
    this.canvas.addEventListener("wheel", this.handleWheel);
    this.canvas.addEventListener("dragover", this.handleDragOver);
    this.canvas.addEventListener("drop", this.handleDrop);
    this.canvas.addEventListener("dragenter", this.handleDragEnter);
    this.canvas.addEventListener("dragleave", this.handleDragLeave);

    // Keyboard events for space key
    window.addEventListener("keydown", this.handleKeyDown);
    window.addEventListener("keyup", this.handleKeyUp);
  }

  /**
   * Remove event listeners
   */
  private removeEventListeners(): void {
    this.canvas.removeEventListener("mousedown", this.handleMouseDown);
    this.canvas.removeEventListener("mousemove", this.handleMouseMove);
    this.canvas.removeEventListener("mouseup", this.handleMouseUp);
    this.canvas.removeEventListener("dblclick", this.handleDoubleClick);
    this.canvas.removeEventListener("wheel", this.handleWheel);
    this.canvas.removeEventListener("dragover", this.handleDragOver);
    this.canvas.removeEventListener("drop", this.handleDrop);
    this.canvas.removeEventListener("dragenter", this.handleDragEnter);
    this.canvas.removeEventListener("dragleave", this.handleDragLeave);

    // Remove keyboard listeners
    window.removeEventListener("keydown", this.handleKeyDown);
    window.removeEventListener("keyup", this.handleKeyUp);
  }

  private handleMouseDown = (e: MouseEvent) => {
    const pos = this.getCanvasCoordinates(e.clientX, e.clientY);
    const nodeId = this.getNodeAtPosition(pos);
    const connectionId = this.getConnectionAtPosition(pos);
    const groupId = this.getGroupAtPosition(pos);

    // Left click - check if clicking on node, connection, resize handle, or empty space
    if (e.button === 0) {
      // PRIORITY 1: Check if clicking on connection handle of selected node (drag to connect)
      if (nodeId && this.selectedNodeId === nodeId) {
        const node = this.nodes.get(nodeId);
        if (node && this.isClickingOnConnectionHandle(pos, node)) {
          // Start connection
          this.startConnecting(nodeId, pos);
          e.preventDefault();
          return; // ✅ Stop propagation to prevent lower priority handlers
        }
      }

      // PRIORITY 2: Check if clicking on a node (nodes have priority over containers)
      // ✅ Focus Priority: Nodes are highest priority (except connection handles)
      if (nodeId) {
        // Left click on node - select and drag
        if (this.onNodeClick) this.onNodeClick(nodeId);
        this.selectedNodeId = nodeId;
        this.selectedConnectionId = null;
        this.selectedGroupId = null;
        this.isDragging = true;
        this.draggedNodeId = nodeId;
        this.dragStart = pos;
        this.canvas.style.cursor = "grabbing";
        e.preventDefault();
        return; // ✅ Stop propagation to prevent container/canvas handlers
      }

      // PRIORITY 3: Check if clicking on connection
      // ✅ Focus Priority: Edges come after nodes but before containers
      if (connectionId) {
        this.selectedConnectionId = connectionId;
        this.selectedNodeId = null;
        this.selectedGroupId = null;
        if (this.onConnectionSelected) this.onConnectionSelected(connectionId);
        this.canvas.style.cursor = "default";
        e.preventDefault();
        return; // ✅ Stop propagation to prevent container/canvas handlers
      }

      // PRIORITY 4: Check if clicking on group resize handle (only if group is already selected)
      if (groupId && this.selectedGroupId === groupId) {
        const resizeInfo = this.getResizeHandleAtPosition(pos);
        if (resizeInfo) {
          this.isResizing = true;
          this.resizingGroupId = resizeInfo.groupId;
          this.resizeHandle = resizeInfo.handle;
          this.resizeSection = resizeInfo.section;
          this.resizeStart = pos;
          this.canvas.style.cursor = this.getResizeCursor(resizeInfo.handle);
          e.preventDefault();
          return; // ✅ Stop propagation when resizing
        }
      }

      // PRIORITY 5: Check if clicking on group (to select it for resizing)
      // ✅ Focus Priority: Containers are lower priority than nodes/edges
      if (groupId) {
        this.selectedGroupId = groupId;
        this.selectedNodeId = null;
        this.selectedConnectionId = null;
        e.preventDefault();
        return; // ✅ Stop propagation to prevent canvas pan handler
      }

      // PRIORITY 6: Left click on empty space - pan viewport and deselect
      // ✅ Focus Priority: Canvas panning is lowest priority (only if nothing else hit)
      e.preventDefault();
      this.isPanning = true;
      this.panStart = { x: e.clientX, y: e.clientY };
      this.canvas.style.cursor = "grabbing";
      this.selectedNodeId = null;
      this.selectedConnectionId = null;
      this.selectedGroupId = null;
    }
  };


  private handleMouseMove = (e: MouseEvent) => {
    const pos = this.getCanvasCoordinates(e.clientX, e.clientY);

    // Handle resize
    if (this.isResizing && this.resizingGroupId) {
      const group = this.groups.get(this.resizingGroupId);
      if (group) {
        const dx = pos.x - this.resizeStart!.x;
        const dy = pos.y - this.resizeStart!.y;

        const minWidth = 400;
        const minHeight = 100;

        // Calculate new dimensions based on resize handle
        let newWidth = group.width;
        let newHeight = group.height;
        let newX = group.position.x;
        let newY = group.position.y;

        // Handle corner resizing
        if (
          this.resizeHandle === "tl" ||
          this.resizeHandle === "tr" ||
          this.resizeHandle === "bl" ||
          this.resizeHandle === "br"
        ) {
          // Horizontal resize
          if (this.resizeHandle === "tl" || this.resizeHandle === "bl") {
            newX += dx;
            newWidth -= dx;
          } else {
            newWidth += dx;
          }

          // Vertical resize
          if (this.resizeHandle === "tl" || this.resizeHandle === "tr") {
            newY += dy;
            newHeight -= dy;
          } else {
            newHeight += dy;
          }

          // Apply constraints
          newWidth = Math.max(newWidth, minWidth);
          newHeight = Math.max(newHeight, minHeight);

          // Update group
          group.position.x = newX;
          group.position.y = newY;
          group.width = newWidth;
          group.height = newHeight;

          // ✅ Reposition child nodes to stay within new container bounds
          if (group.children) {
            for (const childId of group.children) {
              const child = this.nodes.get(childId);
              if (child) {
                const constrainedPos = this.constrainNodeToContainer(child);
                child.position = constrainedPos;
              }
            }
          }

          this.resizeStart = pos;
        }
      }
      return;
    }

    // Handle connection drawing
    if (this.isConnecting) {
      this.connectionCurrentPos = pos;
      return;
    }

    // Handle panning
    if (this.isPanning) {
      const dx = e.clientX - this.panStart.x;
      const dy = e.clientY - this.panStart.y;
      this.offset.x += dx;
      this.offset.y += dy;
      this.panStart = { x: e.clientX, y: e.clientY };
      this.canvas.style.cursor = "grabbing";
      return;
    }

    if (this.isDrawingConnection) {
      this.connectionCurrentPos = pos;
      return;
    }

    if (this.isDragging && this.draggedNodeId) {
      const node = this.nodes.get(this.draggedNodeId);
      if (node) {
        const dx = pos.x - this.dragStart.x;
        const dy = pos.y - this.dragStart.y;

        // Update position without snapping during drag (for smooth movement)
        const newX = node.position.x + dx;
        const newY = node.position.y + dy;

        node.position = { x: newX, y: newY };
        
        // Constrain node within container bounds during drag for real-time feedback
        const constrainedPos = this.constrainNodeToContainer(node);
        node.position = constrainedPos;
        
        this.dragStart = pos;
      }
    } else {
      // Update cursor when hovering over nodes, resize handles, or connection handle
      const resizeInfo = this.getResizeHandleAtPosition(pos);
      if (resizeInfo) {
        this.canvas.style.cursor = this.getResizeCursor(resizeInfo.handle);
        return;
      }

      const hoveringNode = this.getNodeAtPosition(pos);
      if (hoveringNode && this.selectedNodeId === hoveringNode) {
        const node = this.nodes.get(hoveringNode);
        if (node && this.isClickingOnConnectionHandle(pos, node)) {
          this.canvas.style.cursor = "crosshair";
          return;
        }
      }
      this.canvas.style.cursor = hoveringNode ? "grab" : "default";
    }
  };

  private handleMouseUp = (e: MouseEvent) => {
    // Handle resize completion
    if (this.isResizing && this.resizingGroupId) {
      const group = this.groups.get(this.resizingGroupId);
      if (group && this.onGroupResized) {
        this.onGroupResized(this.resizingGroupId, group);
      }
      
      this.isResizing = false;
      this.resizingGroupId = null;
      this.resizeHandle = null;
      this.resizeSection = null;
      this.resizeStart = { x: 0, y: 0 };
      this.canvas.style.cursor = "default";
      return;
    }

    // Handle connection completion
    if (this.isConnecting && this.sourceNodeId) {
      const pos = this.getCanvasCoordinates(e.clientX, e.clientY);
      const targetNodeId = this.getNodeAtPosition(pos);

      // Create connection if valid target
      if (targetNodeId && targetNodeId !== this.sourceNodeId) {
        this.createEdge(this.sourceNodeId, targetNodeId);
      }

      // Cancel connection
      this.cancelEdgeCreation();
      this.canvas.style.cursor = "default";
      return;
    }

    // End panning
    if (this.isPanning) {
      this.isPanning = false;
      this.canvas.style.cursor = "default";
      return;
    }

    if (this.isDragging && this.draggedNodeId) {
      const node = this.nodes.get(this.draggedNodeId);
      if (node) {
        // Constrain node within container bounds
        const constrainedPos = this.constrainNodeToContainer(node);
        node.position = constrainedPos;

        // Snap to grid on mouse up
        if (this.config.snapToGrid && this.config.gridSize) {
          const grid = this.config.gridSize;
          node.position.x = Math.round(node.position.x / grid) * grid;
          node.position.y = Math.round(node.position.y / grid) * grid;
        }
        
        if (this.onNodeDragEnd) {
          this.onNodeDragEnd(this.draggedNodeId, node.position);
        }
      }
      
      this.isDragging = false;
      this.draggedNodeId = null;
      this.canvas.style.cursor = "default";
    }
  };

  private handleDoubleClick = (e: MouseEvent) => {
    const pos = this.getCanvasCoordinates(e.clientX, e.clientY);
    const nodeId = this.getNodeAtPosition(pos);

    if (nodeId && this.onNodeDoubleClick) {
      this.onNodeDoubleClick(nodeId);
    }
  };

  private handleWheel = (e: WheelEvent) => {
    e.preventDefault();
    // Zoom disabled - fixed at 100%
  };

  private handleDragOver = (e: DragEvent) => {
    e.preventDefault();
    e.dataTransfer!.dropEffect = "copy";
  };

  private handleDragEnter = (e: DragEvent) => {
    e.preventDefault();
    this.canvas.style.backgroundColor = "rgba(24, 144, 255, 0.05)";
  };

  private handleDragLeave = (e: DragEvent) => {
    e.preventDefault();
    this.canvas.style.backgroundColor = "";
  };

  private handleDrop = (e: DragEvent) => {
    e.preventDefault();
    this.canvas.style.backgroundColor = "";

    const data = e.dataTransfer?.getData("application/json");
    if (!data) return;

    try {
      const nodeData = JSON.parse(data);
      const pos = this.getCanvasCoordinates(e.clientX, e.clientY);

      if (this.onNodeDropped) {
        this.onNodeDropped(nodeData.type, pos);
      }
    } catch (error) {
      console.error("Failed to parse drop data:", error);
    }
  };

  private handleKeyDown = (e: KeyboardEvent) => {
    // ✅ Handle Delete/Backspace for connection or node deletion
    if ((e.key === "Delete" || e.key === "Backspace")) {
      // Priority: Connection > Node > Group
      if (this.selectedConnectionId) {
        e.preventDefault();
        this.deleteConnection(this.selectedConnectionId);
        return;
      }
      
      if (this.selectedNodeId) {
        e.preventDefault();
        this.deleteNode(this.selectedNodeId);
        return;
      }
      
      if (this.selectedGroupId) {
        e.preventDefault();
        this.deleteGroup(this.selectedGroupId);
        return;
      }
    }

    if (e.code === "Space") {
      this.spaceKeyPressed = true;
      e.preventDefault();
    }
  };

  private handleKeyUp = (e: KeyboardEvent) => {
    if (e.code === "Space") {
      this.spaceKeyPressed = false;
      e.preventDefault();
    }
  };

  /**
   * Convert screen coordinates to canvas coordinates
   */
  private getCanvasCoordinates(screenX: number, screenY: number): Position {
    const rect = this.canvas.getBoundingClientRect();
    const x = (screenX - rect.left - this.offset.x) / this.zoom;
    const y = (screenY - rect.top - this.offset.y) / this.zoom;
    return { x, y };
  }

  /**
   * Get node at a specific position
   */
  private getNodeAtPosition(pos: Position): string | null {
    for (const [id, node] of this.nodes) {
      if (
        pos.x >= node.position.x &&
        pos.x <= node.position.x + node.width &&
        pos.y >= node.position.y &&
        pos.y <= node.position.y + node.height
      ) {
        return id;
      }
    }
    return null;
  }

  /**
   * Get group at position
   */
  private getGroupAtPosition(pos: Position): string | null {
    for (const [id, group] of this.groups) {
      if (
        pos.x >= group.position.x &&
        pos.x <= group.position.x + group.width &&
        pos.y >= group.position.y &&
        pos.y <= group.position.y + group.height
      ) {
        return id;
      }
    }
    return null;
  }

  /**
   * Get which decision section (output/supporting) contains position
   */
  getDecisionSectionAtPosition(pos: Position): "output" | "supporting" | null {
    const groupId = this.getGroupAtPosition(pos);
    if (!groupId) return null;

    const group = this.groups.get(groupId);
    if (!group || group.type !== "container") return null;

    const divideY = group.position.y + (group.height * 4) / 10;

    if (pos.y < divideY) {
      return "output";
    } else {
      return "supporting";
    }
  }

  /**
   * Constrain node position to stay within its container
   */
  private constrainNodeToContainer(node: Node): Position {
    // Find which container this node belongs to
    const containerPos = { x: node.position.x, y: node.position.y };
    let containerId: string | null = null;

    for (const [id, group] of this.groups) {
      if (group.children?.includes(node.id)) {
        containerId = id;
        break;
      }
    }

    if (!containerId) {
      // If not in any container, find if center of node is in a container
      const nodeCenter = {
        x: node.position.x + node.width / 2,
        y: node.position.y + node.height / 2,
      };
      containerId = this.getGroupAtPosition(nodeCenter);
    }

    if (!containerId) {
      return containerPos;
    }

    const container = this.groups.get(containerId);
    if (!container) {
      return containerPos;
    }

    // Constrain node within container bounds with padding
    const padding = 10;
    const minX = container.position.x + padding;
    const maxX = container.position.x + container.width - node.width - padding;
    const minY = container.position.y + padding;
    const maxY = container.position.y + container.height - node.height - padding;

    return {
      x: Math.max(minX, Math.min(maxX, containerPos.x)),
      y: Math.max(minY, Math.min(maxY, containerPos.y)),
    };
  }

  /**
   * Start rendering loop
   */
  private startRenderLoop(): void {
    const render = () => {
      this.render();
      requestAnimationFrame(render);
    };
    requestAnimationFrame(render);
  }

  /**
   * Main render function
   */
  private render(): void {
    this.ctx.clearRect(0, 0, this.canvas.width, this.canvas.height);

    this.ctx.save();
    this.ctx.translate(this.offset.x, this.offset.y);
    this.ctx.scale(this.zoom, this.zoom);

    // Draw grid
    this.drawGrid();

    // Draw groups
    this.drawGroups();

    // Draw connections
    this.drawConnections();

    // Draw nodes
    this.drawNodes();

    // Draw preview edge while connecting
    if (this.isConnecting) {
      this.drawPreviewEdge();
    }

    // Draw connection being created
    if (this.isDrawingConnection && this.connectionFromNodeId) {
      this.drawConnectionLine();
    }

    this.ctx.restore();
  }

  /**
   * Draw grid
   */
  private drawGrid(): void {
    if (!this.config.snapToGrid || !this.config.gridSize) return;

    const gridSize = this.config.gridSize;
    this.ctx.strokeStyle = "#e0e0e0";
    this.ctx.lineWidth = 0.5;

    const startX =
      Math.floor(-this.offset.x / this.zoom / gridSize) * gridSize;
    const startY =
      Math.floor(-this.offset.y / this.zoom / gridSize) * gridSize;
    const endX = startX + (this.canvas.width / this.zoom) * 2;
    const endY = startY + (this.canvas.height / this.zoom) * 2;

    for (let x = startX; x < endX; x += gridSize) {
      this.ctx.beginPath();
      this.ctx.moveTo(x, startY);
      this.ctx.lineTo(x, endY);
      this.ctx.stroke();
    }

    for (let y = startY; y < endY; y += gridSize) {
      this.ctx.beginPath();
      this.ctx.moveTo(startX, y);
      this.ctx.lineTo(endX, y);
      this.ctx.stroke();
    }
  }

  /**
   * Draw groups (containers)
   */
  private drawGroups(): void {
    for (const group of this.groups.values()) {
      this.drawGroup(group);
    }
  }

  /**
   * Draw a single group
   */
  private drawGroup(group: Group): void {
    const isSelected = this.selectedGroupId === group.id;

    // Draw main container background
    this.ctx.fillStyle = "rgba(200, 220, 240, 0.08)";
    this.ctx.strokeStyle = isSelected ? "#1890ff" : "#d0d0d0";
    this.ctx.lineWidth = isSelected ? 2 : 1;
    this.ctx.setLineDash(isSelected ? [5, 5] : []);

    this.ctx.fillRect(
      group.position.x,
      group.position.y,
      group.width,
      group.height
    );
    this.ctx.strokeRect(
      group.position.x,
      group.position.y,
      group.width,
      group.height
    );

    this.ctx.setLineDash([]);

    // Draw dividing line for 4:6 vertical split (top to bottom)
    if (group.type === "container") {
      const divideY = group.position.y + (group.height * 4) / 10;
      this.ctx.strokeStyle = "#d0d0d0";
      this.ctx.lineWidth = 1;
      this.ctx.setLineDash([3, 3]);
      this.ctx.beginPath();
      this.ctx.moveTo(group.position.x, divideY);
      this.ctx.lineTo(group.position.x + group.width, divideY);
      this.ctx.stroke();
      this.ctx.setLineDash([]);

      // Draw section labels
      this.ctx.fillStyle = "#999";
      this.ctx.font = "11px Arial";
      this.ctx.textAlign = "center";

      // Top section (Output Decision) - 40%
      this.ctx.fillText(
        "Output Decision",
        group.position.x + group.width / 2,
        group.position.y + 15
      );

      // Bottom section (Supporting Decision) - 60%
      this.ctx.fillText(
        "Supporting Decision",
        group.position.x + group.width / 2,
        group.position.y + group.height - 15
      );
    }

    // Draw label
    this.ctx.fillStyle = "#333";
    this.ctx.font = "bold 12px Arial";
    this.ctx.textAlign = "left";
    this.ctx.fillText(
      group.label,
      group.position.x + 8,
      group.position.y + 25
    );

    // Draw resize handles for selected groups
    if (isSelected) {
      this.drawResizeHandles(group);
    }
  }

  /**
   * Draw resize handles for a group
   */
  private drawResizeHandles(group: Group): void {
    const handleSize = 8;
    const divider = group.height * 0.4; // 40% from top

    // Top section corners
    const topCorners = [
      // Top-left
      {
        x: group.position.x,
        y: group.position.y,
        label: "tl",
      },
      // Top-right
      {
        x: group.position.x + group.width,
        y: group.position.y,
        label: "tr",
      },
    ];

    // Bottom section corners
    const bottomCorners = [
      // Bottom-left
      {
        x: group.position.x,
        y: group.position.y + group.height,
        label: "bl",
      },
      // Bottom-right
      {
        x: group.position.x + group.width,
        y: group.position.y + group.height,
        label: "br",
      },
    ];

    const allCorners = [...topCorners, ...bottomCorners];

    // Draw handles
    allCorners.forEach((corner) => {
      this.ctx.fillStyle = "rgba(24, 144, 255, 0.8)";
      this.ctx.strokeStyle = "#1890ff";
      this.ctx.lineWidth = 1;

      this.ctx.fillRect(
        corner.x - handleSize / 2,
        corner.y - handleSize / 2,
        handleSize,
        handleSize
      );
      this.ctx.strokeRect(
        corner.x - handleSize / 2,
        corner.y - handleSize / 2,
        handleSize,
        handleSize
      );
    });
  }

  /**
   * Draw nodes
   */
  private drawNodes(): void {
    for (const node of this.nodes.values()) {
      this.drawNode(node);
    }
  }

  /**
   * Draw a single node
   */
  private drawNode(node: Node): void {
    const { position, width, height, label, type } = node;

    // Draw background
    this.ctx.fillStyle =
      this.selectedNodeId === node.id ? "#bbdefb" : "#ffffff";
    this.ctx.strokeStyle =
      this.selectedNodeId === node.id ? "#1976d2" : "#1565c0";
    this.ctx.lineWidth = this.selectedNodeId === node.id ? 3 : 2;

    this.ctx.fillRect(position.x, position.y, width, height);
    this.ctx.strokeRect(position.x, position.y, width, height);

    // Draw label
    this.ctx.fillStyle = "#000000";
    this.ctx.font = "bold 12px Arial";
    this.ctx.textAlign = "center";
    this.ctx.textBaseline = "middle";

    const textX = position.x + width / 2;
    const textY = position.y + height / 2;

    // Wrap text if needed
    const words = label.split(" ");
    let lineHeight = 14;
    let lines: string[] = [];
    let currentLine = "";

    for (const word of words) {
      const testLine = currentLine ? `${currentLine} ${word}` : word;
      const metrics = this.ctx.measureText(testLine);
      if (metrics.width > width - 10) {
        if (currentLine) lines.push(currentLine);
        currentLine = word;
      } else {
        currentLine = testLine;
      }
    }
    if (currentLine) lines.push(currentLine);

    const startY = textY - (lines.length * lineHeight) / 2;
    lines.forEach((line, index) => {
      this.ctx.fillText(line, textX, startY + index * lineHeight);
    });

    // Draw connection handle if selected
    if (this.selectedNodeId === node.id) {
      this.drawConnectionHandle(node);
    }
  }

  /**
   * Draw connections
   */
  private drawConnections(): void {
    for (const connection of this.connections.values()) {
      this.drawConnection(connection);
    }
  }

  /**
   * Draw a single connection with improved arrow head rendering
   */
  private drawConnection(connection: Connection): void {
    const sourceNode = this.nodes.get(connection.source);
    const targetNode = this.nodes.get(connection.target);

    if (!sourceNode || !targetNode) return;

    const startX = sourceNode.position.x + sourceNode.width / 2;
    const startY = sourceNode.position.y + sourceNode.height / 2;
    const endX = targetNode.position.x + targetNode.width / 2;
    const endY = targetNode.position.y + targetNode.height / 2;

    // Determine if this connection is selected
    const isSelected = this.selectedConnectionId === connection.id;

    // Calculate arrow direction from start to end
    const angle = Math.atan2(endY - startY, endX - startX);
    const arrowSize = 15; // Increased for visibility
    const arrowInset = arrowSize + 3;
    
    // Shorten the line to account for arrowhead
    const lineEndX = endX - arrowInset * Math.cos(angle);
    const lineEndY = endY - arrowInset * Math.sin(angle);

    // Draw line with selection styling
    if (isSelected) {
      this.ctx.strokeStyle = "#1976d2";
      this.ctx.lineWidth = 3;
      this.ctx.shadowColor = "rgba(25, 118, 210, 0.3)";
      this.ctx.shadowBlur = 6;
    } else {
      this.ctx.strokeStyle = "#424242";
      this.ctx.lineWidth = 2;
      this.ctx.shadowColor = "transparent";
      this.ctx.shadowBlur = 0;
    }

    this.ctx.beginPath();
    this.ctx.moveTo(startX, startY);
    this.ctx.lineTo(lineEndX, lineEndY);
    this.ctx.stroke();

    // Reset shadow for arrowhead
    this.ctx.shadowColor = "transparent";
    this.ctx.shadowBlur = 0;

    // Draw arrowhead as filled triangle (MUST be filled and stroked for visibility)
    const arrowColor = isSelected ? "#1976d2" : "#424242";
    this.ctx.fillStyle = arrowColor;
    this.ctx.strokeStyle = arrowColor;
    this.ctx.lineWidth = 1.5;
    this.ctx.lineCap = "round";
    this.ctx.lineJoin = "round";
    
    // Create arrow head pointing toward target
    const angle1 = angle - Math.PI / 6;
    const angle2 = angle + Math.PI / 6;
    
    this.ctx.beginPath();
    this.ctx.moveTo(endX, endY); // Arrow tip
    this.ctx.lineTo(
      endX - arrowSize * Math.cos(angle1),
      endY - arrowSize * Math.sin(angle1)
    );
    this.ctx.lineTo(
      endX - arrowSize * Math.cos(angle2),
      endY - arrowSize * Math.sin(angle2)
    );
    this.ctx.closePath();
    
    // ✅ Fill first, then stroke for maximum visibility
    this.ctx.fill();
    this.ctx.stroke();
  }

  /**
   * Draw connection line being created
   */
  private drawConnectionLine(): void {
    const fromNode = this.nodes.get(this.connectionFromNodeId!);
    if (!fromNode) return;

    const startX = fromNode.position.x + fromNode.width / 2;
    const startY = fromNode.position.y + fromNode.height / 2;

    this.ctx.strokeStyle = "#42a5f5";
    this.ctx.lineWidth = 2;
    this.ctx.setLineDash([5, 5]);
    this.ctx.beginPath();
    this.ctx.moveTo(startX, startY);
    this.ctx.lineTo(this.connectionCurrentPos.x, this.connectionCurrentPos.y);
    this.ctx.stroke();
    this.ctx.setLineDash([]);
  }

  /**
   * Add a node to the canvas
   */
  addNode(node: Node): void {
    // Enforce size limits for decision nodes
    let width = node.width || 100;
    let height = node.height || 60;

    if (node.type === "decision") {
      width = 100;
      height = 80;
    }

    this.nodes.set(node.id, {
      ...node,
      width,
      height,
    });
  }

  /**
   * Remove a node from the canvas
   */
  removeNode(nodeId: string): void {
    this.nodes.delete(nodeId);
    // Remove connections related to this node
    for (const [id, conn] of this.connections) {
      if (conn.source === nodeId || conn.target === nodeId) {
        this.connections.delete(id);
      }
    }
    // Remove from groups
    for (const group of this.groups.values()) {
      if (group.children) {
        group.children = group.children.filter((id) => id !== nodeId);
      }
    }
  }

  /**
   * Add a group to the canvas
   */
  addGroup(group: Group): void {
    // Enforce size limits for containers
    let width = group.width;
    let height = group.height;

    if (group.type === "container") {
      width = 606; // Fixed width for containers
      height = 541; // Fixed height for containers
    }

    this.groups.set(group.id, {
      ...group,
      width,
      height,
      children: group.children || [],
    });
  }

  /**
   * Remove a group from the canvas
   */
  removeGroup(groupId: string): void {
    this.groups.delete(groupId);
  }

  /**
   * Get a group by ID
   */
  getGroup(groupId: string): Group | undefined {
    return this.groups.get(groupId);
  }

  /**
   * Get all groups
   */
  getGroups(): Group[] {
    return Array.from(this.groups.values());
  }

  /**
   * Add node to a group
   */
  addNodeToGroup(nodeId: string, groupId: string): void {
    const group = this.groups.get(groupId);
    if (group && !group.children?.includes(nodeId)) {
      if (!group.children) {
        group.children = [];
      }
      group.children.push(nodeId);
    }
  }

  /**
   * Remove node from a group
   */
  removeNodeFromGroup(nodeId: string, groupId: string): void {
    const group = this.groups.get(groupId);
    if (group && group.children) {
      group.children = group.children.filter((id) => id !== nodeId);
    }
  }

  /**
   * Add a connection to the canvas
   */
  addConnection(connection: Connection): void {
    this.connections.set(connection.id, connection);
  }

  /**
   * Remove a connection from the canvas
   */
  removeConnection(connectionId: string): void {
    this.connections.delete(connectionId);
  }

  /**
   * Start creating a connection
   */
  startConnection(nodeId: string): void {
    if (!this.nodes.has(nodeId)) return;
    this.isDrawingConnection = true;
    this.connectionFromNodeId = nodeId;
  }

  /**
   * Complete a connection
   */
  completeConnection(targetNodeId: string): void {
    if (
      !this.isDrawingConnection ||
      !this.connectionFromNodeId ||
      this.connectionFromNodeId === targetNodeId
    ) {
      this.cancelConnection();
      return;
    }

    const connection: Connection = {
      id: `conn_${this.connectionFromNodeId}_${targetNodeId}_${Date.now()}`,
      source: this.connectionFromNodeId,
      target: targetNodeId,
    };

    if (this.onConnectionCreated) {
      this.onConnectionCreated(connection);
    }

    this.cancelConnection();
  }

  /**
   * Cancel connection creation
   */
  cancelConnection(): void {
    this.isDrawingConnection = false;
    this.connectionFromNodeId = null;
    this.connectionCurrentPos = { x: 0, y: 0 };
  }

  /**
   * Set callback for node click
   */
  setOnNodeClick(callback: (nodeId: string) => void): void {
    this.onNodeClick = callback;
  }

  /**
   * Set callback for node double click
   */
  setOnNodeDoubleClick(callback: (nodeId: string) => void): void {
    this.onNodeDoubleClick = callback;
  }

  /**
   * Set callback for node drag end
   */
  setOnNodeDragEnd(
    callback: (nodeId: string, position: Position) => void
  ): void {
    this.onNodeDragEnd = callback;
  }

  /**
   * Set callback for connection created
   */
  setOnConnectionCreated(callback: (connection: Connection) => void): void {
    this.onConnectionCreated = callback;
  }

  /**
   * Set callback for canvas right click
   */
  setOnCanvasRightClick(callback: (position: Position) => void): void {
    this.onCanvasRightClick = callback;
  }

  /**
   * Set callback for node dropped from palette
   */
  setOnNodeDropped(callback: (nodeType: string, position: Position) => void): void {
    this.onNodeDropped = callback;
  }

  /**
   * Set callback for connection selection
   */
  setOnConnectionSelected(callback: (connectionId: string) => void): void {
    this.onConnectionSelected = callback;
  }

  /**
   * Set callback for connection deletion
   */
  setOnConnectionDeleted(callback: (connectionId: string) => void): void {
    this.onConnectionDeleted = callback;
  }

  /**
   * Pan canvas
   */
  pan(dx: number, dy: number): void {
    this.offset.x += dx;
    this.offset.y += dy;
  }

  /**
   * Set zoom level
   */
  setZoom(zoom: number): void {
    const minZoom = this.config.minZoom || 0.1;
    const maxZoom = this.config.maxZoom || 3;
    this.zoom = Math.max(minZoom, Math.min(maxZoom, zoom));
  }

  /**
   * Get zoom level
   */
  getZoom(): number {
    return this.zoom;
  }

  /**
   * Get all nodes
   */
  getNodes(): Node[] {
    return Array.from(this.nodes.values());
  }

  /**
   * Get all connections
   */
  getConnections(): Connection[] {
    return Array.from(this.connections.values());
  }

  /**
   * Get canvas width
   */
  getCanvasWidth(): number {
    return this.canvas.width;
  }

  /**
   * Get canvas height
   */
  getCanvasHeight(): number {
    return this.canvas.height;
  }

  /**
   * Get a specific node
   */
  getNode(nodeId: string): Node | undefined {
    return this.nodes.get(nodeId);
  }

  /**
   * Update a node
   */
  updateNode(nodeId: string, updates: Partial<Node>): void {
    const node = this.nodes.get(nodeId);
    if (node) {
      // Enforce size limits for decision nodes
      if (node.type === "decision") {
        if (updates.width !== undefined) {
          updates.width = 100;
        }
        if (updates.height !== undefined) {
          updates.height = 80;
        }
      }
      Object.assign(node, updates);
    }
  }

  /**
   * Delete a node
   */
  private deleteNode(nodeId: string): void {
    this.removeNode(nodeId);
    this.selectedNodeId = null;
  }

  /**
   * Delete a group
   */
  private deleteGroup(groupId: string): void {
    this.removeGroup(groupId);
    this.selectedGroupId = null;
  }

  /**
   * Select a node
   */
  selectNode(nodeId: string | null): void {
    this.selectedNodeId = nodeId;
  }

  /**
   * Get selected node ID
   */
  getSelectedNodeId(): string | null {
    return this.selectedNodeId;
  }

  /**
   * Check if position is within a group
   */
  isPositionInGroup(pos: Position): string | null {
    return this.getGroupAtPosition(pos);
  }

  /**
   * Get decision section at position (output or supporting)
   */
  getDecisionSection(pos: Position): "output" | "supporting" | null {
    return this.getDecisionSectionAtPosition(pos);
  }

  /**
   * Fit canvas to all nodes and groups
   */
  fitToView(): void {
    // Only fit to groups (containers), not individual nodes
    let minX = Infinity,
      minY = Infinity,
      maxX = -Infinity,
      maxY = -Infinity;

    // Include only groups (containers)
    for (const group of this.groups.values()) {
      minX = Math.min(minX, group.position.x);
      minY = Math.min(minY, group.position.y);
      maxX = Math.max(maxX, group.position.x + group.width);
      maxY = Math.max(maxY, group.position.y + group.height);
    }

    // If no groups, fit to nodes
    if (minX === Infinity || minY === Infinity) {
      for (const node of this.nodes.values()) {
        minX = Math.min(minX, node.position.x);
        minY = Math.min(minY, node.position.y);
        maxX = Math.max(maxX, node.position.x + node.width);
        maxY = Math.max(maxY, node.position.y + node.height);
      }
    }

    // If still no content, return early
    if (minX === Infinity || minY === Infinity) return;

    const padding = 50;
    const width = this.canvas.width;
    const height = this.canvas.height;
    const modelWidth = maxX - minX + padding * 2;
    const modelHeight = maxY - minY + padding * 2;

    // Calculate zoom to fit all content
    this.zoom = Math.min(
      width / modelWidth,
      height / modelHeight,
      this.config.maxZoom || 3
    );

    // Center the content
    this.offset.x = width / 2 - ((minX + maxX) / 2) * this.zoom;
    this.offset.y = height / 2 - ((minY + maxY) / 2) * this.zoom;
  }

  /**
   * Center view on a specific bounding box or all content
   */
  centerView(
    boundingBox?: { minX: number; minY: number; maxX: number; maxY: number }
  ): void {
    let minX = Infinity,
      minY = Infinity,
      maxX = -Infinity,
      maxY = -Infinity;

    if (boundingBox) {
      minX = boundingBox.minX;
      minY = boundingBox.minY;
      maxX = boundingBox.maxX;
      maxY = boundingBox.maxY;
    } else {
      // Calculate bounding box for all groups and nodes
      for (const group of this.groups.values()) {
        minX = Math.min(minX, group.position.x);
        minY = Math.min(minY, group.position.y);
        maxX = Math.max(maxX, group.position.x + group.width);
        maxY = Math.max(maxY, group.position.y + group.height);
      }

      for (const node of this.nodes.values()) {
        minX = Math.min(minX, node.position.x);
        minY = Math.min(minY, node.position.y);
        maxX = Math.max(maxX, node.position.x + node.width);
        maxY = Math.max(maxY, node.position.y + node.height);
      }

      // If no content, return
      if (minX === Infinity) return;
    }

    const padding = 50;
    const width = this.canvas.width;
    const height = this.canvas.height;

    // Center without changing zoom
    const centerX = (minX + maxX) / 2;
    const centerY = (minY + maxY) / 2;
    this.offset.x = width / 2 - centerX * this.zoom;
    this.offset.y = height / 2 - centerY * this.zoom;
  }

  /**
   * Draw connection handle on selected node
   */
  private drawConnectionHandle(node: Node): void {
    const handleSize = 12;
    const handleX = node.position.x + node.width;
    const handleY = node.position.y + node.height / 2;

    // Draw handle circle
    this.ctx.fillStyle = "#1976d2";
    this.ctx.beginPath();
    this.ctx.arc(handleX, handleY, handleSize / 2, 0, Math.PI * 2);
    this.ctx.fill();

    // Draw arrow icon inside handle
    this.ctx.strokeStyle = "#ffffff";
    this.ctx.lineWidth = 1.5;
    this.ctx.beginPath();
    this.ctx.moveTo(handleX - 2, handleY - 2);
    this.ctx.lineTo(handleX + 2, handleY);
    this.ctx.lineTo(handleX - 2, handleY + 2);
    this.ctx.stroke();
  }

  /**
   * Check if click is on the connection handle
   */
  private isClickingOnConnectionHandle(pos: Position, node: Node): boolean {
    const handleSize = 12;
    const handleX = node.position.x + node.width;
    const handleY = node.position.y + node.height / 2;

    const dx = pos.x - handleX;
    const dy = pos.y - handleY;
    const distance = Math.sqrt(dx * dx + dy * dy);

    return distance <= handleSize;
  }

  /**
   * Start connection from a node
   */
  private startConnecting(nodeId: string, pos: Position): void {
    this.isConnecting = true;
    this.sourceNodeId = nodeId;
    this.connectionCurrentPos = pos;
    this.canvas.style.cursor = "crosshair";
  }

  /**
   * Create an edge between two nodes
   */
  private createEdge(sourceId: string, targetId: string): void {
    // ✅ CRITICAL: Prevent self-loops
    if (sourceId === targetId) {
      console.warn("Cannot create self-loop connection");
      return;
    }

    // ✅ CRITICAL: Prevent duplicate connections between same nodes
    for (const conn of this.connections.values()) {
      if (conn.source === sourceId && conn.target === targetId) {
        console.warn(`Connection from ${sourceId} to ${targetId} already exists`);
        return;
      }
    }

    const connectionId = `conn-${Date.now()}-${Math.random().toString(36).substr(2, 9)}`;
    const connection: Connection = {
      id: connectionId,
      source: sourceId,
      target: targetId,
    };

    this.connections.set(connectionId, connection);

    if (this.onConnectionCreated) {
      this.onConnectionCreated(connection);
    }
  }

  /**
   * Cancel edge creation and clean up connection state
   */
  private cancelEdgeCreation(): void {
    this.isConnecting = false;
    this.sourceNodeId = null;
    this.connectionCurrentPos = { x: 0, y: 0 };
  }

  /**
   * Draw preview edge while connecting (with visual feedback)
   */
  private drawPreviewEdge(): void {
    if (!this.isConnecting || !this.sourceNodeId) return;

    const sourceNode = this.nodes.get(this.sourceNodeId);
    if (!sourceNode) return;

    const startX = sourceNode.position.x + sourceNode.width / 2;
    const startY = sourceNode.position.y + sourceNode.height / 2;
    const endX = this.connectionCurrentPos.x;
    const endY = this.connectionCurrentPos.y;

    // ✅ Check if hovering over a valid drop target (any node except source)
    const targetNode = this.getNodeAtPosition(this.connectionCurrentPos);
    const isValidDropTarget = targetNode && targetNode !== this.sourceNodeId;

    // Calculate arrow direction for preview
    const angle = Math.atan2(endY - startY, endX - startX);
    const arrowSize = 15;
    
    // Shorten the preview line to account for arrowhead
    const lineEndX = endX - arrowSize * Math.cos(angle);
    const lineEndY = endY - arrowSize * Math.sin(angle);

    // ✅ Draw dashed preview line with color feedback
    this.ctx.strokeStyle = isValidDropTarget ? "#66bb6a" : "#42a5f5"; // Green if valid, blue otherwise
    this.ctx.lineWidth = 2;
    this.ctx.setLineDash([5, 5]);
    this.ctx.lineCap = "round";
    this.ctx.lineJoin = "round";
    this.ctx.beginPath();
    this.ctx.moveTo(startX, startY);
    this.ctx.lineTo(lineEndX, lineEndY);
    this.ctx.stroke();
    this.ctx.setLineDash([]);

    // ✅ Draw preview arrowhead with color feedback
    this.ctx.fillStyle = isValidDropTarget ? "#66bb6a" : "#42a5f5";
    this.ctx.strokeStyle = isValidDropTarget ? "#66bb6a" : "#42a5f5";
    this.ctx.lineWidth = 1.5;
    this.ctx.lineCap = "round";
    this.ctx.lineJoin = "round";
    this.ctx.beginPath();
    this.ctx.moveTo(endX, endY); // Arrow tip pointing to cursor
    this.ctx.lineTo(
      endX - arrowSize * Math.cos(angle - Math.PI / 6),
      endY - arrowSize * Math.sin(angle - Math.PI / 6)
    );
    this.ctx.lineTo(
      endX - arrowSize * Math.cos(angle + Math.PI / 6),
      endY - arrowSize * Math.sin(angle + Math.PI / 6)
    );
    this.ctx.closePath();
    this.ctx.fill();
    this.ctx.stroke();

    // ✅ Highlight valid drop target node with subtle glow
    if (isValidDropTarget) {
      const targetNodeObj = this.nodes.get(targetNode);
      if (targetNodeObj) {
        this.ctx.fillStyle = "rgba(102, 187, 106, 0.15)"; // Subtle green highlight
        this.ctx.fillRect(
          targetNodeObj.position.x - 2,
          targetNodeObj.position.y - 2,
          targetNodeObj.width + 4,
          targetNodeObj.height + 4
        );
      }
    }

    // ✅ Update cursor to reflect validity
    this.canvas.style.cursor = isValidDropTarget ? "pointer" : "crosshair";
  }

  /**
   * Check if click is on a connection
   */
  private getConnectionAtPosition(pos: Position): string | null {
    const hitDistance = 10; // Pixels

    for (const [id, connection] of this.connections) {
      const sourceNode = this.nodes.get(connection.source);
      const targetNode = this.nodes.get(connection.target);

      if (!sourceNode || !targetNode) continue;

      const startX = sourceNode.position.x + sourceNode.width / 2;
      const startY = sourceNode.position.y + sourceNode.height / 2;
      const endX = targetNode.position.x + targetNode.width / 2;
      const endY = targetNode.position.y + targetNode.height / 2;

      // Calculate distance from point to line segment
      const distance = this.distanceToLineSegment(
        pos.x,
        pos.y,
        startX,
        startY,
        endX,
        endY
      );

      if (distance <= hitDistance) {
        return id;
      }
    }

    return null;
  }

  /**
   * Calculate distance from point to line segment
   */
  private distanceToLineSegment(
    px: number,
    py: number,
    x1: number,
    y1: number,
    x2: number,
    y2: number
  ): number {
    const dx = x2 - x1;
    const dy = y2 - y1;
    const lengthSquared = dx * dx + dy * dy;

    let t = ((px - x1) * dx + (py - y1) * dy) / lengthSquared;
    t = Math.max(0, Math.min(1, t));

    const closestX = x1 + t * dx;
    const closestY = y1 + t * dy;

    const distX = px - closestX;
    const distY = py - closestY;

    return Math.sqrt(distX * distX + distY * distY);
  }

  /**
   * Delete a connection
   */
  private deleteConnection(connectionId: string): void {
    if (this.connections.has(connectionId)) {
      this.connections.delete(connectionId);
      this.selectedConnectionId = null;

      if (this.onConnectionDeleted) {
        this.onConnectionDeleted(connectionId);
      }
    }
  }

  /**
   * Cleanup resources
   */
  destroy(): void {
    this.removeEventListeners();
    this.nodes.clear();
    this.connections.clear();
  }

  /**
   * Export canvas state as JSON
   */
  exportState(): { nodes: Node[]; connections: Connection[]; groups: Group[] } {
    return {
      nodes: Array.from(this.nodes.values()),
      connections: Array.from(this.connections.values()),
      groups: Array.from(this.groups.values()),
    };
  }

  /**
   * Import canvas state from JSON
   */
  importState(state: { nodes: Node[]; connections: Connection[]; groups?: Group[] }): void {
    this.nodes.clear();
    this.connections.clear();
    this.groups.clear();

    for (const node of state.nodes) {
      this.addNode(node);
    }

    for (const connection of state.connections) {
      this.addConnection(connection);
    }

    if (state.groups) {
      for (const group of state.groups) {
        this.addGroup(group);
      }
    }
  }

  /**
   * Get resize handle information at position
   */
  private getResizeHandleAtPosition(
    pos: Position
  ): { groupId: string; handle: "tl" | "tr" | "bl" | "br"; section: "top" | "bottom" } | null {
    if (!this.selectedGroupId) return null;

    const group = this.groups.get(this.selectedGroupId);
    if (!group) return null;

    const handleSize = 16; // Larger hit area for easier clicking
    const divider = group.height * 0.4; // 40% from top

    // Get the 4 corners for top and bottom sections
    const topSection = {
      x: group.position.x,
      y: group.position.y,
      width: group.width,
      height: divider,
    };

    const bottomSection = {
      x: group.position.x,
      y: group.position.y + divider,
      width: group.width,
      height: group.height - divider,
    };

    // Check top-left corner
    if (
      pos.x >= topSection.x - handleSize / 2 &&
      pos.x <= topSection.x + handleSize / 2 &&
      pos.y >= topSection.y - handleSize / 2 &&
      pos.y <= topSection.y + handleSize / 2
    ) {
      return { groupId: this.selectedGroupId, handle: "tl", section: "top" };
    }

    // Check top-right corner
    if (
      pos.x >= topSection.x + topSection.width - handleSize / 2 &&
      pos.x <= topSection.x + topSection.width + handleSize / 2 &&
      pos.y >= topSection.y - handleSize / 2 &&
      pos.y <= topSection.y + handleSize / 2
    ) {
      return { groupId: this.selectedGroupId, handle: "tr", section: "top" };
    }

    // Check bottom-left corner
    if (
      pos.x >= bottomSection.x - handleSize / 2 &&
      pos.x <= bottomSection.x + handleSize / 2 &&
      pos.y >= bottomSection.y + bottomSection.height - handleSize / 2 &&
      pos.y <= bottomSection.y + bottomSection.height + handleSize / 2
    ) {
      return { groupId: this.selectedGroupId, handle: "bl", section: "bottom" };
    }

    // Check bottom-right corner
    if (
      pos.x >= bottomSection.x + bottomSection.width - handleSize / 2 &&
      pos.x <= bottomSection.x + bottomSection.width + handleSize / 2 &&
      pos.y >= bottomSection.y + bottomSection.height - handleSize / 2 &&
      pos.y <= bottomSection.y + bottomSection.height + handleSize / 2
    ) {
      return { groupId: this.selectedGroupId, handle: "br", section: "bottom" };
    }

    return null;
  }

  /**
   * Get cursor style for resize handle
   */
  private getResizeCursor(handle: string): string {
    switch (handle) {
      case "tl":
      case "br":
        return "nwse-resize";
      case "tr":
      case "bl":
        return "nesw-resize";
      default:
        return "default";
    }
  }
}
