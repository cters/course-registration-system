"use client";

import React, { useEffect, useRef, useState } from "react";
import { Button, message, Tooltip, Space, Divider } from "antd";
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
  const containerRef = useRef<HTMLDivElement>(null);
  const editorRef = useRef<any>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [hasUnsavedChanges, setHasUnsavedChanges] = useState(false);
  const [canUndo, setCanUndo] = useState(false);
  const [canRedo, setCanRedo] = useState(false);
  
  // Canvas and interaction state
  const [canvasZoom, setCanvasZoom] = useState(1);
  const [canvasOffset, setCanvasOffset] = useState({ x: 0, y: 0 });
  const [isPanning, setIsPanning] = useState(false);
  const [panStart, setPanStart] = useState({ x: 0, y: 0 });
  const [draggedNode, setDraggedNode] = useState<any>(null);
  const [selectedNode, setSelectedNode] = useState<string | null>(null);
  
  // Decision nodes state
  const [decisionNodes, setDecisionNodes] = useState<any[]>([]);
  
  // Connections state
  const [connections, setConnections] = useState<any[]>([]);
  
  // Only Decision node type available in palette
  const nodeTypes = [
    { type: "decision", label: "Decision", color: "#e6f7ff", borderColor: "#1890ff", icon: "📊" },
  ];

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
  };

  const handleMouseUp = () => {
    setIsPanning(false);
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
      (conn.from === fromId && conn.to === toId) || 
      (conn.from === toId && conn.to === fromId)
    );

    if (!connectionExists && fromId !== toId) {
      const newConnection = {
        id: `conn-${Date.now()}`,
        from: fromId,
        to: toId,
      };
      setConnections(prev => [...prev, newConnection]);
      setHasUnsavedChanges(true);
    }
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
        const rect = e.currentTarget.getBoundingClientRect();
        const position = {
          x: (e.clientX - rect.left - canvasOffset.x) / canvasZoom,
          y: (e.clientY - rect.top - canvasOffset.y) / canvasZoom,
        };
        
        const newNode = {
          id: `${nodeType.type}-${Date.now()}`,
          type: nodeType.type,
          label: `${nodeType.label} ${decisionNodes.length + 1}`,
          position,
          section,
          color: nodeType.color,
          borderColor: nodeType.borderColor,
        };

        setDecisionNodes(prev => [...prev, newNode]);
        setHasUnsavedChanges(true);
        message.success(`Added ${nodeType.label} to ${section} section`);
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
      const result = await editorRef.current.exportXml();
      if (result.xml) {
        setHasUnsavedChanges(false);
        onSave?.({ xml: result.xml, success: true });
      } else {
        throw new Error("Failed to export XML");
      }
    } catch (error) {
      console.error("Save error:", error);
      message.error("Failed to save decision service");
      onSave?.({ xml: "", success: false });
    }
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
      {/* Toolbar */}
      <div
        style={{
          padding: "8px 16px",
          borderBottom: "1px solid #d9d9d9",
          backgroundColor: "#fafafa",
          display: "flex",
          alignItems: "center",
          justifyContent: "space-between",
          flexShrink: 0,
        }}
      >
        <div style={{ display: "flex", alignItems: "center", gap: "8px" }}>
          <h3 style={{ margin: 0, fontSize: "16px", fontWeight: 500 }}>
            {modelName} - Decision Service Editor
          </h3>
          {hasUnsavedChanges && (
            <span style={{ color: "#faad14", fontSize: "12px" }}>●</span>
          )}
        </div>

        <Space size="small">
          <Tooltip title="Save">
            <Button
              type="primary"
              icon={<SaveOutlined />}
              onClick={handleSave}
              disabled={isView}
            >
              Save
            </Button>
          </Tooltip>

          <Tooltip title="Undo">
            <Button
              icon={<UndoOutlined />}
              onClick={handleUndo}
              disabled={!canUndo || isView}
            />
          </Tooltip>

          <Tooltip title="Redo">
            <Button
              icon={<RedoOutlined />}
              onClick={handleRedo}
              disabled={!canRedo || isView}
            />
          </Tooltip>

          <Tooltip title="Fit to Screen">
            <Button icon={<FullscreenOutlined />} onClick={handleFit} />
          </Tooltip>

          <Divider type="vertical" />

          <Tooltip title="Import">
            <Button
              icon={<ImportOutlined />}
              onClick={handleImport}
              disabled={isView}
            />
          </Tooltip>

          <Tooltip title="Export">
            <Button icon={<ExportOutlined />} onClick={handleExport} />
          </Tooltip>

          <Tooltip title="View Mode">
            <Button icon={<EyeOutlined />} disabled />
          </Tooltip>

          <Tooltip title="Help">
            <Button icon={<QuestionCircleOutlined />} />
          </Tooltip>
        </Space>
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
                • Ctrl+scroll to zoom<br/>
                • Shift+click to pan<br/>
                • Click nodes to select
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
                {decisionNodes.filter(node => node.section === "output").length === 0 && (
                  <div>Drop output decisions here</div>
                )}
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
                {decisionNodes.filter(node => node.section === "encapsulated").length === 0 && (
                  <div>Drop encapsulated decisions here</div>
                )}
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
                    border: `2px solid ${selectedNode === node.id ? "#ff4d4f" : node.borderColor}`,
                    borderRadius: "4px",
                    zIndex: 3,
                    display: "flex",
                    alignItems: "center",
                    justifyContent: "center",
                    fontSize: `${12 / canvasZoom}px`,
                    color: "#262626",
                    cursor: draggedNode ? "grabbing" : "grab",
                    userSelect: "none",
                    boxShadow: selectedNode === node.id ? "0 0 8px rgba(255, 77, 79, 0.5)" : "none",
                    transition: "all 0.2s ease",
                  }}
                  onMouseDown={(e) => {
                    handleNodeDragStart(node.id, e);
                    setSelectedNode(node.id);
                  }}
                  onClick={(e) => {
                    e.stopPropagation();
                    setSelectedNode(selectedNode === node.id ? null : node.id);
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
                >
                  {node.label}
                  
                  {/* Node actions when selected */}
                  {selectedNode === node.id && (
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
                          handleMoveNodeToSection(
                            node.id, 
                            node.section === "output" ? "encapsulated" : "output"
                          );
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

              {/* Dynamic Connection Lines */}
              <svg
                style={{
                  position: "absolute",
                  inset: 0,
                  width: "100%",
                  height: "100%",
                  pointerEvents: "none",
                  zIndex: 2,
                }}
              >
                {connections.map((connection) => {
                  const fromNode = decisionNodes.find(n => n.id === connection.from);
                  const toNode = decisionNodes.find(n => n.id === connection.to);
                  
                  if (!fromNode || !toNode) return null;
                  
                  const fromX = fromNode.position.x + 60; // Center of node
                  const fromY = fromNode.position.y + 30;
                  const toX = toNode.position.x + 60;
                  const toY = toNode.position.y + 30;
                  
                  // Calculate arrow direction
                  const angle = Math.atan2(toY - fromY, toX - fromX);
                  const arrowSize = 8;
                  const arrowX = toX - Math.cos(angle) * 60; // Stop at node edge
                  const arrowY = toY - Math.sin(angle) * 30;
                  
                  return (
                    <g key={connection.id}>
                      {/* Connection line */}
                      <line
                        x1={fromX}
                        y1={fromY}
                        x2={arrowX - Math.cos(angle) * arrowSize}
                        y2={arrowY - Math.sin(angle) * arrowSize}
                        stroke="#666"
                        strokeWidth="2"
                        strokeDasharray="5,5"
                      />
                      {/* Arrow head */}
                      <polygon
                        points={`${arrowX},${arrowY} ${arrowX - arrowSize * Math.cos(angle - Math.PI / 6)},${arrowY - arrowSize * Math.sin(angle - Math.PI / 6)} ${arrowX - arrowSize * Math.cos(angle + Math.PI / 6)},${arrowY - arrowSize * Math.sin(angle + Math.PI / 6)}`}
                        fill="#666"
                      />
                    </g>
                  );
                })}
              </svg>
            </div>
          </div>
          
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

        {/* Properties Panel */}
        <div
          className="properties-panel"
          style={{
            width: "300px",
            borderLeft: "1px solid #d9d9d9",
            backgroundColor: "#fafafa",
            display: "flex",
            flexDirection: "column",
          }}
        >
          <div style={{ padding: "16px", borderBottom: "1px solid #f0f0f0" }}>
            <h4 style={{ margin: "0 0 8px 0", color: "#262626" }}>DMN Diagram – General</h4>
          </div>
          <div style={{ padding: "16px", flex: 1, overflow: "auto" }}>
            <div style={{ marginBottom: "16px" }}>
              <label style={{ display: "block", marginBottom: "4px", fontSize: "12px", color: "#262626", fontWeight: "500" }}>
                Model Key
              </label>
              <input
                type="text"
                defaultValue={modelId || ""}
                readOnly
                style={{
                  width: "100%",
                  padding: "4px 8px",
                  border: "1px solid #d9d9d9",
                  borderRadius: "4px",
                  backgroundColor: "#f5f5f5",
                  color: "#262626",
                }}
              />
            </div>
            <div style={{ marginBottom: "16px" }}>
              <label style={{ display: "block", marginBottom: "4px", fontSize: "12px", color: "#262626", fontWeight: "500" }}>
                Name
              </label>
              <input
                type="text"
                defaultValue={modelName || ""}
                readOnly
                style={{
                  width: "100%",
                  padding: "4px 8px",
                  border: "1px solid #d9d9d9",
                  borderRadius: "4px",
                  backgroundColor: "#f5f5f5",
                  color: "#262626",
                }}
              />
            </div>
            <div style={{ marginBottom: "16px" }}>
              <label style={{ display: "block", marginBottom: "4px", fontSize: "12px", color: "#262626", fontWeight: "500" }}>
                Documentation
              </label>
              <textarea
                rows={3}
                placeholder="Enter documentation..."
                readOnly
                style={{
                  width: "100%",
                  padding: "4px 8px",
                  border: "1px solid #d9d9d9",
                  borderRadius: "4px",
                  resize: "vertical",
                  backgroundColor: "#f5f5f5",
                  color: "#262626",
                }}
              />
            </div>

            <div style={{ borderTop: "1px solid #f0f0f0", paddingTop: "16px" }}>
              <h5 style={{ margin: "0 0 12px 0", color: "#262626" }}>Model hierarchy</h5>
              <div style={{ fontSize: "12px", color: "#262626" }}>
                <div>• demo-decision-service</div>
                <div>• decision-1</div>
                <div>• supporting-decision</div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}