'use client';

import React, { useState, useEffect } from 'react';
import { Layout, Button, Space, Typography } from 'antd';
import { DownloadOutlined, SaveOutlined } from '@ant-design/icons';
import WorkflowBpmnModeler from '../components/WorkflowBpmnModeler';
import { SaveResult, User, Group, Category } from '../types';

const { Header, Content } = Layout;
const { Title, Text } = Typography;

export default function HomePage() {
  const [xml, setXml] = useState<string>('');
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
  const [lastSaveResult, setLastSaveResult] = useState<SaveResult | null>(null);

  useEffect(() => {
    // Load sample BPMN XML
    fetch('/Leave.bpmn20.xml')
      .then(response => response.text())
      .then(xmlContent => {
        setXml(xmlContent);
      })
      .catch(error => {
        console.error('Failed to load BPMN XML:', error);
      });
  }, []);

  const handleSave = (data: SaveResult) => {
    console.log('Save result:', data);
    setLastSaveResult(data);
    
    // You can implement your save logic here
    // For example, send to API, save to database, etc.
  };

  const downloadXML = () => {
    if (lastSaveResult?.xml) {
      const blob = new Blob([lastSaveResult.xml], { type: 'application/xml' });
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `${lastSaveResult.process.name || 'diagram'}.bpmn20.xml`;
      a.click();
      window.URL.revokeObjectURL(url);
    }
  };

  const downloadSVG = () => {
    if (lastSaveResult?.svg) {
      const blob = new Blob([lastSaveResult.svg], { type: 'image/svg+xml' });
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `${lastSaveResult.process.name || 'diagram'}.svg`;
      a.click();
      window.URL.revokeObjectURL(url);
    }
  };

  return (
    <Layout style={{ height: '100vh' }}>
      {/* <Header style={{ 
        background: '#fff', 
        padding: '0 24px', 
        borderBottom: '1px solid #f0f0f0',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between'
      }}>
        <Space>
          <Button 
            icon={<DownloadOutlined />} 
            onClick={downloadXML}
            disabled={!lastSaveResult?.xml}
          >
            Download XML
          </Button>
          <Button 
            icon={<DownloadOutlined />} 
            onClick={downloadSVG}
            disabled={!lastSaveResult?.svg}
          >
            Download SVG
          </Button>
          <Button 
            type="primary" 
            icon={<SaveOutlined />}
            disabled={!lastSaveResult}
          >
            Last Saved: {lastSaveResult?.process.name || 'None'}
          </Button>
        </Space>
      </Header> */}
      <Content style={{ padding: 0, height: 'calc(100vh - 64px)' }}>
        <div style={{ height: '100%' }}>
          <WorkflowBpmnModeler
            xml={xml}
            users={users}
            groups={groups}
            categorys={categorys}
            isView={false}
            onSave={handleSave}
          />
        </div>
      </Content>
    </Layout>
  );
}