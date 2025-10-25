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
  UserOutlined,
  RocketOutlined
} from '@ant-design/icons';
import { Button, Tooltip, message } from 'antd';
import BpmnModeler from './BpmnModeler';
import { WorkflowBpmnModelerProps, MessageEventData, SaveResult } from '../types';
import { useDeployment } from '../hooks/useDeployment';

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
  
  // Deployment hook
  const { createDeployment, loading: deploymentLoading, error: deploymentError } = useDeployment();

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
    console.log('🔘 Save button clicked!');
    console.log('BpmnModeler ref exists:', !!bpmnModelerRef.current);
    console.log('handleSave method exists:', !!(bpmnModelerRef.current && bpmnModelerRef.current.handleSave));
    
    if (bpmnModelerRef.current && bpmnModelerRef.current.handleSave) {
      console.log('📞 Calling BpmnModeler.handleSave()...');
      bpmnModelerRef.current.handleSave();
    } else {
      console.warn('❌ BpmnModeler ref not available for save operation');
      console.warn('Ref:', bpmnModelerRef.current);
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

  const handlePublish = async () => {
    console.log('🚀 Publish model button clicked!');
    console.log('Workspace ID:', workspaceId);
    console.log('App ID:', appId);
    console.log('Model ID:', modelId);
    console.log('Model Name:', modelName);
    
    try {
      // Get the current BPMN XML from the modeler
      if (!bpmnModelerRef.current) {
        message.error('BPMN modeler not available');
        return;
      }

      const currentXml = await bpmnModelerRef.current.saveXML();
      
      if (!currentXml) {
        message.error('No BPMN content to deploy');
        return;
      }

      // Create a BPMN file from the XML
      const bpmnBlob = new Blob([currentXml], { type: 'application/xml' });
      const bpmnFile = new File([bpmnBlob], `${modelName || 'process'}.bpmn20.xml`, {
        type: 'application/xml'
      });

      // Create deployment request
      const deploymentData = {
        file: bpmnFile,
        deploymentName: `${modelName || 'process'}-deployment`,
        deploymentKey: `${modelId || 'process'}-${Date.now()}`,
        tenantId: workspaceId
      };

      console.log('📤 Deploying BPMN model...', deploymentData);
      
      const result = await createDeployment(deploymentData);
      
      if (result) {
        message.success(`Model "${modelName}" deployed successfully!`);
        console.log('✅ Deployment successful:', result);
      } else {
        message.error('Failed to deploy model');
        console.error('❌ Deployment failed');
      }
      
    } catch (error) {
      console.error('❌ Error during deployment:', error);
      message.error(`Deployment failed: ${error instanceof Error ? error.message : 'Unknown error'}`);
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
        
        <Tooltip title={deploymentLoading ? "Deploying..." : "Publish Model"}>
          <Button 
            type="text" 
            icon={<RocketOutlined />} 
            onClick={handlePublish}
            loading={deploymentLoading}
            disabled={deploymentLoading}
            style={{ 
              color: deploymentLoading ? '#8c8c8c' : '#52c41a',
              opacity: deploymentLoading ? 0.6 : 1
            }}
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
