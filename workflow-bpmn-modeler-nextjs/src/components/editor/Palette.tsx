"use client";

import React, { useState } from "react";
import { Card, Tooltip, Empty, Spin } from "antd";
import { DragOutlined } from "@ant-design/icons";
import styles from "./Palette.module.css";

export interface PaletteItem {
  id: string;
  label: string;
  icon?: React.ReactNode;
  type: "decision" | "input-data" | "knowledge-source" | string;
  color?: string;
  description?: string;
}

interface PaletteProps {
  items?: PaletteItem[];
  onDragStart?: (item: PaletteItem, e: React.DragEvent) => void;
  isLoading?: boolean;
}

/**
 * Palette Component
 * Left sidebar for selecting and dragging node types onto canvas
 */
export const Palette: React.FC<PaletteProps> = ({
  items = DEFAULT_PALETTE_ITEMS,
  onDragStart,
  isLoading = false,
}) => {
  const [draggedItem, setDraggedItem] = useState<PaletteItem | null>(null);

  const handleDragStart = (item: PaletteItem, e: React.DragEvent) => {
    setDraggedItem(item);
    
    // Store item data for drop handling
    e.dataTransfer.effectAllowed = "copy";
    e.dataTransfer.setData("application/json", JSON.stringify({
      type: item.type,
      id: item.id,
      label: item.label,
    }));

    // Set custom drag image
    const dragImage = new Image();
    dragImage.src =
      "data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='40' height='40'%3E%3Crect width='40' height='40' fill='%23f0f0f0' stroke='%23999' stroke-width='2' rx='4'/%3E%3Ctext x='20' y='20' text-anchor='middle' dy='.3em' fill='%23333' font-size='10'%3ENode%3C/text%3E%3C/svg%3E";
    e.dataTransfer.setDragImage(dragImage, 20, 20);

    if (onDragStart) {
      onDragStart(item, e);
    }
  };

  const handleDragEnd = () => {
    setDraggedItem(null);
  };

  if (isLoading) {
    return (
      <div className={styles.paletteContainer}>
        <Spin size="large" />
      </div>
    );
  }

  if (!items || items.length === 0) {
    return (
      <div className={styles.paletteContainer}>
        <Empty description="No items available" />
      </div>
    );
  }

  return (
    <div className={styles.paletteContainer}>
      <div className={styles.paletteHeader}>
        <h3>Node Types</h3>
      </div>
      <div className={styles.itemsContainer}>
        {items.map((item) => (
          <Tooltip
            key={item.id}
            title={item.description || `Drag to add ${item.label}`}
            placement="right"
          >
            <div
              draggable
              onDragStart={(e) => handleDragStart(item, e)}
              onDragEnd={handleDragEnd}
              className={`${styles.paletteItem} ${
                draggedItem?.id === item.id ? styles.dragging : ""
              }`}
              style={{
                borderLeftColor: item.color || getColorForType(item.type),
              }}
            >
              <div className={styles.itemIcon}>
                <DragOutlined />
              </div>
              <div className={styles.itemContent}>
                <div className={styles.itemLabel}>{item.label}</div>
                <div className={styles.itemType}>{item.type}</div>
              </div>
            </div>
          </Tooltip>
        ))}
      </div>
    </div>
  );
};

/**
 * Default palette items based on stencil set
 */
const DEFAULT_PALETTE_ITEMS: PaletteItem[] = [
  {
    id: "decision",
    label: "Decision",
    type: "decision",
    color: "#1890ff",
    description: "Add a decision node",
  },
];

/**
 * Get color for node type
 */
function getColorForType(type: string): string {
  const colorMap: Record<string, string> = {
    decision: "#1890ff",
  };
  return colorMap[type] || "#999";
}
