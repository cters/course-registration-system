"use client";

import React, { useEffect, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { Button, message, Tooltip, Space, Divider, Input, Modal, Table } from "antd";
import {
  SaveOutlined,
  UndoOutlined,
  RedoOutlined,
  FullscreenOutlined,
  ImportOutlined,
  ExportOutlined,
  EyeOutlined,
  QuestionCircleOutlined,
  ZoomInOutlined,
  ZoomOutOutlined,
  BorderOutlined,
  AimOutlined,
  PlusOutlined,
  UserOutlined,
  CloudUploadOutlined,
} from "@ant-design/icons";

interface DecisionServiceEditorProps {
  xml?: string;
  isView?: boolean;
  onSave?: (data: { xml: string; success: boolean }) => void;
  modelId?: string;
  modelName?: string;
  modelData?: any;
  zoom?: number;
  onZoomIn?: () => void;
  onZoomOut?: () => void;
  onFit?: () => void;
  onCenter?: () => void;
}

declare global {
  interface Window {
    FlowableDecisionServiceEditor?: any;
  }
}

export default function DecisionServiceEditor({
  xml = "",
  isView = false,
  onSave,
  modelId,
  modelName = "Decision Service",
  modelData,
  zoom = 100,
  onZoomIn,
  onZoomOut,
  onFit,
  onCenter,
}: DecisionServiceEditorProps) {
  const router = useRouter();
  const containerRef = useRef<HTMLDivElement>(null);
  const canvasContainerRef = useRef<HTMLDivElement>(null);
  const editorRef = useRef<any>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [hasUnsavedChanges, setHasUnsavedChanges] = useState(false);
  const [canUndo, setCanUndo] = useState(false);
  const [canRedo, setCanRedo] = useState(false);
  const [isDeploying, setIsDeploying] = useState(false);
  
  // Canvas and interaction state
  const [canvasZoom, setCanvasZoom] = useState(1);
  const [canvasOffset, setCanvasOffset] = useState({ x: 0, y: 0 });
  const [isPanning, setIsPanning] = useState(false);
  const [panStart, setPanStart] = useState({ x: 0, y: 0 });
  const [draggedNode, setDraggedNode] = useState<any>(null);
  const [selectedNode, setSelectedNode] = useState<string | null>(null);
  const [showProperties, setShowProperties] = useState<boolean>(true);
  const [selectedElement, setSelectedElement] = useState<any>(null);
  const [showTableModal, setShowTableModal] = useState(false);
  const [selectedTableId, setSelectedTableId] = useState<string | null>(null);
  const [availableTables, setAvailableTables] = useState<any[]>([]);
  const [loadingTables, setLoadingTables] = useState(false);
  const [tableFilterText, setTableFilterText] = useState('');
  
  // Decision nodes state
  const [decisionNodes, setDecisionNodes] = useState<any[]>([]);
  
  // Connections state
  const [connections, setConnections] = useState<any[]>([]);
  
  // Connection drawing state
  const [isDrawingConnection, setIsDrawingConnection] = useState(false);
  const [connectionStart, setConnectionStart] = useState<{ nodeId: string; x: number; y: number } | null>(null);
  const [connectionCurrent, setConnectionCurrent] = useState<{ x: number; y: number } | null>(null);
  const [hoveredNodeId, setHoveredNodeId] = useState<string | null>(null);

  // Helper function to resolve table name from ID or name
  const resolveTableName = (tableRef: string): string => {
    if (!tableRef) return '';
    
    // Try to find by name first
    const byName = availableTables.find(table => table.name === tableRef);
    if (byName) return byName.name;
    
    // Try to find by ID or key
    const byId = availableTables.find(table => table.id === tableRef || table.key === tableRef);
    if (byId) return byId.name;
    
    // Fallback to the tableRef as is
    return tableRef;
  };
  
  // Only Decision node type available in palette
  const nodeTypes = [
    { type: "decision", label: "Decision", color: "#e6f7ff", borderColor: "#1890ff", icon: "📊" },
  ];

  // Fetch decision tables when component mounts and when modal opens
  useEffect(() => {
    if (showTableModal && availableTables.length === 0) {
      fetchDecisionTables();
    }
  }, [showTableModal]);

  // Also fetch decision tables on component mount to enable table name resolution
  useEffect(() => {
    if (availableTables.length === 0) {
      fetchDecisionTables();
    }
  }, []);

  const fetchDecisionTables = async () => {
    setLoadingTables(true);
    try {
      // Get basic auth headers (same as useModels hook)
      const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8080';
      const API_USERNAME = process.env.NEXT_PUBLIC_API_USERNAME || 'rest-admin';
      const API_PASSWORD = process.env.NEXT_PUBLIC_API_PASSWORD || 'test';
      const credentials = btoa(`${API_USERNAME}:${API_PASSWORD}`);

      // Fetch from Flowable Repository API (same as overview page)
      const response = await fetch(`${API_BASE_URL}/repository/models`, {
        method: 'GET',
        headers: {
          'Authorization': `Basic ${credentials}`,
          'Content-Type': 'application/json',
        },
      });

      if (!response.ok) {
        throw new Error('Failed to fetch models');
      }

      const data = await response.json();
      
      // Filter for DMN models (same filtering logic as overview page)
      const models = (data.data || data || []);
      const dmnModels = models.filter((model: any) => {
        const category = model.category?.toLowerCase() || '';
        const name = model.name?.toLowerCase() || '';
        const key = model.key?.toLowerCase() || '';
        
        return category === 'dmn' || 
               category === 'decision' ||
               name.includes('dmn') ||
               key.includes('dmn');
      });
      
      // Transform API response to table format
      const tables = dmnModels.map((table: any) => ({
        id: table.id || table.key,
        name: table.name || table.title,
        description: table.description || `Last modified: ${new Date(table.lastUpdateTime).toLocaleDateString()}`,
        key: table.key,
        lastModified: table.lastUpdateTime ? new Date(table.lastUpdateTime).toLocaleDateString() : 'Unknown',
        category: table.category,
      }));
      
      setAvailableTables(tables);
    } catch (error) {
      console.error('Error fetching decision tables:', error);
      message.error('Failed to load decision tables');
      setAvailableTables([]);
    } finally {
      setLoadingTables(false);
    }
  };

  // Filter tables based on search text
  const filteredTables = availableTables.filter(table =>
    table.name.toLowerCase().includes(tableFilterText.toLowerCase()) ||
    table.description.toLowerCase().includes(tableFilterText.toLowerCase())
  );

  // Parse XML and extract decision nodes
  const parseDecisionServiceXml = (xmlString: string) => {
    try {
      const parser = new DOMParser();
      const xmlDoc = parser.parseFromString(xmlString, 'text/xml');

      // Check for parsing errors
      if (xmlDoc.getElementsByTagName('parsererror').length > 0) {
        console.warn('⚠️ XML parsing error');
        return;
      }

      // ✅ NEW: Build a map of decision ID -> role (from decisionService elements)
      const decisionRoleMap = new Map<string, string>();
      
      xmlDoc.querySelectorAll('decisionService').forEach((serviceEl: Element) => {
        // Map encapsulated decisions
        serviceEl.querySelectorAll('encapsulatedDecision').forEach((el: Element) => {
          const href = el.getAttribute('href');
          if (href) {
            const decisionId = href.replace('#', '').trim();
            decisionRoleMap.set(decisionId, 'encapsulated');
          }
        });
        
        // Map output decisions
        serviceEl.querySelectorAll('outputDecision').forEach((el: Element) => {
          const href = el.getAttribute('href');
          if (href) {
            const decisionId = href.replace('#', '').trim();
            decisionRoleMap.set(decisionId, 'output');
          }
        });
      });

      // Extract decision nodes from DMN XML
      const decisions = xmlDoc.querySelectorAll('decision');
      const extractedNodes: any[] = [];
      const yOffset = 50;

      decisions.forEach((decision: Element, index: number) => {
        const id = decision.getAttribute('id') || `decision-${index}`;
        const name = decision.getAttribute('name') || `Decision ${index + 1}`;
        
        // Extract position from custom attributes (if saved)
        const savedX = decision.getAttribute('data-x');
        const savedY = decision.getAttribute('data-y');
        let position = {
          x: 100 + (index % 3) * 250,
          y: yOffset + Math.floor(index / 3) * 150,
        };
        
        // Use saved position if available
        if (savedX !== null && savedY !== null) {
          position = {
            x: parseFloat(savedX),
            y: parseFloat(savedY),
          };
        }
        
        // Extract description if available
        const description = decision.querySelector('description')?.textContent || '';
        
        // Extract decision table reference if available
        const decisionTable = decision.querySelector('decisionTable');
        // Try to get decision table name from the decision table element, fallback to ID
        let tableRef = decisionTable?.getAttribute('id') || '';
        const decisionTableName = decisionTable?.getAttribute('name');
        
        if (decisionTableName) {
          tableRef = decisionTableName;
        }
        
        // Try to match with availableTables to get the full name
        if (availableTables && availableTables.length > 0) {
          // First try to match by name
          const matchedByName = availableTables.find(table => 
            table.name === tableRef || table.name === decisionTableName
          );
          if (matchedByName) {
            tableRef = matchedByName.name;
          } else {
            // Try to match by ID or key
            const matchedById = availableTables.find(table => 
              table.id === tableRef || table.key === tableRef
            );
            if (matchedById) {
              tableRef = matchedById.name;
            }
          }
        }

        // ✅ NEW: Get role from decisionService mapping
        const role = decisionRoleMap.get(id) || null;

        extractedNodes.push({
          id,
          label: name,
          type: 'decision',
          position,
          description,
          tableRef,
          role,  // ✅ Include role info
        });
      });

      // Only update if nodes were found
      if (extractedNodes.length > 0) {
        console.log('✅ Parsed decision nodes from XML:', extractedNodes);
        setDecisionNodes(extractedNodes);
      }
    } catch (error) {
      console.error('❌ Error parsing XML:', error);
    }
  };

  // Parse XML when it's loaded or when availableTables changes
  useEffect(() => {
    if (xml && xml.trim().length > 0) {
      parseDecisionServiceXml(xml);
    }
  }, [xml, availableTables]);

  // Initialize Flowable Decision Service Editor
  useEffect(() => {
    const initializeEditor = async () => {
      if (!containerRef.current) return;

      setIsLoading(true);

      try {
        // Load Flowable editor scripts if not already loaded
        if (!window.FlowableDecisionServiceEditor) {
          await loadFlowableScripts();
        }

        if (window.FlowableDecisionServiceEditor && containerRef.current) {
          // Initialize the Decision Service editor
          editorRef.current = new window.FlowableDecisionServiceEditor({
            container: containerRef.current,
            xml: xml || createDefaultDecisionServiceXml(),
            propertiesPanelContainer: containerRef.current.querySelector('.properties-panel'),
            elementsPanelContainer: containerRef.current.querySelector('.elements-panel'),
            keyboard: {
              bindTo: document
            },
            // Decision service specific configuration
            decisionService: {
              enableDecisionTableEditor: true,
              enableLiteralExpressionEditor: true,
              enableInvocationEditor: true,
              enableBusinessKnowledgeModelEditor: true,
            },
            // Callbacks
            onChange: () => {
              setHasUnsavedChanges(true);
              updateUndoRedoState();
            },
            onReady: () => {
              console.log("✅ Flowable Decision Service Editor initialized");
              setIsLoading(false);
              updateUndoRedoState();
            },
            onError: (error: any) => {
              console.error("❌ Decision Service Editor error:", error);
              message.error("Failed to initialize Decision Service editor");
            }
          });
        }
      } catch (error) {
        console.error("❌ Failed to initialize Decision Service editor:", error);
        message.error("Failed to load Decision Service editor");
        setIsLoading(false);
      }
    };

    initializeEditor();

    // Cleanup
    return () => {
      if (editorRef.current && editorRef.current.destroy) {
        editorRef.current.destroy();
      }
    };
  }, [xml]);

  // Load Flowable Decision Service Editor scripts
  const loadFlowableScripts = (): Promise<void> => {
    return new Promise((resolve, reject) => {
      // In a real implementation, you would load the actual Flowable editor scripts
      // For now, we'll simulate the loading
      setTimeout(() => {
        // Mock Flowable Decision Service Editor
        window.FlowableDecisionServiceEditor = class MockFlowableDecisionServiceEditor {
          constructor(options: any) {
            this.container = options.container;
            this.xml = options.xml;
            this.onChange = options.onChange;
            this.onReady = options.onReady;
            this.onError = options.onError;
            
            // Simulate initialization
            setTimeout(() => {
              if (this.onReady) this.onReady();
            }, 1000);
          }

          container: HTMLElement;
          xml: string;
          onChange: () => void;
          onReady: () => void;
          onError: (error: any) => void;

          getXml() {
            return this.xml;
          }

          setXml(xml: string) {
            this.xml = xml;
            if (this.onChange) this.onChange();
          }

          canUndo() {
            return Math.random() > 0.5; // Mock implementation
          }

          canRedo() {
            return Math.random() > 0.5; // Mock implementation
          }

          undo() {
            console.log("Undo called");
            if (this.onChange) this.onChange();
          }

          redo() {
            console.log("Redo called");
            if (this.onChange) this.onChange();
          }

          fit() {
            console.log("Fit to screen called");
          }

          zoom(factor: number) {
            console.log("Zoom called with factor:", factor);
          }

          center() {
            console.log("Center view called");
          }

          destroy() {
            console.log("Editor destroyed");
          }

          exportXml() {
            return Promise.resolve({ xml: this.xml });
          }

          importXml(xml: string) {
            return Promise.resolve().then(() => {
              this.setXml(xml);
            });
          }
        };

        resolve();
      }, 100);
    });
  };

  // Create minimal empty decision service XML structure
  const createDefaultDecisionServiceXml = (): string => {
    const timestamp = new Date().toISOString();
    return `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/DMN/" 
             xmlns:dmndi="https://www.omg.org/spec/DMN/20191111/DMNDI/" 
             xmlns:dc="http://www.omg.org/spec/DMN/20180521/DC/" 
             xmlns:di="http://www.omg.org/spec/DMN/20180521/DI/"
             id="${modelId || 'decision-service'}" 
             name="${modelName}" 
             namespace="http://www.flowable.org/dmn">
  
  <decisionService id="decisionService_1" name="${modelName}">
    <description>Empty decision service created on ${timestamp}</description>
  </decisionService>
  
</definitions>`;
  };

  // Update undo/redo button states
  const updateUndoRedoState = () => {
    if (editorRef.current) {
      setCanUndo(editorRef.current.canUndo?.() || false);
      setCanRedo(editorRef.current.canRedo?.() || false);
    }
  };

  // Canvas interaction handlers
  const handleMouseDown = (e: React.MouseEvent) => {
    // Don't pan if drawing connection
    if (isDrawingConnection) return;
    
    if (e.button === 1 || (e.button === 0 && e.shiftKey)) { // Middle click or Shift+click for panning
      setIsPanning(true);
      setPanStart({ x: e.clientX - canvasOffset.x, y: e.clientY - canvasOffset.y });
      e.preventDefault();
    }
  };

  const handleMouseMove = (e: React.MouseEvent) => {
    if (isPanning) {
      setCanvasOffset({
        x: e.clientX - panStart.x,
        y: e.clientY - panStart.y,
      });
    }
    
    // Update connection line while drawing
    if (isDrawingConnection && connectionStart) {
      handleConnectionMouseMove(e);
    }
  };

  const handleMouseUp = () => {
    setIsPanning(false);
    if (isDrawingConnection) {
      handleCancelConnection();
    }
  };

  const handleWheel = (e: React.WheelEvent) => {
    if (e.ctrlKey || e.metaKey) {
      e.preventDefault();
      const delta = e.deltaY > 0 ? 0.9 : 1.1;
      setCanvasZoom(prev => Math.min(Math.max(prev * delta, 0.1), 3));
    }
  };

  // Node interaction handlers
  const handleNodeDragStart = (nodeId: string, e: React.MouseEvent) => {
    const node = decisionNodes.find(n => n.id === nodeId);
    if (node) {
      setDraggedNode({
        ...node,
        dragOffset: {
          x: e.clientX - (node.position.x * canvasZoom + canvasOffset.x),
          y: e.clientY - (node.position.y * canvasZoom + canvasOffset.y),
        }
      });
    }
    e.stopPropagation();
  };

  const handleNodeDrag = (e: React.MouseEvent) => {
    // Update connection line while drawing
    if (isDrawingConnection && connectionStart) {
      handleConnectionMouseMove(e);
      return; // Don't drag node while drawing connection
    }
    
    if (draggedNode) {
      const newPosition = {
        x: (e.clientX - draggedNode.dragOffset.x - canvasOffset.x) / canvasZoom,
        y: (e.clientY - draggedNode.dragOffset.y - canvasOffset.y) / canvasZoom,
      };

      setDecisionNodes(prev => prev.map(node =>
        node.id === draggedNode.id
          ? { ...node, position: newPosition }
          : node
      ));
      setHasUnsavedChanges(true);
    }
  };

  const handleNodeDragEnd = () => {
    setDraggedNode(null);
  };

  // Add new node from palette
  const handleAddNode = (nodeType: any, position?: { x: number, y: number }) => {
    const newNode = {
      id: `${nodeType.type}-${Date.now()}`,
      type: nodeType.type,
      label: `${nodeType.label} ${decisionNodes.length + 1}`,
      position: position || { x: 300, y: 200 },
      section: "encapsulated", // Default to encapsulated section
      color: nodeType.color,
      borderColor: nodeType.borderColor,
      tableRef: '', // Initialize empty table reference
      description: '', // Initialize empty description
    };

    setDecisionNodes(prev => [...prev, newNode]);
    setHasUnsavedChanges(true);
    message.success(`Added ${nodeType.label}`);
  };

  // Delete selected node
  const handleDeleteNode = (nodeId: string) => {
    setDecisionNodes(prev => prev.filter(node => node.id !== nodeId));
    setConnections(prev => prev.filter(conn => conn.from !== nodeId && conn.to !== nodeId));
    setSelectedNode(null);
    setHasUnsavedChanges(true);
  };

  // Add connection between nodes
  const handleAddConnection = (fromId: string, toId: string) => {
    const connectionExists = connections.some(conn => 
      conn.from === fromId && conn.to === toId
    );

    if (!connectionExists && fromId !== toId) {
      const newConnection = {
        id: `conn-${Date.now()}`,
        from: fromId,
        to: toId,
      };
      console.log('🟢 handleAddConnection - Creating connection:', newConnection);
      console.log('🟢 Current nodes:', decisionNodes.map(n => ({ id: n.id, label: n.label })));
      setConnections(prev => [...prev, newConnection]);
      setHasUnsavedChanges(true);
      message.success('Connection created');
    } else if (connectionExists) {
      message.warning('Connection already exists');
    } else if (fromId === toId) {
      message.warning('Cannot connect a node to itself');
    }
  };

  // Start drawing connection from a node
  // Handle mouse move while drawing connection
  const handleConnectionMouseMove = (e: React.MouseEvent) => {
    if (isDrawingConnection && connectionStart && canvasContainerRef.current) {
      const canvasRect = canvasContainerRef.current.getBoundingClientRect();
      const x = (e.clientX - canvasRect.left - canvasOffset.x) / canvasZoom;
      const y = (e.clientY - canvasRect.top - canvasOffset.y) / canvasZoom;
      console.log('🟡 handleConnectionMouseMove - Updating position:', { x, y });
      setConnectionCurrent({ x, y });
    }
  };

  // Cancel connection drawing
  const handleCancelConnection = () => {
    setIsDrawingConnection(false);
    setConnectionStart(null);
    setConnectionCurrent(null);
    setHoveredNodeId(null);
  };

  // Move node between sections
  const handleMoveNodeToSection = (nodeId: string, section: "output" | "encapsulated") => {
    setDecisionNodes(prev => prev.map(node =>
      node.id === nodeId ? { ...node, section } : node
    ));
    setHasUnsavedChanges(true);
  };

  // Handle drop on canvas sections
  const handleDropOnSection = (e: React.DragEvent, section: "output" | "encapsulated") => {
    e.preventDefault();
    const nodeTypeData = e.dataTransfer.getData("application/json");
    if (nodeTypeData) {
      try {
        const nodeType = JSON.parse(nodeTypeData);
        
        // Calculate position relative to canvas container (not section)
        // This way position is in canvas content coordinate system
        if (canvasContainerRef.current) {
          const canvasRect = canvasContainerRef.current.getBoundingClientRect();
          const position = {
            x: (e.clientX - canvasRect.left - canvasOffset.x) / canvasZoom,
            y: (e.clientY - canvasRect.top - canvasOffset.y) / canvasZoom,
          };
          
          // Now adjust position to be relative to section
          const sectionOffsetY = {
            output: 74,
            encapsulated: 314,
          };
          const sectionOffsetX = 150;
          const sectionOffsetTop = sectionOffsetY[section as keyof typeof sectionOffsetY] || 74;
          
          // Subtract section offsets to get position relative to section
          const relativePosition = {
            x: position.x - sectionOffsetX,
            y: position.y - sectionOffsetTop,
          };
          
          console.log('📍 Node dropped at:', { 
            clientX: e.clientX, 
            clientY: e.clientY, 
            canvasPosition: position, 
            relativePosition, 
            section 
          });
          
          const newNode = {
            id: `${nodeType.type}-${Date.now()}`,
            type: nodeType.type,
            label: `${nodeType.label} ${decisionNodes.length + 1}`,
            position: relativePosition,
            section,
            color: nodeType.color,
            borderColor: nodeType.borderColor,
            tableRef: '', // Initialize empty table reference
            description: '', // Initialize empty description
          };

          setDecisionNodes(prev => [...prev, newNode]);
          setHasUnsavedChanges(true);
          message.success(`Added ${nodeType.label} to ${section} section`);
        }
      } catch (error) {
        console.error("Error parsing drop data:", error);
      }
    }
  };


  // Handle save
  const handleSave = async () => {
    if (!editorRef.current) {
      message.error("Editor not initialized");
      return;
    }

    try {
      // Generate XML from current canvas nodes instead of relying on editor's XML
      const generatedXml = generateXmlFromNodes(decisionNodes, modelName || "Decision Service");
      
      if (generatedXml) {
        setHasUnsavedChanges(false);
        onSave?.({ xml: generatedXml, success: true });
      } else {
        throw new Error("Failed to generate XML from nodes");
      }
    } catch (error) {
      console.error("Save error:", error);
      message.error("Failed to save decision service");
      onSave?.({ xml: "", success: false });
    }
  };

  // Deploy Decision Service to Flowable
  const handleDeployDecisionService = async () => {
    setIsDeploying(true);

    try {
      // Generate XML from current nodes
      const generatedXml = generateXmlFromNodes(decisionNodes, modelName || "Decision Service");
      
      if (!generatedXml || generatedXml.trim() === '') {
        message.error('Failed to generate Decision Service XML for deployment');
        setIsDeploying(false);
        return;
      }

      // Check if we have at least one decision node
      if (decisionNodes.length === 0) {
        message.warning('Cannot deploy: Please add at least one decision to the service.');
        setIsDeploying(false);
        return;
      }

      // Create a Blob from the Decision Service XML content
      const dsBlob = new Blob([generatedXml], { type: 'application/xml' });
      const dsFile = new File([dsBlob], `${modelName || 'decision-service'}.dmn`, { type: 'application/xml' });

      // Get Flowable configuration from environment
      const FLOWABLE_BASE_URL = process.env.NEXT_PUBLIC_FLOWABLE_BASE_URL || 'http://localhost:8080';
      const FLOWABLE_USERNAME = process.env.NEXT_PUBLIC_FLOWABLE_USERNAME || 'admin';
      const FLOWABLE_PASSWORD = process.env.NEXT_PUBLIC_FLOWABLE_PASSWORD || 'test';

      // Create Basic Auth credentials
      const credentials = btoa(`${FLOWABLE_USERNAME}:${FLOWABLE_PASSWORD}`);

      // Create FormData for multipart/form-data request
      const formData = new FormData();
      formData.append('file', dsFile);

      console.log('🔍 Deploy Decision Service Debug:');
      console.log('URL:', `${FLOWABLE_BASE_URL}/flowable-rest/dmn-api/dmn-repository/deployments`);
      console.log('Username:', FLOWABLE_USERNAME);
      console.log('Auth header:', `Basic ${credentials}`);

      // Deploy to Flowable REST API
      const response = await fetch(`${FLOWABLE_BASE_URL}/flowable-rest/dmn-api/dmn-repository/deployments`, {
        method: 'POST',
        headers: {
          'Authorization': `Basic ${credentials}`
        },
        body: formData
      });

      if (!response.ok) {
        throw new Error(`Deploy Decision Service failed: ${response.status} ${response.statusText}`);
      }

      const result = await response.json();
      console.log('Deploy Decision Service result:', result);

      // Show success notification
      message.success('Deploy Decision Service successfully');

    } catch (error) {
      console.error('Deploy Decision Service error:', error);
      message.error(`Deploy Decision Service failed: ${error instanceof Error ? error.message : 'Unknown error'}`);
    } finally {
      setIsDeploying(false);
    }
  };

  // Generate XML from decision nodes
  const generateXmlFromNodes = (nodes: any[], serviceName: string): string => {
    const timestamp = new Date().toISOString();
    const API_BASE_URL = process.env.NEXT_PUBLIC_API_BASE_URL || 'http://localhost:8080';

    // Build decision elements from nodes
    const decisionElements = nodes.map((node, index) => {
      // Check if node has actual decision table data
      const hasDecisionTable = node.properties?.decisionTable && node.properties.decisionTable.inputs?.length > 0;
      
      if (hasDecisionTable) {
        // Use actual decision table data from node properties
        const table = node.properties.decisionTable;
        const inputs = table.inputs || [];
        const outputs = table.outputs || [];
        const rules = table.rules || [];

        // Generate input elements
        const inputElements = inputs.map((input: any, i: number) => `
      <input id="input_${node.id}_${i}" label="${input.name || input.label}">
        <inputExpression id="inputExpression_${node.id}_${i}" typeRef="${input.type || 'string'}">
          <text>${input.variableName || input.expression || `input_${i + 1}`}</text>
        </inputExpression>
      </input>`).join('');

        // Generate output elements
        const outputElements = outputs.map((output: any, i: number) => `
      <output id="output_${node.id}_${i}" label="${output.name || output.label}" name="${output.variableName || `output_${i + 1}`}" typeRef="${output.type || 'string'}"/>`).join('');

        // Generate rule elements
        const ruleElements = rules.map((rule: any, ruleIdx: number) => {
          const inputEntries = (rule.inputEntries || []).map((entry: string, entryIdx: number) => 
            `<inputEntry id="inputEntry_${node.id}_${ruleIdx}_${entryIdx}"><text><![CDATA[${entry || '-'}]]></text></inputEntry>`
          ).join('');
          
          const outputEntries = (rule.outputEntries || []).map((entry: string, entryIdx: number) => 
            `<outputEntry id="outputEntry_${node.id}_${ruleIdx}_${entryIdx}"><text><![CDATA[${entry || '-'}]]></text></outputEntry>`
          ).join('');
          
          return `
      <rule id="rule_${node.id}_${ruleIdx}">
        ${inputEntries}
        ${outputEntries}
      </rule>`;
        }).join('');

        return `
  <decision id="${node.id}" name="${node.label}" data-x="${node.position?.x || 0}" data-y="${node.position?.y || 0}">
    <description>${node.description || `Decision ${index + 1}`}</description>
    ${connections.some(c => c.to === node.id) ? `
    <informationRequirement>
      ${connections
        .filter(c => c.to === node.id)
        .map(c => `<requiredDecision href="#${c.from}"/>`)
        .join('\n      ')}
    </informationRequirement>
    ` : ''}
    <decisionTable id="decisionTable_${node.id}" name="${node.tableRef || `Table_${node.id}`}" hitPolicy="${table.hitPolicy || 'FIRST'}">
      ${inputElements}
      ${outputElements}
      ${ruleElements}
    </decisionTable>
  </decision>`;
      } else {
        // Use default template (when no decision table data available)
        return `
  <decision id="${node.id}" name="${node.label}" data-x="${node.position?.x || 0}" data-y="${node.position?.y || 0}">
    <description>${node.description || `Decision ${index + 1}`}</description>
    ${connections.some(c => c.to === node.id) ? `
    <informationRequirement>
      ${connections
        .filter(c => c.to === node.id)
        .map(c => `<requiredDecision href="#${c.from}"/>`)
        .join('\n      ')}
    </informationRequirement>
    ` : ''}
    <decisionTable id="decisionTable_${node.id}" name="${node.tableRef || `Table_${node.id}`}">
      <input id="input_${node.id}" label="Input">
        <inputExpression id="inputExpression_${node.id}" typeRef="string">
          <text>inputVariable</text>
        </inputExpression>
      </input>
      <output id="output_${node.id}" label="Result" name="result" typeRef="string"/>
      <rule id="rule_${node.id}">
        <inputEntry id="inputEntry_${node.id}">
          <text></text>
        </inputEntry>
        <outputEntry id="outputEntry_${node.id}">
          <text></text>
        </outputEntry>
      </rule>
    </decisionTable>
  </decision>`;
      }
    }).join('\n');

    // Build decision service references
    const outputDecision = nodes.length > 0 ? `href="#${nodes[0].id}"` : '';
    const encapsulatedDecisions = nodes.length > 1 
      ? nodes.slice(1).map(node => `<encapsulatedDecision href="#${node.id}"/>`).join('\n    ')
      : '';

    const xml = `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/" 
             xmlns:dmndi="https://www.omg.org/spec/DMN/20191111/DMNDI/" 
             xmlns:dc="http://www.omg.org/spec/DMN/20180521/DC/" 
             xmlns:di="http://www.omg.org/spec/DMN/20180521/DI/"
             xmlns:kie="http://www.drools.org/kie/dmn/1.2"
             xmlns:feel="http://www.omg.org/spec/DMN/20180521/FEEL/"
             xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance"
             id="${modelId || 'decision-service-model'}" 
             name="${serviceName}"
             typeLanguage="http://www.omg.org/spec/DMN/20180521/FEEL/"
             namespace="http://www.flowable.org/dmn">
  
  <decisionService id="decisionService_${Date.now()}" name="${serviceName}">
    <description>Decision service updated on ${timestamp}</description>
    ${outputDecision ? `<outputDecision ${outputDecision}/>` : ''}
    ${encapsulatedDecisions}
  </decisionService>
${decisionElements}
</definitions>`;

    return xml;
  };

  // Handle undo
  const handleUndo = () => {
    if (editorRef.current && editorRef.current.undo) {
      editorRef.current.undo();
      updateUndoRedoState();
    }
  };

  // Handle redo
  const handleRedo = () => {
    if (editorRef.current && editorRef.current.redo) {
      editorRef.current.redo();
      updateUndoRedoState();
    }
  };

  // Handle fit to screen
  const handleFit = () => {
    setCanvasZoom(1);
    setCanvasOffset({ x: 0, y: 0 });
    onFit?.();
  };

  // Handle center view
  const handleCenter = () => {
    setCanvasOffset({ x: 0, y: 0 });
    onCenter?.();
  };

  // Handle zoom in
  const handleZoomIn = () => {
    setCanvasZoom(prev => Math.min(prev * 1.25, 3));
    onZoomIn?.();
  };

  // Handle zoom out
  const handleZoomOut = () => {
    setCanvasZoom(prev => Math.max(prev * 0.8, 0.1));
    onZoomOut?.();
  };

  // Handle import
  const handleImport = () => {
    const input = document.createElement('input');
    input.type = 'file';
    input.accept = '.dmn,.xml';
    input.onchange = async (e) => {
      const file = (e.target as HTMLInputElement).files?.[0];
      if (file) {
        try {
          const text = await file.text();
          if (editorRef.current && editorRef.current.importXml) {
            await editorRef.current.importXml(text);
            setHasUnsavedChanges(true);
            message.success('Decision service imported successfully');
          }
        } catch (error) {
          console.error('Import error:', error);
          message.error('Failed to import decision service');
        }
      }
    };
    input.click();
  };

  // Handle export
  const handleExport = async () => {
    if (!editorRef.current) return;

    try {
      const result = await editorRef.current.exportXml();
      if (result.xml) {
        const blob = new Blob([result.xml], { type: 'application/xml' });
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = `${modelName || 'decision-service'}.dmn`;
        document.body.appendChild(a);
        a.click();
        document.body.removeChild(a);
        URL.revokeObjectURL(url);
        message.success('Decision service exported successfully');
      }
    } catch (error) {
      console.error('Export error:', error);
      message.error('Failed to export decision service');
    }
  };

  return (
    <div style={{ height: "100%", display: "flex", flexDirection: "column" }}>
      {/* Header - Synchronized with other editors */}
      <div style={{
        backgroundColor: '#ffffff',
        borderBottom: '1px solid #e8e8e8',
        padding: '12px 24px',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between'
      }}>
        {/* Left: Logo and Breadcrumbs */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '16px' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            <div style={{
              width: '24px',
              height: '24px',
              backgroundColor: '#ff4d4f',
              borderRadius: '4px',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              color: 'white',
              fontSize: '12px',
              fontWeight: 'bold'
            }}>
              ↑
            </div>
            <span style={{ fontSize: '16px', fontWeight: '600', color: '#262626' }}>
              Flowable DESIGN
            </span>
          </div>

          <div style={{ display: 'flex', alignItems: 'center', gap: '8px', color: '#8c8c8c' }}>
            <span 
              style={{ cursor: 'pointer', color: '#1890ff' }}
              onClick={() => router.push('/')}
            >
              All Models
            </span>
            <span>/</span>
            <span 
              style={{ cursor: 'pointer', color: '#1890ff' }}
              onClick={() => router.push('/')}
            >
              {modelName}
            </span>
          </div>

          <div style={{
            display: 'flex',
            alignItems: 'center',
            gap: '4px',
            padding: '4px 8px',
            backgroundColor: '#f5f5f5',
            borderRadius: '4px',
            border: '1px solid #d9d9d9'
          }}>
            <div style={{
              width: '12px',
              height: '12px',
              backgroundColor: '#9254de',
              borderRadius: '2px',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              color: 'white',
              fontSize: '8px'
            }}>
              ⚡
            </div>
            <span style={{ fontSize: '12px' }}>{modelName}</span>
            <Button type="text" size="small" icon={<PlusOutlined />} />
          </div>
        </div>

        {/* Center: Search */}
        <div style={{ flex: 1, maxWidth: '400px', margin: '0 24px' }}>
          <Input
            placeholder="Search for apps, models and more"
            prefix={<span style={{ color: '#8c8c8c', fontSize: '12px' }}>Ctrl + K</span>}
            style={{ width: '100%' }}
          />
        </div>

        {/* Right: Navigation */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '16px' }}>
          <div style={{ display: 'flex', gap: '8px' }}>
            <Button type="text" size="small">Overview</Button>
            <Button type="text" size="small">Models</Button>
            <Button type="text" size="small" style={{ color: '#9254de', borderBottom: '2px solid #9254de' }}>
              Editing
            </Button>
          </div>
          <Button type="text" icon={<UserOutlined />} />
        </div>
      </div>

      {/* Toolbar */}
      <div
        style={{
          padding: "12px 16px",
          borderBottom: "1px solid #e8e8e8",
          display: "flex",
          alignItems: "center",
          gap: "8px",
        }}
      >
        <Tooltip title="Save">
          <Button 
            type="text" 
            icon={<SaveOutlined />} 
            onClick={handleSave}
            disabled={isView}
          />
        </Tooltip>

        <Tooltip title="Deploy Decision Service">
          <Button 
            type="text" 
            icon={<CloudUploadOutlined />} 
            onClick={handleDeployDecisionService}
            loading={isDeploying}
            disabled={isView || decisionNodes.length === 0}
            style={{ color: '#52c41a' }}
          />
        </Tooltip>

        <Tooltip title="Undo">
          <Button 
            type="text" 
            icon={<UndoOutlined />} 
            onClick={handleUndo}
            disabled={!canUndo || isView}
          />
        </Tooltip>

        <Tooltip title="Redo">
          <Button 
            type="text" 
            icon={<RedoOutlined />} 
            onClick={handleRedo}
            disabled={!canRedo || isView}
          />
        </Tooltip>

        <Divider type="vertical" />

        <Tooltip title="Download">
          <Button 
            type="text" 
            icon={<ExportOutlined />} 
            onClick={handleExport}
          />
        </Tooltip>

        <Tooltip title="Import">
          <Button 
            type="text" 
            icon={<ImportOutlined />} 
            onClick={handleImport}
            disabled={isView}
          />
        </Tooltip>

        <Divider type="vertical" />

        <Tooltip title="Fit to screen">
          <Button 
            type="text" 
            icon={<FullscreenOutlined />} 
            onClick={handleFit}
          />
        </Tooltip>

        <Tooltip title="Zoom In">
          <Button 
            type="text" 
            icon={<ZoomInOutlined />} 
            onClick={handleZoomIn}
          />
        </Tooltip>

        <Tooltip title="Zoom Out">
          <Button 
            type="text" 
            icon={<ZoomOutOutlined />} 
            onClick={handleZoomOut}
          />
        </Tooltip>

        <Tooltip title="Center">
          <Button 
            type="text" 
            icon={<AimOutlined />} 
            onClick={handleCenter}
          />
        </Tooltip>

        <Divider type="vertical" />

        <Tooltip title="Structure view">
          <Button 
            type="text" 
            icon={<EyeOutlined />}
          />
        </Tooltip>

        <Tooltip title="Help">
          <Button 
            type="text" 
            icon={<QuestionCircleOutlined />}
          />
        </Tooltip>
      </div>

      {/* Editor Container */}
      <div style={{ flex: 1, position: "relative", display: "flex" }}>
        {/* Elements Panel */}
        <div
          className="elements-panel"
          style={{
            width: "250px",
            borderRight: "1px solid #d9d9d9",
            backgroundColor: "#fff",
            display: "flex",
            flexDirection: "column",
          }}
        >
          <div style={{ padding: "16px", borderBottom: "1px solid #f0f0f0" }}>
            <h4 style={{ margin: "0 0 8px 0", color: "#262626" }}>Elements</h4>
            <input
              type="text"
              placeholder="Search elements..."
              style={{
                width: "100%",
                padding: "4px 8px",
                border: "1px solid #d9d9d9",
                borderRadius: "4px",
                color: "#262626",
              }}
            />
          </div>
          <div style={{ padding: "16px", display: "flex", flexDirection: "column", gap: "8px" }}>
            {nodeTypes.map((nodeType, index) => (
              <div
                key={index}
                draggable
                style={{
                  padding: "8px",
                  border: `1px solid ${nodeType.borderColor}`,
                  borderRadius: "4px",
                  cursor: "grab",
                  textAlign: "center",
                  backgroundColor: nodeType.color,
                  color: "#262626",
                  fontWeight: "500",
                  fontSize: "12px",
                  transition: "all 0.2s ease",
                  userSelect: "none",
                }}
                onMouseEnter={(e) => {
                  e.currentTarget.style.transform = "scale(1.02)";
                  e.currentTarget.style.boxShadow = "0 2px 4px rgba(0,0,0,0.1)";
                }}
                onMouseLeave={(e) => {
                  e.currentTarget.style.transform = "scale(1)";
                  e.currentTarget.style.boxShadow = "none";
                }}
                onDragStart={(e) => {
                  e.dataTransfer.setData("application/json", JSON.stringify(nodeType));
                  e.currentTarget.style.cursor = "grabbing";
                }}
                onDragEnd={(e) => {
                  e.currentTarget.style.cursor = "grab";
                }}
                onClick={() => handleAddNode(nodeType)}
                title={`Drag to canvas or click to add ${nodeType.label}`}
              >
                {nodeType.icon} {nodeType.label}
              </div>
            ))}
            
            <div style={{ borderTop: "1px solid #f0f0f0", marginTop: "8px", paddingTop: "8px" }}>
              <div style={{ fontSize: "11px", color: "#666", marginBottom: "8px" }}>
                Instructions:
              </div>
              <div style={{ fontSize: "10px", color: "#666", lineHeight: "1.4" }}>
                • Click elements to add to canvas<br/>
                • Drag nodes to move<br/>
                • Drag from blue dot (right) to connect<br/>
                • Drop on green dot (left) to complete<br/>
                • Click connection line to delete<br/>
                • Ctrl+scroll to zoom<br/>
                • Shift+click to pan<br/>
                • Double-click node to rename
              </div>
            </div>
          </div>
        </div>

        {/* Main Canvas */}
        <div style={{ flex: 1, position: "relative", backgroundColor: "#fff" }}>
          {isLoading && (
            <div
              style={{
                position: "absolute",
                inset: 0,
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                backgroundColor: "rgba(255, 255, 255, 0.8)",
                zIndex: 1000,
              }}
            >
              <div>Loading Decision Service Editor...</div>
            </div>
          )}
          
          {/* React Flow Decision Service Canvas */}
          <div 
            ref={canvasContainerRef}
            style={{ 
              width: "100%", 
              height: "100%", 
              position: "relative",
              overflow: "hidden",
              cursor: isPanning ? "grabbing" : "default",
            }}
            onMouseDown={handleMouseDown}
            onMouseMove={handleMouseMove}
            onMouseUp={handleMouseUp}
            onWheel={handleWheel}
            onClick={() => setSelectedNode(null)} // Clear selection when clicking canvas
          >
            {/* Canvas content with zoom and pan transformation */}
            <div
              style={{
                position: "absolute",
                width: "100%",
                height: "100%",
                transform: `translate(${canvasOffset.x}px, ${canvasOffset.y}px) scale(${canvasZoom})`,
                transformOrigin: "0 0",
                transition: isPanning ? "none" : "transform 0.2s ease",
              }}
              onMouseMove={handleNodeDrag}
              onMouseUp={handleNodeDragEnd}
            >
              {/* Parent Decision Service Node */}
              <div
                style={{
                  position: "absolute",
                  left: "150px",
                  top: "74px",
                  width: "606px",
                  height: "541px",
                  backgroundColor: "white",
                  border: "1px solid black",
                  borderRadius: "5px",
                  zIndex: 1,
                }}
              >
                {/* Decision Service Title */}
                <div
                  style={{
                    position: "absolute",
                    top: "-20px",
                    left: "10px",
                    backgroundColor: "white",
                    padding: "2px 8px",
                    fontSize: `${12 / canvasZoom}px`,
                    fontWeight: "bold",
                    color: "#262626",
                  }}
                >
                  {modelName}
                </div>
              </div>

              {/* Output Decisions Section (Top) */}
              <div
                style={{
                  position: "absolute",
                  left: "150px",
                  top: "74px",
                  width: "606px",
                  height: "240px",
                  backgroundColor: "white",
                  border: "1px solid black",
                  borderRadius: "5px 5px 0 0",
                  zIndex: 2,
                  display: "flex",
                  alignItems: "center",
                  justifyContent: "center",
                  color: "#666",
                  fontSize: `${14 / canvasZoom}px`,
                }}
                onDrop={(e) => handleDropOnSection(e, "output")}
                onDragOver={(e) => e.preventDefault()}
              >
                {/* Output Decisions Section Label */}
                <div
                  style={{
                    position: "absolute",
                    top: "8px",
                    left: "12px",
                    fontSize: `${11 / canvasZoom}px`,
                    fontWeight: "500",
                    color: "#262626",
                  }}
                >
                  Output Decisions
                </div>
              </div>

              {/* Encapsulated Decisions Section (Bottom) */}
              <div
                style={{
                  position: "absolute",
                  left: "150px",
                  top: "314px",
                  width: "606px",
                  height: "301px",
                  backgroundColor: "white",
                  borderLeft: "1px solid black",
                  borderRight: "1px solid black",
                  borderBottom: "1px solid black",
                  borderRadius: "0 0 5px 5px",
                  zIndex: 2,
                  display: "flex",
                  alignItems: "center",
                  justifyContent: "center",
                  color: "#666",
                  fontSize: `${14 / canvasZoom}px`,
                }}
                onDrop={(e) => handleDropOnSection(e, "encapsulated")}
                onDragOver={(e) => e.preventDefault()}
              >
                {/* Encapsulated Decisions Section Label */}
                <div
                  style={{
                    position: "absolute",
                    top: "8px",
                    left: "12px",
                    fontSize: `${11 / canvasZoom}px`,
                    fontWeight: "500",
                    color: "#262626",
                  }}
                >
                  Encapsulated Decisions
                </div>
              </div>

              {/* Dynamic Decision Nodes */}
              {decisionNodes.map((node) => (
                <div
                  key={node.id}
                  style={{
                    position: "absolute",
                    left: `${node.position.x}px`,
                    top: `${node.position.y}px`,
                    width: "120px",
                    height: "60px",
                    backgroundColor: node.color,
                    border: `${
                      selectedNode === node.id 
                        ? "3px solid #ff4d4f" 
                        : hoveredNodeId === node.id && isDrawingConnection && connectionStart?.nodeId !== node.id
                        ? "2px solid #52c41a"
                        : "2px solid #1890ff"
                    }`,
                    borderRadius: "4px",
                    zIndex: 3,
                    display: "flex",
                    alignItems: "center",
                    justifyContent: "center",
                    fontSize: `${12 / canvasZoom}px`,
                    color: "#262626",
                    cursor: draggedNode ? "grabbing" : "grab",
                    userSelect: "none",
                    boxShadow: selectedNode === node.id 
                      ? "0 0 8px rgba(255, 77, 79, 0.5)" 
                      : hoveredNodeId === node.id && isDrawingConnection && connectionStart?.nodeId !== node.id
                      ? "0 0 8px rgba(82, 196, 26, 0.5)"
                      : "0 2px 4px rgba(24, 144, 255, 0.15)",
                    transition: "all 0.2s ease",
                  }}
                  onMouseDown={(e) => {
                    if (!isDrawingConnection) {
                      handleNodeDragStart(node.id, e);
                    }
                  }}
                  onClick={(e) => {
                    e.stopPropagation();
                    
                    // If drawing connection, complete it by left click
                    if (isDrawingConnection && connectionStart && connectionStart.nodeId !== node.id) {
                      console.log('🟢 Completing connection:', { from: connectionStart.nodeId, to: node.id });
                      handleAddConnection(connectionStart.nodeId, node.id);
                      setIsDrawingConnection(false);
                      setConnectionStart(null);
                      setConnectionCurrent(null);
                      setHoveredNodeId(null);
                      return;
                    }
                    
                    // Handle normal selection
                    if (selectedNode === node.id) {
                      setSelectedNode(null);
                      setSelectedElement(null);
                      setShowProperties(false);
                      // Cancel connection drawing if clicking on source node
                      if (isDrawingConnection && connectionStart?.nodeId === node.id) {
                        setIsDrawingConnection(false);
                        setConnectionStart(null);
                        setConnectionCurrent(null);
                      }
                    } else {
                      setSelectedNode(node.id);
                      setSelectedElement({
                        id: node.id,
                        name: node.label,
                        documentation: node.description || '',
                        decisionTableRef: node.tableRef,
                      });
                      setShowProperties(true);
                    }
                  }}
                  onDoubleClick={() => {
                    const newLabel = prompt("Enter new label:", node.label);
                    if (newLabel && newLabel.trim()) {
                      setDecisionNodes(prev => prev.map(n => 
                        n.id === node.id ? { ...n, label: newLabel.trim() } : n
                      ));
                      setHasUnsavedChanges(true);
                    }
                  }}
                  onMouseEnter={() => {
                    if (isDrawingConnection) {
                      setHoveredNodeId(node.id);
                    }
                  }}
                  onMouseLeave={() => {
                    if (isDrawingConnection) {
                      setHoveredNodeId(null);
                    }
                  }}
                >
                  {/* Node label and role */}
                  <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'center', gap: '2px' }}>
                    <div>{node.label}</div>
                    {node.role && (
                      <div style={{ fontSize: `${10 / canvasZoom}px`, opacity: 0.7, fontWeight: 'normal', fontStyle: 'italic' }}>
                        ({node.role})
                      </div>
                    )}
                  </div>
                  
                  {/* Node actions when selected - Left side (Copy, Cut, Delete) */}
                  {selectedNode === node.id && (
                    <div
                      style={{
                        position: "absolute",
                        left: "-50px",
                        top: "50%",
                        transform: "translateY(-50%)",
                        display: "flex",
                        flexDirection: "column",
                        gap: "6px",
                        zIndex: 10,
                      }}
                    >
                      {/* Copy button */}
                      <button
                        style={{
                          width: "28px",
                          height: "28px",
                          border: "1px solid #d9d9d9",
                          borderRadius: "3px",
                          backgroundColor: "#fff",
                          cursor: "pointer",
                          fontSize: "14px",
                          display: "flex",
                          alignItems: "center",
                          justifyContent: "center",
                          transition: "all 0.2s ease",
                          boxShadow: "0 2px 4px rgba(0,0,0,0.1)",
                        }}
                        onMouseEnter={(e) => {
                          e.currentTarget.style.backgroundColor = "#f5f5f5";
                          e.currentTarget.style.borderColor = "#1890ff";
                        }}
                        onMouseLeave={(e) => {
                          e.currentTarget.style.backgroundColor = "#fff";
                          e.currentTarget.style.borderColor = "#d9d9d9";
                        }}
                        onClick={(e) => {
                          e.stopPropagation();
                          // Copy node to clipboard as JSON
                          const nodeCopy = {
                            label: node.label,
                            description: node.description,
                            tableRef: node.tableRef,
                          };
                          navigator.clipboard.writeText(JSON.stringify(nodeCopy)).then(() => {
                            message.success('Node copied to clipboard');
                          });
                        }}
                        title="Copy node"
                      >
                        📋
                      </button>

                      {/* Cut button */}
                      <button
                        style={{
                          width: "28px",
                          height: "28px",
                          border: "1px solid #d9d9d9",
                          borderRadius: "3px",
                          backgroundColor: "#fff",
                          cursor: "pointer",
                          fontSize: "14px",
                          display: "flex",
                          alignItems: "center",
                          justifyContent: "center",
                          transition: "all 0.2s ease",
                          boxShadow: "0 2px 4px rgba(0,0,0,0.1)",
                        }}
                        onMouseEnter={(e) => {
                          e.currentTarget.style.backgroundColor = "#f5f5f5";
                          e.currentTarget.style.borderColor = "#faad14";
                        }}
                        onMouseLeave={(e) => {
                          e.currentTarget.style.backgroundColor = "#fff";
                          e.currentTarget.style.borderColor = "#d9d9d9";
                        }}
                        onClick={(e) => {
                          e.stopPropagation();
                          // Cut node (copy + prepare for delete)
                          const nodeCopy = {
                            label: node.label,
                            description: node.description,
                            tableRef: node.tableRef,
                          };
                          navigator.clipboard.writeText(JSON.stringify(nodeCopy)).then(() => {
                            // Mark node as "to be deleted" (visual feedback)
                            const updatedNodes = decisionNodes.map(n =>
                              n.id === node.id ? { ...n, _isCut: true } : n
                            );
                            setDecisionNodes(updatedNodes);
                            message.success('Node cut to clipboard');
                          });
                        }}
                        title="Cut node"
                      >
                        ✂️
                      </button>

                      {/* Delete button */}
                      <button
                        style={{
                          width: "28px",
                          height: "28px",
                          border: "1px solid #ff4d4f",
                          borderRadius: "3px",
                          backgroundColor: "#fff2f0",
                          cursor: "pointer",
                          fontSize: "14px",
                          display: "flex",
                          alignItems: "center",
                          justifyContent: "center",
                          transition: "all 0.2s ease",
                          boxShadow: "0 2px 4px rgba(0,0,0,0.1)",
                        }}
                        onMouseEnter={(e) => {
                          e.currentTarget.style.backgroundColor = "#ffccc7";
                          e.currentTarget.style.borderColor = "#ff4d4f";
                        }}
                        onMouseLeave={(e) => {
                          e.currentTarget.style.backgroundColor = "#fff2f0";
                          e.currentTarget.style.borderColor = "#ff4d4f";
                        }}
                        onClick={(e) => {
                          e.stopPropagation();
                          if (confirm(`Delete ${node.label}?`)) {
                            handleDeleteNode(node.id);
                          }
                        }}
                        title="Delete node"
                      >
                        🗑️
                      </button>
                    </div>
                  )}

                  {/* Node actions when selected - Right side (Arrow selection) */}
                  {selectedNode === node.id && (
                    <div
                      style={{
                        position: "absolute",
                        right: "-50px",
                        top: "50%",
                        transform: "translateY(-50%)",
                        display: "flex",
                        flexDirection: "column",
                        gap: "6px",
                        zIndex: 10,
                      }}
                    >
                      {/* Arrow direction selector */}
                      <button
                        style={{
                          width: "28px",
                          height: "28px",
                          border: "1px solid #1890ff",
                          borderRadius: "3px",
                          backgroundColor: "#e6f7ff",
                          cursor: "pointer",
                          fontSize: "14px",
                          display: "flex",
                          alignItems: "center",
                          justifyContent: "center",
                          transition: "all 0.2s ease",
                          boxShadow: "0 2px 4px rgba(0,0,0,0.1)",
                        }}
                        onMouseEnter={(e) => {
                          e.currentTarget.style.backgroundColor = "#bae7ff";
                          e.currentTarget.style.borderColor = "#0050b3";
                        }}
                        onMouseLeave={(e) => {
                          e.currentTarget.style.backgroundColor = "#e6f7ff";
                          e.currentTarget.style.borderColor = "#1890ff";
                        }}
                        onClick={(e) => {
                          e.stopPropagation();
                          console.log('🔴 Arrow button clicked for node:', node.id);
                          // Start connection drawing from the right edge of current node
                          // Node position is already in canvas coordinates
                          const sectionOffsetY = {
                            output: 74,
                            encapsulated: 314,
                          };
                          const sectionOffsetX = 150;
                          const sectionOffsetTop = sectionOffsetY[node.section as keyof typeof sectionOffsetY] || 74;
                          
                          // Node dimensions: width 120px, height 60px, center at 30px
                          // Start from right edge of node
                          // const startX = sectionOffsetX + node.position.x + 120;
                          // const startY = sectionOffsetTop + node.position.y + 30;
                          const startX = sectionOffsetX + node.position.x - 120;
                          const startY = sectionOffsetTop + node.position.y - 30;
                          
                          console.log('🔴 Setting connection from arrow button:', { nodeId: node.id, startX, startY });
                          setIsDrawingConnection(true);
                          setConnectionStart({ nodeId: node.id, x: startX, y: startY });
                          setConnectionCurrent({ x: startX, y: startY });
                          message.info('Click on another element to complete the connection');
                        }}
                        title="Connect this node to another"
                      >
                        ➜
                      </button>

                      {/* Move to section button */}
                      <button
                        style={{
                          width: "28px",
                          height: "28px",
                          border: "1px solid #d9d9d9",
                          borderRadius: "3px",
                          backgroundColor: "#fff",
                          cursor: "pointer",
                          fontSize: "14px",
                          display: "flex",
                          alignItems: "center",
                          justifyContent: "center",
                          transition: "all 0.2s ease",
                          boxShadow: "0 2px 4px rgba(0,0,0,0.1)",
                        }}
                        onMouseEnter={(e) => {
                          e.currentTarget.style.backgroundColor = "#f5f5f5";
                          e.currentTarget.style.borderColor = "#1890ff";
                        }}
                        onMouseLeave={(e) => {
                          e.currentTarget.style.backgroundColor = "#fff";
                          e.currentTarget.style.borderColor = "#d9d9d9";
                        }}
                        onClick={(e) => {
                          e.stopPropagation();
                          handleMoveNodeToSection(
                            node.id, 
                            node.section === "output" ? "encapsulated" : "output"
                          );
                          message.info(`Moved to ${node.section === "output" ? "encapsulated" : "output"} section`);
                        }}
                        title={`Move to ${node.section === "output" ? "encapsulated" : "output"} section`}
                      >
                        ↕️
                      </button>
                    </div>
                  )}

                  {/* Old action buttons - Top (kept for backward compatibility, can be removed later) */}
                  {selectedNode === node.id && false && (
                    <div
                      style={{
                        position: "absolute",
                        top: "-30px",
                        right: "0px",
                        display: "flex",
                        gap: "4px",
                        zIndex: 10,
                      }}
                    >
                      <button
                        style={{
                          width: "20px",
                          height: "20px",
                          border: "1px solid #d9d9d9",
                          borderRadius: "2px",
                          backgroundColor: "#fff",
                          cursor: "pointer",
                          fontSize: "10px",
                          display: "flex",
                          alignItems: "center",
                          justifyContent: "center",
                        }}
                        onClick={(e) => {
                          e.stopPropagation();
                        }}
                        title="Move to other section"
                      >
                        ↕️
                      </button>
                      <button
                        style={{
                          width: "20px",
                          height: "20px",
                          border: "1px solid #ff4d4f",
                          borderRadius: "2px",
                          backgroundColor: "#fff2f0",
                          cursor: "pointer",
                          fontSize: "10px",
                          display: "flex",
                          alignItems: "center",
                          justifyContent: "center",
                        }}
                        onClick={(e) => {
                          e.stopPropagation();
                          if (confirm(`Delete ${node.label}?`)) {
                            handleDeleteNode(node.id);
                          }
                        }}
                        title="Delete node"
                      >
                        🗑️
                      </button>
                    </div>
                  )}
                </div>
              ))}
            </div>
          </div>

          {/* SVG for connections - positioned outside canvas content to avoid double transform */}
          <svg
            width="100%"
            height="100%"
            style={{
              position: "absolute",
              inset: 0,
              pointerEvents: "none",
              zIndex: 5,
              overflow: "visible",
              transform: `translate(${canvasOffset.x}px, ${canvasOffset.y}px) scale(${canvasZoom})`,
              transformOrigin: "0 0",
            }}
          >
            {/* Arrow marker definition */}
            <defs>
              <marker
                id="arrowhead-normal"
                markerWidth="10"
                markerHeight="10"
                refX="9"
                refY="3"
                orient="auto"
              >
                <polygon points="0 0, 10 3, 0 6" fill="#666" />
              </marker>
              <marker
                id="arrowhead-temporary"
                markerWidth="10"
                markerHeight="10"
                refX="9"
                refY="3"
                orient="auto"
              >
                <polygon points="0 0, 10 3, 0 6" fill="#ff4d4f" />
              </marker>
            </defs>

            {/* Render all connections */}
            {connections.length > 0 ? (console.log('🟢 Rendering', connections.length, 'connections'), null) : null}
            {connections.map((connection) => {
              const fromNode = decisionNodes.find(n => n.id === connection.from);
              const toNode = decisionNodes.find(n => n.id === connection.to);
              
              console.log('🔵 Rendering connection:', { connectionId: connection.id, from: connection.from, to: connection.to, fromNodeFound: !!fromNode, toNodeFound: !!toNode, totalNodes: decisionNodes.length, nodeIds: decisionNodes.map(n => n.id) });
              console.log('🔵 From node:', fromNode ? { id: fromNode.id, position: fromNode.position, section: fromNode.section } : 'NOT FOUND');
              console.log('🔵 To node:', toNode ? { id: toNode.id, position: toNode.position, section: toNode.section } : 'NOT FOUND');
              
              if (!fromNode || !toNode) {
                console.log('❌ Node not found for connection:', connection);
                return null;
              }
              
              // Add section offset to position
              const sectionOffsetY = {
                output: 74,
                encapsulated: 314,
              };
              
              const fromOffsetY = sectionOffsetY[fromNode.section as keyof typeof sectionOffsetY] || 74;
              const toOffsetY = sectionOffsetY[toNode.section as keyof typeof sectionOffsetY] || 74;
              
              const fromX = fromNode.position.x + 150 + 120;
              const fromY = fromNode.position.y + fromOffsetY + 30;
              const toX = toNode.position.x + 150;
              const toY = toNode.position.y + toOffsetY + 30;
              
              // Calculate curve control points for better visualization
              const controlX = (fromX + toX) / 2;
              const controlY = Math.min(fromY, toY) - 50;
              
              console.log('✅ Rendering permanent connection path:', { connectionId: connection.id, fromX, fromY, toX, toY, controlX, controlY });
              
              return (
                <g key={connection.id}>
                  {/* Debug: Always render a simple line first */}
                  <line x1={fromX} y1={fromY} x2={toX} y2={toY} stroke="#ff00ff" strokeWidth="3" opacity="0.7" />
                  
                  {/* Curved connection line */}
                  <path
                    d={`M ${fromX} ${fromY} Q ${controlX} ${controlY} ${toX} ${toY}`}
                    stroke="#666"
                    strokeWidth="2"
                    fill="none"
                    markerEnd="url(#arrowhead-normal)"
                  />
                  {/* Debug circles to show endpoints */}
                  <circle cx={fromX} cy={fromY} r="5" fill="#ff0000" opacity="0.5" />
                  <circle cx={toX} cy={toY} r="5" fill="#00ff00" opacity="0.5" />
                  {/* Click area for deletion */}
                  <g
                    style={{ cursor: "pointer" }}
                    onClick={() => {
                      if (confirm("Delete this connection?")) {
                        setConnections(prev => prev.filter(c => c.id !== connection.id));
                        setHasUnsavedChanges(true);
                        message.success("Connection deleted");
                      }
                    }}
                  >
                    <path
                      d={`M ${fromX} ${fromY} Q ${controlX} ${controlY} ${toX} ${toY}`}
                      stroke="transparent"
                      strokeWidth="10"
                      fill="none"
                    />
                    <title>Click to delete connection</title>
                  </g>
                </g>
              );
            })}

            {/* Temporary connection line while drawing */}
            {isDrawingConnection && connectionStart && connectionCurrent && (
              <g>
                <path
                  d={`M ${connectionStart.x} ${connectionStart.y} L ${connectionCurrent.x} ${connectionCurrent.y}`}
                  stroke="#ff4d4f"
                  strokeWidth="2"
                  strokeDasharray="5,5"
                  fill="none"
                  markerEnd="url(#arrowhead-temporary)"
                />
              </g>
            )}
            
            {/* Debug text showing connection count */}
            <text x="10" y="20" fill="#000" fontSize="16" fontWeight="bold">
              Connections: {connections.length}
            </text>
            
            {/* Debug rect to test SVG visibility */}
            <rect x="10" y="30" width="200" height="30" fill="#ffff00" opacity="0.5" stroke="#ff0000" strokeWidth="2" />
            <text x="20" y="55" fill="#000" fontSize="12">SVG is visible!</text>
            
            {/* Large background rect to test if anything renders */}
            <rect x="0" y="0" width="9999" height="9999" fill="#cccccc" opacity="0.1" />
          </svg>
          
          <div ref={containerRef} style={{ width: "100%", height: "100%", position: "absolute", opacity: 0, pointerEvents: "none" }} />

          {/* Zoom Controls */}
          <div
            style={{
              position: "absolute",
              bottom: "16px",
              left: "16px",
              display: "flex",
              flexDirection: "column",
              gap: "4px",
              backgroundColor: "#fff",
              border: "1px solid #d9d9d9",
              borderRadius: "6px",
              padding: "4px",
            }}
          >
            <Tooltip title="Zoom In">
              <Button size="small" icon={<ZoomInOutlined />} onClick={handleZoomIn} />
            </Tooltip>
            <Tooltip title="Zoom Out">
              <Button size="small" icon={<ZoomOutOutlined />} onClick={handleZoomOut} />
            </Tooltip>
            <Tooltip title="Fit to Screen">
              <Button size="small" icon={<BorderOutlined />} onClick={handleFit} />
            </Tooltip>
            <Tooltip title="Center View">
              <Button size="small" icon={<AimOutlined />} onClick={handleCenter} />
            </Tooltip>
          </div>

          {/* Zoom Level Display */}
          <div
            style={{
              position: "absolute",
              bottom: "16px",
              left: "80px",
              backgroundColor: "#fff",
              border: "1px solid #d9d9d9",
              borderRadius: "4px",
              padding: "4px 8px",
              fontSize: "12px",
              color: "#262626",
              fontWeight: "500",
            }}
          >
            {Math.round(canvasZoom * 100)}%
          </div>
          
          {/* Canvas Info Display */}
          <div
            style={{
              position: "absolute",
              top: "16px",
              right: "320px",
              backgroundColor: "#fff",
              border: "1px solid #d9d9d9",
              borderRadius: "4px",
              padding: "8px 12px",
              fontSize: "11px",
              color: "#666",
              opacity: 0.8,
            }}
          >
            <div>Nodes: {decisionNodes.length}</div>
            <div>Connections: {connections.length}</div>
            {selectedNode && <div>Selected: {decisionNodes.find(n => n.id === selectedNode)?.label}</div>}
          </div>
        </div>

        {/* Properties Panel - Right Sidebar */}
        {showProperties && (
          <div
            className="properties-panel"
            style={{
              width: "350px",
              borderLeft: "1px solid #d9d9d9",
              backgroundColor: "#ffffff",
              display: "flex",
              flexDirection: "column",
              height: "100%",
            }}
          >
            {/* Header */}
            <div style={{ padding: "16px", borderBottom: "1px solid #f0f0f0", backgroundColor: "#fafafa" }}>
              <h4 style={{ margin: "0", color: "#262626", fontSize: "14px", fontWeight: "600" }}>
                {selectedElement ? "Element Properties" : "DMN Diagram – General"}
              </h4>
            </div>

            {/* Content */}
            <div style={{ padding: "16px", flex: 1, overflow: "auto" }}>
              {selectedElement ? (
                // Selected Element Properties
                <>
                  <div style={{ marginBottom: "16px" }}>
                    <label style={{ display: "block", marginBottom: "8px", fontSize: "12px", color: "#262626", fontWeight: "500" }}>
                      Element Name
                    </label>
                    <input
                      type="text"
                      value={selectedElement?.name ?? ""}
                      onChange={(e) => {
                        setSelectedElement({ ...selectedElement, name: e.target.value });
                        const node = decisionNodes.find(n => n.id === selectedElement.id);
                        if (node) {
                          setDecisionNodes(prev => prev.map(n =>
                            n.id === selectedElement.id ? { ...n, label: e.target.value } : n
                          ));
                          setHasUnsavedChanges(true);
                        }
                      }}
                      style={{
                        width: "100%",
                        padding: "8px 12px",
                        border: "1px solid #d9d9d9",
                        borderRadius: "4px",
                        fontSize: "12px",
                        color: "#262626",
                        boxSizing: "border-box",
                      }}
                    />
                  </div>

                  <div style={{ marginBottom: "16px" }}>
                    <label style={{ display: "block", marginBottom: "8px", fontSize: "12px", color: "#262626", fontWeight: "500" }}>
                      Documentation
                    </label>
                    <textarea
                      rows={4}
                      placeholder="Enter element documentation..."
                      value={selectedElement?.documentation ?? ""}
                      onChange={(e) => {
                        setSelectedElement({ ...selectedElement, documentation: e.target.value });
                        const node = decisionNodes.find(n => n.id === selectedElement.id);
                        if (node) {
                          setDecisionNodes(prev => prev.map(n =>
                            n.id === selectedElement.id ? { ...n, description: e.target.value } : n
                          ));
                          setHasUnsavedChanges(true);
                        }
                      }}
                      style={{
                        width: "100%",
                        padding: "8px 12px",
                        border: "1px solid #d9d9d9",
                        borderRadius: "4px",
                        fontSize: "12px",
                        resize: "vertical",
                        color: "#262626",
                        boxSizing: "border-box",
                      }}
                    />
                  </div>

                  <div style={{ marginBottom: "16px" }}>
                    <label style={{ display: "block", marginBottom: "8px", fontSize: "12px", color: "#262626", fontWeight: "500" }}>
                      Decision Table Reference
                    </label>
                    <div style={{ display: "flex", gap: "8px", alignItems: "center" }}>
                      <input
                        type="text"
                        value={resolveTableName(selectedElement?.decisionTableRef ?? "")}
                        placeholder="Click to select a table"
                        readOnly
                        onClick={() => setShowTableModal(true)}
                        style={{
                          flex: 1,
                          padding: "8px 12px",
                          border: "1px solid #d9d9d9",
                          borderRadius: "4px",
                          fontSize: "12px",
                          backgroundColor: "#f5f5f5",
                          color: "#262626",
                          cursor: "pointer",
                          boxSizing: "border-box",
                        }}
                      />
                      <Button
                        type="text"
                        icon={<PlusOutlined />}
                        onClick={() => setShowTableModal(true)}
                        style={{ fontSize: "12px" }}
                        title="Select a decision table"
                      />
                      {selectedElement?.decisionTableRef && (
                        <Button
                          type="text"
                          danger
                          onClick={() => {
                            setSelectedElement({
                              ...selectedElement,
                              decisionTableRef: '',
                            });
                            setDecisionNodes(prev => prev.map(n =>
                              n.id === selectedElement.id
                                ? { ...n, tableRef: '' }
                                : n
                            ));
                            setHasUnsavedChanges(true);
                            message.success('Decision table reference removed');
                          }}
                          style={{ fontSize: "12px" }}
                          title="Clear decision table reference"
                        >
                          ✕
                        </Button>
                      )}
                    </div>
                  </div>

                  <div style={{ borderTop: "1px solid #f0f0f0", paddingTop: "16px" }}>
                    <h5 style={{ margin: "0 0 8px 0", color: "#262626", fontSize: "12px", fontWeight: "600" }}>Details</h5>
                    <div style={{ fontSize: "11px", color: "#666", lineHeight: "1.6" }}>
                      <div><strong>ID:</strong> {selectedElement.id}</div>
                      <div><strong>Type:</strong> Decision</div>
                    </div>
                  </div>
                </>
              ) : (
                // General Diagram Properties
                <>
                  <div style={{ marginBottom: "16px" }}>
                    <label style={{ display: "block", marginBottom: "8px", fontSize: "12px", color: "#262626", fontWeight: "500" }}>
                      Model Key
                    </label>
                    <input
                      type="text"
                      value={modelId ?? ""}
                      readOnly
                      style={{
                        width: "100%",
                        padding: "8px 12px",
                        border: "1px solid #d9d9d9",
                        borderRadius: "4px",
                        backgroundColor: "#f5f5f5",
                        fontSize: "12px",
                        color: "#262626",
                        boxSizing: "border-box",
                      }}
                    />
                  </div>
                  <div style={{ marginBottom: "16px" }}>
                    <label style={{ display: "block", marginBottom: "8px", fontSize: "12px", color: "#262626", fontWeight: "500" }}>
                      Model Name
                    </label>
                    <input
                      type="text"
                      value={modelName ?? ""}
                      readOnly
                      style={{
                        width: "100%",
                        padding: "8px 12px",
                        border: "1px solid #d9d9d9",
                        borderRadius: "4px",
                        backgroundColor: "#f5f5f5",
                        fontSize: "12px",
                        color: "#262626",
                        boxSizing: "border-box",
                      }}
                    />
                  </div>

                  <div style={{ borderTop: "1px solid #f0f0f0", paddingTop: "16px" }}>
                    <h5 style={{ margin: "0 0 12px 0", color: "#262626", fontSize: "12px", fontWeight: "600" }}>Model Hierarchy</h5>
                    <div style={{ fontSize: "11px", color: "#262626", lineHeight: "1.8" }}>
                      <div style={{ marginBottom: "8px" }}>📊 <strong>{modelName}</strong></div>
                      {decisionNodes.length > 0 ? (
                        decisionNodes.map(node => (
                          <div key={node.id} style={{ marginLeft: "16px", cursor: "pointer", color: "#1890ff" }}>
                            ○ {node.label}
                          </div>
                        ))
                      ) : (
                        <div style={{ color: "#999", fontStyle: "italic" }}>No elements yet</div>
                      )}
                    </div>
                  </div>
                </>
              )}
            </div>
          </div>
        )}

        {/* Decision Table Selection Modal */}
        <Modal
          title="Select Decision Table"
          open={showTableModal}
          onCancel={() => {
            setShowTableModal(false);
            setSelectedTableId(null);
            setTableFilterText('');
          }}
          width={750}
          footer={[
            <Button key="cancel" onClick={() => {
              setShowTableModal(false);
              setSelectedTableId(null);
              setTableFilterText('');
            }}>
              Cancel
            </Button>,
            <Button
              key="submit"
              type="primary"
              onClick={() => {
                if (selectedTableId && selectedElement) {
                  const selectedTable = availableTables.find(t => t.id === selectedTableId);
                  if (selectedTable) {
                    setSelectedElement({
                      ...selectedElement,
                      decisionTableRef: selectedTable.name,
                    });
                    // Update the decision node with the table reference
                    setDecisionNodes(prev => prev.map(n =>
                      n.id === selectedElement.id
                        ? { ...n, tableRef: selectedTable.name }
                        : n
                    ));
                    setHasUnsavedChanges(true);
                    setShowTableModal(false);
                    setSelectedTableId(null);
                    setTableFilterText('');
                    message.success(`Decision table '${selectedTable.name}' linked successfully`);
                  }
                } else {
                  message.warning("Please select a decision table");
                }
              }}
              disabled={!selectedTableId}
            >
              Finish
            </Button>,
          ]}
        >
          <div style={{ marginBottom: "16px" }}>
            <Input
              placeholder="Filter by name"
              value={tableFilterText}
              onChange={(e) => setTableFilterText(e.target.value)}
              style={{ marginBottom: "12px" }}
            />
            <p style={{ fontSize: "12px", color: "#666", margin: "8px 0" }}>
              {filteredTables.length} decision table{filteredTables.length !== 1 ? 's' : ''} available
            </p>
          </div>

          <Table
            rowKey="id"
            dataSource={filteredTables}
            columns={[
              {
                title: "Model",
                dataIndex: "name",
                key: "name",
                width: "40%",
                render: (text) => <div style={{ fontWeight: "500" }}>{text}</div>,
              },
              {
                title: "Modified",
                dataIndex: "lastModified",
                key: "lastModified",
                width: "30%",
                render: (text) => <div style={{ fontSize: "12px", color: "#666" }}>{text || 'Unknown'}</div>,
              },
              {
                title: "Workspace",
                key: "workspace",
                width: "30%",
                render: () => <div style={{ fontSize: "12px", color: "#999" }}>My workspace</div>,
              },
            ]}
            pagination={false}
            size="small"
            loading={loadingTables}
            locale={{
              emptyText: loadingTables ? "Loading decision tables..." : "No decision tables found",
            }}
            rowClassName={(record) =>
              selectedTableId === record.id ? "ant-table-row-selected" : ""
            }
            onRow={(record) => ({
              onClick: () => setSelectedTableId(record.id),
              style: {
                cursor: "pointer",
                backgroundColor: selectedTableId === record.id ? "#e6f7ff" : "transparent",
              },
            })}
          />
        </Modal>
      </div>
    </div>
  );
}