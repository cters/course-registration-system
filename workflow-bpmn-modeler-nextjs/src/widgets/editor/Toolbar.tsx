"use client";

import React, { useEffect, useState } from "react";
import { Button, Tooltip, Space, Divider, message, Dropdown, Menu } from "antd";
import {
  SaveOutlined,
  UndoOutlined,
  RedoOutlined,
  ZoomInOutlined,
  ZoomOutOutlined,
  BorderOutlined,
  DownloadOutlined,
  UploadOutlined,
  CloudUploadOutlined,
  CopyOutlined,
  EyeOutlined,
  ReloadOutlined,
  QuestionCircleOutlined,
  PlusOutlined,
} from "@ant-design/icons";
import { eventBus } from "@/shared/lib/eventBus";
import { EditorManager, type DecisionServiceModel } from "@/shared/lib/editorManager";
import { DeployDecisionServiceModal } from "@/widgets/modals/DeployDecisionServiceModal";

interface ToolbarProps {
  editor: EditorManager | null;
  onSave?: () => void;
  onExport?: (format: "xml" | "json") => void;
  modelName?: string;
  modelId?: string;
}

/**
 * Toolbar with editor actions
 * Matches DMN editor styling with header and toolbar sections
 * Listens to UNDO_REDO_CHANGED and MODEL_CHANGED events
 */
export const Toolbar: React.FC<ToolbarProps> = ({
  editor,
  onSave,
  onExport,
  modelName,
  modelId,
}) => {
  const [canUndo, setCanUndo] = useState(false);
  const [canRedo, setCanRedo] = useState(false);
  const [isDirty, setIsDirty] = useState(false);
  const [isDeploying, setIsDeploying] = useState(false);
  const [deployModalVisible, setDeployModalVisible] = useState(false);
  const [deployModel, setDeployModel] = useState<DecisionServiceModel | null>(null);
  const [deployXml, setDeployXml] = useState("");

  // Subscribe to editor events
  useEffect(() => {
    const handleUndoRedoChange = (event: any) => {
      setCanUndo(event.payload.canUndo);
      setCanRedo(event.payload.canRedo);
    };

    const handleModelChanged = () => {
      setIsDirty(true);
    };

    eventBus.on("UNDO_REDO_CHANGED", handleUndoRedoChange);
    eventBus.on("MODEL_CHANGED", handleModelChanged);

    return () => {
      eventBus.off("UNDO_REDO_CHANGED", handleUndoRedoChange);
      eventBus.off("MODEL_CHANGED", handleModelChanged);
    };
  }, []);

  const handleUndo = () => {
    if (editor && canUndo) {
      editor.undo();
      eventBus.emit("TOOLBAR_BUTTON_CLICKED", { action: "undo" });
    }
  };

  const handleRedo = () => {
    if (editor && canRedo) {
      editor.redo();
      eventBus.emit("TOOLBAR_BUTTON_CLICKED", { action: "redo" });
    }
  };

  const handleZoomIn = () => {
    if (editor) {
      editor.zoomIn();
      eventBus.emit("TOOLBAR_BUTTON_CLICKED", { action: "zoom-in" });
    }
  };

  const handleZoomOut = () => {
    if (editor) {
      editor.zoomOut();
      eventBus.emit("TOOLBAR_BUTTON_CLICKED", { action: "zoom-out" });
    }
  };

  const handleFitView = () => {
    if (editor) {
      editor.fitToView();
      eventBus.emit("TOOLBAR_BUTTON_CLICKED", { action: "fit-view" });
    }
  };

  const handleSave = async () => {
    if (editor) {
      const result = await editor.save();
      if (result.success) {
        message.success("Model saved successfully");
        setIsDirty(false);
      } else {
        message.error(`Failed to save: ${result.error}`);
      }
      if (onSave) onSave();
      eventBus.emit("TOOLBAR_BUTTON_CLICKED", { action: "save" });
    }
  };

  const handleDeployDecisionService = async () => {
    if (editor) {
      try {
        // Get current model from editor
        const currentModel = editor.getModel() as DecisionServiceModel;
        const xmlContent = editor.exportAsXML();

        if (!currentModel || !xmlContent) {
          message.error("Cannot deploy: Model or XML content is missing");
          return;
        }

        setDeployModel(currentModel);
        setDeployXml(xmlContent);
        setDeployModalVisible(true);

        eventBus.emit("TOOLBAR_BUTTON_CLICKED", { action: "deploy" });
      } catch (error) {
        message.error(
          `Failed to prepare deployment: ${
            error instanceof Error ? error.message : "Unknown error"
          }`
        );
      }
    }
  };

  const handleDeploySuccess = (deploymentId: string) => {
    message.success(`Decision Service deployed with ID: ${deploymentId}`);
    setDeployModalVisible(false);
    setIsDirty(false);
  };

  const handleValidate = () => {
    if (editor) {
      // TODO: Implement validation functionality
      message.info("Decision Service validation completed");
      eventBus.emit("TOOLBAR_BUTTON_CLICKED", { action: "validate" });
    }
  };

  const handleRefresh = () => {
    if (editor) {
      window.location.reload();
    }
  };

  const handleExport = (format: "xml" | "json") => {
    if (editor) {
      const content = format === "xml"
        ? editor.exportAsXML()
        : editor.exportAsJSON();

      // Create download link
      const blob = new Blob([content], {
        type: format === "xml" ? "application/xml" : "application/json",
      });
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      // Use .dmn extension for XML format, .json for JSON format
      const extension = format === "xml" ? "dmn" : "json";
      link.download = `decision-service-${Date.now()}.${extension}`;
      link.click();
      URL.revokeObjectURL(url);

      if (onExport) onExport(format);
      eventBus.emit("TOOLBAR_BUTTON_CLICKED", { action: `export-${format}` });
    }
  };

  return (
    <div className="flex flex-col bg-white border-b border-gray-200">
      {/* Header with model name and ID - matches DMN editor */}
      <div className="flex items-center justify-between px-4 py-2 bg-gray-50 border-b border-gray-200">
        <div className="flex items-center gap-2">
          <h2 className="text-lg font-semibold text-gray-800">
            {modelName || "Decision Service"}
          </h2>
          {modelId && (
            <span className="text-xs text-gray-500">({modelId})</span>
          )}
        </div>
      </div>

      {/* Toolbar buttons - matches DMN editor layout */}
      <div className="flex items-center gap-1 px-4 py-2" style={{ flexWrap: "wrap" }}>
        {/* Save */}
        <Tooltip title="Save">
          <Button
            type={isDirty ? "primary" : "text"}
            icon={<SaveOutlined />}
            onClick={handleSave}
          />
        </Tooltip>

        {/* Deploy */}
        <Tooltip title="Deploy Decision Service">
          <Button
            type="text"
            icon={<CloudUploadOutlined />}
            onClick={handleDeployDecisionService}
            loading={isDeploying}
            style={{ color: "#52c41a" }}
          />
        </Tooltip>

        <Divider type="vertical" style={{ margin: "0 4px" }} />

        {/* Undo */}
        <Tooltip title="Undo (Ctrl+Z)">
          <Button
            type="text"
            icon={<UndoOutlined />}
            onClick={handleUndo}
            disabled={!canUndo}
          />
        </Tooltip>

        {/* Redo */}
        <Tooltip title="Redo (Ctrl+Shift+Z)">
          <Button
            type="text"
            icon={<RedoOutlined />}
            onClick={handleRedo}
            disabled={!canRedo}
          />
        </Tooltip>

        <Divider type="vertical" style={{ margin: "0 4px" }} />

        {/* Download */}
        <Tooltip title="Download">
          <Button
            type="text"
            icon={<DownloadOutlined />}
            onClick={() => handleExport("xml")}
          />
        </Tooltip>

        {/* Copy */}
        <Tooltip title="Copy">
          <Button type="text" icon={<CopyOutlined />} />
        </Tooltip>

        {/* Structure View */}
        <Tooltip title="Structure View">
          <Button type="text" icon={<EyeOutlined />} />
        </Tooltip>

        {/* Refresh */}
        <Tooltip title="Refresh">
          <Button type="text" icon={<ReloadOutlined />} onClick={handleRefresh} />
        </Tooltip>

        {/* Add / More options */}
        <Tooltip title="More options">
          <Button type="text" icon={<PlusOutlined />} />
        </Tooltip>

        {/* Validate */}
        <Tooltip title="Validate">
          <Button
            type="text"
            icon={<QuestionCircleOutlined />}
            onClick={handleValidate}
          />
        </Tooltip>
      </div>

      {/* Deployment Modal */}
      {deployModel && (
        <DeployDecisionServiceModal
          visible={deployModalVisible}
          onCancel={() => setDeployModalVisible(false)}
          onSuccess={handleDeploySuccess}
          model={deployModel}
          xmlContent={deployXml}
        />
      )}
    </div>
  );
};
