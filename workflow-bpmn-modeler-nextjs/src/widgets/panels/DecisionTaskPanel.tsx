'use client';

import React from 'react';
import { Form, Input, Select, Card, Switch, InputNumber, Divider } from 'antd';

interface DecisionTaskPanelProps {
  element: unknown;
  modeler: unknown;
  users: Array<{ id: string; name: string }>;
  groups: Array<{ id: string; name: string }>;
  categorys: Array<{ id: string; name: string }>;
}

const DecisionTaskPanel: React.FC<DecisionTaskPanelProps> = ({ element, modeler, users, groups, categorys }) => {
  const [form] = Form.useForm();

  // Initialize form values when element changes
  React.useEffect(() => {
    if (element) {
      const elementWithBusinessObject = element as { businessObject: Record<string, unknown> };
      const businessObject = elementWithBusinessObject.businessObject;
      form.setFieldsValue({
        id: businessObject.id || 'DmnTask_38',
        name: businessObject.name || 'Hậu kiểm các điều kiện môn học',
        documentation: businessObject.documentation || '',
        decisionServiceReference: businessObject.decisionServiceReference || 'Hau Kiem Cac Dieu Kien Mon Hoc (hauKiemCacDieuKienMonHoc)',
        inSameDeploymentForDecisionService: businessObject.inSameDeploymentForDecisionService || true,
        fallbackToDefaultTenantForDecisionService: businessObject.fallbackToDefaultTenantForDecisionService || true,
        throwErrorIfNoRulesWereHit: businessObject.throwErrorIfNoRulesWereHit || false,
        asynchronous: businessObject.asynchronous || false,
        leaveAsynchronously: businessObject.leaveAsynchronously || false,
        isForCompensation: businessObject.isForCompensation || false,
        skipExpression: businessObject.skipExpression || '',
        includeInHistory: businessObject.includeInHistory || false,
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
    <Card title="Decision Task Properties" size="small" style={{ maxHeight: '80vh', overflowY: 'auto' }}>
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

        <Divider orientation="left" plain>Decision Service Configuration</Divider>

        {/* Decision Service Properties */}
        <Form.Item label="Decision service reference" name="decisionServiceReference">
          <Input placeholder="Hau Kiem Cac Dieu Kien Mon Hoc (hauKiemCacDieuKienMonHoc)" />
        </Form.Item>

        <Form.Item label="In same deployment for decision service" name="inSameDeploymentForDecisionService" valuePropName="checked">
          <Switch />
        </Form.Item>

        <Form.Item label="Fallback to default tenant for decision service" name="fallbackToDefaultTenantForDecisionService" valuePropName="checked">
          <Switch />
        </Form.Item>

        <Form.Item label="Throw error if no rules were hit" name="throwErrorIfNoRulesWereHit" valuePropName="checked">
          <Switch />
        </Form.Item>

        <Divider orientation="left" plain>Advanced Options</Divider>

        {/* Advanced Options */}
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

export default DecisionTaskPanel;
