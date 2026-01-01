"use client";

import React, { useEffect, useRef, useState } from "react";
import { useRouter } from "next/navigation";
import { Spin, message, Button } from "antd";
import { LeftOutlined, RightOutlined } from "@ant-design/icons";
import {
  EditorManager,
  DecisionServiceModel,
  setGlobalEditorManager,
} from "@/shared/lib/editorManager";
import { StencilSet } from "@/shared/lib/editorManager";
import { eventBus } from "@/shared/lib/eventBus";
import { CanvasContainer } from "./CanvasContainer";
import { Toolbar } from "./Toolbar";
import { PropertyPanel } from "./PropertyPanel";
import { Palette } from "./Palette";
import { useNavigationGuard } from "@/shared/hooks";

interface DecisionServiceEditorClientProps {
  model: DecisionServiceModel;
  stencilSet?: StencilSet;
  onSave?: (model: DecisionServiceModel, xmlContent: string) => void;
  onNavigateToDecisionService?: (serviceId: string) => void;
  getModelSourceFn?: (modelId: string) => Promise<string>;
}

/**
 * Main Decision Service Editor Client Component
 * Handles:
 * - Editor initialization and lifecycle
 * - Event coordination between components
 * - Navigation with unsaved changes guard
 */
export const DecisionServiceEditorClient: React.FC<
  DecisionServiceEditorClientProps
> = ({
  model,
  stencilSet,
  onSave,
  onNavigateToDecisionService,
  getModelSourceFn,
}) => {
  const router = useRouter();
  const canvasContainerRef = useRef<HTMLDivElement>(null);
  const [editor, setEditor] = useState<EditorManager | null>(null);
  const [isInitializing, setIsInitializing] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [isRightSidebarOpen, setIsRightSidebarOpen] = useState(true);

  // Setup navigation guard for unsaved changes
  useNavigationGuard(editor);

  // Initialize editor on mount
  useEffect(() => {
    const initializeEditor = async () => {
      try {
        setIsInitializing(true);

        // Create editor instance
        const editorManager = new EditorManager(model, getModelSourceFn);

        // Get canvas from container
        const canvas = canvasContainerRef.current?.querySelector("canvas") as HTMLCanvasElement;
        if (!canvas) {
          throw new Error("Canvas reference not available");
        }

        // Initialize editor with canvas
        await editorManager.initialize(canvas, stencilSet, {
          gridSize: 20,
          snapToGrid: false,
          zoom: 1,
          minZoom: 1,
          maxZoom: 1,
        });

        // Set global reference
        setGlobalEditorManager(editorManager);

        // Set state
        setEditor(editorManager);
        setError(null);

        // Setup keyboard shortcuts
        setupKeyboardShortcuts(editorManager);

        // Setup event listeners for decision service navigation
        setupDecisionServiceNavigation(editorManager);
      } catch (err) {
        const errorMessage = err instanceof Error ? err.message : "Unknown error";
        console.error("Failed to initialize editor:", err);
        setError(errorMessage);
        message.error(`Failed to initialize editor: ${errorMessage}`);
      } finally {
        setIsInitializing(false);
      }
    };

    initializeEditor();

    return () => {
      if (editor) {
        editor.destroy();
        setGlobalEditorManager(null);
      }
    };
  }, [model, stencilSet]);

  // Setup keyboard shortcuts
  const setupKeyboardShortcuts = (editor: EditorManager) => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.ctrlKey || e.metaKey) {
        switch (e.key.toLowerCase()) {
          case "z":
            e.preventDefault();
            if (e.shiftKey) {
              editor.redo();
            } else {
              editor.undo();
            }
            break;
          case "s":
            e.preventDefault();
            handleSave();
            break;
          case "h":
            // ✅ Ctrl+H to toggle sidebar
            e.preventDefault();
            setIsRightSidebarOpen(!isRightSidebarOpen);
            break;
          default:
            break;
        }
      }
    };

    window.addEventListener("keydown", handleKeyDown);
    return () => window.removeEventListener("keydown", handleKeyDown);
  };

  // Setup decision service navigation
  const setupDecisionServiceNavigation = (editor: EditorManager) => {
    const handleDecisionServiceReferenceUpdate = (event: any) => {
      const { serviceId } = event.payload;
      if (onNavigateToDecisionService) {
        onNavigateToDecisionService(serviceId);
      }
    };

    eventBus.on(
      "DECISION_SERVICE_REFERENCE_UPDATED",
      handleDecisionServiceReferenceUpdate
    );

    return () => {
      eventBus.off(
        "DECISION_SERVICE_REFERENCE_UPDATED",
        handleDecisionServiceReferenceUpdate
      );
    };
  };

  const handleSave = async () => {
    if (editor) {
      // Debug: Log current state of decisionServiceRef in all nodes
      const currentModel = editor.getModel();
      
      // Print header
      console.log("\n" + "=".repeat(80));
      console.log("💾 SAVE OPERATION - DECISION SERVICE REF CHECK");
      console.log("=".repeat(80));
      
      console.log(`\n📊 Total nodes: ${currentModel.nodes.length}\n`);
      
      // Check each node
      let hasExternalReferences = false;
      currentModel.nodes.forEach((node, idx) => {
        const hasRef = !!node.properties?.decisionServiceRef;
        if (hasRef) hasExternalReferences = true;
        
        const status = hasRef ? "✅ SET" : "❌ NOT SET";
        const refValue = node.properties?.decisionServiceRef || "-";
        
        console.log(`Node ${idx}: ${node.type.toUpperCase()}`);
        console.log(`  Label: "${node.label}"`);
        console.log(`  ID: ${node.id}`);
        console.log(`  decisionServiceRef: ${status} → ${refValue}`);
        
        if (hasRef) {
          console.log(`  decisionServiceName: ${node.properties?.decisionServiceName || "-"}`);
          console.log(`  decisionServiceRole: ${node.properties?.decisionServiceRole || "-"}`);
        }
        console.log("");
      });
      
      console.log("-".repeat(80));
      console.log(`\n📈 Summary:`);
      console.log(`  - Total decision nodes: ${currentModel.nodes.filter(n => n.type === "decision").length}`);
      console.log(`  - Nodes with decisionServiceRef: ${currentModel.nodes.filter(n => n.properties?.decisionServiceRef).length}`);
      console.log(`  - Will use async export: ${hasExternalReferences ? "✅ YES" : "❌ NO"}`);
      console.log("\n" + "=".repeat(80) + "\n");

      const result = await editor.save();
      if (result.success) {
        const savedModel = editor.getModel();
        // Export as XML
        const xmlContent = editor.exportAsXML();
        if (onSave) {
          onSave(savedModel, xmlContent);
        }
      }
    }
  };

  const handleExport = (format: "xml" | "json") => {
    console.log(`Exporting as ${format}`);
  };

  if (error) {
    return (
      <div className="flex items-center justify-center h-full">
        <div className="text-center">
          <h2 className="text-xl font-semibold text-red-600 mb-2">
            Error Loading Editor
          </h2>
          <p className="text-gray-600">{error}</p>
        </div>
      </div>
    );
  }

  return (
    <Spin spinning={isInitializing} tip="Initializing editor...">
      <div className="flex flex-col h-screen w-screen">
        {/* Toolbar */}
        <Toolbar 
          editor={editor} 
          onSave={handleSave} 
          onExport={handleExport}
          modelName={model?.name}
          modelId={model?.id}
        />

        {/* Main content area */}
        <div className="flex flex-1">
          {/* Palette */}
          <div className="overflow-auto border-r border-gray-200 h-full" style={{ width: "240px" }}>
            <Palette isLoading={isInitializing} />
          </div>

          {/* Canvas */}
          <div className="flex-1 overflow-hidden" ref={canvasContainerRef}>
            <CanvasContainer
              onCanvasRef={(canvas) => {
                // Canvas is now available in the container
              }}
            />
          </div>

          {/* Right Sidebar - includes toggle button and content */}
          {/* ✅ Sidebar collapse/expand with smooth animation and proper z-ordering */}
          <div className="flex transition-all duration-300 ease-in-out bg-white shadow-lg"
            style={{
              width: isRightSidebarOpen ? "360px" : "44px",
              borderLeft: "1px solid #e5e7eb",
            }}
          >
            {/* Toggle Button - always visible */}
            <Button
              type="text"
              icon={isRightSidebarOpen ? <RightOutlined /> : <LeftOutlined />}
              onClick={() => setIsRightSidebarOpen(!isRightSidebarOpen)}
              className="flex-shrink-0 bg-white hover:bg-gray-100 transition-all duration-200 rounded-none"
              style={{
                width: "44px",
                minWidth: "44px",
                height: "100%",
                padding: "0",
                display: "flex",
                alignItems: "center",
                justifyContent: "center",
                borderRight: "1px solid #e5e7eb",
                color: "#424242",
                fontSize: "16px",
              }}
              title={isRightSidebarOpen ? "Hide properties (Ctrl+H)" : "Show properties (Ctrl+H)"}
            />

            {/* Property Panel Content - hidden when sidebar is collapsed */}
            <div className={`overflow-hidden transition-all duration-300 ease-in-out h-full bg-gray-50 flex-1`}
              style={{
                visibility: isRightSidebarOpen ? "visible" : "hidden",
                opacity: isRightSidebarOpen ? 1 : 0,
              }}
            >
              <div className="h-full overflow-auto">
                <PropertyPanel
                  editor={editor}
                  onDecisionServiceReferenceSelect={(serviceId) => {
                    eventBus.emit("DECISION_SERVICE_REFERENCE_UPDATED", {
                      serviceId,
                    });
                  }}
                />
              </div>
            </div>
          </div>
        </div>
      </div>
    </Spin>
  );
};
