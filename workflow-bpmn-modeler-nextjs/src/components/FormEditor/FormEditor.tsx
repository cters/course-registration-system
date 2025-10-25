'use client';

import React, { useState, useCallback } from 'react';
import { Layout, Card, Typography, Button, Space, Input, Tooltip } from 'antd';
import { 
  SaveOutlined, 
  CopyOutlined, 
  UndoOutlined, 
  RedoOutlined, 
  PictureOutlined, 
  DownloadOutlined, 
  TableOutlined, 
  SearchOutlined, 
  ReloadOutlined, 
  FolderOutlined, 
  PlayCircleOutlined, 
  BulbOutlined, 
  SettingOutlined, 
  QuestionCircleOutlined 
} from '@ant-design/icons';
import ComponentPalette from '@/components/FormEditor/ComponentPalette';
import FormCanvas from '@/components/FormEditor/FormCanvas';
import PropertyPanel from '@/components/FormEditor/PropertyPanel';
import { FormComponent, FormElement } from '@/components/FormEditor/types';

const { Header, Sider, Content } = Layout;
const { Title } = Typography;

interface FormEditorProps {
  modelId: string;
  modelName: string;
  initialForm?: FormElement[];
}

const FormEditor: React.FC<FormEditorProps> = ({ 
  modelId, 
  modelName, 
  initialForm = [] 
}) => {
  const [formElements, setFormElements] = useState<FormElement[]>(initialForm);
  const [selectedElement, setSelectedElement] = useState<FormElement | null>(null);
  const [searchQuery, setSearchQuery] = useState('');

  const handleAddElement = useCallback((element: FormElement) => {
    setFormElements(prev => [...prev, element]);
  }, []);

  const handleAddComponent = useCallback((component: FormComponent, position?: { x: number; y: number }) => {
    const newElement: FormElement = {
      id: `element_${Date.now()}`,
      type: component.type,
      name: component.name,
      properties: { ...component.defaultProperties },
      position: position || { x: 100, y: 100 },
      size: component.defaultSize || { width: 200, height: 40 }
    };
    
    setFormElements(prev => [...prev, newElement]);
  }, []);

  const handleUpdateElement = useCallback((elementId: string, updates: Partial<FormElement>) => {
    setFormElements(prev => 
      prev.map(el => 
        el.id === elementId ? { ...el, ...updates } : el
      )
    );
  }, []);

  const handleDeleteElement = useCallback((elementId: string) => {
    setFormElements(prev => prev.filter(el => el.id !== elementId));
    if (selectedElement?.id === elementId) {
      setSelectedElement(null);
    }
  }, [selectedElement]);

  const handleSelectElement = useCallback((element: FormElement | null) => {
    setSelectedElement(element);
  }, []);

  const handleSave = () => {
    console.log('Saving form:', { modelId, modelName, formElements });
    // TODO: Implement save functionality
  };

  const handleCopy = () => {
    console.log('Copying form');
    // TODO: Implement copy functionality
  };

  const handleUndo = () => {
    console.log('Undo');
    // TODO: Implement undo functionality
  };

  const handleRedo = () => {
    console.log('Redo');
    // TODO: Implement redo functionality
  };

  return (
    <Layout style={{ height: '100vh', backgroundColor: '#f5f5f5' }}>
      {/* Top Header/Toolbar */}
      <Header style={{ 
        backgroundColor: '#fff', 
        borderBottom: '1px solid #e8e8e8',
        padding: '0 24px',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between'
      }}>
        <Space size="middle">
          <Tooltip title="Save">
            <Button type="text" icon={<SaveOutlined />} onClick={handleSave} />
          </Tooltip>
          <Tooltip title="Copy">
            <Button type="text" icon={<CopyOutlined />} onClick={handleCopy} />
          </Tooltip>
          <Tooltip title="Undo">
            <Button type="text" icon={<UndoOutlined />} onClick={handleUndo} />
          </Tooltip>
          <Tooltip title="Redo">
            <Button type="text" icon={<RedoOutlined />} onClick={handleRedo} />
          </Tooltip>
          <Tooltip title="Image">
            <Button type="text" icon={<PictureOutlined />} />
          </Tooltip>
          <Tooltip title="Download">
            <Button type="text" icon={<DownloadOutlined />} />
          </Tooltip>
          <Tooltip title="Table">
            <Button type="text" icon={<TableOutlined />} />
          </Tooltip>
          <Tooltip title="Search">
            <Button type="text" icon={<SearchOutlined />} />
          </Tooltip>
          <Tooltip title="Refresh">
            <Button type="text" icon={<ReloadOutlined />} />
          </Tooltip>
          <Tooltip title="Folder">
            <Button type="text" icon={<FolderOutlined />} />
          </Tooltip>
          <Tooltip title="Play">
            <Button type="text" icon={<PlayCircleOutlined />} />
          </Tooltip>
          <Tooltip title="Lightbulb">
            <Button type="text" icon={<BulbOutlined />} />
          </Tooltip>
          <Tooltip title="Settings">
            <Button type="text" icon={<SettingOutlined />} />
          </Tooltip>
          <Tooltip title="Help">
            <Button type="text" icon={<QuestionCircleOutlined />} />
          </Tooltip>
        </Space>
        
        <Input
          placeholder="Search for a property"
          prefix={<SearchOutlined />}
          style={{ width: 200 }}
          value={searchQuery}
          onChange={(e) => setSearchQuery(e.target.value)}
        />
      </Header>

      <Layout>
        {/* Left Sidebar - Component Palette */}
        <Sider 
          width={300} 
          style={{ 
            backgroundColor: '#fff', 
            borderRight: '1px solid #e8e8e8',
            overflow: 'auto'
          }}
        >
          <ComponentPalette onAddElement={handleAddComponent} />
        </Sider>

        {/* Main Canvas - Form Design Area */}
        <Content style={{ padding: '24px', overflow: 'auto' }}>
          <FormCanvas
            elements={formElements}
            onSelectElement={handleSelectElement}
            onUpdateElement={handleUpdateElement}
            onDeleteElement={handleDeleteElement}
            onAddElement={handleAddElement}
            selectedElement={selectedElement}
          />
        </Content>

        {/* Right Sidebar - Properties Panel */}
        <Sider 
          width={350} 
          style={{ 
            backgroundColor: '#fff', 
            borderLeft: '1px solid #e8e8e8',
            overflow: 'auto'
          }}
        >
          <PropertyPanel
            selectedElement={selectedElement}
            onUpdateElement={handleUpdateElement}
            modelId={modelId}
            modelName={modelName}
          />
        </Sider>
      </Layout>
    </Layout>
  );
};

export default FormEditor;
