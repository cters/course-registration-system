'use client';

import React, { useRef, useCallback, useState, useEffect } from 'react';
import { Card, Button, Space, Typography, message, Dropdown, Menu } from 'antd';
import { DeleteOutlined, EditOutlined, CopyOutlined, MoreOutlined } from '@ant-design/icons';
import { FormCanvasProps, FormElement } from '@/components/FormEditor/types';
import FormElementRenderer from '@/components/FormEditor/FormElementRenderer';

const { Text } = Typography;

const FormCanvas: React.FC<FormCanvasProps> = ({
  elements,
  selectedElement,
  onSelectElement,
  onUpdateElement,
  onDeleteElement,
  onAddElement
}) => {
  const canvasRef = useRef<HTMLDivElement>(null);
  const [isDragging, setIsDragging] = useState(false);
  const [dragPreview, setDragPreview] = useState<{ x: number; y: number; component: any; layout?: any } | null>(null);
  const [draggedElement, setDraggedElement] = useState<FormElement | null>(null);
  const [dragOffset, setDragOffset] = useState<{ x: number; y: number }>({ x: 0, y: 0 });

  const handleDragOver = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    e.dataTransfer.dropEffect = 'copy';
    
    // Update drag preview position with intelligent layout
    const rect = canvasRef.current?.getBoundingClientRect();
    if (rect && dragPreview) {
      const rawPosition = {
        x: e.clientX - rect.left,
        y: e.clientY - rect.top
      };
      
      const layout = calculateLayoutPosition(
        rawPosition.x,
        rawPosition.y,
        dragPreview.component.defaultSize?.width || 200,
        dragPreview.component.defaultSize?.height || 40
      );
      
      setDragPreview(prev => prev ? {
        ...prev,
        x: layout.x,
        y: layout.y,
        layout
      } : null);
    }
  }, [dragPreview]);

  const handleDrop = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(false);
    setDragPreview(null);
    
    try {
      const componentData = JSON.parse(e.dataTransfer.getData('application/json'));
      const rect = canvasRef.current?.getBoundingClientRect();
      
      if (rect) {
        const rawPosition = {
          x: e.clientX - rect.left,
          y: e.clientY - rect.top
        };
        
        // Calculate intelligent layout position
        const layout = calculateLayoutPosition(
          rawPosition.x, 
          rawPosition.y, 
          componentData.defaultSize?.width || 200,
          componentData.defaultSize?.height || 40
        );
        
        // Add the component to the canvas
        const newElement: FormElement = {
          id: `element_${Date.now()}`,
          type: componentData.type,
          name: componentData.name,
          properties: { ...componentData.defaultProperties },
          position: { x: layout.x, y: layout.y },
          size: { width: layout.width, height: componentData.defaultSize?.height || 40 }
        };
        
        // Add the element to the form
        onAddElement(newElement);
        message.success(`${componentData.name} added to form`);
      }
    } catch (error) {
      console.error('Error handling drop:', error);
      message.error('Failed to add component');
    }
  }, [onAddElement]);

  const handleDragEnter = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    setIsDragging(true);
    
    // Set up drag preview
    try {
      const componentData = JSON.parse(e.dataTransfer.getData('application/json'));
      const rect = canvasRef.current?.getBoundingClientRect();
      if (rect) {
        setDragPreview({
          x: e.clientX - rect.left,
          y: e.clientY - rect.top,
          component: componentData
        });
      }
    } catch (error) {
      // Ignore errors during drag enter
    }
  }, []);

  const handleDragLeave = useCallback((e: React.DragEvent) => {
    e.preventDefault();
    // Only clear dragging if we're leaving the canvas entirely
    if (!canvasRef.current?.contains(e.relatedTarget as Node)) {
      setIsDragging(false);
      setDragPreview(null);
    }
  }, []);

  const handleElementClick = useCallback((element: FormElement) => {
    onSelectElement(element);
  }, [onSelectElement]);

  const handleElementDoubleClick = useCallback((element: FormElement) => {
    // TODO: Open element editor
    message.info(`Edit ${element.name} properties`);
  }, []);

  const handleElementMouseDown = useCallback((element: FormElement, e: React.MouseEvent) => {
    e.preventDefault();
    setDraggedElement(element);
    const rect = canvasRef.current?.getBoundingClientRect();
    if (rect) {
      setDragOffset({
        x: e.clientX - rect.left - element.position.x,
        y: e.clientY - rect.top - element.position.y
      });
    }
  }, []);

  const snapToGrid = (x: number, y: number, gridSize: number = 20) => {
    return {
      x: Math.round(x / gridSize) * gridSize,
      y: Math.round(y / gridSize) * gridSize
    };
  };

  // Calculate intelligent layout positioning
  const calculateLayoutPosition = (dropX: number, dropY: number, elementWidth: number, elementHeight: number, excludeElementId?: string) => {
    const GRID_SIZE = 20;
    const CANVAS_WIDTH = 800; // Approximate canvas width
    const MARGIN = 20;
    const PADDING = 20;
    
    // Snap to grid
    const snappedX = Math.round(dropX / GRID_SIZE) * GRID_SIZE;
    const snappedY = Math.round(dropY / GRID_SIZE) * GRID_SIZE;
    
    // Calculate available width (canvas width minus margins)
    const availableWidth = CANVAS_WIDTH - (MARGIN * 2) - (PADDING * 2);
    
    // Find elements in the same row (similar Y position), excluding the element being moved
    const sameRowElements = elements
      .filter(el => el.id !== excludeElementId)
      .filter(el => {
        const rowThreshold = 40; // Elements within 40px vertically are considered same row
        return Math.abs(el.position.y - snappedY) < rowThreshold;
      })
      .sort((a, b) => a.position.x - b.position.x);
    
    if (sameRowElements.length === 0) {
      // First element in a new row - take full width
      return {
        x: MARGIN + PADDING,
        y: snappedY,
        width: availableWidth
      };
    } else {
      // Calculate how many elements can fit in this row
      const totalElementsInRow = sameRowElements.length + 1;
      const elementWidth = Math.floor(availableWidth / totalElementsInRow);
      
      // Position based on index in row
      const elementIndex = sameRowElements.length;
      const x = MARGIN + PADDING + (elementIndex * elementWidth);
      
      return {
        x,
        y: snappedY,
        width: elementWidth
      };
    }
  };

  // Recalculate layout for all elements in a row
  const recalculateRowLayout = (rowY: number, excludeElementId?: string) => {
    const rowThreshold = 40;
    const CANVAS_WIDTH = 800;
    const MARGIN = 20;
    const PADDING = 20;
    const availableWidth = CANVAS_WIDTH - (MARGIN * 2) - (PADDING * 2);
    
    // Find all elements in the same row
    const rowElements = elements
      .filter(el => el.id !== excludeElementId)
      .filter(el => Math.abs(el.position.y - rowY) < rowThreshold)
      .sort((a, b) => a.position.x - b.position.x);
    
    if (rowElements.length > 1) {
      const elementWidth = Math.floor(availableWidth / rowElements.length);
      
      // Update positions for all elements in the row
      rowElements.forEach((element, index) => {
        const newX = MARGIN + PADDING + (index * elementWidth);
        if (element.position.x !== newX || element.size.width !== elementWidth) {
          onUpdateElement(element.id, {
            position: { ...element.position, x: newX },
            size: { ...element.size, width: elementWidth }
          });
        }
      });
    }
  };

  const handleElementMouseMove = useCallback((e: React.MouseEvent) => {
    if (draggedElement && canvasRef.current) {
      const rect = canvasRef.current.getBoundingClientRect();
      const rawPosition = {
        x: e.clientX - rect.left - dragOffset.x,
        y: e.clientY - rect.top - dragOffset.y
      };
      
      // Calculate intelligent layout position
      const layout = calculateLayoutPosition(
        rawPosition.x,
        rawPosition.y,
        draggedElement.size.width,
        draggedElement.size.height,
        draggedElement.id
      );
      
      onUpdateElement(draggedElement.id, { 
        position: { x: layout.x, y: layout.y },
        size: { ...draggedElement.size, width: layout.width }
      });
    }
  }, [draggedElement, dragOffset, onUpdateElement]);

  const handleElementMouseUp = useCallback(() => {
    if (draggedElement) {
      // Recalculate layout for the row the element was moved from
      recalculateRowLayout(draggedElement.position.y, draggedElement.id);
      
      // Recalculate layout for the row the element was moved to
      recalculateRowLayout(draggedElement.position.y);
    }
    
    setDraggedElement(null);
    setDragOffset({ x: 0, y: 0 });
  }, [draggedElement]);

  const handleDeleteElement = useCallback((elementId: string, e: React.MouseEvent) => {
    e.stopPropagation();
    
    // Find the element being deleted to get its row position
    const elementToDelete = elements.find(el => el.id === elementId);
    if (elementToDelete) {
      // Recalculate layout for the row after deletion
      recalculateRowLayout(elementToDelete.position.y, elementId);
    }
    
    onDeleteElement(elementId);
    message.success('Element deleted');
  }, [onDeleteElement, elements, recalculateRowLayout]);

  const handleCopyElement = useCallback((element: FormElement) => {
    const newElement: FormElement = {
      ...element,
      id: `element_${Date.now()}`,
      name: `${element.name} (Copy)`,
      position: {
        x: element.position.x + 20,
        y: element.position.y + 20
      }
    };
    onAddElement(newElement);
    message.success('Element copied');
  }, [onAddElement]);

  // Keyboard shortcuts
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      // Ignore when typing in an editable field
      const active = document.activeElement as HTMLElement | null;
      if (active) {
        const tag = active.tagName;
        const isEditableTag = tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT';
        const isContentEditable = active.isContentEditable;
        const isAntEditor = !!active.closest?.(
          '.ant-input, .ant-select, .ant-select-dropdown, .ant-mentions, .ant-picker, .ant-cascader, .ant-tree-select, .ant-textarea'
        );
        if (isEditableTag || isContentEditable || isAntEditor) {
          return;
        }
      }

      if (selectedElement) {
        if (e.key === 'Delete' || e.key === 'Backspace') {
          onDeleteElement(selectedElement.id);
          message.success('Element deleted');
        } else if (e.ctrlKey && e.key === 'c') {
          handleCopyElement(selectedElement);
        }
      }
    };

    document.addEventListener('keydown', handleKeyDown);
    return () => document.removeEventListener('keydown', handleKeyDown);
  }, [selectedElement, onDeleteElement, handleCopyElement]);

  const getElementContextMenu = (element: FormElement) => (
    <Menu>
      <Menu.Item key="edit" icon={<EditOutlined />} onClick={() => handleElementDoubleClick(element)}>
        Edit Properties
      </Menu.Item>
      <Menu.Item key="copy" icon={<CopyOutlined />} onClick={() => handleCopyElement(element)}>
        Copy Element
      </Menu.Item>
      <Menu.Divider />
      <Menu.Item key="delete" icon={<DeleteOutlined />} danger onClick={() => onDeleteElement(element.id)}>
        Delete Element
      </Menu.Item>
    </Menu>
  );

  const handleElementUpdate = useCallback((elementId: string, updates: Partial<FormElement>) => {
    onUpdateElement(elementId, updates);
  }, [onUpdateElement]);

  return (
    <div
      ref={canvasRef}
      style={{
        width: '100%',
        height: '100%',
        minHeight: '600px',
        backgroundColor: isDragging ? '#f0f8ff' : '#fafafa',
        border: isDragging ? '2px dashed #1890ff' : '1px dashed #d9d9d9',
        borderRadius: '8px',
        position: 'relative',
        overflow: 'auto',
        padding: '20px',
        transition: 'all 0.3s ease',
        backgroundImage: `
          linear-gradient(rgba(0,0,0,0.1) 1px, transparent 1px),
          linear-gradient(90deg, rgba(0,0,0,0.1) 1px, transparent 1px)
        `,
        backgroundSize: '20px 20px'
      }}
      onDragOver={handleDragOver}
      onDrop={handleDrop}
      onDragEnter={handleDragEnter}
      onDragLeave={handleDragLeave}
      onMouseMove={handleElementMouseMove}
      onMouseUp={handleElementMouseUp}
    >
      {/* Drop Zone Indicator */}
      {isDragging && !dragPreview && (
        <div
          style={{
            position: 'absolute',
            top: '50%',
            left: '50%',
            transform: 'translate(-50%, -50%)',
            textAlign: 'center',
            color: '#1890ff',
            fontSize: '18px',
            fontWeight: 'bold',
            zIndex: 1000,
            pointerEvents: 'none'
          }}
        >
          <div style={{ 
            padding: '20px', 
            border: '2px dashed #1890ff', 
            borderRadius: '8px',
            backgroundColor: 'rgba(24, 144, 255, 0.1)'
          }}>
            Drop component here
          </div>
        </div>
      )}

      {/* Row Guidelines */}
      {isDragging && elements.length > 0 && (
        <>
          {Array.from(new Set(elements.map(el => Math.round(el.position.y / 40) * 40))).map((rowY, index) => (
            <div
              key={`row-${rowY}`}
              style={{
                position: 'absolute',
                left: '20px',
                right: '20px',
                top: `${rowY + 20}px`,
                height: '2px',
                backgroundColor: 'rgba(24, 144, 255, 0.3)',
                zIndex: 500,
                pointerEvents: 'none'
              }}
            />
          ))}
        </>
      )}

      {/* Drag Preview */}
      {dragPreview && (
        <div
          style={{
            position: 'absolute',
            left: dragPreview.x,
            top: dragPreview.y,
            width: dragPreview.layout?.width || dragPreview.component.defaultSize?.width || 200,
            height: dragPreview.component.defaultSize?.height || 40,
            border: '2px dashed #1890ff',
            borderRadius: '4px',
            backgroundColor: 'rgba(24, 144, 255, 0.1)',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            zIndex: 1000,
            pointerEvents: 'none'
          }}
        >
          <Text type="secondary" style={{ fontSize: '12px' }}>
            {dragPreview.component.name}
          </Text>
        </div>
      )}

      {elements.length === 0 ? (
        <div
          style={{
            position: 'absolute',
            top: '50%',
            left: '50%',
            transform: 'translate(-50%, -50%)',
            textAlign: 'center',
            color: '#999'
          }}
        >
          <Text type="secondary" style={{ fontSize: '16px' }}>
            Drag components from the left panel to start building your form
          </Text>
        </div>
      ) : (
        elements.map(element => (
          <div
            key={element.id}
            style={{
              position: 'absolute',
              left: element.position.x,
              top: element.position.y,
              width: element.size.width,
              height: element.size.height,
              border: selectedElement?.id === element.id ? '2px solid #1890ff' : '1px solid #d9d9d9',
              borderRadius: '4px',
              backgroundColor: '#fff',
              cursor: draggedElement?.id === element.id ? 'grabbing' : 'grab',
              zIndex: selectedElement?.id === element.id ? 10 : 1,
              boxShadow: selectedElement?.id === element.id ? '0 2px 8px rgba(0,0,0,0.15)' : '0 1px 3px rgba(0,0,0,0.1)',
              opacity: draggedElement?.id === element.id ? 0.8 : 1,
              transform: draggedElement?.id === element.id ? 'rotate(2deg)' : 'none',
              transition: draggedElement?.id === element.id ? 'none' : 'all 0.2s ease'
            }}
            onClick={() => handleElementClick(element)}
            onDoubleClick={() => handleElementDoubleClick(element)}
            onMouseDown={(e) => handleElementMouseDown(element, e)}
          >
            {/* Element Content */}
            <div style={{ padding: '8px', height: '100%', position: 'relative' }}>
              <FormElementRenderer
                element={element}
                onUpdate={(updates: Partial<FormElement>) => handleElementUpdate(element.id, updates)}
              />
              
              {/* Element Controls */}
              {selectedElement?.id === element.id && (
                <div
                  style={{
                    position: 'absolute',
                    top: '-30px',
                    right: '0',
                    zIndex: 20
                  }}
                >
                  <Space size="small">
                    <Button
                      type="text"
                      size="small"
                      icon={<EditOutlined />}
                      onClick={(e) => {
                        e.stopPropagation();
                        handleElementDoubleClick(element);
                      }}
                    />
                    <Button
                      type="text"
                      size="small"
                      icon={<CopyOutlined />}
                      onClick={(e) => {
                        e.stopPropagation();
                        handleCopyElement(element);
                      }}
                    />
                    <Dropdown
                      overlay={getElementContextMenu(element)}
                      trigger={['click']}
                      placement="bottomRight"
                    >
                      <Button
                        type="text"
                        size="small"
                        icon={<MoreOutlined />}
                        onClick={(e) => e.stopPropagation()}
                      />
                    </Dropdown>
                  </Space>
                </div>
              )}
            </div>
          </div>
        ))
      )}
    </div>
  );
};

export default FormCanvas;
