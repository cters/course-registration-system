'use client';

import React from 'react';
import { Form, Input, Card } from 'antd';
import { PanelProps } from '@/shared/types';

interface SequenceFlowPanelProps extends PanelProps {
  element: unknown;
}

const SequenceFlowPanel: React.FC<SequenceFlowPanelProps> = ({ element, modeler }) => {
  const [form] = Form.useForm();

  React.useEffect(() => {
    if (element) {
      const elementWithBusinessObject = element as { businessObject: Record<string, unknown> & { conditionExpression?: { body: string } } };
      const businessObject = elementWithBusinessObject.businessObject;
      form.setFieldsValue({
        id: businessObject.id,
        name: businessObject.name,
        condition: businessObject.conditionExpression?.body
      });
    }
  }, [element, form]);

  const handleValuesChange = (changedValues: Record<string, unknown>) => {
    if (!element || !modeler) return;

    const modeling = (modeler as { get: (key: string) => { updateProperties: (element: unknown, props: Record<string, unknown>) => void } }).get('modeling');
    const updates: Record<string, unknown> = {};
    
    Object.keys(changedValues).forEach(key => {
      if (key === 'condition') {
        // Handle condition expression
        if (changedValues[key]) {
          updates.conditionExpression = {
            $type: 'bpmn:FormalExpression',
            body: changedValues[key]
          };
        } else {
          updates.conditionExpression = null;
        }
      } else {
        updates[key] = changedValues[key];
      }
    });
    
    modeling.updateProperties(element, updates);
  };

  return (
    <Card title="Sequence Flow Properties" size="small">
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
        
        <Form.Item label="Condition" name="condition">
          <Input.TextArea rows={3} placeholder="Enter condition expression" />
        </Form.Item>
      </Form>
    </Card>
  );
};

export default SequenceFlowPanel;
