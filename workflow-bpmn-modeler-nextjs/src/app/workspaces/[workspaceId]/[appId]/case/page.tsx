'use client';

import React, { use } from 'react';
import { useSearchParams } from 'next/navigation';
import { Card, Typography, Button } from 'antd';
import { FileTextOutlined } from '@ant-design/icons';

const { Title, Paragraph } = Typography;

export default function CaseEditorPage({ params }: { params: Promise<{ workspaceId: string; appId: string }> }) {
  // Unwrap the params Promise using React.use()
  const resolvedParams = use(params);
  const searchParams = useSearchParams();
  const modelId = searchParams.get('modelId') || 'case-model-1';
  const modelName = searchParams.get('modelName') || 'case1';
  return (
    <div style={{ 
      height: '100vh', 
      backgroundColor: '#f5f5f5',
      display: 'flex',
      alignItems: 'center',
      justifyContent: 'center'
    }}>
      <Card style={{ textAlign: 'center', maxWidth: '500px' }}>
        <div style={{ fontSize: '64px', color: '#52c41a', marginBottom: '24px' }}>
          <FileTextOutlined />
        </div>
        <Title level={2}>Case Editor (CMMN)</Title>
        <Paragraph>
          Model: {modelName} (ID: {modelId})
        </Paragraph>
        <Paragraph>
          Case Management Model and Notation (CMMN) editor for creating and editing case models will be implemented here.
        </Paragraph>
        <Paragraph>
          This editor will provide a visual interface for designing case management processes,
          including case plans, milestones, and case tasks.
        </Paragraph>
        <Button type="primary" size="large">
          Coming Soon
        </Button>
      </Card>
    </div>
  );
}
