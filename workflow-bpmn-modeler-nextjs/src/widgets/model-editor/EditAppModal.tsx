import React, { useEffect } from 'react';
import { Modal, Form, Input, Button, message } from 'antd';
import { App, AppUpdatePayload } from '@/entities/app/types';

interface EditAppModalProps {
  visible: boolean;
  app: App | null;
  onCancel: () => void;
  onSave: (values: AppUpdatePayload) => Promise<boolean>;
  loading?: boolean;
}

const EditAppModal: React.FC<EditAppModalProps> = ({
  visible,
  app,
  onCancel,
  onSave,
  loading = false
}) => {
  const [form] = Form.useForm();

  useEffect(() => {
    if (visible && app) {
      form.setFieldsValue({
        name: app.name,
        key: app.key,
        description: app.description || ''
      });
    }
  }, [visible, app, form]);

  const handleSubmit = async () => {
    try {
      const values = await form.validateFields();
      const success = await onSave(values);
      if (success) {
        form.resetFields();
        onCancel();
      }
    } catch (error) {
      console.error('Form validation failed:', error);
    }
  };

  const handleCancel = () => {
    form.resetFields();
    onCancel();
  };

  return (
    <Modal
      title="Edit App"
      open={visible}
      onCancel={handleCancel}
      footer={[
        <Button key="cancel" onClick={handleCancel}>
          Cancel
        </Button>,
        <Button
          key="save"
          type="primary"
          loading={loading}
          onClick={handleSubmit}
        >
          Save Changes
        </Button>
      ]}
      width={500}
    >
      <Form
        form={form}
        layout="vertical"
        requiredMark={false}
      >
        <Form.Item
          name="name"
          label="App Name"
          rules={[
            { required: true, message: 'Please enter app name' },
            { min: 1, max: 100, message: 'Name must be between 1 and 100 characters' }
          ]}
        >
          <Input placeholder="Enter app name" />
        </Form.Item>

        <Form.Item
          name="key"
          label="App Key"
          rules={[
            { required: true, message: 'Please enter app key' },
            { 
              pattern: /^[a-z0-9-]+$/,
              message: 'Key must contain only lowercase letters, numbers, and hyphens'
            },
            { min: 1, max: 50, message: 'Key must be between 1 and 50 characters' }
          ]}
        >
          <Input placeholder="Enter app key (e.g., my-app)" />
        </Form.Item>

        <Form.Item
          name="description"
          label="Description"
        >
          <Input.TextArea
            placeholder="Enter app description (optional)"
            rows={3}
            maxLength={500}
            showCount
          />
        </Form.Item>
      </Form>
    </Modal>
  );
};

export default EditAppModal;
