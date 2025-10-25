'use client';

import React, { useState, useEffect, use } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import { 
  UserOutlined
} from '@ant-design/icons';
import { message, Spin } from 'antd';
import WorkflowBpmnModeler from '@/components/WorkflowBpmnModeler';
import { SaveResult, User, Group, Category } from '@/types';
import { useGetModel, useGetModelSource, useModelSource } from '@/hooks';

export default function BpmnEditorPage({ params }: { params: Promise<{ workspaceId: string; appId: string }> }) {
  // Unwrap the params Promise using React.use()
  const resolvedParams = use(params);
  const router = useRouter();
  const searchParams = useSearchParams();
  const modelId = searchParams.get('modelId') || 'bpmn-model-1';
  const modelName = searchParams.get('modelName') || 'bpmn1';
  const [zoom, setZoom] = useState(100);
  const [xml, setXml] = useState<string>('');
  const [lastSaveResult, setLastSaveResult] = useState<SaveResult | null>(null);
  
  // State for model data and loading
  const [modelData, setModelData] = useState<any>(null);
  const [isLoading, setIsLoading] = useState(true);

  // Use hooks for getting model data and source
  const { getModel, loading: modelLoading, error: modelError } = useGetModel();
  const { getModelSource, loading: sourceLoading, error: sourceError } = useGetModelSource();
  const { saveModelSource, loading: saveLoading, error: saveError } = useModelSource();

  // Mock data for BPMN modeler
  const [users] = useState<User[]>([
    { name: 'John Doe', id: 'john' },
    { name: 'Jane Smith', id: 'jane' },
    { name: 'Bob Johnson', id: 'bob' }
  ]);
  const [groups] = useState<Group[]>([
    { name: 'Web Team', id: 'web' },
    { name: 'Java Team', id: 'java' },
    { name: 'Python Team', id: 'python' }
  ]);
  const [categorys] = useState<Category[]>([
    { name: 'OA', id: 'oa' },
    { name: 'Finance', id: 'finance' }
  ]);

  // Load model data and source when component mounts
  useEffect(() => {
    const loadModelData = async () => {
      setIsLoading(true);
      
      try {
        // Load model metadata
        const modelResult = await getModel(modelId);
        if (modelResult.success) {
          setModelData(modelResult.data);
        } else {
          console.warn('Failed to load model data:', modelResult.error);
        }

        // Load model source (BPMN XML)
        const sourceResult = await getModelSource(modelId);
        if (sourceResult.success && sourceResult.data) {
          setXml(sourceResult.data);
        } else {
          console.warn('Failed to load model source, using fallback:', sourceResult.error);
          // Fallback to sample BPMN XML if model source not found
          fetch('/Leave.bpmn20.xml')
            .then(response => response.text())
            .then(xmlContent => {
              setXml(xmlContent);
            })
            .catch(error => {
              console.error('Failed to load fallback BPMN XML:', error);
            });
        }
      } catch (error) {
        console.error('Error loading model data:', error);
        message.error('Failed to load model data');
      } finally {
        setIsLoading(false);
      }
    };

    if (modelId) {
      loadModelData();
    }
  }, [modelId, getModel, getModelSource]);

  const handleSave = async (data: SaveResult) => {
    console.log('=== BPMN SAVE DEBUG START ===');
    console.log('Save result received:', data);
    console.log('Model ID:', modelId);
    console.log('Model Data:', modelData);
    console.log('Model Name:', modelName);
    console.log('Save loading state:', saveLoading);
    console.log('Save error state:', saveError);
    setLastSaveResult(data);
    
    try {
      if (modelId && data.xml) {
        console.log('✅ Model ID and XML present, proceeding with save...');
        const filename = `${modelData?.name || modelName}.bpmn20.xml`;
        console.log('📁 Filename:', filename);
        console.log('📄 XML content length:', data.xml.length);
        console.log('🔗 API Base URL:', process.env.NEXT_PUBLIC_API_BASE_URL);
        
        // Show loading message
        message.loading('Saving BPMN model...', 0);
        
        // Save BPMN XML to server using the model source hook
        const result = await saveModelSource(modelId, data.xml, filename);
        console.log('💾 Save API result:', result);
        
        // Hide loading message
        message.destroy();
        
        if (result.success) {
          console.log('✅ Save successful!');
          message.success('BPMN model saved successfully');
        } else {
          console.log('❌ Save failed:', result.error);
          message.error(result.error || 'Failed to save BPMN model');
        }
      } else {
        console.warn('❌ Missing required data:');
        console.warn('Model ID:', modelId);
        console.warn('XML content:', data.xml ? 'Present' : 'Missing');
        console.warn('Data object:', data);
        message.warning('No model ID or XML content to save');
      }
    } catch (error) {
      console.error('💥 Save error caught:', error);
      console.error('Error stack:', error instanceof Error ? error.stack : 'No stack trace');
      message.destroy(); // Hide loading message
      message.error('Failed to save BPMN model');
    }
    console.log('=== BPMN SAVE DEBUG END ===');
  };


  // Show loading state while fetching model data
  if (isLoading) {
    return (
      <div style={{ 
        height: '100vh', 
        display: 'flex', 
        justifyContent: 'center', 
        alignItems: 'center',
        flexDirection: 'column',
        gap: '16px'
      }}>
        <Spin size="large" />
        <div>Loading model data...</div>
      </div>
    );
  }

  return (
    <div style={{ 
      height: '100vh', 
      backgroundColor: '#f5f5f5',
      display: 'flex',
      flexDirection: 'column',
      overflow: 'hidden'
    }}>
      {/* Main Content - BPMN Modeler */}
      <div style={{ flex: 1, minHeight: 0 }}>
        <WorkflowBpmnModeler
          xml={xml}
          users={users}
          groups={groups}
          categorys={categorys}
          isView={false}
          onSave={handleSave}
          workspaceId={resolvedParams.workspaceId}
          appId={resolvedParams.appId}
          modelId={modelId}
          modelName={modelData?.name || modelName}
          modelData={modelData}
        />
      </div>
    </div>
  );
}
