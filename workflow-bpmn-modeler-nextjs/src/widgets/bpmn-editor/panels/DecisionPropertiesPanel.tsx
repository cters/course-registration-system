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
import {
  LoadingOutlined,
} from '@ant-design/icons';

interface DecisionElement {
  id: string;
  name: string;
  documentation?: string;
}

interface DecisionPropertiesPanelProps {
  element: DecisionElement;
  onUpdate: (updates: Partial<DecisionElement>) => void;
  loading?: boolean;
}

export const DecisionPropertiesPanel: React.FC<DecisionPropertiesPanelProps> = ({
  element,
  onUpdate,
  loading = false,
}) => {
  const [form] = Form.useForm();
  const [hasChanges, setHasChanges] = useState(false);

  useEffect(() => {
    form.setFieldsValue({
      id: element.id,
      name: element.name,
      documentation: element.documentation,
    });
  }, [element, form]);

  const handleFieldChange = () => {
    setHasChanges(true);
  };

  const handleSave = () => {
    const values = form.getFieldsValue();
    onUpdate({
      name: values.name,
      documentation: values.documentation,
    });
    setHasChanges(false);
  };

  const handleReset = () => {
    form.setFieldsValue({
      id: element.id,
      name: element.name,
      documentation: element.documentation,
    });
    setHasChanges(false);
  };

  return (
    <div style={{ padding: '16px', height: '100%', overflowY: 'auto' }}>
      <h3 style={{ marginBottom: '16px', color: '#262626' }}>
        Decision - General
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
            rules={[{ required: true, message: 'Please enter decision name' }]}
          >
            <Input
              placeholder="Decision name"
              onChange={handleFieldChange}
            />
          </Form.Item>

          {/* Documentation */}
          <Form.Item label="Documentation" name="documentation">
            <Input.TextArea
              rows={3}
              placeholder="Add documentation..."
              onChange={handleFieldChange}
            />
          </Form.Item>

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

export default DecisionPropertiesPanel;
