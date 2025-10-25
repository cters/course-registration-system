'use client';

import React from 'react';
import { 
  Input, 
  InputNumber, 
  DatePicker, 
  Select, 
  Radio, 
  Checkbox, 
  Switch, 
  Slider, 
  Button, 
  Typography, 
  Space, 
  Divider,
  Card,
  Image,
  Alert,
  Table,
  Tabs,
  Collapse,
  Steps,
  Upload,
  Rate,
  Progress,
  Tag,
  Badge,
  Tooltip,
  List,
  Avatar,
  Empty
} from 'antd';
import { 
  UserOutlined, 
  TeamOutlined, 
  LinkOutlined, 
  FilePdfOutlined, 
  PictureOutlined,
  DatabaseOutlined,
  SettingOutlined,
  PlayCircleOutlined,
  CloudOutlined,
  RobotOutlined,
  PlusCircleOutlined,
  SearchOutlined,
  EyeOutlined,
  ThunderboltOutlined
} from '@ant-design/icons';
import { FormElement } from './types';

const { Text, Title, Paragraph } = Typography;
const { TextArea } = Input;
const { Option } = Select;
const { Panel } = Collapse;
const { TabPane } = Tabs;

interface FormElementRendererProps {
  element: FormElement;
  onUpdate: (updates: Partial<FormElement>) => void;
}

const FormElementRenderer: React.FC<FormElementRendererProps> = ({ element, onUpdate }) => {
  const { type, properties } = element;

  const renderDataEntryElement = () => {
    switch (type) {
      case 'text':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <Input 
              placeholder={properties.placeholder} 
              disabled 
              style={{ marginTop: 4 }}
            />
          </div>
        );
      
      case 'number':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <InputNumber 
              placeholder={properties.placeholder} 
              disabled 
              style={{ marginTop: 4, width: '100%' }}
            />
          </div>
        );
      
      case 'decimal':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <InputNumber 
              placeholder={properties.placeholder} 
              precision={properties.precision || 2}
              disabled 
              style={{ marginTop: 4, width: '100%' }}
            />
          </div>
        );
      
      case 'date':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <DatePicker 
              disabled 
              style={{ marginTop: 4, width: '100%' }}
            />
          </div>
        );
      
      case 'multiline-text':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <TextArea 
              placeholder={properties.placeholder} 
              rows={properties.rows || 3}
              disabled 
              style={{ marginTop: 4 }}
            />
          </div>
        );
      
      case 'rich-text':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <div 
              style={{ 
                border: '1px solid #d9d9d9', 
                borderRadius: '4px', 
                padding: '8px', 
                marginTop: 4,
                minHeight: '60px',
                backgroundColor: '#fafafa'
              }}
            >
              <Text type="secondary">Rich text editor</Text>
            </div>
          </div>
        );
      
      case 'password':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <Input.Password 
              placeholder={properties.placeholder} 
              disabled 
              style={{ marginTop: 4 }}
            />
          </div>
        );
      
      case 'attachment':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <Upload disabled style={{ marginTop: 4 }}>
              <Button icon={<Upload />}>Upload File</Button>
            </Upload>
          </div>
        );
      
      case 'text-list':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <Select 
              placeholder="Select option" 
              disabled 
              style={{ marginTop: 4, width: '100%' }}
            >
              {(properties.options || []).map((option: string, index: number) => (
                <Option key={index} value={option}>{option}</Option>
              ))}
            </Select>
          </div>
        );
      
      case 'email':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <Input 
              type="email"
              placeholder={properties.placeholder} 
              disabled 
              style={{ marginTop: 4 }}
            />
          </div>
        );
      
      default:
        return <Text type="secondary">Unknown data entry element</Text>;
    }
  };

  const renderSelectionElement = () => {
    switch (type) {
      case 'radio-buttons':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <Radio.Group disabled style={{ marginTop: 4 }}>
              {(properties.options || []).map((option: string, index: number) => (
                <Radio key={index} value={option}>{option}</Radio>
              ))}
            </Radio.Group>
          </div>
        );
      
      case 'switch':
        return (
          <div>
            <Space>
              <Text strong>{properties.label}</Text>
              <Switch disabled checked={properties.checked} />
            </Space>
          </div>
        );
      
      case 'slider':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <Slider 
              min={properties.min || 0} 
              max={properties.max || 100} 
              value={properties.value || 50}
              disabled 
              style={{ marginTop: 4 }}
            />
          </div>
        );
      
      case 'checkbox':
        return (
          <div>
            <Checkbox disabled checked={properties.checked}>
              {properties.label}
            </Checkbox>
          </div>
        );
      
      case 'checkbox-group':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <Checkbox.Group disabled style={{ marginTop: 4 }}>
              {(properties.options || []).map((option: string, index: number) => (
                <Checkbox key={index} value={option}>{option}</Checkbox>
              ))}
            </Checkbox.Group>
          </div>
        );
      
      case 'select-single':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <Select 
              placeholder="Select option" 
              disabled 
              style={{ marginTop: 4, width: '100%' }}
            >
              {(properties.options || []).map((option: string, index: number) => (
                <Option key={index} value={option}>{option}</Option>
              ))}
            </Select>
          </div>
        );
      
      case 'select-multiple':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <Select 
              mode="multiple"
              placeholder="Select options" 
              disabled 
              style={{ marginTop: 4, width: '100%' }}
            >
              {(properties.options || []).map((option: string, index: number) => (
                <Option key={index} value={option}>{option}</Option>
              ))}
            </Select>
          </div>
        );
      
      case 'person':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <Select 
              placeholder="Select person" 
              disabled 
              style={{ marginTop: 4, width: '100%' }}
              suffixIcon={<UserOutlined />}
            >
              <Option value="user1">John Doe</Option>
              <Option value="user2">Jane Smith</Option>
            </Select>
          </div>
        );
      
      case 'group-of-people':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <Select 
              mode="multiple"
              placeholder="Select group" 
              disabled 
              style={{ marginTop: 4, width: '100%' }}
              suffixIcon={<TeamOutlined />}
            >
              <Option value="group1">Development Team</Option>
              <Option value="group2">Design Team</Option>
            </Select>
          </div>
        );
      
      case 'button':
        return (
          <Button 
            type={properties.type || 'primary'} 
            disabled
            style={{ width: '100%' }}
          >
            {properties.label}
          </Button>
        );
      
      case 'rest-button':
        return (
          <Button 
            type="primary" 
            disabled
            icon={<CloudOutlined />}
            style={{ width: '100%' }}
          >
            {properties.label}
          </Button>
        );
      
      case 'expression-button':
        return (
          <Button 
            type="primary" 
            disabled
            icon={<ThunderboltOutlined />}
            style={{ width: '100%' }}
          >
            {properties.label}
          </Button>
        );
      
      case 'outcome-button':
        return (
          <Button 
            type="primary" 
            disabled
            style={{ width: '100%' }}
          >
            {properties.label}
          </Button>
        );
      
      default:
        return <Text type="secondary">Unknown selection element</Text>;
    }
  };

  const renderDisplayElement = () => {
    switch (type) {
      case 'blank-space':
        return <div style={{ height: properties.height || 20 }} />;
      
      case 'text-display':
        return (
          <Text style={{ fontSize: properties.fontSize || 14 }}>
            {properties.text || 'Text Display'}
          </Text>
        );
      
      case 'html-display':
        return (
          <div 
            dangerouslySetInnerHTML={{ __html: properties.html || '<p>HTML Content</p>' }}
            style={{ border: '1px solid #d9d9d9', padding: '8px', borderRadius: '4px' }}
          />
        );
      
      case 'list':
        return (
          <List
            size="small"
            dataSource={properties.items || ['Item 1', 'Item 2', 'Item 3']}
            renderItem={(item: string) => <List.Item>{item}</List.Item>}
          />
        );
      
      case 'image':
        return (
          <Image
            src={properties.src || '/placeholder-image.png'}
            alt={properties.alt || 'Image'}
            width={properties.width || 200}
            height={properties.height || 150}
            style={{ border: '1px solid #d9d9d9', borderRadius: '4px' }}
          />
        );
      
      case 'link':
        return (
          <a href={properties.url || '#'} target={properties.target || '_blank'}>
            <LinkOutlined /> {properties.text || 'Link'}
          </a>
        );
      
      case 'pdf-document':
        return (
          <div style={{ 
            border: '1px solid #d9d9d9', 
            borderRadius: '4px', 
            padding: '8px',
            textAlign: 'center',
            backgroundColor: '#fafafa'
          }}>
            <FilePdfOutlined style={{ fontSize: '24px', color: '#ff4d4f' }} />
            <div>PDF Document</div>
          </div>
        );
      
      case 'document-gallery':
        return (
          <div style={{ 
            border: '1px solid #d9d9d9', 
            borderRadius: '4px', 
            padding: '8px',
            backgroundColor: '#fafafa'
          }}>
            <Text>Document Gallery</Text>
          </div>
        );
      
      case 'data-table':
        return (
          <Table
            columns={(properties.columns || []).map((col: string) => ({ title: col, dataIndex: col, key: col }))}
            dataSource={(properties.data || []).map((item: any, index: number) => ({ ...item, key: index }))}
            pagination={properties.pagination ? { pageSize: 5 } : false}
            size="small"
          />
        );
      
      case 'horizontal-line':
        return (
          <Divider style={{ 
            borderColor: properties.color || '#d9d9d9',
            borderStyle: properties.style || 'solid'
          }} />
        );
      
      case 'alert':
        return (
          <Alert
            message={properties.message || 'Alert message'}
            type={properties.type || 'info'}
            showIcon
          />
        );
      
      case 'validation-panel':
        return (
          <Card size="small" title="Validation">
            <div>
              <Text type="danger">Errors: {properties.errors?.length || 0}</Text>
              <br />
              <Text type="warning">Warnings: {properties.warnings?.length || 0}</Text>
            </div>
          </Card>
        );
      
      default:
        return <Text type="secondary">Unknown display element</Text>;
    }
  };

  const renderContainerElement = () => {
    switch (type) {
      case 'panel':
        return (
          <Card 
            title={properties.title || 'Panel'} 
            size="small"
            style={{ height: '100%' }}
          >
            <Text type="secondary">Panel content</Text>
          </Card>
        );
      
      case 'modal':
        return (
          <Card 
            title={properties.title || 'Modal'} 
            size="small"
            style={{ height: '100%' }}
          >
            <Text type="secondary">Modal content</Text>
          </Card>
        );
      
      case 'tabs':
        return (
          <Tabs 
            defaultActiveKey={properties.activeKey || 'tab1'}
            size="small"
            style={{ height: '100%' }}
          >
            <TabPane tab="Tab 1" key="tab1">
              <Text type="secondary">Tab 1 content</Text>
            </TabPane>
            <TabPane tab="Tab 2" key="tab2">
              <Text type="secondary">Tab 2 content</Text>
            </TabPane>
          </Tabs>
        );
      
      case 'accordion':
        return (
          <Collapse 
            defaultActiveKey={['1']}
            size="small"
            style={{ height: '100%' }}
          >
            <Panel header="Panel 1" key="1">
              <Text type="secondary">Panel 1 content</Text>
            </Panel>
            <Panel header="Panel 2" key="2">
              <Text type="secondary">Panel 2 content</Text>
            </Panel>
          </Collapse>
        );
      
      case 'wizard':
        return (
          <div>
            <Steps
              current={properties.currentStep || 0}
              size="small"
              items={[
                { title: 'Step 1' },
                { title: 'Step 2' },
                { title: 'Step 3' }
              ]}
            />
            <div style={{ marginTop: '16px' }}>
              <Text type="secondary">Wizard content</Text>
            </div>
          </div>
        );
      
      case 'button-group':
        return (
          <Space>
            <Button size="small" disabled>Button 1</Button>
            <Button size="small" disabled>Button 2</Button>
            <Button size="small" disabled>Button 3</Button>
          </Space>
        );
      
      case 'subform':
        return (
          <Card 
            title={properties.title || 'Subform'} 
            size="small"
            style={{ height: '100%' }}
          >
            <Text type="secondary">Subform content</Text>
          </Card>
        );
      
      case 'iframe':
        return (
          <div style={{ 
            border: '1px solid #d9d9d9', 
            borderRadius: '4px', 
            padding: '8px',
            textAlign: 'center',
            backgroundColor: '#fafafa',
            height: '100%',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center'
          }}>
            <Text type="secondary">Iframe Content</Text>
          </div>
        );
      
      default:
        return <Text type="secondary">Unknown container element</Text>;
    }
  };

  const renderFlowableWorkElement = () => {
    switch (type) {
      case 'data-object-select':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <Select 
              placeholder="Select data object" 
              disabled 
              style={{ marginTop: 4, width: '100%' }}
              suffixIcon={<DatabaseOutlined />}
            >
              <Option value="obj1">Data Object 1</Option>
              <Option value="obj2">Data Object 2</Option>
            </Select>
          </div>
        );
      
      case 'data-object-data-table':
        return (
          <div>
            <Text strong>Data Object Table</Text>
            <Table
              columns={[
                { title: 'ID', dataIndex: 'id', key: 'id' },
                { title: 'Name', dataIndex: 'name', key: 'name' }
              ]}
              dataSource={[
                { id: '1', name: 'Object 1', key: '1' },
                { id: '2', name: 'Object 2', key: '2' }
              ]}
              size="small"
              pagination={false}
            />
          </div>
        );
      
      case 'service-model-select':
        return (
          <div>
            <Text strong>{properties.label}</Text>
            <Select 
              placeholder="Select service model" 
              disabled 
              style={{ marginTop: 4, width: '100%' }}
              suffixIcon={<SettingOutlined />}
            >
              <Option value="svc1">Service Model 1</Option>
              <Option value="svc2">Service Model 2</Option>
            </Select>
          </div>
        );
      
      case 'task-list':
        return (
          <div>
            <Text strong>Task List</Text>
            <List
              size="small"
              dataSource={[
                { title: 'Task 1', status: 'Pending' },
                { title: 'Task 2', status: 'Completed' }
              ]}
              renderItem={(item: any) => (
                <List.Item>
                  <List.Item.Meta
                    title={item.title}
                    description={item.status}
                  />
                </List.Item>
              )}
            />
          </div>
        );
      
      case 'process-list':
        return (
          <div>
            <Text strong>Process List</Text>
            <List
              size="small"
              dataSource={[
                { title: 'Process 1', status: 'Active' },
                { title: 'Process 2', status: 'Completed' }
              ]}
              renderItem={(item: any) => (
                <List.Item>
                  <List.Item.Meta
                    title={item.title}
                    description={item.status}
                  />
                </List.Item>
              )}
            />
          </div>
        );
      
      case 'case-list':
        return (
          <div>
            <Text strong>Case List</Text>
            <List
              size="small"
              dataSource={[
                { title: 'Case 1', status: 'Open' },
                { title: 'Case 2', status: 'Closed' }
              ]}
              renderItem={(item: any) => (
                <List.Item>
                  <List.Item.Meta
                    title={item.title}
                    description={item.status}
                  />
                </List.Item>
              )}
            />
          </div>
        );
      
      case 'chart':
        return (
          <div style={{ 
            border: '1px solid #d9d9d9', 
            borderRadius: '4px', 
            padding: '8px',
            textAlign: 'center',
            backgroundColor: '#fafafa'
          }}>
            <Text strong>{properties.title || 'Chart'}</Text>
            <div style={{ height: '100px', display: 'flex', alignItems: 'center', justifyContent: 'center' }}>
              <Text type="secondary">Chart visualization</Text>
            </div>
          </div>
        );
      
      case 'action-button':
        return (
          <Button 
            type="primary" 
            disabled
            icon={<PlayCircleOutlined />}
            style={{ width: '100%' }}
          >
            {properties.label}
          </Button>
        );
      
      case 'service-button':
        return (
          <Button 
            type="primary" 
            disabled
            icon={<CloudOutlined />}
            style={{ width: '100%' }}
          >
            {properties.label}
          </Button>
        );
      
      case 'ai-agent-button':
        return (
          <Button 
            type="primary" 
            disabled
            icon={<RobotOutlined />}
            style={{ width: '100%' }}
          >
            {properties.label}
          </Button>
        );
      
      case 'create-instance-button':
        return (
          <Button 
            type="primary" 
            disabled
            icon={<PlusCircleOutlined />}
            style={{ width: '100%' }}
          >
            {properties.label}
          </Button>
        );
      
      case 'query-data-table':
        return (
          <div>
            <Button 
              type="primary" 
              disabled
              icon={<SearchOutlined />}
              style={{ marginBottom: 8, width: '100%' }}
            >
              {properties.label}
            </Button>
            <Table
              columns={[
                { title: 'Column 1', dataIndex: 'col1', key: 'col1' },
                { title: 'Column 2', dataIndex: 'col2', key: 'col2' }
              ]}
              dataSource={[]}
              size="small"
              pagination={false}
            />
          </div>
        );
      
      case 'abbyy-manual-review':
        return (
          <Button 
            type="primary" 
            disabled
            icon={<EyeOutlined />}
            style={{ width: '100%' }}
          >
            {properties.label}
          </Button>
        );
      
      case 'user-event-listener-button':
        return (
          <Button 
            type="primary" 
            disabled
            icon={<ThunderboltOutlined />}
            style={{ width: '100%' }}
          >
            {properties.label}
          </Button>
        );
      
      default:
        return <Text type="secondary">Unknown Flowable work element</Text>;
    }
  };

  const getElementCategory = (elementType: string) => {
    if (['text', 'number', 'decimal', 'date', 'multiline-text', 'rich-text', 'password', 'attachment', 'text-list', 'email'].includes(elementType)) {
      return 'data-entry';
    }
    if (['radio-buttons', 'switch', 'slider', 'checkbox', 'checkbox-group', 'select-single', 'select-multiple', 'person', 'group-of-people', 'button', 'rest-button', 'expression-button', 'outcome-button'].includes(elementType)) {
      return 'selection';
    }
    if (['blank-space', 'text-display', 'html-display', 'list', 'image', 'link', 'pdf-document', 'document-gallery', 'data-table', 'horizontal-line', 'alert', 'validation-panel'].includes(elementType)) {
      return 'display';
    }
    if (['panel', 'modal', 'tabs', 'master-detail', 'accordion', 'wizard', 'button-group', 'outcome-button-group', 'subform', 'iframe'].includes(elementType)) {
      return 'container';
    }
    if (['data-object-select', 'data-object-data-table', 'service-model-select', 'service-model-data-table', 'task-list', 'process-list', 'case-list', 'chart', 'action-button', 'service-button', 'ai-agent-button', 'create-instance-button', 'query-data-table', 'abbyy-manual-review', 'user-event-listener-button'].includes(elementType)) {
      return 'flowable-work';
    }
    return 'unknown';
  };

  const category = getElementCategory(type);

  switch (category) {
    case 'data-entry':
      return renderDataEntryElement();
    case 'selection':
      return renderSelectionElement();
    case 'display':
      return renderDisplayElement();
    case 'container':
      return renderContainerElement();
    case 'flowable-work':
      return renderFlowableWorkElement();
    default:
      return <Text type="secondary">Unknown element type: {type}</Text>;
  }
};

export default FormElementRenderer;
