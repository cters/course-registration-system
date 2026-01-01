'use client';

import React, { useEffect, useRef, useState, useCallback } from 'react';
import { Layout, Button, Tooltip, message } from 'antd';
import { 
  PropertySafetyOutlined,
  CommentOutlined,
  HistoryOutlined,
  SettingOutlined,
  EditOutlined,
  LeftOutlined,
  DownOutlined
} from '@ant-design/icons';
import Modeler from 'bpmn-js/lib/Modeler';
import { BpmnModelerProps, SaveResult, ProcessData, BpmnModelerInstance } from './types';
import Panel from './Panel';
import CustomPalette from './CustomPalette';
import BpmData from '@/shared/lib/BpmData';
import getInitStr from '@/shared/lib/flowable/init';
import flowableModdle from '@/shared/lib/flowable/flowable.json';
import customTranslate from '@/shared/lib/common/customTranslate';
import { CustomPaletteModuleDefinition } from '@/shared/lib/custom/CustomPaletteProvider';
import 'bpmn-js/dist/assets/diagram-js.css';
import 'bpmn-js/dist/assets/bpmn-font/css/bpmn.css';
import 'bpmn-js/dist/assets/bpmn-font/css/bpmn-codes.css';
import 'bpmn-js/dist/assets/bpmn-font/css/bpmn-embedded.css';
import '@/shared/lib/bpmn-modeler.scss';

const { Header, Content, Sider } = Layout;

const BpmnModeler = React.forwardRef<any, BpmnModelerProps>(({
  xml: initialXml = '',
  users = [],
  groups = [],
  categorys = [],
  isView = false,
  onSave
}, ref) => {
  const canvasRef = useRef<HTMLDivElement>(null);
  const [modeler, setModeler] = useState<BpmnModelerInstance | null>(null);
  const [isModelerReady, setIsModelerReady] = useState<boolean>(false);
  const [showProperties, setShowProperties] = useState<boolean>(false);
  const [selectedElement, setSelectedElement] = useState<any>(null);
  const [showModelHierarchy, setShowModelHierarchy] = useState<boolean>(true);
  const [showCustomPalette, setShowCustomPalette] = useState<boolean>(true);
  const [modelKey, setModelKey] = useState<string>('bpmn2');
  const [modelName, setModelName] = useState<string>('bpmn2');
  const [documentation, setDocumentation] = useState<string>('');
  const [isEditingName, setIsEditingName] = useState<boolean>(false);
  const [isEditingDoc, setIsEditingDoc] = useState<boolean>(false);
  const creationDate = '10/9/2025 2:42:42 PM';
  const modificationDate = '10/9/2025 2:43:09 PM';
  // const [xml] = useState(initialXml);

  // Add CSS styles for better text input visibility
  useEffect(() => {
    const style = document.createElement('style');
    style.textContent = `
      /* Universal input styling - most aggressive approach */
      input,
      input:focus,
      textarea,
      textarea:focus,
      input[type="text"],
      input[type="text"]:focus,
      input[type="search"],
      input[type="search"]:focus,
      input[type="email"],
      input[type="email"]:focus,
      input[type="password"],
      input[type="password"]:focus {
        color: #000000 !important;
        background-color: #ffffff !important;
        border: 1px solid #d9d9d9 !important;
        border-radius: 4px !important;
        padding: 4px 8px !important;
        font-size: 14px !important;
        font-family: inherit !important;
      }
      
      /* BPMN.js specific selectors */
      .bpmn-modeler input,
      .bpmn-modeler input:focus,
      .bpmn-modeler textarea,
      .bpmn-modeler textarea:focus,
      .djs-palette input,
      .djs-palette input:focus,
      .djs-palette textarea,
      .djs-palette textarea:focus,
      .properties-panel input,
      .properties-panel input:focus,
      .properties-panel textarea,
      .properties-panel textarea:focus,
      .djs-direct-editing-content input,
      .djs-direct-editing-content input:focus,
      .djs-direct-editing-content textarea,
      .djs-direct-editing-content textarea:focus,
      .djs-direct-editing input,
      .djs-direct-editing input:focus,
      .djs-direct-editing textarea,
      .djs-direct-editing textarea:focus,
      .djs-element input,
      .djs-element input:focus,
      .djs-element textarea,
      .djs-element textarea:focus,
      .djs-shape input,
      .djs-shape input:focus,
      .djs-shape textarea,
      .djs-shape textarea:focus,
      .djs-label input,
      .djs-label input:focus,
      .djs-label textarea,
      .djs-label textarea:focus,
      .djs-text input,
      .djs-text input:focus,
      .djs-text textarea,
      .djs-text textarea:focus,
      .canvas input,
      .canvas input:focus,
      .canvas textarea,
      .canvas textarea:focus,
      .flow-containers input,
      .flow-containers input:focus,
      .flow-containers textarea,
      .flow-containers textarea:focus,
      .djs-overlay input,
      .djs-overlay input:focus,
      .djs-overlay textarea,
      .djs-overlay textarea:focus,
      .djs-context-pad input,
      .djs-context-pad input:focus,
      .djs-context-pad textarea,
      .djs-context-pad textarea:focus,
      .djs-popup input,
      .djs-popup input:focus,
      .djs-popup textarea,
      .djs-popup textarea:focus {
        color: #000000 !important;
        background-color: #ffffff !important;
        border: 1px solid #d9d9d9 !important;
        border-radius: 4px !important;
        padding: 4px 8px !important;
        font-size: 14px !important;
        font-family: inherit !important;
      }
      
      /* SVG text elements for BPMN labels */
      .djs-element text,
      .djs-shape text,
      .djs-label text,
      .djs-text text,
      .canvas text,
      .flow-containers text {
        fill: #000000 !important;
        color: #000000 !important;
      }
      
      /* Placeholder styling */
      input::placeholder,
      textarea::placeholder,
      input[type="text"]::placeholder,
      input[type="search"]::placeholder,
      input[type="email"]::placeholder,
      input[type="password"]::placeholder {
        color: #8c8c8c !important;
        opacity: 1 !important;
      }
      
      /* Focus states */
      input:focus,
      textarea:focus,
      input[type="text"]:focus,
      input[type="search"]:focus,
      input[type="email"]:focus,
      input[type="password"]:focus {
        border-color: #1890ff !important;
        box-shadow: 0 0 0 2px rgba(24, 144, 255, 0.2) !important;
        outline: none !important;
        color: #000000 !important;
        background-color: #ffffff !important;
      }
      
      /* Context pad specific styling */
      .djs-context-pad .entry,
      .djs-context-pad .entry:hover,
      .djs-context-pad .entry:focus,
      .djs-context-pad .entry:active,
      .djs-context-pad .entry.selected,
      .djs-context-pad .entry.disabled,
      .djs-context-pad .entry svg,
      .djs-context-pad .entry svg path,
      .djs-context-pad .entry svg circle,
      .djs-context-pad .entry svg rect,
      .djs-context-pad .entry svg polygon,
      .djs-context-pad .entry svg line,
      .djs-context-pad .entry svg g,
      .djs-context-pad .entry .icon,
      .djs-context-pad .entry .icon svg,
      .djs-context-pad .entry .icon svg path,
      .djs-context-pad .entry .icon svg circle,
      .djs-context-pad .entry .icon svg rect,
      .djs-context-pad .entry .icon svg polygon,
      .djs-context-pad .entry .icon svg line,
      .djs-context-pad .entry .icon svg g {
        fill: #000000 !important;
        color: #000000 !important;
        stroke: #000000 !important;
      }
      
      /* Context pad button styling */
      .djs-context-pad button,
      .djs-context-pad button:hover,
      .djs-context-pad button:focus,
      .djs-context-pad button:active,
      .djs-context-pad button svg,
      .djs-context-pad button svg path,
      .djs-context-pad button svg circle,
      .djs-context-pad button svg rect,
      .djs-context-pad button svg polygon,
      .djs-context-pad button svg line,
      .djs-context-pad button svg g {
        fill: #000000 !important;
        color: #000000 !important;
        stroke: #000000 !important;
      }
      
      
      /* Override any existing styles that might interfere */
      * input,
      * input:focus,
      * textarea,
      * textarea:focus {
        color: #000000 !important;
        background-color: #ffffff !important;
      }
    `;
    document.head.appendChild(style);
    
    return () => {
      document.head.removeChild(style);
    };
  }, []);

  // Initialize modeler
  useEffect(() => {
    if (canvasRef.current && !modeler) {
      const modelerInstance = new Modeler({
        container: canvasRef.current,
        additionalModules: [
          {
            translate: ['value', customTranslate]
          },
          CustomPaletteModuleDefinition
        ],
        moddleExtensions: {
          flowable: flowableModdle
        }
      });

      setModeler(modelerInstance as unknown as BpmnModelerInstance);

      // Initialize diagram
      if (!initialXml) {
        modelerInstance.importXML(getInitStr()).then(() => {
          adjustPalette();
          fitViewport();
          const p = getProcess();
          if (p) {
            setModelKey(p.id || 'bpmn2');
            setModelName(p.name || 'bpmn2');
          }
          // reset selection
          setSelectedElement(null);
          // Apply additional input styling after modeler is ready
          applyInputStyling();
          // Mark modeler as ready after successful import
          setIsModelerReady(true);
        }).catch(() => {
          setIsModelerReady(false);
        });
      } else {
        modelerInstance.importXML(initialXml).then(() => {
          adjustPalette();
          fitViewport();
          const p = getProcess();
          if (p) {
            setModelKey(p.id || 'bpmn2');
            setModelName(p.name || 'bpmn2');
          }
          setSelectedElement(null);
          // Apply additional input styling after modeler is ready
          applyInputStyling();
          // Mark modeler as ready after successful import
          setIsModelerReady(true);
        }).catch(() => {
          setIsModelerReady(false);
        });
      }
    }

    return () => {
      if (modeler) {
        modeler.destroy();
      }
      setIsModelerReady(false);
      // Clean up MutationObserver and interval
      if ((window as any).bpmnInputObserver) {
        (window as any).bpmnInputObserver.disconnect();
        delete (window as any).bpmnInputObserver;
      }
      if ((window as any).bpmnInputInterval) {
        clearInterval((window as any).bpmnInputInterval);
        delete (window as any).bpmnInputInterval;
      }
    };
  }, [initialXml, modeler]);

  const handleCustomElementClick = useCallback((elementType: string, options?: any) => {
    if (!modeler || !isModelerReady) {
      console.warn('Modeler not ready yet');
      return;
    }
    
    try {
      // Check if modeler is fully initialized and has the required services
      if (!modeler.get || typeof modeler.get !== 'function') {
        console.warn('Modeler not fully initialized yet');
        return;
      }
      
      const modeling = modeler.get('modeling') as any;
      const elementFactory = modeler.get('elementFactory') as any;
      const canvas = modeler.get('canvas') as any;
      const elementRegistry = modeler.get('elementRegistry') as any;
      
      if (!modeling || !elementFactory || !canvas) {
        console.warn('Modeler services not ready yet');
        return;
      }
      
      // Additional check to ensure modeling service has the createShape method
      if (typeof modeling.createShape !== 'function') {
        console.warn('Modeling service createShape method not available');
        return;
      }
      
      // Determine default size based on element type
      const getDefaultShapeSize = (type: string) => {
        if (type === 'bpmn:StartEvent' || type === 'bpmn:EndEvent') {
          return { width: 36, height: 36 };
        }
        if (type.includes('Gateway')) {
          return { width: 50, height: 50 };
        }
        return { width: 100, height: 80 };
      };

      // Size intermediate catch events like start/end events
      const defaultSize = getDefaultShapeSize(elementType === 'bpmn:IntermediateCatchEvent' ? 'bpmn:StartEvent' : elementType);

      // Choose appropriate parent: prefer first Participant (pool) if exists, else canvas root
      const getDefaultParent = () => {
        const all = elementRegistry.getAll?.() || [];
        const participant = all.find((el: any) => el.type === 'bpmn:Participant');
        return participant || canvas.getRootElement();
      };

      const parent = getDefaultParent();

      // Create element at center of canvas
      const element = elementFactory.createShape({
        type: elementType,
        ...options
      });
      
      const viewbox = canvas.viewbox();
      const center = {
        x: viewbox.x + viewbox.width / 2,
        y: viewbox.y + viewbox.height / 2
      };
      
      // Add element to canvas using modeling service
      const shape = modeling.createShape(element, {
        x: center.x,
        y: center.y,
        width: defaultSize.width,
        height: defaultSize.height
      }, parent);

      // Handle HTTP Task special case - set Flowable attribute
      if (options?.isHttpTask) {
        console.log('🔧 Setting HTTP Task Flowable attribute');
        modeling.updateProperties(shape, {
          'flowable:type': 'http'
        });
      }

      // Handle Decision Task special case - set Flowable attribute
      if (options?.isDecisionTask) {
        console.log('🔧 Setting Decision Task Flowable attribute');
        modeling.updateProperties(shape, {
          'flowable:type': 'dmn'
        });
      }
      
    } catch (error) {
      console.error('Error creating element:', error);
    }
  }, [modeler, isModelerReady]);

  const handleElementDragStart = useCallback((elementType: string) => {
    // This is called when drag starts - we can add visual feedback here if needed
    console.log('Drag started for element:', elementType);
  }, []);

  // Add drop zone functionality to the canvas
  useEffect(() => {
    if (!modeler || !canvasRef.current) return;

      const canvas = canvasRef.current;
    let dragPreview: HTMLElement | null = null;
    let dropIndicator: HTMLElement | null = null;
    let hoveredPool: any = null;
    
    const handleDragOver = (e: DragEvent) => {
      e.preventDefault();
      e.dataTransfer!.dropEffect = 'copy';
      
      // Get drag data to check if it's a lane
      const data = e.dataTransfer?.getData('application/bpmn-element');
      if (!data) return;
      
      const elementData = JSON.parse(data);
      const elementType = elementData.type;
      
      if (elementType === 'bpmn:Lane') {
        // Convert screen coordinates to canvas coordinates
        const rect = canvas.getBoundingClientRect();
        const x = e.clientX - rect.left;
        const y = e.clientY - rect.top;
        
        const canvasService = modeler.get('canvas') as any;
        const viewbox = canvasService.viewbox();
        const rectWidth = rect.width || 1;
        const rectHeight = rect.height || 1;
        const viewboxWidth = viewbox.width || 1;
        const viewboxHeight = viewbox.height || 1;
        
        const canvasX = viewbox.x + (x / rectWidth) * viewboxWidth;
        const canvasY = viewbox.y + (y / rectHeight) * viewboxHeight;
        
        // Find pool at position
        const pool = findPoolAtPosition(modeler, canvasX, canvasY);
        
        if (pool && pool !== hoveredPool) {
          // Remove previous highlight
          if (hoveredPool) {
            removePoolHighlight(modeler, hoveredPool);
          }
          
          // Highlight new pool
          highlightPool(modeler, pool);
          hoveredPool = pool;
          
          // Show drop indicator
          showDropIndicator(modeler, pool, canvasX, canvasY);
        } else if (!pool && hoveredPool) {
          // Remove highlight if not over pool
          removePoolHighlight(modeler, hoveredPool);
          hideDropIndicator();
          hoveredPool = null;
        }
      }
    };

    const handleDrop = (e: DragEvent) => {
      e.preventDefault();
      
      if (!modeler || !isModelerReady) {
        console.warn('Modeler not ready yet');
        return;
      }
      
      // Clean up visual effects
      if (hoveredPool) {
        removePoolHighlight(modeler, hoveredPool);
        hoveredPool = null;
      }
      hideDropIndicator();
      
      try {
        const data = e.dataTransfer?.getData('application/bpmn-element');
        console.log('🎯 Drop data received:', data);
        
        if (!data) {
          console.log('❌ No drag data found');
          return;
        }

        const elementData = JSON.parse(data);
        const elementType = elementData.type;
        const options = elementData.options || undefined;
        
        console.log('📦 Parsed element data:', { elementType, options });

        // Get canvas reference first
        const canvasElement = canvasRef.current;
        if (!canvasElement) return;

        // Get drop position relative to canvas
        const rect = canvasElement.getBoundingClientRect();
        const x = e.clientX - rect.left;
        const y = e.clientY - rect.top;

        // Convert screen coordinates to canvas coordinates with validation
        const canvasService = modeler.get('canvas') as any;
        const viewbox = canvasService.viewbox();
        
        // Ensure we have valid dimensions
        const rectWidth = Math.max(rect.width || 1, 1);
        const rectHeight = Math.max(rect.height || 1, 1);
        const viewboxWidth = Math.max(viewbox.width || 1, 1);
        const viewboxHeight = Math.max(viewbox.height || 1, 1);
        
        // Calculate coordinates with bounds checking
        const normalizedX = Math.max(0, Math.min(1, x / rectWidth));
        const normalizedY = Math.max(0, Math.min(1, y / rectHeight));
        
        const canvasX = viewbox.x + normalizedX * viewboxWidth;
        const canvasY = viewbox.y + normalizedY * viewboxHeight;
        
        // Validate coordinates are finite numbers
        let finalX = canvasX;
        let finalY = canvasY;
        if (!isFinite(canvasX) || !isFinite(canvasY) || canvasX < 0 || canvasY < 0) {
          console.warn('Invalid coordinates, using center position');
          finalX = viewbox.x + viewboxWidth / 2;
          finalY = viewbox.y + viewboxHeight / 2;
        }

        // Check if we're dropping a lane on a pool
        if (elementType === 'bpmn:Lane') {
          const pool = findPoolAtPosition(modeler, finalX, finalY);
          
          if (pool) {
            console.log('Dropping lane on pool:', pool.id);
            // Create lane with animation
            createLaneInPoolWithAnimation(modeler, pool);
            return;
          }
        }

        // Regular element creation using modeling service
        // Check if modeler is fully initialized and has the required services
        if (!modeler.get || typeof modeler.get !== 'function') {
          console.warn('Modeler not fully initialized yet');
          return;
        }
        
        const modeling = modeler.get('modeling') as any;
        const elementFactory = modeler.get('elementFactory') as any;
        const canvas = modeler.get('canvas') as any;
        const elementRegistry = modeler.get('elementRegistry') as any;
        
        if (!modeling || !elementFactory || !canvas) {
          console.warn('Modeler services not ready yet');
          return;
        }
        
        // Additional check to ensure modeling service has the createShape method
        if (typeof modeling.createShape !== 'function') {
          console.warn('Modeling service createShape method not available');
          return;
        }
        
        // Determine default size based on element type
        const getDefaultShapeSize = (type: string) => {
          if (type === 'bpmn:StartEvent' || type === 'bpmn:EndEvent') {
            return { width: 36, height: 36 };
          }
          if (type.includes('Gateway')) {
            return { width: 50, height: 50 };
          }
          return { width: 100, height: 80 };
        };

        // Size intermediate catch events like start/end events
        const defaultSize = getDefaultShapeSize(elementType === 'bpmn:IntermediateCatchEvent' ? 'bpmn:StartEvent' : elementType);

        // Choose appropriate parent: prefer first Participant (pool) if exists, else canvas root
        const getDefaultParent = () => {
          const all = elementRegistry.getAll?.() || [];
          const participant = all.find((el: any) => el.type === 'bpmn:Participant');
          return participant || canvas.getRootElement();
        };

        const parent = getDefaultParent();

        // Create the element definition
        const element = elementFactory.createShape({
          type: elementType,
          ...options
        });
        
        // Add element to canvas using modeling service
        const shape = modeling.createShape(element, {
          x: finalX,
          y: finalY,
          width: defaultSize.width,
          height: defaultSize.height
        }, parent);
        
      } catch (error) {
        console.error('Error dropping element:', error);
      }
    };

    const handleDragLeave = () => {
      // Clean up when leaving the drop zone
      if (hoveredPool) {
        removePoolHighlight(modeler, hoveredPool);
        hoveredPool = null;
      }
      hideDropIndicator();
    };

    canvas.addEventListener('dragover', handleDragOver);
    canvas.addEventListener('drop', handleDrop);
    canvas.addEventListener('dragleave', handleDragLeave);

    return () => {
      canvas.removeEventListener('dragover', handleDragOver);
      canvas.removeEventListener('drop', handleDrop);
      canvas.removeEventListener('dragleave', handleDragLeave);
      
      // Clean up any remaining visual effects
      if (hoveredPool) {
        removePoolHighlight(modeler, hoveredPool);
      }
      hideDropIndicator();
    };
  }, [modeler, isModelerReady]);

  // Function to apply input styling to dynamically created elements
  const applyInputStyling = useCallback(() => {
    const style = document.createElement('style');
    style.id = 'bpmn-input-styling';
    style.textContent = `
      /* Ultra-aggressive input styling */
      input,
      input:focus,
      textarea,
      textarea:focus,
      input[type="text"],
      input[type="text"]:focus,
      input[type="search"],
      input[type="search"]:focus,
      input[type="email"],
      input[type="email"]:focus,
      input[type="password"],
      input[type="password"]:focus,
      .djs-direct-editing input,
      .djs-direct-editing input:focus,
      .djs-direct-editing textarea,
      .djs-direct-editing textarea:focus,
      .djs-direct-editing-content input,
      .djs-direct-editing-content input:focus,
      .djs-direct-editing-content textarea,
      .djs-direct-editing-content textarea:focus,
      .djs-element input,
      .djs-element input:focus,
      .djs-element textarea,
      .djs-element textarea:focus,
      .djs-shape input,
      .djs-shape input:focus,
      .djs-shape textarea,
      .djs-shape textarea:focus,
      .djs-label input,
      .djs-label input:focus,
      .djs-label textarea,
      .djs-label textarea:focus,
      .djs-text input,
      .djs-text input:focus,
      .djs-text textarea,
      .djs-text textarea:focus,
      .canvas input,
      .canvas input:focus,
      .canvas textarea,
      .canvas textarea:focus,
      .flow-containers input,
      .flow-containers input:focus,
      .flow-containers textarea,
      .flow-containers textarea:focus,
      .djs-overlay input,
      .djs-overlay input:focus,
      .djs-overlay textarea,
      .djs-overlay textarea:focus,
      .djs-context-pad input,
      .djs-context-pad input:focus,
      .djs-context-pad textarea,
      .djs-context-pad textarea:focus,
      .djs-popup input,
      .djs-popup input:focus,
      .djs-popup textarea,
      .djs-popup textarea:focus {
        color: #000000 !important;
        background-color: #ffffff !important;
        border: 1px solid #d9d9d9 !important;
        border-radius: 4px !important;
        padding: 4px 8px !important;
        font-size: 14px !important;
        font-family: inherit !important;
      }
      
      /* SVG text elements */
      .djs-element text,
      .djs-shape text,
      .djs-label text,
      .djs-text text,
      .canvas text,
      .flow-containers text {
        fill: #000000 !important;
        color: #000000 !important;
      }
      
      input:focus,
      textarea:focus {
        border-color: #1890ff !important;
        box-shadow: 0 0 0 2px rgba(24, 144, 255, 0.2) !important;
        outline: none !important;
        color: #000000 !important;
        background-color: #ffffff !important;
      }
      
      input::placeholder,
      textarea::placeholder {
        color: #8c8c8c !important;
        opacity: 1 !important;
      }
      
      /* Context pad specific styling */
      .djs-context-pad .entry,
      .djs-context-pad .entry:hover,
      .djs-context-pad .entry:focus,
      .djs-context-pad .entry:active,
      .djs-context-pad .entry.selected,
      .djs-context-pad .entry.disabled,
      .djs-context-pad .entry svg,
      .djs-context-pad .entry svg path,
      .djs-context-pad .entry svg circle,
      .djs-context-pad .entry svg rect,
      .djs-context-pad .entry svg polygon,
      .djs-context-pad .entry svg line,
      .djs-context-pad .entry svg g,
      .djs-context-pad .entry .icon,
      .djs-context-pad .entry .icon svg,
      .djs-context-pad .entry .icon svg path,
      .djs-context-pad .entry .icon svg circle,
      .djs-context-pad .entry .icon svg rect,
      .djs-context-pad .entry .icon svg polygon,
      .djs-context-pad .entry .icon svg line,
      .djs-context-pad .entry .icon svg g {
        fill: #000000 !important;
        color: #000000 !important;
        stroke: #000000 !important;
      }
      
      /* Context pad button styling */
      .djs-context-pad button,
      .djs-context-pad button:hover,
      .djs-context-pad button:focus,
      .djs-context-pad button:active,
      .djs-context-pad button svg,
      .djs-context-pad button svg path,
      .djs-context-pad button svg circle,
      .djs-context-pad button svg rect,
      .djs-context-pad button svg polygon,
      .djs-context-pad button svg line,
      .djs-context-pad button svg g {
        fill: #000000 !important;
        color: #000000 !important;
        stroke: #000000 !important;
      }
      
      /* Nuclear option - override everything */
      * input,
      * input:focus,
      * textarea,
      * textarea:focus {
        color: #000000 !important;
        background-color: #ffffff !important;
      }
      
    `;
    
    // Remove existing style if it exists
    const existingStyle = document.getElementById('bpmn-input-styling');
    if (existingStyle) {
      document.head.removeChild(existingStyle);
    }
    
    document.head.appendChild(style);
    
    // Set up MutationObserver to watch for dynamically created inputs and context pad elements
    const observer = new MutationObserver((mutations) => {
      mutations.forEach((mutation) => {
        mutation.addedNodes.forEach((node) => {
          if (node.nodeType === Node.ELEMENT_NODE) {
            const element = node as Element;
            
            // Handle input elements
            const inputs = element.querySelectorAll('input, textarea');
            inputs.forEach((input) => {
              const inputElement = input as HTMLInputElement | HTMLTextAreaElement;
              inputElement.style.color = '#000000';
              inputElement.style.backgroundColor = '#ffffff';
              inputElement.style.border = '1px solid #d9d9d9';
              inputElement.style.borderRadius = '4px';
              inputElement.style.padding = '4px 8px';
              inputElement.style.fontSize = '14px';
              inputElement.style.fontFamily = 'inherit';
            });
            
            // Handle context pad elements
            const contextPadEntries = element.querySelectorAll('.djs-context-pad .entry');
            contextPadEntries.forEach((entry) => {
              const svgElements = entry.querySelectorAll('svg, svg path, svg circle, svg rect, svg polygon, svg line, svg g');
              svgElements.forEach((svg) => {
                const svgElement = svg as SVGElement;
                svgElement.style.fill = '#000000';
                svgElement.style.color = '#000000';
                svgElement.style.stroke = '#000000';
              });
            });
            
          }
        });
      });
    });
    
    // Start observing
    if (canvasRef.current) {
      observer.observe(canvasRef.current, {
        childList: true,
        subtree: true
      });
    }
    
    // Store observer for cleanup
    (window as any).bpmnInputObserver = observer;
    
    // Additional aggressive approach - periodic check for inputs and context pad elements
    const intervalId = setInterval(() => {
      // Check input elements
      const allInputs = document.querySelectorAll('input, textarea');
      allInputs.forEach((input) => {
        const inputElement = input as HTMLInputElement | HTMLTextAreaElement;
        if (inputElement.style.color !== '#000000') {
          inputElement.style.color = '#000000';
          inputElement.style.backgroundColor = '#ffffff';
        }
      });
      
      // Check context pad elements
      const contextPadEntries = document.querySelectorAll('.djs-context-pad .entry');
      contextPadEntries.forEach((entry) => {
        const svgElements = entry.querySelectorAll('svg, svg path, svg circle, svg rect, svg polygon, svg line, svg g');
        svgElements.forEach((svg) => {
          const svgElement = svg as SVGElement;
          if (svgElement.style.fill !== '#000000') {
            svgElement.style.fill = '#000000';
            svgElement.style.color = '#000000';
            svgElement.style.stroke = '#000000';
          }
        });
      });
      
    }, 100); // Check every 100ms
    
    // Store interval for cleanup
    (window as any).bpmnInputInterval = intervalId;
  }, []);

  // Visual feedback functions
  const highlightPool = useCallback((modeler: any, pool: any) => {
    const canvas = modeler.get('canvas') as any;
    const gfx = canvas.getGraphics(pool);
    
    if (gfx) {
      gfx.style.stroke = '#1890ff';
      gfx.style.strokeWidth = '3px';
      gfx.style.strokeDasharray = '5,5';
      gfx.style.transition = 'all 0.3s ease';
    }
  }, []);

  const removePoolHighlight = useCallback((modeler: any, pool: any) => {
    const canvas = modeler.get('canvas') as any;
    const gfx = canvas.getGraphics(pool);
    
    if (gfx) {
      gfx.style.stroke = '';
      gfx.style.strokeWidth = '';
      gfx.style.strokeDasharray = '';
      gfx.style.transition = '';
    }
  }, []);

  const showDropIndicator = useCallback((modeler: any, pool: any, x: number, y: number) => {
    const canvas = modeler.get('canvas') as any;
    const gfx = canvas.getGraphics(pool);
    
    if (!gfx) return;
    
    const bbox = gfx.getBBox();
    const existingLanes = getLanesInPool(modeler, pool);
    const laneHeight = 100;
    const indicatorY = bbox.y + 50 + (existingLanes.length * laneHeight);
    
    // Create or update drop indicator
    let indicator = document.getElementById('lane-drop-indicator');
    if (!indicator) {
      indicator = document.createElement('div');
      indicator.id = 'lane-drop-indicator';
      indicator.style.position = 'absolute';
      indicator.style.pointerEvents = 'none';
      indicator.style.zIndex = '1000';
      indicator.style.border = '2px dashed #1890ff';
      indicator.style.backgroundColor = 'rgba(24, 144, 255, 0.1)';
      indicator.style.borderRadius = '4px';
      indicator.style.transition = 'all 0.3s ease';
      document.body.appendChild(indicator);
    }
    
    // Position the indicator
    const canvasRect = canvasRef.current?.getBoundingClientRect();
    if (canvasRect) {
      const viewbox = canvas.viewbox();
      const scaleX = canvasRect.width / viewbox.width;
      const scaleY = canvasRect.height / viewbox.height;
      
      indicator.style.left = `${canvasRect.left + (bbox.x - viewbox.x) * scaleX}px`;
      indicator.style.top = `${canvasRect.top + (indicatorY - viewbox.y) * scaleY}px`;
      indicator.style.width = `${bbox.width * scaleX}px`;
      indicator.style.height = `${laneHeight * scaleY}px`;
      indicator.style.display = 'block';
    }
  }, []);

  const hideDropIndicator = useCallback(() => {
    const indicator = document.getElementById('lane-drop-indicator');
    if (indicator) {
      indicator.style.display = 'none';
    }
  }, []);

  const createLaneInPoolWithAnimation = useCallback((modeler: any, pool: any) => {
    // Check if modeler is fully initialized and has the required services
    if (!modeler || !isModelerReady || !modeler.get || typeof modeler.get !== 'function') {
      console.warn('Modeler not fully initialized yet');
      return;
    }
    
    const elementFactory = modeler.get('elementFactory') as any;
    const modeling = modeler.get('modeling') as any;
    const canvas = modeler.get('canvas') as any;
    
    if (!modeling || !elementFactory || !canvas) {
      console.warn('Modeler services not ready yet');
      return;
    }
    
    // Additional check to ensure modeling service has the createShape method
    if (typeof modeling.createShape !== 'function') {
      console.warn('Modeling service createShape method not available');
      return;
    }
    
    try {
      // Get existing lanes in the pool
      const existingLanes = getLanesInPool(modeler, pool);
      
      // Calculate position for new lane
      const laneHeight = 100;
      const laneY = calculateLanePosition(modeler, pool, existingLanes.length);
      
      // Create the lane element
      const laneElement = elementFactory.createShape({
        type: 'bpmn:Lane',
        businessObject: {
          $type: 'bpmn:Lane',
          name: `Lane ${existingLanes.length + 1}`
        }
      });
      
      // Create lane with initial animation state
      const laneShape = modeling.createShape(laneElement, {
        x: pool.x || 0,
        y: laneY,
        width: pool.width || 300,
        height: laneHeight
      }, {
        parent: pool
      });
      
      // Animate the lane creation
      animateLaneCreation(modeler, laneShape, pool);
      
      console.log('Created animated lane in pool:', pool.id);
      
    } catch (error) {
      console.error('Error creating animated lane in pool:', error);
    }
  }, [isModelerReady]);

  const animateLaneCreation = useCallback((modeler: any, laneShape: any, pool: any) => {
    const canvas = modeler.get('canvas') as any;
    const gfx = canvas.getGraphics(laneShape);
    
    if (!gfx) return;
    
    // Initial state - invisible and compressed
    gfx.style.opacity = '0';
    gfx.style.transform = 'scaleY(0)';
    gfx.style.transformOrigin = 'top';
    gfx.style.transition = 'all 0.5s cubic-bezier(0.4, 0, 0.2, 1)';
    
    // Trigger animation after a short delay
    setTimeout(() => {
      gfx.style.opacity = '1';
      gfx.style.transform = 'scaleY(1)';
    }, 50);
    
    // Animate pool expansion
    animatePoolExpansion(modeler, pool);
  }, []);

  const animatePoolExpansion = useCallback((modeler: any, pool: any) => {
    const canvas = modeler.get('canvas') as any;
    const modeling = modeler.get('modeling') as any;
    const gfx = canvas.getGraphics(pool);
    
    if (!gfx) return;
    
    const bbox = gfx.getBBox();
    const newHeight = bbox.height + 100; // Add height for new lane
    
    // Animate pool height expansion
    gfx.style.transition = 'all 0.5s cubic-bezier(0.4, 0, 0.2, 1)';
    
    // Update pool dimensions
    setTimeout(() => {
      modeling.resizeShape(pool, {
        width: bbox.width,
        height: newHeight
      });
    }, 100);
  }, []);

  // Helper function to find pool at a given position
  const findPoolAtPosition = useCallback((modeler: any, x: number, y: number) => {
    const elementRegistry = modeler.get('elementRegistry') as any;
    const canvas = modeler.get('canvas') as any;
    
    // Get all elements
    const elements = elementRegistry.getAll();
    
    // Find pools (participants) that contain the drop position
    for (const element of elements) {
      if (element.type === 'bpmn:Participant') {
        const gfx = canvas.getGraphics(element);
        if (gfx) {
          const bbox = gfx.getBBox();
          if (bbox && x >= bbox.x && x <= bbox.x + bbox.width && 
              y >= bbox.y && y <= bbox.y + bbox.height) {
            return element;
          }
        }
      }
    }
    return null;
  }, []);

  // Helper function to create a lane within a pool
  const createLaneInPool = useCallback((modeler: any, pool: any) => {
    // Check if modeler is fully initialized and has the required services
    if (!modeler || !isModelerReady || !modeler.get || typeof modeler.get !== 'function') {
      console.warn('Modeler not fully initialized yet');
      return;
    }
    
    const elementFactory = modeler.get('elementFactory') as any;
    const modeling = modeler.get('modeling') as any;
    const canvas = modeler.get('canvas') as any;
    
    if (!modeling || !elementFactory || !canvas) {
      console.warn('Modeler services not ready yet');
      return;
    }
    
    // Additional check to ensure modeling service has the createShape method
    if (typeof modeling.createShape !== 'function') {
      console.warn('Modeling service createShape method not available');
      return;
    }
    
    try {
      // Get existing lanes in the pool
      const existingLanes = getLanesInPool(modeler, pool);
      
      // Calculate position for new lane (below existing lanes)
      const laneHeight = 100; // Standard lane height
      const laneY = calculateLanePosition(modeler, pool, existingLanes.length);
      
      // Create the lane element
      const laneElement = elementFactory.createShape({
        type: 'bpmn:Lane',
        businessObject: {
          $type: 'bpmn:Lane',
          name: `Lane ${existingLanes.length + 1}`
        }
      });
      
      // Set the lane as a child of the pool
      const laneShape = modeling.createShape(laneElement, {
        x: pool.x || 0,
        y: laneY,
        width: pool.width || 300,
        height: laneHeight
      }, {
        parent: pool
      });
      
      console.log('Created lane in pool:', pool.id, 'at position:', laneY);
      
    } catch (error) {
      console.error('Error creating lane in pool:', error);
    }
  }, [isModelerReady]);

  // Helper function to get existing lanes in a pool
  const getLanesInPool = useCallback((modeler: any, pool: any) => {
    const elementRegistry = modeler.get('elementRegistry') as any;
    const elements = elementRegistry.getAll();
    
    return elements.filter((element: any) => 
      element.type === 'bpmn:Lane' && 
      element.parent === pool
    );
  }, []);

  // Helper function to calculate lane position
  const calculateLanePosition = useCallback((modeler: any, pool: any, laneIndex: number) => {
    const canvas = modeler.get('canvas') as any;
    const gfx = canvas.getGraphics(pool);
    
    if (!gfx) return pool.y || 0;
    
    const bbox = gfx.getBBox();
    const laneHeight = 100;
    const poolTop = bbox.y;
    
    // Start lanes below the pool header (first 50px)
    return poolTop + 50 + (laneIndex * laneHeight);
  }, []);

  const adjustPalette = useCallback(() => {
    try {
      const canvas = canvasRef.current;
      if (!canvas) return;

      // Find and hide the original bpmn-js palette
      const djsPalette = canvas.children[0]?.children[1]?.children[4] as HTMLElement;
      if (djsPalette) {
        djsPalette.style.display = 'none';
      }

      // Also try to find palette in other possible locations
      const paletteSelectors = [
        '.djs-palette',
        '.bjs-palette', 
        '[data-palette]',
        '.djs-element-templates'
      ];

      paletteSelectors.forEach(selector => {
        const paletteElement = canvas.querySelector(selector) as HTMLElement;
        if (paletteElement) {
          paletteElement.style.display = 'none';
        }
      });

    } catch (e) {
      console.log('Error hiding palette:', e);
    }
  }, []);

  const fitViewport = useCallback(() => {
    if (!modeler) return;
    
    const canvas = modeler.get('canvas') as any;
    canvas.zoom('fit-viewport');
    
    const bbox = (document.querySelector('.flow-containers .viewport') as SVGGraphicsElement)?.getBBox();
    if (!bbox) return;

    const currentViewbox = canvas.viewbox();
    const elementMid = {
      x: bbox.x + bbox.width / 2 - 65,
      y: bbox.y + bbox.height / 2
    };

    canvas.viewbox({
      x: elementMid.x - currentViewbox.width / 2,
      y: elementMid.y - currentViewbox.height / 2,
      width: currentViewbox.width,
      height: currentViewbox.height
    });

    const newZoom = bbox.width / currentViewbox.width * 1.8;
    canvas.zoom(newZoom);
  }, [modeler]);

  // Subscribe to selection changes
  useEffect(() => {
    if (!modeler) return;
    const eventBus: any = (modeler as any).get('eventBus');
    const onSelectionChanged = (e: any) => {
      const selection = e.newSelection || [];
      setSelectedElement(selection.length ? selection[0] : null);
      if (selection && selection.length > 0) {
        setShowProperties(true);
      }
    };
    eventBus.on('selection.changed', onSelectionChanged);
    return () => {
      eventBus.off('selection.changed', onSelectionChanged);
    };
  }, [modeler]);

  const getBusinessObject = (el: any): any => {
    if (!el) return null;
    return el.businessObject || null;
  };

  const getAttr = (bo: any, key: string): any => {
    if (!bo) return undefined;
    if (bo.get && typeof bo.get === 'function') return bo.get(key);
    return (bo.$attrs && bo.$attrs[key]) || bo[key];
  };

  const renderBool = (val: unknown) => (val === true ? 'True' : 'False');

  const renderDefaultPanelRow = (label: string, value?: string | boolean) => (
    <div>
      <div style={{ fontSize: '12px', color: '#8c8c8c', marginBottom: '4px' }}>{label}</div>
      <div style={{ fontSize: '14px', color: value ? '#262626' : '#8c8c8c' }}>{
        typeof value === 'boolean' ? renderBool(value) : (value || '<not set>')
      }</div>
    </div>
  );

  const createNewDiagram = useCallback(async (data: string) => {
    if (!modeler) return;

    // Handle CDATA sections
    const processedData = data.replace(/<!\[CDATA\[(.+?)]]>/g, (match, str) => {
      return str.replace(/</g, '&lt;');
    });

    try {
      await modeler.importXML(processedData);
      adjustPalette();
      fitViewport();
    } catch (err: unknown) {
      const error = err as Error;
      console.error(error.message);
      message.error('Failed to load diagram');
    }
  }, [modeler, adjustPalette, fitViewport]);

  const newDiagram = useCallback(() => {
    if (modeler) {
      createNewDiagram(getInitStr());
    }
  }, [modeler, createNewDiagram]);

  const zoomViewport = useCallback((zoomIn: boolean = true) => {
    if (!modeler) return;
    
    const canvas = modeler.get('canvas') as any;
    const currentZoom = canvas.zoom();
    const newZoom = currentZoom + (zoomIn ? 0.1 : -0.1);
    canvas.zoom(newZoom);
  }, [modeler]);

  const undo = () => {
    if (modeler) {
      (modeler.get('commandStack') as any).undo();
    }
  };

  const redo = () => {
    if (modeler) {
      (modeler.get('commandStack') as any).redo();
    }
  };

  const getProcessElement = () => {
    if (!modeler) return null;
    
    const rootElements = (modeler.getDefinitions() as any).rootElements;
    for (let i = 0; i < rootElements.length; i++) {
      if (rootElements[i].$type === 'bpmn:Process') {
        return rootElements[i];
      }
    }
    return null;
  };

  const getProcess = (): ProcessData => {
    const element = getProcessElement();
    if (!element) {
      return { id: '', name: '', category: '' };
    }
    
    return {
      id: (element as any).id,
      name: (element as any).name,
      category: (element as any).$attrs?.['flowable:processCategory'] || ''
    };
  };

  const saveXML = async (download: boolean = false): Promise<string> => {
    console.log('saveXML called, modeler exists:', !!modeler);
    if (!modeler) {
      console.error('Modeler is not available for XML save');
      return '';
    }
    
    try {
      console.log('Calling modeler.saveXML...');
      const { xml } = await modeler.saveXML({ format: true });
      console.log('XML saved successfully, length:', xml.length);
      if (download) {
        const processElement = getProcessElement();
        const filename = processElement?.name ? `${processElement.name}.bpmn20.xml` : 'diagram.bpmn20.xml';
        downloadFile(filename, xml, 'application/xml');
      }
      return xml;
    } catch (err) {
      console.error('Error saving XML:', err);
      message.error('Failed to save XML');
      return '';
    }
  };

  const saveImg = async (download: boolean = false): Promise<string> => {
    console.log('saveImg called, modeler exists:', !!modeler);
    if (!modeler) {
      console.error('Modeler is not available for SVG save');
      return '';
    }
    
    try {
      console.log('Calling modeler.saveSVG...');
      const { svg } = await modeler.saveSVG({ format: true });
      console.log('SVG saved successfully, length:', svg.length);
      if (download) {
        const processElement = getProcessElement();
        const filename = processElement?.name || 'diagram';
        downloadFile(filename, svg, 'image/svg+xml');
      }
      return svg;
    } catch (err) {
      console.error('Error saving SVG:', err);
      message.error('Failed to save SVG');
      return '';
    }
  };

  const handleSave = async () => {
    console.log('BpmnModeler handleSave called');
    console.log('Modeler exists:', !!modeler);
    
    if (!modeler) {
      console.error('Modeler is not initialized');
      return;
    }
    
    try {
      console.log('Getting process data...');
      const process = getProcess();
      console.log('Process data:', process);
      
      console.log('Saving XML...');
      const xml = await saveXML();
      console.log('XML length:', xml.length);
      console.log('XML preview:', xml.substring(0, 200));
      
      console.log('Saving SVG...');
      const svg = await saveImg();
      console.log('SVG length:', svg.length);
      
      const result: SaveResult = { process, xml, svg };
      console.log('Save result:', result);
      
      if (onSave) {
        console.log('Calling onSave callback');
        onSave(result);
      } else {
        console.warn('onSave callback is not provided');
      }
      
      // Post message for iframe communication
      if (window.parent !== window) {
        window.parent.postMessage(result, '*');
      }
    } catch (err) {
      console.error('Error saving:', err);
      message.error('Failed to save model');
    }
  };

  // Expose methods through ref
  React.useImperativeHandle(ref, () => ({
    handleSave,
    zoomViewport,
    fitViewport,
    undo,
    redo,
    saveXML
  }));

  const handleUpload = (file: File) => {
    const reader = new FileReader();
    reader.readAsText(file, 'utf-8');
    reader.onload = () => {
      if (reader.result) {
        createNewDiagram(reader.result as string);
      }
    };
    return false; // Prevent default upload behavior
  };

  const downloadFile = (filename: string, data: string, type: string) => {
    const url = window.URL.createObjectURL(new Blob([data], { type }));
    const a = document.createElement('a');
    a.href = url;
    a.download = filename;
    a.click();
    window.URL.revokeObjectURL(url);
  };

  if (isView) {
    return (
      <div className="flow-containers view-mode">
        <div ref={canvasRef} className="canvas" />
      </div>
    );
  }

  return (
    <div className="flow-containers bpmn-modeler" style={{ height: '100%', width: "100%", display: 'flex', overflow: 'hidden', minHeight: 0 }}>
      {/* Central Canvas with integrated bpmn-js palette */}
      <div style={{ 
        flex: 1,
        backgroundColor: '#fafafa',
        position: 'relative',
        overflow: 'hidden',
        minHeight: 0
      }}>
        <div ref={canvasRef} className="canvas" style={{ height: '100%', width: '100%' }} />
        {/* Custom Palette Toggle */}
        <CustomPalette
          onElementClick={handleCustomElementClick}
          onElementDragStart={handleElementDragStart}
          isVisible={showCustomPalette}
          onToggle={() => setShowCustomPalette(!showCustomPalette)}
        />
      </div>

      {/* Right Icon Bar */}
      <div style={{
        width: '60px',
        backgroundColor: '#ffffff',
        borderLeft: '1px solid #e8e8e8',
        display: 'flex',
        flexDirection: 'column',
        alignItems: 'center',
        padding: '16px 8px',
        gap: '8px'
      }}>
        <Tooltip title="Properties" placement="left">
          <Button
            type="text"
            icon={<PropertySafetyOutlined />}
            onClick={() => setShowProperties(prev => !prev)}
            style={{
              color: '#595959',
              width: '40px',
              height: '40px',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center'
            }}
          />
        </Tooltip>
        
        <Tooltip title="Comments" placement="left">
          <Button
            type="text"
            icon={<CommentOutlined />}
            style={{
              color: '#595959',
              width: '40px',
              height: '40px',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center'
            }}
          />
        </Tooltip>
        
        <Tooltip title="History" placement="left">
          <Button
            type="text"
            icon={<HistoryOutlined />}
            style={{
              color: '#595959',
              width: '40px',
              height: '40px',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center'
            }}
          />
        </Tooltip>
        
        <div style={{ 
          width: '24px', 
          height: '1px', 
          backgroundColor: '#e8e8e8',
          margin: '8px 0'
        }} />
        
        <Tooltip title="Settings" placement="left">
          <Button
            type="text"
            icon={<SettingOutlined />}
            style={{
              color: '#595959',
              width: '40px',
              height: '40px',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center'
            }}
          />
        </Tooltip>

        {/* Bottom chevron to show/hide details */}
        <div style={{ marginTop: 'auto', paddingTop: '16px' }}>
          <Tooltip title={showProperties ? "Hide Details" : "Show Details"} placement="left">
            <Button
              type="text"
              icon={<LeftOutlined style={{ transform: showProperties ? 'rotate(0deg)' : 'rotate(180deg)', transition: 'transform 0.2s' }} />}
              onClick={() => setShowProperties(prev => !prev)}
              style={{
                color: '#595959',
                width: '40px',
                height: '40px',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center'
              }}
            />
          </Tooltip>
        </div>
      </div>

      {/* Right Sidebar */}
      {showProperties && (
        <div style={{
          width: '400px',
          backgroundColor: '#ffffff',
          borderLeft: '1px solid #e8e8e8',
          display: 'flex',
          flexDirection: 'column',
          height: '100%'
        }}>
          {/* Properties Section - Scrollable */}
          <div style={{
            flex: showModelHierarchy ? '1' : '1',
            overflowY: 'auto',
            padding: '16px'
          }}>
            <Panel
              modeler={modeler as unknown as BpmnModelerInstance}
              users={users}
              groups={groups}
              categorys={categorys}
            />
          </div>

          {/* Model Hierarchy Section - Collapsible */}
          <div style={{
            borderTop: '1px solid #e8e8e8',
            backgroundColor: '#fafafa'
          }}>
            <div 
              style={{
                padding: '12px 16px',
                display: 'flex',
                justifyContent: 'space-between',
                alignItems: 'center',
                cursor: 'pointer',
                backgroundColor: showModelHierarchy ? '#f0f0f0' : '#fafafa'
              }}
              onClick={() => setShowModelHierarchy(!showModelHierarchy)}
            >
              <span style={{ fontWeight: '500', color: '#262626' }}>Model hierarchy</span>
              <Button 
                type="text" 
                icon={<DownOutlined style={{ transform: showModelHierarchy ? 'rotate(0deg)' : 'rotate(-90deg)', transition: 'transform 0.2s' }} />}
                style={{ padding: '4px', color: '#595959' }}
              />
            </div>
            
            {showModelHierarchy && (
              <div style={{ padding: '8px 16px 16px 16px' }}>
                <div style={{
                  display: 'flex',
                  alignItems: 'center',
                  gap: '8px',
                  padding: '8px',
                  backgroundColor: '#ffffff',
                  borderRadius: '4px',
                  border: '1px solid #e8e8e8'
                }}>
                  <div style={{
                    width: '16px',
                    height: '16px',
                    backgroundColor: '#1890ff',
                    borderRadius: '50%',
                    display: 'flex',
                    alignItems: 'center',
                    justifyContent: 'center',
                    color: 'white',
                    fontSize: '10px',
                    fontWeight: 'bold'
                  }}>
                    ⚡
                  </div>
                  <span style={{ color: '#262626', fontSize: '14px' }}>{modelKey}</span>
                </div>
              </div>
            )}
          </div>
        </div>
      )}
    </div>
  );
});

export default BpmnModeler;
