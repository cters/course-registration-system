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
import { BpmnModelerProps, SaveResult, ProcessData, BpmnModelerInstance } from '../types';
import Panel from './Panel';
import BpmData from '../lib/BpmData';
import getInitStr from '../lib/flowable/init';
import flowableModdle from '../lib/flowable/flowable.json';
import customTranslate from '../lib/common/customTranslate';
import { CustomPaletteModuleDefinition } from '../lib/custom/CustomPaletteProvider';
import 'bpmn-js/dist/assets/diagram-js.css';
import 'bpmn-js/dist/assets/bpmn-font/css/bpmn.css';
import 'bpmn-js/dist/assets/bpmn-font/css/bpmn-codes.css';
import 'bpmn-js/dist/assets/bpmn-font/css/bpmn-embedded.css';
import '../styles/bpmn-modeler.scss';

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
  const [showProperties, setShowProperties] = useState<boolean>(false);
  const [selectedElement, setSelectedElement] = useState<any>(null);
  const [showModelHierarchy, setShowModelHierarchy] = useState<boolean>(true);
  const [modelKey, setModelKey] = useState<string>('bpmn2');
  const [modelName, setModelName] = useState<string>('bpmn2');
  const [documentation, setDocumentation] = useState<string>('');
  const [isEditingName, setIsEditingName] = useState<boolean>(false);
  const [isEditingDoc, setIsEditingDoc] = useState<boolean>(false);
  const creationDate = '10/9/2025 2:42:42 PM';
  const modificationDate = '10/9/2025 2:43:09 PM';
  // const [xml] = useState(initialXml);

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

      setModeler(modelerInstance as BpmnModelerInstance);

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
        }).catch(() => {});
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
        }).catch(() => {});
      }
    }

    return () => {
      if (modeler) {
        modeler.destroy();
      }
    };
  }, [initialXml, modeler]);

  const adjustPalette = useCallback(() => {
    try {
      const canvas = canvasRef.current;
      if (!canvas) return;

      const djsPalette = canvas.children[0]?.children[1]?.children[4] as HTMLElement;
      if (!djsPalette) return;

      const djsPalStyle = {
        width: '140px',
        padding: '8px',
        background: 'white',
        left: '20px',
        borderRadius: '8px',
        boxShadow: '0 2px 8px rgba(0,0,0,0.15)',
        border: '1px solid #e9ecef',
        opacity: '1',
        zIndex: '1000'
      };

      Object.assign(djsPalette.style, djsPalStyle);

      const palette = djsPalette.children[0] as HTMLElement;
      if (!palette) return;

      const allGroups = palette.children;
      if (allGroups[0]) {
        (allGroups[0] as HTMLElement).style.display = 'none';
      }

      // Modify control styles
      for (const gKey in allGroups) {
        const group = allGroups[gKey] as HTMLElement;
        for (const cKey in group.children) {
          const control = group.children[cKey] as HTMLElement;
          const controlStyle = {
            display: 'flex',
            justifyContent: 'flex-start',
            alignItems: 'center',
            width: '100%',
            padding: '8px',
            minHeight: '32px',
            cursor: 'pointer'
          };

          if (
            control.className &&
            control.dataset &&
            control.className.indexOf('entry') !== -1
          ) {
            const controlProps = new BpmData().getControl(control.dataset.action as string);
            control.innerHTML = `<div style='font-size: 16px;font-weight:600;margin-left:15px;color:#333;text-shadow:0 1px 2px rgba(0,0,0,0.1);'>${controlProps['title']}</div>`;
            Object.assign(control.style, {
              ...controlStyle,
              backgroundColor: '#f8f9fa',
              border: '1px solid #e9ecef',
              borderRadius: '4px',
              marginBottom: '2px',
              boxShadow: '0 1px 3px rgba(0,0,0,0.1)',
              opacity: '1',
              transition: 'all 0.2s ease'
            });
          }
        }
      }
    } catch (e) {
      console.log('Error adjusting palette:', e);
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
    redo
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
    <div className="flow-containers" style={{ height: '100%', width: "100%", display: 'flex', overflow: 'hidden', minHeight: 0 }}>
      {/* Central Canvas with integrated bpmn-js palette */}
      <div style={{ 
        flex: 1,
        backgroundColor: '#fafafa',
        position: 'relative',
        overflow: 'hidden',
        minHeight: 0
      }}>
        <div ref={canvasRef} className="canvas" style={{ height: '100%', width: '100%' }} />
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
              modeler={modeler as BpmnModelerInstance}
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
