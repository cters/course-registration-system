'use client';

import React, { useState } from 'react';
import { Modal, Form, Input, Select, Button, Space, message } from 'antd';
import { useModels } from '@/hooks';
import { ModelRequest } from '@/types';

const { TextArea } = Input;
const { Option } = Select;

interface SimpleCreateModelModalProps {
  visible: boolean;
  onCancel: () => void;
  onSuccess?: () => void;
}

const SimpleCreateModelModal: React.FC<SimpleCreateModelModalProps> = ({ 
  visible, 
  onCancel, 
  onSuccess 
}) => {
  const [form] = Form.useForm();
  const { createModel, loading } = useModels();

  const handleCreate = async (values: ModelRequest) => {
    try {
      const result = await createModel(values);
      if (result) {
        message.success('Model created successfully');
        form.resetFields();
        onSuccess?.();
        onCancel();
      } else {
        message.error('Failed to create model');
      }
    } catch (error) {
      message.error('Failed to create model');
    }
  };

  const handleNameChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const name = e.target.value;
    // Auto-generate key from name
    const key = name.toLowerCase().replace(/[^a-z0-9]/g, '-').replace(/-+/g, '-').replace(/^-|-$/g, '');
    form.setFieldsValue({ key });
  };

  return (
    <Modal
      title="Create New Model"
      open={visible}
      onCancel={onCancel}
      footer={null}
      width={550}
    >
      <Form
        form={form}
        layout="vertical"
        onFinish={handleCreate}
      >
        {/* Two Column Layout */}
        <div style={{ display: 'flex', gap: '16px' }}>
          {/* Left Column: Name, Category, Description */}
          <div style={{ flex: 1 }}>
            <Form.Item
              name="name"
              label="Name"
              rules={[{ required: true, message: 'Please enter model name' }]}
            >
              <Input 
                placeholder="Model Name" 
                onChange={handleNameChange}
              />
            </Form.Item>
            
            <Form.Item
              name="category"
              label="Category"
            >
              <Select placeholder="Select category">
                <Option value="General">General</Option>
                <Option value="Business Process">Business Process</Option>
                <Option value="Approval Workflow">Approval Workflow</Option>
                <Option value="Customer Service">Customer Service</Option>
                <Option value="HR Process">HR Process</Option>
                <Option value="Finance">Finance</Option>
              </Select>
            </Form.Item>
            
            <Form.Item
              name="metaInfo"
              label="Description"
            >
              <TextArea rows={2} placeholder="Model description" />
            </Form.Item>
          </div>

          {/* Right Column: Key, Version */}
          <div style={{ flex: 1 }}>
            <Form.Item
              name="key"
              label="Key"
              rules={[{ required: true, message: 'Please enter model key' }]}
            >
              <Input placeholder="model-key" />
            </Form.Item>
            
            <Form.Item
              name="version"
              label="Version"
            >
              <Input type="number" placeholder="1" />
            </Form.Item>
          </div>
        </div>
        
        <Form.Item>
          <Space style={{ width: '100%', justifyContent: 'flex-end' }}>
            <Button onClick={onCancel}>
              Cancel
            </Button>
            <Button type="primary" htmlType="submit" loading={loading}>
              Create
            </Button>
          </Space>
        </Form.Item>
      </Form>
    </Modal>
  );
};

export default SimpleCreateModelModal;
