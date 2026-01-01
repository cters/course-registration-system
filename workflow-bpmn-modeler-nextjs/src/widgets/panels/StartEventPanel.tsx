'use client';

import React from 'react';
import { Form, Input, Card, Switch, Select, Divider } from 'antd';
import { PanelProps } from '@/shared/types';

interface StartEventPanelProps extends PanelProps {
  element: unknown;
}

const StartEventPanel: React.FC<StartEventPanelProps> = ({ element, modeler }) => {
  const [form] = Form.useForm();

  React.useEffect(() => {
    if (element) {
      const elementWithBusinessObject = element as { businessObject: Record<string, any> & { $attrs: Record<string, any> } };
      const businessObject = elementWithBusinessObject.businessObject;
      const attrs = businessObject.$attrs || {};

      form.setFieldsValue({
        initiatorVariable: attrs['flowable:initiator'],
        interrupting: attrs['flowable:interrupting'] !== 'false',
        startFormReference: attrs['flowable:startFormReference'],
        workFormReference: attrs['flowable:workFormReference'],
        validateFormFields: attrs['flowable:validateFormFields'] === 'true',
        validateWorkFormFields: attrs['flowable:validateWorkFormFields'] === 'true',
        outputMappingTypeStartForm: attrs['flowable:outputMappingTypeStartForm'] || 'Allowed',
        outputMappingsToStartForm: attrs['flowable:outputMappingsToStartForm'],
        inputMappingTypeWorkForm: attrs['flowable:inputMappingTypeWorkForm'] || 'Allowed',
        inputMappingsToWorkForm: attrs['flowable:inputMappingsToWorkForm'],
        outputMappingTypeWorkForm: attrs['flowable:outputMappingTypeWorkForm'] || 'Allowed',
        outputMappingsToWorkForm: attrs['flowable:outputMappingsToWorkForm'],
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
        executionListeners: attrs['flowable:executionListeners'],
        formProperties: attrs['flowable:formProperties']
      });
    }
  }, [element, form]);

  const handleValuesChange = (changedValues: Record<string, unknown>) => {
    if (!element || !modeler) return;

    const modeling = (modeler as { get: (key: string) => { updateProperties: (element: unknown, props: Record<string, unknown>) => void } }).get('modeling');
    const updates: Record<string, unknown> = {};
    
    // Map form fields to Flowable attributes
    Object.keys(changedValues).forEach(key => {
      if (key === 'initiatorVariable') updates['flowable:initiator'] = changedValues[key];
      else if (key === 'interrupting') updates['flowable:interrupting'] = changedValues[key];
      else if (key === 'startFormReference') updates['flowable:startFormReference'] = changedValues[key];
      else if (key === 'workFormReference') updates['flowable:workFormReference'] = changedValues[key];
      else if (key === 'validateFormFields') updates['flowable:validateFormFields'] = changedValues[key];
      else if (key === 'validateWorkFormFields') updates['flowable:validateWorkFormFields'] = changedValues[key];
      else if (key === 'outputMappingTypeStartForm') updates['flowable:outputMappingTypeStartForm'] = changedValues[key];
      else if (key === 'outputMappingsToStartForm') updates['flowable:outputMappingsToStartForm'] = changedValues[key];
      else if (key === 'inputMappingTypeWorkForm') updates['flowable:inputMappingTypeWorkForm'] = changedValues[key];
      else if (key === 'inputMappingsToWorkForm') updates['flowable:inputMappingsToWorkForm'] = changedValues[key];
      else if (key === 'outputMappingTypeWorkForm') updates['flowable:outputMappingTypeWorkForm'] = changedValues[key];
      else if (key === 'outputMappingsToWorkForm') updates['flowable:outputMappingsToWorkForm'] = changedValues[key];
      else if (key === 'asynchronous') updates['flowable:asynchronous'] = changedValues[key];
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
      else if (key === 'formProperties') updates['flowable:formProperties'] = changedValues[key];
    });
    
    modeling.updateProperties(element, updates);
  };

  return (
    <Card title="Start Event Properties" size="small">
      <Form
        form={form}
        layout="vertical"
        onValuesChange={handleValuesChange}
        size="small"
      >
        <Form.Item label="Initiator variable" name="initiatorVariable">
          <Input placeholder="initiator" />
        </Form.Item>

        <Form.Item label="Interrupting" name="interrupting" valuePropName="checked">
          <Switch />
        </Form.Item>

        <Form.Item label="Start form reference" name="startFormReference">
          <Input placeholder="<not set>" />
        </Form.Item>

        <Form.Item label="Work form reference" name="workFormReference">
          <Input placeholder="<not set>" />
        </Form.Item>

        <Form.Item label="Validate form fields (server-side)" name="validateFormFields" valuePropName="checked">
          <Switch />
        </Form.Item>

        <Form.Item label="Validate work form fields (server-side)" name="validateWorkFormFields" valuePropName="checked">
          <Switch />
        </Form.Item>

        <Form.Item label="Output mapping type start form" name="outputMappingTypeStartForm">
          <Select>
            <Select.Option value="Allowed">Allowed</Select.Option>
            <Select.Option value="Not allowed">Not allowed</Select.Option>
          </Select>
        </Form.Item>

        <Form.Item label="Output mappings to start form" name="outputMappingsToStartForm">
          <Input placeholder="<not set>" />
        </Form.Item>

        <Form.Item label="Input mapping type work form" name="inputMappingTypeWorkForm">
          <Select>
            <Select.Option value="Allowed">Allowed</Select.Option>
            <Select.Option value="Not allowed">Not allowed</Select.Option>
          </Select>
        </Form.Item>

        <Form.Item label="Input mappings to work form" name="inputMappingsToWorkForm">
          <Input placeholder="<not set>" />
        </Form.Item>

        <Form.Item label="Output mapping type work form" name="outputMappingTypeWorkForm">
          <Select>
            <Select.Option value="Allowed">Allowed</Select.Option>
            <Select.Option value="Not allowed">Not allowed</Select.Option>
          </Select>
        </Form.Item>

        <Form.Item label="Output mappings to work form" name="outputMappingsToWorkForm">
          <Input placeholder="<not set>" />
        </Form.Item>

        <Divider />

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

        <Form.Item label="Form properties" name="formProperties">
          <Input placeholder="<not set>" />
        </Form.Item>
      </Form>
    </Card>
  );
};

export default StartEventPanel;
