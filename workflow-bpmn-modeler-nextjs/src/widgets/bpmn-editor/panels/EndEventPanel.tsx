'use client';

import React from 'react';
import { Form, Input, Card, Switch, Select, Divider } from 'antd';
import { PanelProps } from '@/shared/types';

interface EndEventPanelProps extends PanelProps {
  element: unknown;
}

const EndEventPanel: React.FC<EndEventPanelProps> = ({ element, modeler }) => {
  const [form] = Form.useForm();

  React.useEffect(() => {
    if (element) {
      const elementWithBusinessObject = element as { businessObject: Record<string, any> & { $attrs: Record<string, any> } };
      const businessObject = elementWithBusinessObject.businessObject;
      const attrs = businessObject.$attrs || {};

      form.setFieldsValue({
        asynchronous: attrs['flowable:asynchronous'] === 'true',
        leaveAsynchronously: attrs['flowable:leaveAsynchronously'] === 'true',
        modelId: businessObject.id,
        name: businessObject.name,
        documentation: Array.isArray(businessObject.documentation) && businessObject.documentation[0]?.text ? businessObject.documentation[0].text : undefined,
        fontSize: attrs['flowable:fontSize'] || '12',
        fontWeight: attrs['flowable:fontWeight'] || 'Normal',
        borderColor: attrs['flowable:borderColor'],
        fontStyle: attrs['flowable:fontStyle'] || 'Normal',
        fontColor: attrs['flowable:fontColor'],
        backgroundColor: attrs['flowable:backgroundColor'],
        executionListeners: attrs['flowable:executionListeners']
      });
    }
  }, [element, form]);

  const handleValuesChange = (changedValues: Record<string, unknown>) => {
    if (!element || !modeler) return;

    const modeling = (modeler as { get: (key: string) => { updateProperties: (element: unknown, props: Record<string, unknown>) => void } }).get('modeling');
    const updates: Record<string, unknown> = {};
    
    // Map form fields to Flowable attributes
    Object.keys(changedValues).forEach(key => {
      if (key === 'asynchronous') updates['flowable:asynchronous'] = changedValues[key];
      else if (key === 'leaveAsynchronously') updates['flowable:leaveAsynchronously'] = changedValues[key];
      else if (key === 'modelId') updates['id'] = changedValues[key];
      else if (key === 'name') updates['name'] = changedValues[key];
      else if (key === 'fontSize') updates['flowable:fontSize'] = changedValues[key];
      else if (key === 'fontWeight') updates['flowable:fontWeight'] = changedValues[key];
      else if (key === 'borderColor') updates['flowable:borderColor'] = changedValues[key];
      else if (key === 'fontStyle') updates['flowable:fontStyle'] = changedValues[key];
      else if (key === 'fontColor') updates['flowable:fontColor'] = changedValues[key];
      else if (key === 'backgroundColor') updates['flowable:backgroundColor'] = changedValues[key];
      else if (key === 'executionListeners') updates['flowable:executionListeners'] = changedValues[key];
    });
    
    modeling.updateProperties(element, updates);
  };

  return (
    <Card title="End Event Properties" size="small">
      <Form
        form={form}
        layout="vertical"
        onValuesChange={handleValuesChange}
        size="small"
      >
        <Form.Item label="Asynchronous" name="asynchronous" valuePropName="checked">
          <Switch />
        </Form.Item>

        <Form.Item label="Leave asynchronously" name="leaveAsynchronously" valuePropName="checked">
          <Switch />
        </Form.Item>

        <Form.Item label="Model Id" name="modelId">
          <Input />
        </Form.Item>

        <Form.Item label="Name" name="name">
          <Input placeholder="<not set>" />
        </Form.Item>

        <Form.Item label="Documentation" name="documentation">
          <Input.TextArea placeholder="<not set>" rows={3} />
        </Form.Item>

        <Divider />

        <Form.Item label="Font size" name="fontSize">
          <Input />
        </Form.Item>

        <Form.Item label="Font weight" name="fontWeight">
          <Select>
            <Select.Option value="Normal">Normal</Select.Option>
            <Select.Option value="Bold">Bold</Select.Option>
          </Select>
        </Form.Item>

        <Form.Item label="Border color" name="borderColor">
          <Input placeholder="*" />
        </Form.Item>

        <Form.Item label="Font style" name="fontStyle">
          <Select>
            <Select.Option value="Normal">Normal</Select.Option>
            <Select.Option value="Italic">Italic</Select.Option>
          </Select>
        </Form.Item>

        <Form.Item label="Font color" name="fontColor">
          <Input />
        </Form.Item>

        <Form.Item label="Background color" name="backgroundColor">
          <Input />
        </Form.Item>

        <Form.Item label="Execution listeners" name="executionListeners">
          <Input placeholder="<not set>" />
        </Form.Item>
      </Form>
    </Card>
  );
};

export default EndEventPanel;
