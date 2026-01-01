'use client';

import React, { useState } from 'react';
import { Card, Form, Input, Select, Divider, Button, Space } from 'antd';
import { SettingOutlined } from '@ant-design/icons';
import { PanelProps } from '@/shared/types';
import TimerConfigurationModal, { TimerConfiguration } from './TimerConfigurationModal';

interface TimerIntermediateEventPanelProps extends PanelProps {
  element: unknown;
}

const TimerIntermediateEventPanel: React.FC<TimerIntermediateEventPanelProps> = ({ element, modeler }) => {
  const [form] = Form.useForm();
  const [modalVisible, setModalVisible] = useState(false);
  const [timerConfig, setTimerConfig] = useState<TimerConfiguration | undefined>();

  React.useEffect(() => {
    if (!element) return;
    const elementWithBO = element as { businessObject: Record<string, any> & { $attrs?: Record<string, any>, eventDefinitions?: any[] } };
    const bo = elementWithBO.businessObject || {};
    const attrs = bo.$attrs || {};

    // Prefer BPMN timeDate if present, else fallback to flowable attribute
    const timerDef = Array.isArray(bo.eventDefinitions) && bo.eventDefinitions[0] ? bo.eventDefinitions[0] : undefined;
    const timeDate = timerDef && timerDef.timeDate && timerDef.timeDate.body ? timerDef.timeDate.body : undefined;

    form.setFieldsValue({
      modelId: bo.id,
      name: bo.name,
      documentation: Array.isArray(bo.documentation) && bo.documentation[0]?.text ? bo.documentation[0].text : undefined,
      timerConfiguration: timeDate || attrs['flowable:timerConfiguration'],
      jobCategory: attrs['flowable:jobCategory'],
      fontSize: attrs['flowable:fontSize'] || '12',
      fontWeight: attrs['flowable:fontWeight'] || 'Normal',
      borderColor: attrs['flowable:borderColor'],
      fontStyle: attrs['flowable:fontStyle'] || 'Normal',
      fontColor: attrs['flowable:fontColor'],
      backgroundColor: attrs['flowable:backgroundColor'],
      executionListeners: attrs['flowable:executionListeners']
    });
  }, [element, form]);

  const handleValuesChange = (changedValues: Record<string, unknown>) => {
    if (!element || !modeler) return;
    const modeling = (modeler as { get: (k: string) => any }).get('modeling');
    const bpmnFactory = (modeler as { get: (k: string) => any }).get('bpmnFactory');

    const updates: Record<string, unknown> = {};

    Object.keys(changedValues).forEach((key) => {
      if (key === 'modelId') updates['id'] = changedValues[key];
      else if (key === 'name') updates['name'] = changedValues[key];
      else if (key === 'timerConfiguration') {
        // Update Flowable attribute for persistence/compatibility
        updates['flowable:timerConfiguration'] = changedValues[key];
        // Attempt to map to BPMN TimerEventDefinition.timeDate expression if available
        try {
          const el = element as any;
          const bo = el.businessObject;
          if (Array.isArray(bo.eventDefinitions) && bo.eventDefinitions[0]) {
            const timerDef = bo.eventDefinitions[0];
            const expr = bpmnFactory.create('bpmn:Expression', { body: String(changedValues[key] || '') });
            timerDef.timeDate = expr;
          }
        } catch (_) {
          // noop fallback - attribute is still set
        }
      }
      else if (key === 'documentation') updates['documentation'] = [{ text: changedValues[key] }];
      else if (key === 'jobCategory') updates['flowable:jobCategory'] = changedValues[key];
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

  const handleOpenModal = () => {
    setModalVisible(true);
  };

  const handleCloseModal = () => {
    setModalVisible(false);
  };

  const handleTimerConfigFinish = (config: TimerConfiguration) => {
    setTimerConfig(config);
    // Convert config to timer configuration string
    let timerString = '';
    
    switch (config.timerType) {
      case 'cycle':
        if (config.cycle) {
          const { years = 0, months = 0, days = 0, hours = 0, minutes = 0, seconds = 0, unlimited, numberOfCycles } = config.cycle;
          if (unlimited) {
            timerString = `R/${years}Y${months}M${days}D${hours}H${minutes}M${seconds}S`;
          } else if (numberOfCycles) {
            timerString = `R${numberOfCycles}/${years}Y${months}M${days}D${hours}H${minutes}M${seconds}S`;
          } else {
            timerString = `R/${years}Y${months}M${days}D${hours}H${minutes}M${seconds}S`;
          }
        }
        break;
      case 'duration':
        if (config.duration) {
          const { years = 0, months = 0, days = 0, hours = 0, minutes = 0, seconds = 0 } = config.duration;
          timerString = `P${years}Y${months}M${days}DT${hours}H${minutes}M${seconds}S`;
        }
        break;
      case 'date':
        if (config.date?.dateTime) {
          timerString = config.date.dateTime.toISOString();
        }
        break;
      case 'technical':
        if (config.technical?.expression) {
          timerString = config.technical.expression;
        }
        break;
    }
    
    form.setFieldsValue({ timerConfiguration: timerString });
    handleValuesChange({ timerConfiguration: timerString });
  };

  return (
    <Card title="Timer Intermediate Event Properties" size="small">
      <Form
        form={form}
        layout="vertical"
        onValuesChange={handleValuesChange}
        size="small"
      >
        <Form.Item label="Model Id" name="modelId">
          <Input />
        </Form.Item>

        <Form.Item label="Name" name="name">
          <Input placeholder="<not set>" />
        </Form.Item>

        <Form.Item label="Documentation" name="documentation">
          <Input.TextArea placeholder="<not set>" rows={3} />
        </Form.Item>

        <Form.Item label="Timer configuration" name="timerConfiguration" rules={[{ required: true, message: 'Required' }]}>
          <Space.Compact style={{ width: '100%' }}>
            <Input placeholder="2025-10-31T03:00:00.000Z" readOnly />
            <Button 
              type="primary" 
              icon={<SettingOutlined />} 
              onClick={handleOpenModal}
              style={{ minWidth: 'auto' }}
            >
              Configure
            </Button>
          </Space.Compact>
        </Form.Item>

        <Form.Item label="Job Category" name="jobCategory">
          <Input placeholder="<not set>" />
        </Form.Item>

        <Divider />

        <Form.Item label="Font size" name="fontSize" initialValue="12">
          <Input />
        </Form.Item>

        <Form.Item label="Font weight" name="fontWeight" initialValue="Normal">
          <Select>
            <Select.Option value="Normal">Normal</Select.Option>
            <Select.Option value="Bold">Bold</Select.Option>
          </Select>
        </Form.Item>

        <Form.Item label="Border color" name="borderColor" rules={[{ required: true, message: 'Required' }]}>
          <Input placeholder="*" />
        </Form.Item>

        <Form.Item label="Font style" name="fontStyle" initialValue="Normal">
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

      <TimerConfigurationModal
        visible={modalVisible}
        onClose={handleCloseModal}
        onFinish={handleTimerConfigFinish}
        initialConfig={timerConfig}
      />
    </Card>
  );
};

export default TimerIntermediateEventPanel;


