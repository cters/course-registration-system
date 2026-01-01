'use client';

import React from 'react';
import { Form, Input, Card } from 'antd';
import { PanelProps } from '@/shared/types';

interface GatewayPanelProps extends PanelProps {
  element: unknown;
}

const GatewayPanel: React.FC<GatewayPanelProps> = ({ element, modeler }) => {
  const [form] = Form.useForm();

  React.useEffect(() => {
    if (element) {
      const elementWithBusinessObject = element as { businessObject: Record<string, unknown> & { default?: { id: string } } };
      const businessObject = elementWithBusinessObject.businessObject;
      form.setFieldsValue({
        id: businessObject.id,
        name: businessObject.name,
        defaultFlow: businessObject.default?.id
      });
    }
  }, [element, form]);

  const handleValuesChange = (changedValues: Record<string, unknown>) => {
    if (!element || !modeler) return;

    const modeling = (modeler as { get: (key: string) => { updateProperties: (element: unknown, props: Record<string, unknown>) => void } }).get('modeling');
    modeling.updateProperties(element, changedValues);
  };

  return (
    <Card title="Gateway Properties" size="small">
      <Form
        form={form}
        layout="vertical"
        onValuesChange={handleValuesChange}
        size="small"
      >
        <Form.Item label="ID" name="id">
          <Input />
        </Form.Item>
        
        <Form.Item label="Name" name="name">
          <Input />
        </Form.Item>
        
        <Form.Item label="Default Flow" name="defaultFlow">
          <Input placeholder="Default flow ID" />
        </Form.Item>
      </Form>
    </Card>
  );
};

export default GatewayPanel;
