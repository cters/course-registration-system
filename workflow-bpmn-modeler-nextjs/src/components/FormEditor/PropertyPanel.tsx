'use client';

import React, { useState, useEffect } from 'react';
import { 
  Card, 
  Typography, 
  Form, 
  Input, 
  InputNumber, 
  Select, 
  Switch, 
  Button, 
  Space, 
  Divider, 
  DatePicker, 
  ColorPicker,
  Slider,
  Radio,
  Checkbox,
  Upload,
  message,
  Tabs,
  Collapse,
  List,
  Tag,
  Tooltip,
  Row,
  Col
} from 'antd';
import { 
  EditOutlined, 
  SaveOutlined, 
  CloseOutlined, 
  PlusOutlined, 
  DeleteOutlined,
  InfoCircleOutlined,
  SettingOutlined,
  SearchOutlined,
  CheckCircleOutlined,
  ExclamationCircleOutlined
} from '@ant-design/icons';
import { PropertyPanelProps, FormElement } from './types';

const { Title, Text, Paragraph } = Typography;
const { TextArea } = Input;
const { Option } = Select;
const { Panel } = Collapse;
const { TabPane } = Tabs;

const PropertyPanel: React.FC<PropertyPanelProps> = ({
  selectedElement,
  onUpdateElement,
  modelId,
  modelName
}) => {
  const [form] = Form.useForm();
  const [activeTab, setActiveTab] = useState('general');

  useEffect(() => {
    if (selectedElement) {
      form.setFieldsValue(selectedElement.properties);
    } else {
      form.resetFields();
    }
  }, [selectedElement, form]);

  const handlePropertyChange = (changedValues: any, allValues: any) => {
    if (selectedElement) {
      onUpdateElement(selectedElement.id, {
        properties: { ...selectedElement.properties, ...changedValues }
      });
    }
  };

  const renderGeneralProperties = () => {
    if (!selectedElement) {
      return (
        <div style={{ textAlign: 'center', padding: '40px 20px' }}>
          <Text type="secondary">Select an element to configure its properties</Text>
        </div>
      );
    }

    return (
      <Form
        form={form}
        layout="vertical"
        onValuesChange={handlePropertyChange}
        initialValues={selectedElement.properties}
        preserve={false}
      >
        <Card size="small" title="Common" style={{ marginBottom: 16 }}>
          <Form.Item label="Model Key" required>
            <Input value={modelId} disabled />
          </Form.Item>
          
          <Form.Item label="Name" required>
            <Input 
              value={selectedElement.name}
              onChange={(e) => onUpdateElement(selectedElement.id, { name: e.target.value })}
            />
          </Form.Item>
          
          <Form.Item label="Creation date">
            <Input value={new Date().toLocaleString()} disabled />
          </Form.Item>
          
          <Form.Item label="Modification date">
            <Input value={new Date().toLocaleString()} disabled />
          </Form.Item>
        </Card>

        <Card size="small" title="Element Properties" style={{ marginBottom: 16 }}>
          {renderElementSpecificProperties()}
        </Card>

        <Card size="small" title="Other">
          <Form.Item name="required" valuePropName="checked">
            <Switch checkedChildren="Required" unCheckedChildren="Optional" />
          </Form.Item>
          
          <Form.Item name="disabled" valuePropName="checked">
            <Switch checkedChildren="Disabled" unCheckedChildren="Enabled" />
          </Form.Item>
          
          <Form.Item name="visible" valuePropName="checked">
            <Switch checkedChildren="Visible" unCheckedChildren="Hidden" />
          </Form.Item>
        </Card>

        <Card size="small" title="Model hierarchy">
          <Collapse size="small">
            <Panel header="Form Elements" key="1">
              <List
                size="small"
                dataSource={[
                  { name: 'form chon dot dang ky', type: 'form' },
                  { name: 'Soan Danh Sach Khoa Hoc', type: 'form' },
                  { name: 'Hau Kiem Cac Dieu Kien Mon Hoc', type: 'data-table' },
                  { name: modelName, type: 'form' }
                ]}
                renderItem={(item: any) => (
                  <List.Item>
                    <Space>
                      <Tag color="blue">{item.type}</Tag>
                      <Text>{item.name}</Text>
                    </Space>
                  </List.Item>
                )}
              />
            </Panel>
          </Collapse>
        </Card>
      </Form>
    );
  };

  const renderElementSpecificProperties = () => {
    if (!selectedElement) return null;

    const { type, properties } = selectedElement;

    switch (type) {
      // Data Entry Properties
      case 'text':
      case 'number':
      case 'decimal':
      case 'email':
        return (
          <>
            <Form.Item name="label" label="Label">
              <Input />
            </Form.Item>
            <Form.Item name="placeholder" label="Placeholder">
              <Input />
            </Form.Item>
            <Form.Item name="required" valuePropName="checked" label="Required">
              <Switch />
            </Form.Item>
          </>
        );

      case 'date':
        return (
          <>
            <Form.Item name="label" label="Label">
              <Input />
            </Form.Item>
            <Form.Item name="required" valuePropName="checked" label="Required">
              <Switch />
            </Form.Item>
            <Form.Item name="format" label="Date Format">
              <Select defaultValue="YYYY-MM-DD">
                <Option value="YYYY-MM-DD">YYYY-MM-DD</Option>
                <Option value="MM/DD/YYYY">MM/DD/YYYY</Option>
                <Option value="DD/MM/YYYY">DD/MM/YYYY</Option>
              </Select>
            </Form.Item>
          </>
        );

      case 'multiline-text':
        return (
          <>
            <Form.Item name="label" label="Label">
              <Input />
            </Form.Item>
            <Form.Item name="placeholder" label="Placeholder">
              <Input />
            </Form.Item>
            <Form.Item name="rows" label="Rows">
              <InputNumber min={1} max={10} />
            </Form.Item>
            <Form.Item name="required" valuePropName="checked" label="Required">
              <Switch />
            </Form.Item>
          </>
        );

      case 'rich-text':
        return (
          <>
            <Form.Item name="label" label="Label">
              <Input />
            </Form.Item>
            <Form.Item name="required" valuePropName="checked" label="Required">
              <Switch />
            </Form.Item>
            <Form.Item name="toolbar" label="Toolbar">
              <Checkbox.Group>
                <Checkbox value="bold">Bold</Checkbox>
                <Checkbox value="italic">Italic</Checkbox>
                <Checkbox value="underline">Underline</Checkbox>
                <Checkbox value="list">List</Checkbox>
              </Checkbox.Group>
            </Form.Item>
          </>
        );

      case 'password':
        return (
          <>
            <Form.Item name="label" label="Label">
              <Input />
            </Form.Item>
            <Form.Item name="placeholder" label="Placeholder">
              <Input />
            </Form.Item>
            <Form.Item name="required" valuePropName="checked" label="Required">
              <Switch />
            </Form.Item>
            <Form.Item name="showPassword" valuePropName="checked" label="Show Password">
              <Switch />
            </Form.Item>
          </>
        );

      case 'attachment':
        return (
          <>
            <Form.Item name="label" label="Label">
              <Input />
            </Form.Item>
            <Form.Item name="multiple" valuePropName="checked" label="Multiple Files">
              <Switch />
            </Form.Item>
            <Form.Item name="accept" label="Accepted File Types">
              <Select mode="tags" placeholder="e.g., .pdf, .doc, .jpg">
                <Option value=".pdf">PDF</Option>
                <Option value=".doc">Word</Option>
                <Option value=".jpg">JPEG</Option>
                <Option value=".png">PNG</Option>
              </Select>
            </Form.Item>
            <Form.Item name="maxSize" label="Max File Size (MB)">
              <InputNumber min={1} max={100} />
            </Form.Item>
          </>
        );

      case 'text-list':
        return (
          <>
            <Form.Item name="label" label="Label">
              <Input />
            </Form.Item>
            <Form.Item name="options" label="Options">
              <Select mode="tags" placeholder="Add options">
                <Option value="Option 1">Option 1</Option>
                <Option value="Option 2">Option 2</Option>
              </Select>
            </Form.Item>
            <Form.Item name="required" valuePropName="checked" label="Required">
              <Switch />
            </Form.Item>
          </>
        );

      // Selection Properties
      case 'radio-buttons':
      case 'checkbox-group':
        return (
          <>
            <Form.Item name="label" label="Label">
              <Input />
            </Form.Item>
            <Form.Item name="options" label="Options">
              <Select mode="tags" placeholder="Add options">
                <Option value="Option 1">Option 1</Option>
                <Option value="Option 2">Option 2</Option>
              </Select>
            </Form.Item>
            <Form.Item name="required" valuePropName="checked" label="Required">
              <Switch />
            </Form.Item>
            <Form.Item name="direction" label="Direction">
              <Radio.Group>
                <Radio value="vertical">Vertical</Radio>
                <Radio value="horizontal">Horizontal</Radio>
              </Radio.Group>
            </Form.Item>
          </>
        );

      case 'switch':
        return (
          <>
            <Form.Item name="label" label="Label">
              <Input />
            </Form.Item>
            <Form.Item name="checked" valuePropName="checked" label="Default State">
              <Switch />
            </Form.Item>
            <Form.Item name="required" valuePropName="checked" label="Required">
              <Switch />
            </Form.Item>
          </>
        );

      case 'slider':
        return (
          <>
            <Form.Item name="label" label="Label">
              <Input />
            </Form.Item>
            <Form.Item name="min" label="Minimum Value">
              <InputNumber />
            </Form.Item>
            <Form.Item name="max" label="Maximum Value">
              <InputNumber />
            </Form.Item>
            <Form.Item name="step" label="Step">
              <InputNumber min={0.1} step={0.1} />
            </Form.Item>
            <Form.Item name="value" label="Default Value">
              <InputNumber />
            </Form.Item>
          </>
        );

      case 'select-single':
        return (
          <>
            <Card size="small" title="Basics" style={{ marginBottom: 16 }}>
              <Form.Item name="id" label="ID" rules={[{ required: true, message: 'ID is required' }]}>
                <Input />
              </Form.Item>
              <Form.Item name="label" label="Label">
                <Input />
              </Form.Item>
              <Form.Item name="labelPosition" label="Label Position">
                <Select>
                  <Option value="top">Top</Option>
                  <Option value="left">Left</Option>
                  <Option value="right">Right</Option>
                  <Option value="hidden">Hidden</Option>
                </Select>
              </Form.Item>
              <Form.Item name="labelTooltip" label="Label tooltip">
                <Input />
              </Form.Item>
              <Form.Item name="documentation" label="Documentation">
                <TextArea rows={2} />
              </Form.Item>
              <Form.Item name="value" label="Value" rules={[{ required: true, message: 'Value is required' }]}>
                <Input placeholder="e.g., {{PeriodID}}" />
              </Form.Item>
              <Form.Item name="defaultValue" label="Default value">
                <Input />
              </Form.Item>
              <Form.Item name="placeholder" label="Placeholder">
                <Input />
              </Form.Item>
              <Form.Item name="tabIndex" label="Tab Index">
                <InputNumber />
              </Form.Item>
              <Form.Item name="events" label="Events">
                <TextArea rows={2} />
              </Form.Item>
              <Form.Item name="enableAutocomplete" valuePropName="checked" label="Enable autocomplete">
                <Switch />
              </Form.Item>
              <Form.Item name="invalidSelection" label="Invalid selection">
                <Input />
              </Form.Item>
              <Form.Item name="required" valuePropName="checked" label="Required">
                <Switch />
              </Form.Item>
              <Form.Item name="validationPanelDisplay" label="Validation Panel Display">
                <Select>
                  <Option value="show">Show</Option>
                  <Option value="hide">Hide</Option>
                </Select>
              </Form.Item>
              <Form.Item name="customValidations" label="Custom validations">
                <TextArea rows={2} />
              </Form.Item>
            </Card>

            <Card size="small" title="Data Source" style={{ marginBottom: 16 }}>
              <Form.Item name="dataSource" label="Data source">
                <Select>
                  <Option value="REST">REST</Option>
                  <Option value="Static">Static</Option>
                </Select>
              </Form.Item>
              <Form.Item name="queryUrl" label="Query URL" rules={[{ required: true, message: 'Query URL is required' }]}>
                <Input />
              </Form.Item>
              <Form.Item name="lookupUrl" label="Lookup URL" rules={[{ required: true, message: 'Lookup URL is required' }]}>
                <Input />
              </Form.Item>
              <Form.Item name="path" label="Path">
                <Input />
              </Form.Item>
              <Form.Item name="clientSideFilter" valuePropName="checked" label="Client side filter">
                <Switch />
              </Form.Item>
              <Form.Item name="queryParameters" label="Query Parameters">
                <TextArea rows={2} />
              </Form.Item>
              <Form.Item name="format" label="Format">
                <Input />
              </Form.Item>
              <Form.Item name="storage" label="Storage" rules={[{ required: true, message: 'Storage is required' }]}>
                <Select>
                  <Option value="ID">ID</Option>
                  <Option value="VALUE">VALUE</Option>
                  <Option value="OBJECT">OBJECT</Option>
                </Select>
              </Form.Item>
              <Form.Item name="mapTo" label="Map to" rules={[{ required: true, message: 'Map to is required' }]}>
                <Input />
              </Form.Item>
            </Card>

            <Card size="small" title="Navigation & Display" style={{ marginBottom: 16 }}>
              <Form.Item name="navigationUrl" label="Navigation URL">
                <Input />
              </Form.Item>
              <Form.Item name="target" label="Target">
                <Select>
                  <Option value="_blank">_blank</Option>
                  <Option value="_self">_self</Option>
                </Select>
              </Form.Item>
              <Form.Item name="ignored" valuePropName="checked" label="Ignored">
                <Switch />
              </Form.Item>
              <Form.Item name="visible" valuePropName="checked" label="Visible">
                <Switch />
              </Form.Item>
              <Form.Item name="enabled" valuePropName="checked" label="Enabled">
                <Switch />
              </Form.Item>
              <Form.Item name="description" label="Description">
                <TextArea rows={2} />
              </Form.Item>
              <Form.Item name="styleClass" label="Style class">
                <Input />
              </Form.Item>
            </Card>

            <Card size="small" title="Options">
              <Form.Item name="options" label="Options">
                <Select mode="tags" placeholder="Add options">
                  <Option value="Option 1">Option 1</Option>
                  <Option value="Option 2">Option 2</Option>
                </Select>
              </Form.Item>
            </Card>
          </>
        );

      case 'select-multiple':
        return (
          <>
            <Form.Item name="label" label="Label">
              <Input />
            </Form.Item>
            <Form.Item name="options" label="Options">
              <Select mode="tags" placeholder="Add options">
                <Option value="Option 1">Option 1</Option>
                <Option value="Option 2">Option 2</Option>
              </Select>
            </Form.Item>
            <Form.Item name="required" valuePropName="checked" label="Required">
              <Switch />
            </Form.Item>
            <Form.Item name="searchable" valuePropName="checked" label="Searchable">
              <Switch />
            </Form.Item>
            <Form.Item name="clearable" valuePropName="checked" label="Clearable">
              <Switch />
            </Form.Item>
          </>
        );

      case 'person':
      case 'group-of-people':
        return (
          <>
            <Form.Item name="label" label="Label">
              <Input />
            </Form.Item>
            <Form.Item name="required" valuePropName="checked" label="Required">
              <Switch />
            </Form.Item>
            <Form.Item name="multiple" valuePropName="checked" label="Multiple Selection">
              <Switch />
            </Form.Item>
            <Form.Item name="searchable" valuePropName="checked" label="Searchable">
              <Switch />
            </Form.Item>
          </>
        );

      case 'button':
      case 'rest-button':
      case 'expression-button':
      case 'outcome-button':
        return (
          <>
            <Form.Item name="label" label="Button Text">
              <Input />
            </Form.Item>
            <Form.Item name="type" label="Button Type">
              <Select>
                <Option value="primary">Primary</Option>
                <Option value="default">Default</Option>
                <Option value="dashed">Dashed</Option>
                <Option value="link">Link</Option>
              </Select>
            </Form.Item>
            <Form.Item name="size" label="Button Size">
              <Select>
                <Option value="small">Small</Option>
                <Option value="middle">Middle</Option>
                <Option value="large">Large</Option>
              </Select>
            </Form.Item>
            <Form.Item name="disabled" valuePropName="checked" label="Disabled">
              <Switch />
            </Form.Item>
          </>
        );

      // Display Properties
      case 'text-display':
        return (
          <>
            <Form.Item name="text" label="Text Content">
              <TextArea rows={3} />
            </Form.Item>
            <Form.Item name="fontSize" label="Font Size">
              <InputNumber min={8} max={72} />
            </Form.Item>
            <Form.Item name="fontWeight" label="Font Weight">
              <Select>
                <Option value="normal">Normal</Option>
                <Option value="bold">Bold</Option>
                <Option value="lighter">Lighter</Option>
              </Select>
            </Form.Item>
            <Form.Item name="color" label="Text Color">
              <Input type="color" />
            </Form.Item>
          </>
        );

      case 'html-display':
        return (
          <>
            <Form.Item name="html" label="HTML Content">
              <TextArea rows={6} />
            </Form.Item>
            <Form.Item name="sanitize" valuePropName="checked" label="Sanitize HTML">
              <Switch />
            </Form.Item>
          </>
        );

      case 'image':
        return (
          <>
            <Form.Item name="src" label="Image Source">
              <Input />
            </Form.Item>
            <Form.Item name="alt" label="Alt Text">
              <Input />
            </Form.Item>
            <Form.Item name="width" label="Width">
              <InputNumber />
            </Form.Item>
            <Form.Item name="height" label="Height">
              <InputNumber />
            </Form.Item>
            <Form.Item name="fit" label="Object Fit">
              <Select>
                <Option value="cover">Cover</Option>
                <Option value="contain">Contain</Option>
                <Option value="fill">Fill</Option>
              </Select>
            </Form.Item>
          </>
        );

      case 'data-table':
        return (
          <>
            <Form.Item name="columns" label="Columns">
              <Select mode="tags" placeholder="Add columns">
                <Option value="Column 1">Column 1</Option>
                <Option value="Column 2">Column 2</Option>
              </Select>
            </Form.Item>
            <Form.Item name="pagination" valuePropName="checked" label="Pagination">
              <Switch />
            </Form.Item>
            <Form.Item name="pageSize" label="Page Size">
              <InputNumber min={5} max={100} />
            </Form.Item>
            <Form.Item name="sortable" valuePropName="checked" label="Sortable">
              <Switch />
            </Form.Item>
            <Form.Item name="filterable" valuePropName="checked" label="Filterable">
              <Switch />
            </Form.Item>
          </>
        );

      case 'alert':
        return (
          <>
            <Form.Item name="message" label="Alert Message">
              <TextArea rows={2} />
            </Form.Item>
            <Form.Item name="type" label="Alert Type">
              <Select>
                <Option value="success">Success</Option>
                <Option value="info">Info</Option>
                <Option value="warning">Warning</Option>
                <Option value="error">Error</Option>
              </Select>
            </Form.Item>
            <Form.Item name="showIcon" valuePropName="checked" label="Show Icon">
              <Switch />
            </Form.Item>
            <Form.Item name="closable" valuePropName="checked" label="Closable">
              <Switch />
            </Form.Item>
          </>
        );

      // Container Properties
      case 'panel':
        return (
          <>
            <Form.Item name="title" label="Panel Title">
              <Input />
            </Form.Item>
            <Form.Item name="collapsible" valuePropName="checked" label="Collapsible">
              <Switch />
            </Form.Item>
            <Form.Item name="bordered" valuePropName="checked" label="Bordered">
              <Switch />
            </Form.Item>
            <Form.Item name="shadow" label="Shadow">
              <Select>
                <Option value="none">None</Option>
                <Option value="small">Small</Option>
                <Option value="medium">Medium</Option>
                <Option value="large">Large</Option>
              </Select>
            </Form.Item>
          </>
        );

      case 'tabs':
        return (
          <>
            <Form.Item name="tabs" label="Tab Items">
              <Select mode="tags" placeholder="Add tabs">
                <Option value="Tab 1">Tab 1</Option>
                <Option value="Tab 2">Tab 2</Option>
              </Select>
            </Form.Item>
            <Form.Item name="activeKey" label="Default Active Tab">
              <Input />
            </Form.Item>
            <Form.Item name="animated" valuePropName="checked" label="Animated">
              <Switch />
            </Form.Item>
            <Form.Item name="centered" valuePropName="checked" label="Centered">
              <Switch />
            </Form.Item>
          </>
        );

      case 'accordion':
        return (
          <>
            <Form.Item name="panels" label="Panel Items">
              <Select mode="tags" placeholder="Add panels">
                <Option value="Panel 1">Panel 1</Option>
                <Option value="Panel 2">Panel 2</Option>
              </Select>
            </Form.Item>
            <Form.Item name="multiple" valuePropName="checked" label="Multiple Panels Open">
              <Switch />
            </Form.Item>
            <Form.Item name="ghost" valuePropName="checked" label="Ghost Mode">
              <Switch />
            </Form.Item>
          </>
        );

      // Flowable Work Properties
      case 'data-object-select':
      case 'service-model-select':
        return (
          <>
            <Form.Item name="label" label="Label">
              <Input />
            </Form.Item>
            <Form.Item name="required" valuePropName="checked" label="Required">
              <Switch />
            </Form.Item>
            <Form.Item name="multiple" valuePropName="checked" label="Multiple Selection">
              <Switch />
            </Form.Item>
            <Form.Item name="searchable" valuePropName="checked" label="Searchable">
              <Switch />
            </Form.Item>
            <Form.Item name="filter" label="Filter Expression">
              <TextArea rows={2} />
            </Form.Item>
          </>
        );

      case 'task-list':
      case 'process-list':
      case 'case-list':
        return (
          <>
            <Form.Item name="filter" label="Filter">
              <Select>
                <Option value="all">All</Option>
                <Option value="active">Active</Option>
                <Option value="completed">Completed</Option>
                <Option value="pending">Pending</Option>
              </Select>
            </Form.Item>
            <Form.Item name="sortBy" label="Sort By">
              <Select>
                <Option value="name">Name</Option>
                <Option value="date">Date</Option>
                <Option value="status">Status</Option>
              </Select>
            </Form.Item>
            <Form.Item name="sortOrder" label="Sort Order">
              <Select>
                <Option value="asc">Ascending</Option>
                <Option value="desc">Descending</Option>
              </Select>
            </Form.Item>
            <Form.Item name="pageSize" label="Page Size">
              <InputNumber min={5} max={100} />
            </Form.Item>
          </>
        );

      case 'chart':
        return (
          <>
            <Form.Item name="title" label="Chart Title">
              <Input />
            </Form.Item>
            <Form.Item name="type" label="Chart Type">
              <Select>
                <Option value="bar">Bar Chart</Option>
                <Option value="line">Line Chart</Option>
                <Option value="pie">Pie Chart</Option>
                <Option value="area">Area Chart</Option>
              </Select>
            </Form.Item>
            <Form.Item name="width" label="Width">
              <InputNumber />
            </Form.Item>
            <Form.Item name="height" label="Height">
              <InputNumber />
            </Form.Item>
            <Form.Item name="showLegend" valuePropName="checked" label="Show Legend">
              <Switch />
            </Form.Item>
          </>
        );

      default:
        return (
          <div>
            <Text type="secondary">No specific properties for this element type.</Text>
          </div>
        );
    }
  };

  const renderValidationProperties = () => {
    if (!selectedElement) return null;

    return (
      <Form
        form={form}
        layout="vertical"
        onValuesChange={handlePropertyChange}
        preserve={false}
      >
        <Card size="small" title="Validation Rules">
          <Form.Item name="required" valuePropName="checked" label="Required Field">
            <Switch />
          </Form.Item>
          
          <Form.Item name="minLength" label="Minimum Length">
            <InputNumber min={0} />
          </Form.Item>
          
          <Form.Item name="maxLength" label="Maximum Length">
            <InputNumber min={0} />
          </Form.Item>
          
          <Form.Item name="pattern" label="Pattern (Regex)">
            <Input placeholder="e.g., ^[a-zA-Z0-9]+$" />
          </Form.Item>
          
          <Form.Item name="customValidation" label="Custom Validation">
            <TextArea rows={3} placeholder="JavaScript validation function" />
          </Form.Item>
        </Card>

        <Card size="small" title="Error Messages">
          <Form.Item name="requiredMessage" label="Required Error Message">
            <Input placeholder="This field is required" />
          </Form.Item>
          
          <Form.Item name="patternMessage" label="Pattern Error Message">
            <Input placeholder="Invalid format" />
          </Form.Item>
          
          <Form.Item name="customMessage" label="Custom Error Message">
            <Input placeholder="Custom validation error" />
          </Form.Item>
        </Card>
      </Form>
    );
  };

  const renderStylingProperties = () => {
    if (!selectedElement) return null;

    return (
      <Form
        form={form}
        layout="vertical"
        onValuesChange={handlePropertyChange}
        preserve={false}
      >
        <Card size="small" title="Layout">
          <Row gutter={16}>
            <Col span={12}>
              <Form.Item name="width" label="Width">
                <InputNumber style={{ width: '100%' }} />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item name="height" label="Height">
                <InputNumber style={{ width: '100%' }} />
              </Form.Item>
            </Col>
          </Row>
          
          <Form.Item name="margin" label="Margin">
            <Input placeholder="e.g., 10px 5px" />
          </Form.Item>
          
          <Form.Item name="padding" label="Padding">
            <Input placeholder="e.g., 10px 5px" />
          </Form.Item>
        </Card>

        <Card size="small" title="Colors">
          <Form.Item name="backgroundColor" label="Background Color">
            <Input type="color" />
          </Form.Item>
          
          <Form.Item name="borderColor" label="Border Color">
            <Input type="color" />
          </Form.Item>
          
          <Form.Item name="textColor" label="Text Color">
            <Input type="color" />
          </Form.Item>
        </Card>

        <Card size="small" title="Typography">
          <Form.Item name="fontSize" label="Font Size">
            <InputNumber min={8} max={72} style={{ width: '100%' }} />
          </Form.Item>
          
          <Form.Item name="fontWeight" label="Font Weight">
            <Select>
              <Option value="normal">Normal</Option>
              <Option value="bold">Bold</Option>
              <Option value="lighter">Lighter</Option>
            </Select>
          </Form.Item>
          
          <Form.Item name="textAlign" label="Text Alignment">
            <Select>
              <Option value="left">Left</Option>
              <Option value="center">Center</Option>
              <Option value="right">Right</Option>
            </Select>
          </Form.Item>
        </Card>
      </Form>
    );
  };

  const renderDataProperties = () => {
    if (!selectedElement) return null;

    return (
      <Form
        form={form}
        layout="vertical"
        onValuesChange={handlePropertyChange}
        preserve={false}
      >
        <Card size="small" title="Data Binding">
          <Form.Item name="dataField" label="Data Field">
            <Input placeholder="e.g., user.name" />
          </Form.Item>
          
          <Form.Item name="dataSource" label="Data Source">
            <Select>
              <Option value="form">Form Data</Option>
              <Option value="api">API Response</Option>
              <Option value="local">Local Storage</Option>
              <Option value="session">Session Storage</Option>
            </Select>
          </Form.Item>
          
          <Form.Item name="defaultValue" label="Default Value">
            <Input />
          </Form.Item>
        </Card>

        <Card size="small" title="Events">
          <Form.Item name="onChange" label="On Change">
            <TextArea rows={2} placeholder="JavaScript function" />
          </Form.Item>
          
          <Form.Item name="onClick" label="On Click">
            <TextArea rows={2} placeholder="JavaScript function" />
          </Form.Item>
          
          <Form.Item name="onFocus" label="On Focus">
            <TextArea rows={2} placeholder="JavaScript function" />
          </Form.Item>
        </Card>
      </Form>
    );
  };

  return (
    <div style={{ padding: '16px' }}>
      <Title level={4} style={{ marginBottom: '16px' }}>
        {selectedElement ? `${selectedElement.name} - Properties` : 'Form - General'}
      </Title>
      
      <Tabs 
        activeKey={activeTab} 
        onChange={setActiveTab}
        items={[
          {
            key: 'general',
            label: (
              <span>
                <SettingOutlined />
                General
              </span>
            ),
            children: renderGeneralProperties()
          },
          {
            key: 'validation',
            label: (
              <span>
                <CheckCircleOutlined />
                Validation
              </span>
            ),
            children: renderValidationProperties()
          },
          {
            key: 'styling',
            label: (
              <span>
                <ExclamationCircleOutlined />
                Styling
              </span>
            ),
            children: renderStylingProperties()
          },
          {
            key: 'data',
            label: (
              <span>
                <SearchOutlined />
                Data
              </span>
            ),
            children: renderDataProperties()
          }
        ]}
      />
    </div>
  );
};

export default PropertyPanel;
