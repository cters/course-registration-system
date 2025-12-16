'use client';

import React, { useState, useEffect } from 'react';
import {
  Form,
  Input,
  Button,
  Space,
  Divider,
  Spin,
} from 'antd';
import { LoadingOutlined } from '@ant-design/icons';

interface DiagramInfo {
  id: string;
  name: string;
  documentation?: string;
  namespace?: string;
  createdDate?: string;
  modifiedDate?: string;
}

interface DecisionServicePropertiesPanelProps {
  diagramInfo: DiagramInfo;
  onUpdate?: (updates: Partial<DiagramInfo>) => void;
  loading?: boolean;
}

export const DecisionServicePropertiesPanel: React.FC<DecisionServicePropertiesPanelProps> = ({
  diagramInfo,
  onUpdate,
  loading = false,
}) => {
  const [form] = Form.useForm();
  const [hasChanges, setHasChanges] = useState(false);

  useEffect(() => {
    form.setFieldsValue({
      id: diagramInfo.id,
      name: diagramInfo.name,
      documentation: diagramInfo.documentation,
      namespace: diagramInfo.namespace,
    });
  }, [diagramInfo, form]);

  const handleFieldChange = () => {
    setHasChanges(true);
  };

  const handleSave = () => {
    const values = form.getFieldsValue();
    onUpdate?.({
      name: values.name,
      documentation: values.documentation,
      namespace: values.namespace,
    });
    setHasChanges(false);
  };

  const handleReset = () => {
    form.setFieldsValue({
      id: diagramInfo.id,
      name: diagramInfo.name,
      documentation: diagramInfo.documentation,
      namespace: diagramInfo.namespace,
    });
    setHasChanges(false);
  };

  return (
    <div style={{ padding: '16px', height: '100%', overflowY: 'auto' }}>
      <h3 style={{ marginBottom: '16px', color: '#262626' }}>
        DMN Diagram - General
      </h3>

      <Spin spinning={loading} indicator={<LoadingOutlined />}>
        <Form form={form} layout="vertical">
          {/* Element Id */}
          <Form.Item label="Element Id" name="id">
            <Input disabled style={{ color: '#8c8c8c' }} />
          </Form.Item>

          {/* Name */}
          <Form.Item
            label="Name"
            name="name"
            rules={[{ required: true, message: 'Please enter diagram name' }]}
          >
            <Input
              placeholder="Diagram name"
              onChange={handleFieldChange}
            />
          </Form.Item>

          {/* Namespace */}
          <Form.Item label="Namespace" name="namespace">
            <Input
              placeholder="http://www.flowable.org/dmn"
              onChange={handleFieldChange}
            />
          </Form.Item>

          {/* Documentation */}
          <Form.Item label="Documentation" name="documentation">
            <Input.TextArea
              rows={4}
              placeholder="Add documentation about this decision service..."
              onChange={handleFieldChange}
            />
          </Form.Item>

          {/* Metadata (Read-only) */}
          <Divider style={{ margin: '16px 0' }} />
          
          <div style={{ marginBottom: '16px' }}>
            <label style={{ 
              display: 'block', 
              marginBottom: '8px', 
              fontWeight: 500,
              color: '#262626'
            }}>
              Metadata
            </label>

            {diagramInfo.createdDate && (
              <div style={{ 
                padding: '8px', 
                backgroundColor: '#fafafa',
                borderRadius: '4px',
                marginBottom: '8px',
                fontSize: '12px'
              }}>
                <div style={{ color: '#8c8c8c' }}>
                  Created: {new Date(diagramInfo.createdDate).toLocaleString()}
                </div>
              </div>
            )}

            {diagramInfo.modifiedDate && (
              <div style={{ 
                padding: '8px', 
                backgroundColor: '#fafafa',
                borderRadius: '4px',
                fontSize: '12px'
              }}>
                <div style={{ color: '#8c8c8c' }}>
                  Modified: {new Date(diagramInfo.modifiedDate).toLocaleString()}
                </div>
              </div>
            )}
          </div>

          {/* Save/Reset Buttons */}
          <Divider style={{ margin: '16px 0' }} />
          <Space style={{ width: '100%', justifyContent: 'flex-end' }}>
            <Button onClick={handleReset} disabled={!hasChanges}>
              Reset
            </Button>
            <Button
              type="primary"
              onClick={handleSave}
              disabled={!hasChanges}
              loading={loading}
            >
              Save
            </Button>
          </Space>
        </Form>
      </Spin>
    </div>
  );
};

export default DecisionServicePropertiesPanel;
