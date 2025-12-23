"use client";

import React, { useEffect, useRef, useState } from "react";
import { message, Spin, Empty, Button, Space } from "antd";
import {
  ZoomInOutlined,
  ZoomOutOutlined,
  BorderOutlined,
  AimOutlined,
  DownloadOutlined,
} from "@ant-design/icons";
import { parseDmnXml } from "@/utils/dmnParser";

interface DMNVisualizerRendererProps {
  xml: string;
  zoom?: number;
  onZoomChange?: (zoom: number) => void;
  onZoomIn?: () => void;
  onZoomOut?: () => void;
  onFit?: () => void;
  onCenter?: () => void;
  readOnly?: boolean;
}

/**
 * DMN Visualizer - Renders DMN diagrams from XML
 * Shows decision services, decisions, and decision tables
 */
export default function DMNVisualizerRenderer({
  xml,
  zoom = 100,
  onZoomChange,
  onZoomIn,
  onZoomOut,
  onFit,
  onCenter,
  readOnly = false,
}: DMNVisualizerRendererProps) {
  const containerRef = useRef<HTMLDivElement>(null);
  const svgRef = useRef<SVGSVGElement>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [parsedData, setParsedData] = useState<any>(null);
  const [elements, setElements] = useState<any[]>([]);
  const [canvasOffset, setCanvasOffset] = useState({ x: 0, y: 0 });
  const [isPanning, setIsPanning] = useState(false);
  const [panStart, setPanStart] = useState({ x: 0, y: 0 });
  const [canvasZoom, setCanvasZoom] = useState(1);

  // Parse XML on mount or change
  useEffect(() => {
    try {
      setIsLoading(true);
      setError(null);

      if (!xml || xml.trim().length === 0) {
        setError("No XML content provided");
        setIsLoading(false);
        return;
      }

      console.log("🔄 Parsing DMN XML for visualization, length:", xml.length);

      const parsed = parseDmnXml(xml);
      if (!parsed) {
        setError("Failed to parse DMN XML - invalid or malformed content");
        setIsLoading(false);
        return;
      }

      console.log("✅ DMN XML parsed successfully:", parsed);
      setParsedData(parsed);

      // Build visualization elements from parsed data
      const vElements: any[] = [];

      // Add decision services
      if (parsed.decisionServices && parsed.decisionServices.length > 0) {
        parsed.decisionServices.forEach((service: any, idx: number) => {
          vElements.push({
            id: service.id,
            type: "decisionService",
            name: service.name,
            description: service.description,
            x: 100 + idx * 350,
            y: 50,
            width: 300,
            height: 150,
            outputs: service.outputDecisions,
            encapsulated: service.encapsulatedDecisions,
          });
        });
      }

      // Add decisions
      if (parsed.decisions && parsed.decisions.length > 0) {
        parsed.decisions.forEach((decision: any, idx: number) => {
          const y = 250 + (idx % 3) * 150;
          const x = 100 + Math.floor(idx / 3) * 250;

          vElements.push({
            id: decision.id,
            type: "decision",
            name: decision.name,
            x,
            y,
            width: 200,
            height: 100,
            hasTable: !!decision.decisionTable,
          });
        });
      }

      setElements(vElements);
      setIsLoading(false);

      console.log("✅ Visualization elements created:", vElements.length);
    } catch (err) {
      const errorMsg =
        err instanceof Error ? err.message : "Unknown error during parsing";
      console.error("❌ DMN parsing error:", err);
      setError(errorMsg);
      setIsLoading(false);
    }
  }, [xml]);

  // Handle pan
  const handleMouseDown = (e: React.MouseEvent) => {
    if (e.button === 1 || (e.button === 0 && e.shiftKey)) {
      setIsPanning(true);
      setPanStart({
        x: e.clientX - canvasOffset.x,
        y: e.clientY - canvasOffset.y,
      });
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

  // Handle zoom
  const handleWheel = (e: React.WheelEvent) => {
    if (e.ctrlKey || e.metaKey) {
      e.preventDefault();
      const delta = e.deltaY > 0 ? 0.9 : 1.1;
      const newZoom = Math.min(Math.max(canvasZoom * delta, 0.1), 3);
      setCanvasZoom(newZoom);
      onZoomChange?.(newZoom * 100);
    }
  };

  const handleZoomIn = () => {
    const newZoom = Math.min(canvasZoom * 1.25, 3);
    setCanvasZoom(newZoom);
    onZoomIn?.();
  };

  const handleZoomOut = () => {
    const newZoom = Math.max(canvasZoom * 0.8, 0.1);
    setCanvasZoom(newZoom);
    onZoomOut?.();
  };

  const handleFit = () => {
    setCanvasZoom(1);
    setCanvasOffset({ x: 0, y: 0 });
    onFit?.();
  };

  const handleCenter = () => {
    setCanvasOffset({ x: 0, y: 0 });
    onCenter?.();
  };

  // Export as image
  const handleExport = () => {
    if (!svgRef.current) return;

    try {
      const svg = svgRef.current;
      const serializer = new XMLSerializer();
      const svgString = serializer.serializeToString(svg);
      const canvas = document.createElement("canvas");
      canvas.width = svg.clientWidth;
      canvas.height = svg.clientHeight;

      const ctx = canvas.getContext("2d");
      if (!ctx) return;

      const img = new Image();
      img.onload = () => {
        ctx.drawImage(img, 0, 0);
        const link = document.createElement("a");
        link.href = canvas.toDataURL("image/png");
        link.download = "dmn-diagram.png";
        link.click();
        message.success("Diagram exported as PNG");
      };

      img.src = "data:image/svg+xml;base64," + btoa(svgString);
    } catch (err) {
      console.error("Export error:", err);
      message.error("Failed to export diagram");
    }
  };

  if (isLoading) {
    return (
      <div
        style={{
          height: "100%",
          display: "flex",
          justifyContent: "center",
          alignItems: "center",
        }}
      >
        <Spin size="large" tip="Rendering DMN diagram..." />
      </div>
    );
  }

  if (error) {
    return (
      <div
        style={{
          height: "100%",
          display: "flex",
          justifyContent: "center",
          alignItems: "center",
          flexDirection: "column",
          gap: "16px",
        }}
      >
        <Empty
          description={error}
          style={{ marginTop: "50px" }}
          image={Empty.PRESENTED_IMAGE_SIMPLE}
        >
          <p style={{ color: "#ff4d4f", marginTop: "16px" }}>
            {error}
          </p>
          {error.includes("parse") && (
            <p style={{ fontSize: "12px", color: "#666", marginTop: "8px" }}>
              Check browser console (F12) for detailed error messages
            </p>
          )}
        </Empty>
      </div>
    );
  }

  if (elements.length === 0) {
    return (
      <div
        style={{
          height: "100%",
          display: "flex",
          justifyContent: "center",
          alignItems: "center",
        }}
      >
        <Empty
          description="No DMN elements found"
          image={Empty.PRESENTED_IMAGE_SIMPLE}
        />
      </div>
    );
  }

  return (
    <div
      style={{
        height: "100%",
        display: "flex",
        flexDirection: "column",
        overflow: "hidden",
      }}
    >
      {/* Toolbar */}
      <div
        style={{
          padding: "8px 16px",
          borderBottom: "1px solid #f0f0f0",
          display: "flex",
          gap: "8px",
          background: "#fafafa",
        }}
      >
        <Space>
          <Button
            type="text"
            size="small"
            icon={<ZoomInOutlined />}
            onClick={handleZoomIn}
            title="Zoom in (Ctrl+Scroll)"
          />
          <Button
            type="text"
            size="small"
            icon={<ZoomOutOutlined />}
            onClick={handleZoomOut}
            title="Zoom out (Ctrl+Scroll)"
          />
          <Button
            type="text"
            size="small"
            icon={<BorderOutlined />}
            onClick={handleFit}
            title="Fit to view"
          />
          <Button
            type="text"
            size="small"
            icon={<AimOutlined />}
            onClick={handleCenter}
            title="Center diagram"
          />
          <Button
            type="text"
            size="small"
            icon={<DownloadOutlined />}
            onClick={handleExport}
            title="Export as PNG"
          />
        </Space>
        <span style={{ marginLeft: "auto", fontSize: "12px", color: "#666" }}>
          {elements.length} element(s) • Zoom: {Math.round(canvasZoom * 100)}%
        </span>
      </div>

      {/* Canvas */}
      <div
        ref={containerRef}
        style={{
          flex: 1,
          overflow: "auto",
          background: "#fff",
          cursor: isPanning ? "grabbing" : "grab",
        }}
        onMouseDown={handleMouseDown}
        onMouseMove={handleMouseMove}
        onMouseUp={handleMouseUp}
        onMouseLeave={handleMouseUp}
        onWheel={handleWheel}
      >
        <svg
          ref={svgRef}
          style={{
            minWidth: "100%",
            minHeight: "100%",
            transform: `translate(${canvasOffset.x}px, ${canvasOffset.y}px) scale(${canvasZoom})`,
            transformOrigin: "0 0",
          }}
        >
          {/* Draw elements */}
          {elements.map((element) => (
            <g key={element.id}>
              {element.type === "decisionService" ? (
                <>
                  {/* Decision Service Box */}
                  <rect
                    x={element.x}
                    y={element.y}
                    width={element.width}
                    height={element.height}
                    fill="#e6f7ff"
                    stroke="#1890ff"
                    strokeWidth="2"
                    rx="4"
                  />
                  {/* Title */}
                  <text
                    x={element.x + element.width / 2}
                    y={element.y + 25}
                    textAnchor="middle"
                    fontSize="14"
                    fontWeight="bold"
                    fill="#000"
                  >
                    {element.name}
                  </text>
                  {/* Type label */}
                  <text
                    x={element.x + element.width / 2}
                    y={element.y + 45}
                    textAnchor="middle"
                    fontSize="11"
                    fill="#666"
                  >
                    Decision Service
                  </text>
                  {/* Outputs indicator */}
                  {element.outputs && element.outputs.length > 0 && (
                    <text
                      x={element.x + 10}
                      y={element.y + element.height - 10}
                      fontSize="10"
                      fill="#52c41a"
                    >
                      ↓ Outputs: {element.outputs.length}
                    </text>
                  )}
                  {/* Encapsulated indicator */}
                  {element.encapsulated && element.encapsulated.length > 0 && (
                    <text
                      x={element.x + element.width / 2 + 50}
                      y={element.y + element.height - 10}
                      fontSize="10"
                      fill="#722ed1"
                    >
                      ○ Internal: {element.encapsulated.length}
                    </text>
                  )}
                </>
              ) : (
                <>
                  {/* Decision Box */}
                  <rect
                    x={element.x}
                    y={element.y}
                    width={element.width}
                    height={element.height}
                    fill={element.hasTable ? "#f6ffed" : "#fff7e6"}
                    stroke={element.hasTable ? "#52c41a" : "#fa8c16"}
                    strokeWidth="2"
                    rx="4"
                  />
                  {/* Title */}
                  <text
                    x={element.x + element.width / 2}
                    y={element.y + 35}
                    textAnchor="middle"
                    fontSize="13"
                    fontWeight="bold"
                    fill="#000"
                  >
                    {element.name}
                  </text>
                  {/* Table indicator */}
                  {element.hasTable && (
                    <text
                      x={element.x + element.width / 2}
                      y={element.y + 60}
                      textAnchor="middle"
                      fontSize="10"
                      fill="#52c41a"
                    >
                      📊 Decision Table
                    </text>
                  )}
                </>
              )}
            </g>
          ))}
        </svg>
      </div>

      {/* Info footer */}
      <div
        style={{
          padding: "8px 16px",
          borderTop: "1px solid #f0f0f0",
          fontSize: "12px",
          color: "#666",
          background: "#fafafa",
        }}
      >
        {parsedData && (
          <>
            Model: <strong>{parsedData.name}</strong> •
            {parsedData.decisionServices && parsedData.decisionServices.length > 0 && (
              <>
                {" "}
                Services: <strong>{parsedData.decisionServices.length}</strong> •
              </>
            )}
            Decisions: <strong>{parsedData.decisions?.length || 0}</strong> •
            Hint: <em>Shift+Drag to pan, Ctrl+Scroll to zoom</em>
          </>
        )}
      </div>
    </div>
  );
}
