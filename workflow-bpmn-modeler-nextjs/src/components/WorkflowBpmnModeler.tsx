'use client';

import React, { useState, useEffect, useRef } from 'react';
import { useRouter } from 'next/navigation';
import { 
  SaveOutlined,
  UndoOutlined,
  RedoOutlined,
  ZoomInOutlined,
  ZoomOutOutlined,
  FullscreenOutlined,
  UserOutlined
} from '@ant-design/icons';
import { Button, Tooltip } from 'antd';
import BpmnModeler from './BpmnModeler';
import { WorkflowBpmnModelerProps, MessageEventData, SaveResult } from '../types';

const WorkflowBpmnModeler = React.forwardRef<any, WorkflowBpmnModelerProps>(({
  xml: initialXml = '',
  users: initialUsers = [],
  groups: initialGroups = [],
  categorys: initialCategorys = [],
  isView: initialIsView = false,
  onSave,
  workspaceId = '1',
  appId = 'bpmn2',
  modelId = 'bpmn-model-1',
  modelName = 'bpmn1',
  modelData
}, ref) => {
  const router = useRouter();
  const [xml, setXml] = useState(initialXml);
  const [users, setUsers] = useState(initialUsers);
  const [groups, setGroups] = useState(initialGroups);
  const [categorys, setCategorys] = useState(initialCategorys);
  const [isView, setIsView] = useState(initialIsView);
  const [zoom, setZoom] = useState(100);
  const bpmnModelerRef = useRef<any>(null);

  // Expose methods through ref
  React.useImperativeHandle(ref, () => ({
    zoomViewport: (zoomIn: boolean = true) => {
      if (bpmnModelerRef.current && bpmnModelerRef.current.zoomViewport) {
        bpmnModelerRef.current.zoomViewport(zoomIn);
      }
    },
    fitViewport: () => {
      if (bpmnModelerRef.current && bpmnModelerRef.current.fitViewport) {
        bpmnModelerRef.current.fitViewport();
      }
    },
    undo: () => {
      if (bpmnModelerRef.current && bpmnModelerRef.current.undo) {
        bpmnModelerRef.current.undo();
      }
    },
    redo: () => {
      if (bpmnModelerRef.current && bpmnModelerRef.current.redo) {
        bpmnModelerRef.current.redo();
      }
    }
  }));

  useEffect(() => {
    const handleMessage = (event: MessageEvent<MessageEventData>) => {
      setData(event.data);
    };

    window.addEventListener('message', handleMessage);
    
    return () => {
      window.removeEventListener('message', handleMessage);
    };
  }, []);

  const setData = (eventData: MessageEventData) => {
    if (eventData.xml !== undefined) setXml(eventData.xml);
    if (eventData.users !== undefined) setUsers(eventData.users);
    if (eventData.groups !== undefined) setGroups(eventData.groups);
    if (eventData.categorys !== undefined) setCategorys(eventData.categorys);
    if (eventData.isView !== undefined) setIsView(eventData.isView);
  };

  const handleSave = (data: SaveResult) => {
    if (onSave) {
      onSave(data);
    }
  };

  const handleSaveClick = () => {
    if (bpmnModelerRef.current && bpmnModelerRef.current.handleSave) {
      bpmnModelerRef.current.handleSave();
    } else {
      console.warn('BpmnModeler ref not available for save operation');
    }
  };

  const handleUndo = () => {
    if (bpmnModelerRef.current && bpmnModelerRef.current.undo) {
      bpmnModelerRef.current.undo();
    }
  };

  const handleRedo = () => {
    if (bpmnModelerRef.current && bpmnModelerRef.current.redo) {
      bpmnModelerRef.current.redo();
    }
  };

  const handleZoomIn = () => {
    if (bpmnModelerRef.current && bpmnModelerRef.current.zoomViewport) {
      bpmnModelerRef.current.zoomViewport(true);
      setZoom(prev => Math.min(prev + 10, 200));
    }
  };

  const handleZoomOut = () => {
    if (bpmnModelerRef.current && bpmnModelerRef.current.zoomViewport) {
      bpmnModelerRef.current.zoomViewport(false);
      setZoom(prev => Math.max(prev - 10, 50));
    }
  };

  const handleFitToScreen = () => {
    if (bpmnModelerRef.current && bpmnModelerRef.current.fitViewport) {
      bpmnModelerRef.current.fitViewport();
      setZoom(100);
    }
  };

  return (
    <div className="workflow-bpmn-modeler" style={{ 
      height: '100%', 
      backgroundColor: '#f5f5f5',
      display: 'flex',
      flexDirection: 'column'
    }}>
      {/* Header with Breadcrumbs */}
      <div style={{ 
        backgroundColor: '#ffffff',
        borderBottom: '1px solid #e8e8e8',
        padding: '12px 24px',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between'
      }}>
        {/* Left: Breadcrumbs */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
          <span 
            style={{ fontSize: '14px', color: '#1890ff', cursor: 'pointer' }}
            onClick={() => router.push('/workspaces')}
          >
            Workspaces
          </span>
          <span style={{ fontSize: '14px', color: '#8c8c8c' }}>→</span>
          <span 
            style={{ fontSize: '14px', color: '#1890ff', cursor: 'pointer' }}
            onClick={() => router.push(`/workspaces/${workspaceId}`)}
          >
            My workspace
          </span>
          <span style={{ fontSize: '14px', color: '#8c8c8c' }}>→</span>
          <span 
            style={{ fontSize: '14px', color: '#1890ff', cursor: 'pointer' }}
            onClick={() => router.push(`/workspaces/${workspaceId}/${appId}`)}
          >
            {appId}
          </span>
        </div>

        {/* Right: User Profile */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '12px' }}>
          <span style={{ fontSize: '14px', color: '#8c8c8c' }}>Zoom: {zoom}%</span>
          <div style={{
            width: '32px',
            height: '32px',
            backgroundColor: '#f0f0f0',
            borderRadius: '50%',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            cursor: 'pointer'
          }}>
            <UserOutlined style={{ color: '#8c8c8c' }} />
          </div>
        </div>
      </div>

      {/* Toolbar */}
      <div style={{ 
        backgroundColor: '#ffffff',
        borderBottom: '1px solid #e8e8e8',
        padding: '8px 24px',
        display: 'flex',
        alignItems: 'center',
        gap: '8px'
      }}>
        <Tooltip title="Save">
          <Button 
            type="text" 
            icon={<SaveOutlined />} 
            onClick={handleSaveClick}
            style={{ color: '#595959' }}
          />
        </Tooltip>
        
        <div style={{ width: '1px', height: '20px', backgroundColor: '#e8e8e8', margin: '0 8px' }} />
        
        <Tooltip title="Undo">
          <Button 
            type="text" 
            icon={<UndoOutlined />} 
            onClick={handleUndo}
            style={{ color: '#595959' }}
          />
        </Tooltip>
        <Tooltip title="Redo">
          <Button 
            type="text" 
            icon={<RedoOutlined />} 
            onClick={handleRedo}
            style={{ color: '#595959' }}
          />
        </Tooltip>
        
        <div style={{ width: '1px', height: '20px', backgroundColor: '#e8e8e8', margin: '0 8px' }} />
        
        <Tooltip title="Zoom In">
          <Button 
            type="text" 
            icon={<ZoomInOutlined />} 
            onClick={handleZoomIn}
            style={{ color: '#595959' }}
          />
        </Tooltip>
        <Tooltip title="Zoom Out">
          <Button 
            type="text" 
            icon={<ZoomOutOutlined />} 
            onClick={handleZoomOut}
            style={{ color: '#595959' }}
          />
        </Tooltip>
        <Tooltip title="Fit to Screen">
          <Button 
            type="text" 
            icon={<FullscreenOutlined />} 
            onClick={handleFitToScreen}
            style={{ color: '#595959' }}
          />
        </Tooltip>
      </div>

      {/* Main Content */}
      <div style={{ flex: 1, minHeight: 0, overflow: 'hidden' }}>
        <BpmnModeler
          ref={bpmnModelerRef}
          xml={xml}
          users={users}
          groups={groups}
          categorys={categorys}
          isView={isView}
          onSave={handleSave}
        />
      </div>
    </div>
  );
});

export default WorkflowBpmnModeler;
