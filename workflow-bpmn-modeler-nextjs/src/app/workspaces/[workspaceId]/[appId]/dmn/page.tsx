'use client';

import React, { useEffect, useState, use } from 'react';
import { useSearchParams } from 'next/navigation';
import { message, Spin } from 'antd';
import DmnEditor from '@/components/DmnEditor';
import { useModelSource, useGetModel, useGetModelSource } from '@/hooks';

export default function DmnEditorPage({ params }: { params: Promise<{ workspaceId: string; appId: string }> }) {
  // Unwrap the params Promise using React.use()
  const resolvedParams = use(params);
  const searchParams = useSearchParams();
  const modelId = searchParams.get('modelId') || 'dmn-model-1';
  const modelName = searchParams.get('modelName') || 'dmn1';

  // State for model data and loading
  const [modelData, setModelData] = useState<any>(null);
  const [modelSource, setModelSource] = useState<string>('');
  const [isLoading, setIsLoading] = useState(true);

  // Use the model source hook for saving
  const { saveModelSource, loading: saveLoading, error: saveError } = useModelSource();
  
  // Use hooks for getting model data and source
  const { getModel, loading: modelLoading, error: modelError } = useGetModel();
  const { getModelSource, loading: sourceLoading, error: sourceError } = useGetModelSource();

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

        // Load model source (XML)
        const sourceResult = await getModelSource(modelId);
        if (sourceResult.success) {
          setModelSource(sourceResult.data || '');
        } else {
          console.warn('Failed to load model source:', sourceResult.error);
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

  const handleSave = async (data: any) => {
    console.log('Saving DMN decision table:', data);
    
    try {
      // The DmnEditor will handle the XML generation and call saveModelSource internally
      // This callback is for any additional local save logic if needed
      message.success('DMN decision table saved successfully');
    } catch (error) {
      console.error('Save error:', error);
      message.error('Failed to save DMN decision table');
    }
  };

  const handleExport = (data: any) => {
    console.log('Exporting DMN decision table:', data);
    // Implement export logic here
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
    <div style={{ height: '100vh', overflow: 'hidden' }}>
      <DmnEditor
        modelName={modelData?.name || modelName}
        modelId={modelId}
        modelData={modelData}
        modelSource={modelSource}
        onSave={handleSave}
        onExport={handleExport}
        saveModelSource={saveModelSource}
        saveLoading={saveLoading}
        saveError={saveError}
        workspaceId={resolvedParams.workspaceId}
        appId={resolvedParams.appId}
      />
    </div>
  );
}
