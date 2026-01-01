'use client';

import React from 'react';
import { Form, Input, Select, Card, Switch, InputNumber, Divider } from 'antd';

interface HttpTaskPanelProps {
  element: unknown;
  modeler: unknown;
  users: Array<{ id: string; name: string }>;
  groups: Array<{ id: string; name: string }>;
  categorys: Array<{ id: string; name: string }>;
}

const HttpTaskPanel: React.FC<HttpTaskPanelProps> = ({ element, modeler, users, groups, categorys }) => {
  const [form] = Form.useForm();

  // Initialize form values when element changes
  React.useEffect(() => {
    if (element) {
      const elementWithBusinessObject = element as { businessObject: Record<string, unknown> };
      const businessObject = elementWithBusinessObject.businessObject;
      form.setFieldsValue({
        id: businessObject.id || 'HttpTask_28',
        name: businessObject.name || 'Mở ĐKMH đợt 1',
        documentation: businessObject.documentation || '',
        requestMethod: businessObject.requestMethod || 'PATCH',
        requestUrl: businessObject.requestUrl || 'http://localhost:9093/v1/api/registration/period/{{$PeriodID}}/open',
        requestHeaders: businessObject.requestHeaders || 'accept: application/json',
        requestSecureHeaders: businessObject.requestSecureHeaders || '',
        requestBody: businessObject.requestBody || '',
        responseVariableName: businessObject.responseVariableName || '',
        handleStatusCodes: businessObject.handleStatusCodes || '',
        failStatusCodes: businessObject.failStatusCodes || '',
        requestBodyEncoding: businessObject.requestBodyEncoding || '',
        requestTimeout: businessObject.requestTimeout || '',
        disallowRedirects: businessObject.disallowRedirects || false,
        saveRequestVariables: businessObject.saveRequestVariables || false,
        saveResponseDetails: businessObject.saveResponseDetails || false,
        resultVariablePrefix: businessObject.resultVariablePrefix || '',
        ignoreExceptions: businessObject.ignoreExceptions || false,
        exceptionMappings: businessObject.exceptionMappings || '',
        asynchronous: businessObject.asynchronous || false,
        leaveAsynchronously: businessObject.leaveAsynchronously || false,
        isForCompensation: businessObject.isForCompensation || false,
        skipExpression: businessObject.skipExpression || '',
        includeInHistory: businessObject.includeInHistory || false,
        executeParallelInSameTransaction: businessObject.executeParallelInSameTransaction || false,
        fontSize: businessObject.fontSize || 12,
        fontWeight: businessObject.fontWeight || 'Normal',
        fontStyle: businessObject.fontStyle || 'Normal',
        fontColor: businessObject.fontColor || '#000000',
        backgroundColor: businessObject.backgroundColor || '#ffffff',
        borderColor: businessObject.borderColor || '#000000',
        executionListeners: businessObject.executionListeners || '',
        multiInstanceType: businessObject.multiInstanceType || 'None'
      });
    }
  }, [element, form]);

  const handleValuesChange = (changedValues: Record<string, unknown>) => {
    if (!element || !modeler) return;

    const modeling = (modeler as { get: (key: string) => { updateProperties: (element: unknown, props: Record<string, unknown>) => void } }).get('modeling');

    // Update properties
    Object.keys(changedValues).forEach(key => {
      if (key === 'id' || key === 'name') {
        modeling.updateProperties(element, { [key]: changedValues[key] });
      } else {
        // Update flowable properties
        const flowableKey = `flowable:${key}`;
        modeling.updateProperties(element, { [flowableKey]: changedValues[key] });
      }
    });
  };

  return (
    <Card title="HTTP Task Properties" size="small" style={{ maxHeight: '80vh', overflowY: 'auto' }}>
      <Form
        form={form}
        layout="vertical"
        onValuesChange={handleValuesChange}
        size="small"
      >
        {/* Basic Properties */}
        <Form.Item label="Model Id" name="id">
          <Input />
        </Form.Item>
        
        <Form.Item label="Name" name="name">
          <Input />
        </Form.Item>
        
        <Form.Item label="Documentation" name="documentation">
          <Input.TextArea rows={3} placeholder="<not set>" />
        </Form.Item>

        <Divider orientation="left" plain>HTTP Request Configuration</Divider>

        {/* HTTP Request Properties */}
        <Form.Item label="Request method" name="requestMethod">
          <Select
            options={[
              { value: 'GET', label: 'GET' },
              { value: 'POST', label: 'POST' },
              { value: 'PUT', label: 'PUT' },
              { value: 'PATCH', label: 'PATCH' },
              { value: 'DELETE', label: 'DELETE' },
              { value: 'HEAD', label: 'HEAD' },
              { value: 'OPTIONS', label: 'OPTIONS' }
            ]}
          />
        </Form.Item>

        <Form.Item label="Request URL" name="requestUrl">
          <Input placeholder="http://localhost:9093/v1/api/registration/period/{{$PeriodID}}/open" />
        </Form.Item>

        <Form.Item label="Request headers" name="requestHeaders">
          <Input.TextArea rows={2} placeholder="accept: application/json" />
        </Form.Item>

        <Form.Item label="Request secure headers" name="requestSecureHeaders">
          <Input.TextArea rows={2} placeholder="<not set>" />
        </Form.Item>

        <Form.Item label="Request body" name="requestBody">
          <Input.TextArea rows={3} placeholder="<not set>" />
        </Form.Item>

        <Form.Item label="Response variable name" name="responseVariableName">
          <Input placeholder="<not set>" />
        </Form.Item>

        <Form.Item label="Handle status codes" name="handleStatusCodes">
          <Input placeholder="<not set>" />
        </Form.Item>

        <Form.Item label="Fail status codes" name="failStatusCodes">
          <Input placeholder="<not set>" />
        </Form.Item>

        <Form.Item label="Request body encoding" name="requestBodyEncoding">
          <Select
            placeholder="<not set>"
            allowClear
            options={[
              { value: 'UTF-8', label: 'UTF-8' },
              { value: 'ISO-8859-1', label: 'ISO-8859-1' },
              { value: 'US-ASCII', label: 'US-ASCII' }
            ]}
          />
        </Form.Item>

        <Form.Item label="Request timeout" name="requestTimeout">
          <InputNumber placeholder="<not set>" style={{ width: '100%' }} />
        </Form.Item>

        <Divider orientation="left" plain>Advanced Options</Divider>

        {/* Advanced Options */}
        <Form.Item label="Disallow redirects" name="disallowRedirects" valuePropName="checked">
          <Switch />
        </Form.Item>

        <Form.Item label="Save request variables" name="saveRequestVariables" valuePropName="checked">
          <Switch />
        </Form.Item>

        <Form.Item label="Save response details" name="saveResponseDetails" valuePropName="checked">
          <Switch />
        </Form.Item>

        <Form.Item label="Result variable prefix" name="resultVariablePrefix">
          <Input placeholder="<not set>" />
        </Form.Item>

        <Form.Item label="Ignore exceptions" name="ignoreExceptions" valuePropName="checked">
          <Switch />
        </Form.Item>

        <Form.Item label="Exception Mappings" name="exceptionMappings">
          <Input.TextArea rows={2} placeholder="<not set>" />
        </Form.Item>

        <Form.Item label="Asynchronous" name="asynchronous" valuePropName="checked">
          <Switch />
        </Form.Item>

        <Form.Item label="Leave asynchronously" name="leaveAsynchronously" valuePropName="checked">
          <Switch />
        </Form.Item>

        <Form.Item label="Is for compensation" name="isForCompensation" valuePropName="checked">
          <Switch />
        </Form.Item>

        <Form.Item label="Skip expression" name="skipExpression">
          <Input placeholder="<not set>" />
        </Form.Item>

        <Form.Item label="Include in history" name="includeInHistory" valuePropName="checked">
          <Switch />
        </Form.Item>

        <Form.Item label="Execute parallel in same transaction" name="executeParallelInSameTransaction" valuePropName="checked">
          <Switch />
        </Form.Item>

        <Divider orientation="left" plain>Visual Properties</Divider>

        {/* Visual Properties */}
        <Form.Item label="Font size" name="fontSize">
          <InputNumber min={8} max={72} style={{ width: '100%' }} />
        </Form.Item>

        <Form.Item label="Font weight" name="fontWeight">
          <Select
            options={[
              { value: 'Normal', label: 'Normal' },
              { value: 'Bold', label: 'Bold' },
              { value: 'Lighter', label: 'Lighter' }
            ]}
          />
        </Form.Item>

        <Form.Item label="Font style" name="fontStyle">
          <Select
            options={[
              { value: 'Normal', label: 'Normal' },
              { value: 'Italic', label: 'Italic' },
              { value: 'Oblique', label: 'Oblique' }
            ]}
          />
        </Form.Item>

        <Form.Item label="Font color" name="fontColor">
          <Input type="color" defaultValue="#000000" />
        </Form.Item>

        <Form.Item label="Background color" name="backgroundColor">
          <Input type="color" defaultValue="#ffffff" />
        </Form.Item>

        <Form.Item label="Border color" name="borderColor">
          <Input type="color" defaultValue="#000000" />
        </Form.Item>

        <Form.Item label="Execution listeners" name="executionListeners">
          <Input.TextArea rows={2} placeholder="<not set>" />
        </Form.Item>

        <Form.Item label="Multi instance type" name="multiInstanceType">
          <Select
            options={[
              { value: 'None', label: 'None' },
              { value: 'Sequential', label: 'Sequential' },
              { value: 'Parallel', label: 'Parallel' }
            ]}
          />
        </Form.Item>
      </Form>
    </Card>
  );
};

export default HttpTaskPanel;
