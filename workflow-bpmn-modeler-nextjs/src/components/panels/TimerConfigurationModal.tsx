'use client';

import React, { useState } from 'react';
import { Modal, Radio, InputNumber, Checkbox, DatePicker, Input, Button, Form, Row, Col, Tooltip, Space } from 'antd';
import { ClockCircleOutlined, InfoCircleOutlined } from '@ant-design/icons';
import dayjs from 'dayjs';

interface TimerConfigurationModalProps {
  visible: boolean;
  onClose: () => void;
  onFinish: (config: TimerConfiguration) => void;
  initialConfig?: TimerConfiguration;
}

export interface TimerConfiguration {
  timerType: 'cycle' | 'duration' | 'date' | 'technical';
  cycle?: {
    years?: number;
    months?: number;
    days?: number;
    hours?: number;
    minutes?: number;
    seconds?: number;
    unlimited?: boolean;
    numberOfCycles?: number;
  };
  duration?: {
    years?: number;
    months?: number;
    days?: number;
    hours?: number;
    minutes?: number;
    seconds?: number;
  };
  date?: {
    dateTime?: dayjs.Dayjs;
  };
  technical?: {
    expression?: string;
  };
}

const TimerConfigurationModal: React.FC<TimerConfigurationModalProps> = ({
  visible,
  onClose,
  onFinish,
  initialConfig
}) => {
  const [form] = Form.useForm();
  const [timerType, setTimerType] = useState<'cycle' | 'duration' | 'date' | 'technical'>(
    initialConfig?.timerType || 'cycle'
  );

  const handleFinish = () => {
    form.validateFields().then((values) => {
      const config: TimerConfiguration = {
        timerType,
        ...values
      };
      onFinish(config);
      onClose();
    });
  };

  const renderCycleFields = () => (
    <div>
      <Row gutter={16}>
        <Col span={8}>
          <Form.Item label="Years" name={['cycle', 'years']}>
            <InputNumber min={0} style={{ width: '100%' }} />
          </Form.Item>
        </Col>
        <Col span={8}>
          <Form.Item label="Months" name={['cycle', 'months']}>
            <InputNumber min={0} max={11} style={{ width: '100%' }} />
          </Form.Item>
        </Col>
        <Col span={8}>
          <Form.Item label="Days" name={['cycle', 'days']}>
            <InputNumber min={0} max={30} style={{ width: '100%' }} />
          </Form.Item>
        </Col>
      </Row>
      <Row gutter={16}>
        <Col span={8}>
          <Form.Item label="Hours" name={['cycle', 'hours']}>
            <InputNumber min={0} max={23} style={{ width: '100%' }} />
          </Form.Item>
        </Col>
        <Col span={8}>
          <Form.Item label="Minutes" name={['cycle', 'minutes']}>
            <InputNumber min={0} max={59} style={{ width: '100%' }} />
          </Form.Item>
        </Col>
        <Col span={8}>
          <Form.Item label="Seconds" name={['cycle', 'seconds']}>
            <InputNumber min={0} max={59} style={{ width: '100%' }} />
          </Form.Item>
        </Col>
      </Row>
      <Row gutter={16}>
        <Col span={12}>
          <Form.Item name={['cycle', 'unlimited']} valuePropName="checked">
            <Checkbox>Unlimited cycles</Checkbox>
          </Form.Item>
        </Col>
        <Col span={12}>
          <Form.Item label="Number of cycles" name={['cycle', 'numberOfCycles']}>
            <InputNumber min={1} style={{ width: '100%' }} />
          </Form.Item>
        </Col>
      </Row>
    </div>
  );

  const renderDurationFields = () => (
    <div>
      <Row gutter={16}>
        <Col span={8}>
          <Form.Item label="Years" name={['duration', 'years']}>
            <InputNumber min={0} style={{ width: '100%' }} />
          </Form.Item>
        </Col>
        <Col span={8}>
          <Form.Item label="Months" name={['duration', 'months']}>
            <InputNumber min={0} max={11} style={{ width: '100%' }} />
          </Form.Item>
        </Col>
        <Col span={8}>
          <Form.Item label="Days" name={['duration', 'days']}>
            <InputNumber min={0} max={30} style={{ width: '100%' }} />
          </Form.Item>
        </Col>
      </Row>
      <Row gutter={16}>
        <Col span={8}>
          <Form.Item label="Hours" name={['duration', 'hours']}>
            <InputNumber min={0} max={23} style={{ width: '100%' }} />
          </Form.Item>
        </Col>
        <Col span={8}>
          <Form.Item label="Minutes" name={['duration', 'minutes']}>
            <InputNumber min={0} max={59} style={{ width: '100%' }} />
          </Form.Item>
        </Col>
        <Col span={8}>
          <Form.Item label="Seconds" name={['duration', 'seconds']}>
            <InputNumber min={0} max={59} style={{ width: '100%' }} />
          </Form.Item>
        </Col>
      </Row>
    </div>
  );

  const renderDateFields = () => (
    <div>
      <Form.Item label="Date and Time" name={['date', 'dateTime']}>
        <DatePicker
          showTime
          format="YYYY-MM-DD HH:mm:ss"
          style={{ width: '100%' }}
          placeholder="Select date and time"
        />
      </Form.Item>
    </div>
  );

  const renderTechnicalFields = () => (
    <div>
      <Form.Item 
        label="Technical Expression" 
        name={['technical', 'expression']}
        tooltip="Enter technical timer expression (e.g., PT5M for 5 minutes, R/PT1H for every hour)"
      >
        <Input.TextArea 
          rows={3} 
          placeholder="Enter technical timer expression"
        />
      </Form.Item>
    </div>
  );

  const getTimerTypeDescription = (type: string) => {
    const descriptions = {
      cycle: 'Configure repeating cycles with specific intervals',
      duration: 'Set a fixed duration before the timer fires',
      date: 'Set a specific date and time when the timer will fire',
      technical: 'Use technical expressions for advanced timer configuration'
    };
    return descriptions[type as keyof typeof descriptions] || '';
  };

  return (
    <Modal
      title={
        <Space>
          <ClockCircleOutlined />
          Timer Intermediate Event
        </Space>
      }
      open={visible}
      onCancel={onClose}
      width={800}
      style={{ top: 20 }}
      footer={[
        <Button key="cancel" onClick={onClose}>
          Cancel
        </Button>,
        <Button key="finish" type="primary" onClick={handleFinish}>
          Finish
        </Button>
      ]}
    >
      <Form
        form={form}
        layout="vertical"
        initialValues={initialConfig}
        onValuesChange={(changedValues) => {
          if (changedValues.timerType) {
            setTimerType(changedValues.timerType);
          }
        }}
      >
        <Form.Item label="Timer Type" name="timerType" required>
          <Radio.Group 
            value={timerType} 
            onChange={(e) => setTimerType(e.target.value)}
            style={{ width: '100%' }}
          >
            <Space direction="vertical" style={{ width: '100%' }}>
              <Radio value="cycle">
                <Space>
                  Cycle
                  <Tooltip title={getTimerTypeDescription('cycle')}>
                    <InfoCircleOutlined style={{ color: '#1890ff' }} />
                  </Tooltip>
                </Space>
              </Radio>
              <Radio value="duration">
                <Space>
                  Duration
                  <Tooltip title={getTimerTypeDescription('duration')}>
                    <InfoCircleOutlined style={{ color: '#1890ff' }} />
                  </Tooltip>
                </Space>
              </Radio>
              <Radio value="date">
                <Space>
                  Date
                  <Tooltip title={getTimerTypeDescription('date')}>
                    <InfoCircleOutlined style={{ color: '#1890ff' }} />
                  </Tooltip>
                </Space>
              </Radio>
              <Radio value="technical">
                <Space>
                  Technical
                  <Tooltip title={getTimerTypeDescription('technical')}>
                    <InfoCircleOutlined style={{ color: '#1890ff' }} />
                  </Tooltip>
                </Space>
              </Radio>
            </Space>
          </Radio.Group>
        </Form.Item>

        <div style={{ marginTop: 24 }}>
          {timerType === 'cycle' && renderCycleFields()}
          {timerType === 'duration' && renderDurationFields()}
          {timerType === 'date' && renderDateFields()}
          {timerType === 'technical' && renderTechnicalFields()}
        </div>
      </Form>
    </Modal>
  );
};

export default TimerConfigurationModal;
