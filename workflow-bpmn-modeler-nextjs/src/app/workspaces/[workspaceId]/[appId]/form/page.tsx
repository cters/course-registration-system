'use client';

import React, { use } from 'react';
import { useSearchParams } from 'next/navigation';
import { Card, Typography, Button } from 'antd';
import { FormOutlined } from '@ant-design/icons';

const { Title, Paragraph } = Typography;

export default function FormEditorPage({ params }: { params: Promise<{ workspaceId: string; appId: string }> }) {
  // Unwrap the params Promise using React.use()
  const resolvedParams = use(params);
  const searchParams = useSearchParams();
  const modelId = searchParams.get('modelId') || 'form-model-1';
  const modelName = searchParams.get('modelName') || 'form1';
  return (
    <div style={{ 
      height: '100vh', 
      backgroundColor: '#f5f5f5',
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'center'
    }}>
      <Card style={{ textAlign: 'center', maxWidth: '500px' }}>
        <div style={{ fontSize: '64px', color: '#fa8c16', marginBottom: '24px' }}>
          <FormOutlined />
        </div>
        <Title level={2}>Form Editor</Title>
        <Paragraph>
          Model: {modelName} (ID: {modelId})
        </Paragraph>
        <Paragraph>
          Form editor for creating and editing Flowable forms will be implemented here.
        </Paragraph>
        <Paragraph>
          This editor will provide a visual interface for designing forms with various input types,
          validation rules, and form layouts.
        </Paragraph>
        <Button type="primary" size="large">
          Coming Soon
        </Button>
      </Card>
    </div>
  );
}
