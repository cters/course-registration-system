"use client";

import React, { useState } from "react";
import { Button, message, Tooltip, Space, Divider, Input, Tabs } from "antd";
import {
  SaveOutlined,
  ImportOutlined,
  ExportOutlined,
  CodeOutlined,
  FileTextOutlined,
  CopyOutlined,
} from "@ant-design/icons";
import DMNVisualizerRenderer from "./DMNVisualizerRenderer";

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

/**
 * Decision Service Editor - Simplified version with DMN visualization
 * Uses DMNVisualizerRenderer to display the DMN diagram
 */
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
  const [viewMode, setViewMode] = useState<"diagram" | "xml">("diagram");
  const [hasUnsavedChanges, setHasUnsavedChanges] = useState(false);
  const [xmlContent, setXmlContent] = useState(xml);

  React.useEffect(() => {
    setXmlContent(xml);
  }, [xml]);

  // Handle save
  const handleSave = async () => {
    if (!xmlContent) {
      message.error("No XML content to save");
      return;
    }

    try {
      setHasUnsavedChanges(false);
      onSave?.({ xml: xmlContent, success: true });
      message.success("Decision Service saved successfully");
    } catch (error) {
      console.error("Save error:", error);
      message.error("Failed to save decision service");
      onSave?.({ xml: "", success: false });
    }
  };

  // Handle import XML from file
  const handleImport = () => {
    const input = document.createElement('input');
    input.type = 'file';
    input.accept = '.dmn,.xml';
    input.onchange = async (e) => {
      const file = (e.target as HTMLInputElement).files?.[0];
      if (file) {
        try {
          const text = await file.text();
          setXmlContent(text);
          setHasUnsavedChanges(true);
          message.success('DMN file imported');
        } catch (error) {
          console.error('Import error:', error);
          message.error('Failed to import file');
        }
      }
    };
    input.click();
  };

  // Handle export as DMN file
  const handleExport = () => {
    if (!xmlContent) return;

    try {
      const blob = new Blob([xmlContent], { type: 'application/xml' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `${modelName || 'decision-service'}.dmn`;
      document.body.appendChild(a);
      a.click();
      document.body.removeChild(a);
      URL.revokeObjectURL(url);
      message.success('DMN file exported');
    } catch (error) {
      console.error('Export error:', error);
      message.error('Failed to export file');
    }
  };

  // Copy XML to clipboard
  const handleCopyXml = () => {
    navigator.clipboard.writeText(xmlContent).then(() => {
      message.success('XML copied to clipboard');
    }).catch(() => {
      message.error('Failed to copy');
    });
  };

  return (
    <div style={{ height: "100%", display: "flex", flexDirection: "column" }}>
      {/* Toolbar */}
      <div
        style={{
          padding: '12px 16px',
          borderBottom: '1px solid #e8e8e8',
          display: 'flex',
          alignItems: 'center',
          gap: '12px',
          backgroundColor: '#fafafa',
        }}
      >
        <Space size="small">
          <Tooltip title="Save">
            <Button
              type="primary"
              icon={<SaveOutlined />}
              onClick={handleSave}
              disabled={isView}
              size="small"
            >
              Save
            </Button>
          </Tooltip>
          
          <Tooltip title="Import DMN file">
            <Button
              icon={<ImportOutlined />}
              onClick={handleImport}
              disabled={isView}
              size="small"
            >
              Import
            </Button>
          </Tooltip>

          <Tooltip title="Export as DMN file">
            <Button
              icon={<ExportOutlined />}
              onClick={handleExport}
              size="small"
            >
              Export
            </Button>
          </Tooltip>

          {hasUnsavedChanges && (
            <span style={{ color: '#ff4d4f', fontSize: '12px', fontWeight: 'bold' }}>
              ⚠️ Unsaved changes
            </span>
          )}
        </Space>

        <Divider type="vertical" />

        <Tabs
          activeKey={viewMode}
          onChange={(key) => setViewMode(key as "diagram" | "xml")}
          style={{ marginBottom: '-12px' }}
          items={[
            {
              key: 'diagram',
              label: (
                <span>
                  <FileTextOutlined /> Diagram
                </span>
              ),
            },
            {
              key: 'xml',
              label: (
                <span>
                  <CodeOutlined /> XML
                </span>
              ),
            },
          ]}
        />

        <div style={{ marginLeft: 'auto', fontSize: '12px', color: '#666' }}>
          {modelName} • {xmlContent.length} bytes
        </div>
      </div>

      {/* Main Content */}
      <div style={{ flex: 1, minHeight: 0, overflow: 'hidden' }}>
        {viewMode === "diagram" ? (
          // Diagram View
          <DMNVisualizerRenderer
            xml={xmlContent}
            zoom={zoom}
            onZoomChange={onZoomIn}
            onZoomIn={onZoomIn}
            onZoomOut={onZoomOut}
            onFit={onFit}
            onCenter={onCenter}
            readOnly={isView}
          />
        ) : (
          // XML View
          <div style={{ height: '100%', display: 'flex', flexDirection: 'column', backgroundColor: '#fff' }}>
            {/* XML Toolbar */}
            <div style={{ padding: '8px 16px', borderBottom: '1px solid #f0f0f0', backgroundColor: '#fafafa' }}>
              <Space size="small">
                <Tooltip title="Copy XML">
                  <Button
                    type="text"
                    size="small"
                    icon={<CopyOutlined />}
                    onClick={handleCopyXml}
                  >
                    Copy
                  </Button>
                </Tooltip>
              </Space>
              <span style={{ marginLeft: '16px', fontSize: '12px', color: '#666' }}>
                Lines: {xmlContent.split('\n').length}
              </span>
            </div>

            {/* XML Editor */}
            <textarea
              value={xmlContent}
              onChange={(e) => {
                setXmlContent(e.target.value);
                setHasUnsavedChanges(true);
              }}
              style={{
                flex: 1,
                padding: '16px',
                fontFamily: 'monospace',
                fontSize: '12px',
                border: 'none',
                resize: 'none',
                color: '#262626',
                backgroundColor: '#fff',
              }}
              readOnly={isView}
            />
          </div>
        )}
      </div>
    </div>
  );
}
