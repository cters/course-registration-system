'use client';

import React, { useState } from 'react';
import { Card, Input, Typography, Space, Tooltip, Divider } from 'antd';
import { 
  // Data Entry Icons
  FontSizeOutlined, 
  NumberOutlined, 
  CalculatorOutlined, 
  CalendarOutlined, 
  FileTextOutlined, 
  BoldOutlined, 
  LockOutlined, 
  PaperClipOutlined, 
  UnorderedListOutlined, 
  MailOutlined,
  // Selection Icons
  DotChartOutlined, 
  CheckSquareOutlined, 
  SlidersOutlined, 
  CheckOutlined, 
  DownOutlined, 
  UserOutlined, 
  TeamOutlined, 
  BugOutlined, 
  ApiOutlined, 
  ThunderboltOutlined,
  // Display Icons
  BorderOutlined, 
  FileTextOutlined as TextOutlined, 
  CodeOutlined, 
  UnorderedListOutlined as ListOutlined, 
  PictureOutlined, 
  LinkOutlined, 
  FilePdfOutlined, 
  FolderOutlined, 
  TableOutlined, 
  MinusOutlined, 
  ExclamationCircleOutlined, 
  CheckCircleOutlined,
  // Container Icons
  AppstoreOutlined, 
  MailOutlined as ModalOutlined, 
  TableOutlined as TabOutlined, 
  PartitionOutlined, 
  MenuFoldOutlined, 
  NodeIndexOutlined, 
  GroupOutlined, 
  FormOutlined,
  // Flowable Work Icons
  DatabaseOutlined, 
  TableOutlined as DataTableOutlined, 
  SettingOutlined, 
  UnorderedListOutlined as TaskListOutlined, 
  NodeIndexOutlined as ProcessOutlined, 
  RiseOutlined, 
  BarChartOutlined, 
  PlayCircleOutlined, 
  CloudOutlined, 
  RobotOutlined, 
  PlusCircleOutlined, 
  SearchOutlined, 
  EyeOutlined, 
  ThunderboltOutlined as EventOutlined
} from '@ant-design/icons';
import { ComponentPaletteProps, FormComponent } from './types';

const { Title, Text } = Typography;

const ComponentPalette: React.FC<ComponentPaletteProps> = ({ onAddElement }) => {
  const [searchQuery, setSearchQuery] = useState('');

  const dataEntryComponents: FormComponent[] = [
    {
      id: 'text',
      name: 'Text',
      type: 'text',
      category: 'data-entry',
      icon: <FontSizeOutlined />,
      defaultProperties: { label: 'Text Field', placeholder: 'Enter text', required: false },
      defaultSize: { width: 200, height: 40 },
      description: 'Simple text input field'
    },
    {
      id: 'number',
      name: 'Number',
      type: 'number',
      category: 'data-entry',
      icon: <NumberOutlined />,
      defaultProperties: { label: 'Number Field', placeholder: 'Enter number', required: false },
      defaultSize: { width: 200, height: 40 },
      description: 'Numerical input field'
    },
    {
      id: 'decimal',
      name: 'Decimal',
      type: 'decimal',
      category: 'data-entry',
      icon: <CalculatorOutlined />,
      defaultProperties: { label: 'Decimal Field', placeholder: 'Enter decimal', required: false, precision: 2 },
      defaultSize: { width: 200, height: 40 },
      description: 'Decimal number input field'
    },
    {
      id: 'date',
      name: 'Date',
      type: 'date',
      category: 'data-entry',
      icon: <CalendarOutlined />,
      defaultProperties: { label: 'Date Field', required: false },
      defaultSize: { width: 200, height: 40 },
      description: 'Date selection field'
    },
    {
      id: 'multiline-text',
      name: 'Multiline Text',
      type: 'multiline-text',
      category: 'data-entry',
      icon: <FileTextOutlined />,
      defaultProperties: { label: 'Multiline Text', placeholder: 'Enter text', rows: 3, required: false },
      defaultSize: { width: 300, height: 80 },
      description: 'Multi-line text input field'
    },
    {
      id: 'rich-text',
      name: 'Rich Text',
      type: 'rich-text',
      category: 'data-entry',
      icon: <BoldOutlined />,
      defaultProperties: { label: 'Rich Text', required: false },
      defaultSize: { width: 300, height: 100 },
      description: 'Rich text editor with formatting'
    },
    {
      id: 'password',
      name: 'Password',
      type: 'password',
      category: 'data-entry',
      icon: <LockOutlined />,
      defaultProperties: { label: 'Password', placeholder: 'Enter password', required: false },
      defaultSize: { width: 200, height: 40 },
      description: 'Password input field'
    },
    {
      id: 'attachment',
      name: 'Attachment',
      type: 'attachment',
      category: 'data-entry',
      icon: <PaperClipOutlined />,
      defaultProperties: { label: 'Attachment', required: false, multiple: false },
      defaultSize: { width: 200, height: 60 },
      description: 'File upload field'
    },
    {
      id: 'text-list',
      name: 'Text List',
      type: 'text-list',
      category: 'data-entry',
      icon: <UnorderedListOutlined />,
      defaultProperties: { label: 'Text List', options: [], required: false },
      defaultSize: { width: 200, height: 40 },
      description: 'Predefined list of text entries'
    },
    {
      id: 'email',
      name: 'Email',
      type: 'email',
      category: 'data-entry',
      icon: <MailOutlined />,
      defaultProperties: { label: 'Email', placeholder: 'Enter email', required: false },
      defaultSize: { width: 200, height: 40 },
      description: 'Email input with validation'
    }
  ];

  const selectionComponents: FormComponent[] = [
    {
      id: 'radio-buttons',
      name: 'Radio Buttons',
      type: 'radio-buttons',
      category: 'selection',
      icon: <DotChartOutlined />,
      defaultProperties: { label: 'Radio Group', options: [], required: false },
      defaultSize: { width: 200, height: 80 },
      description: 'Single choice from multiple options'
    },
    {
      id: 'switch',
      name: 'Switch',
      type: 'switch',
      category: 'selection',
      icon: <CheckSquareOutlined />,
      defaultProperties: { label: 'Switch', checked: false, required: false },
      defaultSize: { width: 200, height: 40 },
      description: 'Toggle on/off control'
    },
    {
      id: 'slider',
      name: 'Slider',
      type: 'slider',
      category: 'selection',
      icon: <SlidersOutlined />,
      defaultProperties: { label: 'Slider', min: 0, max: 100, value: 50, required: false },
      defaultSize: { width: 200, height: 40 },
      description: 'Range value selector'
    },
    {
      id: 'checkbox',
      name: 'Checkbox',
      type: 'checkbox',
      category: 'selection',
      icon: <CheckOutlined />,
      defaultProperties: { label: 'Checkbox', checked: false, required: false },
      defaultSize: { width: 200, height: 40 },
      description: 'Single checkbox option'
    },
    {
      id: 'checkbox-group',
      name: 'Checkbox Group',
      type: 'checkbox-group',
      category: 'selection',
      icon: <CheckSquareOutlined />,
      defaultProperties: { label: 'Checkbox Group', options: [], required: false },
      defaultSize: { width: 200, height: 80 },
      description: 'Multiple checkbox options'
    },
    {
      id: 'select-single',
      name: 'Select (Single)',
      type: 'select-single',
      category: 'selection',
      icon: <DownOutlined />,
      defaultProperties: {
        id: 'single-select2',
        label: 'Label',
        labelPosition: 'top',
        labelTooltip: '',
        documentation: '',
        value: '',
        defaultValue: '',
        placeholder: '',
        tabIndex: 0,
        events: '',
        enableAutocomplete: false,
        invalidSelection: '',
        required: false,
        validationPanelDisplay: 'show',
        customValidations: '',
        dataSource: 'REST',
        queryUrl: '',
        lookupUrl: '',
        path: '',
        clientSideFilter: false,
        queryParameters: '',
        format: '',
        storage: 'ID',
        mapTo: 'value',
        navigationUrl: '',
        target: '_blank',
        ignored: false,
        visible: true,
        enabled: true,
        description: '',
        styleClass: '',
        options: []
      },
      defaultSize: { width: 200, height: 40 },
      description: 'Single selection dropdown'
    },
    {
      id: 'select-multiple',
      name: 'Select (Multiple)',
      type: 'select-multiple',
      category: 'selection',
      icon: <DownOutlined />,
      defaultProperties: { label: 'Multi Select', options: [], required: false },
      defaultSize: { width: 200, height: 40 },
      description: 'Multiple selection dropdown'
    },
    {
      id: 'person',
      name: 'Person',
      type: 'person',
      category: 'selection',
      icon: <UserOutlined />,
      defaultProperties: { label: 'Person', required: false },
      defaultSize: { width: 200, height: 40 },
      description: 'User selection field'
    },
    {
      id: 'group-of-people',
      name: 'Group Of People',
      type: 'group-of-people',
      category: 'selection',
      icon: <TeamOutlined />,
      defaultProperties: { label: 'Group', required: false },
      defaultSize: { width: 200, height: 40 },
      description: 'Group/team selection field'
    },
    {
      id: 'button',
      name: 'Button',
      type: 'button',
      category: 'selection',
      icon: <BugOutlined />,
      defaultProperties: { label: 'Button', action: 'submit', type: 'primary' },
      defaultSize: { width: 100, height: 40 },
      description: 'Clickable button'
    },
    {
      id: 'rest-button',
      name: 'REST Button',
      type: 'rest-button',
      category: 'selection',
      icon: <ApiOutlined />,
      defaultProperties: { label: 'REST Button', url: '', method: 'GET' },
      defaultSize: { width: 120, height: 40 },
      description: 'Button that triggers REST API call'
    },
    {
      id: 'expression-button',
      name: 'Expression Button',
      type: 'expression-button',
      category: 'selection',
      icon: <ThunderboltOutlined />,
      defaultProperties: { label: 'Expression Button', expression: '' },
      defaultSize: { width: 140, height: 40 },
      description: 'Button that evaluates expression'
    },
    {
      id: 'outcome-button',
      name: 'Outcome Button',
      type: 'outcome-button',
      category: 'selection',
      icon: <BugOutlined />,
      defaultProperties: { label: 'Outcome Button', outcome: '' },
      defaultSize: { width: 120, height: 40 },
      description: 'Button that triggers outcome'
    }
  ];

  const displayComponents: FormComponent[] = [
    {
      id: 'blank-space',
      name: 'Blank Space',
      type: 'blank-space',
      category: 'display',
      icon: <BorderOutlined />,
      defaultProperties: { height: 20 },
      defaultSize: { width: 200, height: 20 },
      description: 'Empty space for layout'
    },
    {
      id: 'text-display',
      name: 'Text Display',
      type: 'text-display',
      category: 'display',
      icon: <TextOutlined />,
      defaultProperties: { text: 'Text Display', fontSize: 14 },
      defaultSize: { width: 200, height: 30 },
      description: 'Static text display'
    },
    {
      id: 'html-display',
      name: 'HTML Display',
      type: 'html-display',
      category: 'display',
      icon: <CodeOutlined />,
      defaultProperties: { html: '<p>HTML Content</p>' },
      defaultSize: { width: 300, height: 100 },
      description: 'HTML content display'
    },
    {
      id: 'list',
      name: 'List',
      type: 'list',
      category: 'display',
      icon: <ListOutlined />,
      defaultProperties: { items: [], type: 'unordered' },
      defaultSize: { width: 200, height: 100 },
      description: 'List of items display'
    },
    {
      id: 'image',
      name: 'Image',
      type: 'image',
      category: 'display',
      icon: <PictureOutlined />,
      defaultProperties: { src: '', alt: 'Image', width: 200, height: 150 },
      defaultSize: { width: 200, height: 150 },
      description: 'Image display'
    },
    {
      id: 'link',
      name: 'Link',
      type: 'link',
      category: 'display',
      icon: <LinkOutlined />,
      defaultProperties: { text: 'Link', url: '', target: '_blank' },
      defaultSize: { width: 200, height: 30 },
      description: 'Clickable link'
    },
    {
      id: 'pdf-document',
      name: 'PDF Document',
      type: 'pdf-document',
      category: 'display',
      icon: <FilePdfOutlined />,
      defaultProperties: { src: '', width: 400, height: 300 },
      defaultSize: { width: 400, height: 300 },
      description: 'PDF document viewer'
    },
    {
      id: 'document-gallery',
      name: 'Document Gallery',
      type: 'document-gallery',
      category: 'display',
      icon: <FolderOutlined />,
      defaultProperties: { documents: [], columns: 3 },
      defaultSize: { width: 300, height: 200 },
      description: 'Collection of documents'
    },
    {
      id: 'data-table',
      name: 'Data Table',
      type: 'data-table',
      category: 'display',
      icon: <DataTableOutlined />,
      defaultProperties: { columns: [], data: [], pagination: true },
      defaultSize: { width: 400, height: 200 },
      description: 'Tabular data display'
    },
    {
      id: 'horizontal-line',
      name: 'Horizontal Line',
      type: 'horizontal-line',
      category: 'display',
      icon: <MinusOutlined />,
      defaultProperties: { style: 'solid', color: '#d9d9d9' },
      defaultSize: { width: 200, height: 1 },
      description: 'Horizontal separator line'
    },
    {
      id: 'alert',
      name: 'Alert',
      type: 'alert',
      category: 'display',
      icon: <ExclamationCircleOutlined />,
      defaultProperties: { message: 'Alert message', type: 'info' },
      defaultSize: { width: 300, height: 50 },
      description: 'Alert or warning message'
    },
    {
      id: 'validation-panel',
      name: 'Validation Panel',
      type: 'validation-panel',
      category: 'display',
      icon: <CheckCircleOutlined />,
      defaultProperties: { errors: [], warnings: [] },
      defaultSize: { width: 300, height: 100 },
      description: 'Validation errors and warnings display'
    }
  ];

  const containerComponents: FormComponent[] = [
    {
      id: 'panel',
      name: 'Panel',
      type: 'panel',
      category: 'container',
      icon: <AppstoreOutlined />,
      defaultProperties: { title: 'Panel', collapsible: false },
      defaultSize: { width: 300, height: 200 },
      description: 'Container to group form elements'
    },
    {
      id: 'modal',
      name: 'Modal',
      type: 'modal',
      category: 'container',
      icon: <ModalOutlined />,
      defaultProperties: { title: 'Modal', visible: false },
      defaultSize: { width: 400, height: 300 },
      description: 'Dialog box container'
    },
    {
      id: 'tabs',
      name: 'Tabs',
      type: 'tabs',
      category: 'container',
      icon: <TabOutlined />,
      defaultProperties: { tabs: [], activeKey: 'tab1' },
      defaultSize: { width: 400, height: 300 },
      description: 'Tabbed interface container'
    },
    {
      id: 'master-detail',
      name: 'Master Detail',
      type: 'master-detail',
      category: 'container',
      icon: <PartitionOutlined />,
      defaultProperties: { masterWidth: 200, detailWidth: 300 },
      defaultSize: { width: 500, height: 300 },
      description: 'Master-detail layout container'
    },
    {
      id: 'accordion',
      name: 'Accordion',
      type: 'accordion',
      category: 'container',
      icon: <MenuFoldOutlined />,
      defaultProperties: { panels: [], multiple: false },
      defaultSize: { width: 300, height: 200 },
      description: 'Collapsible panel container'
    },
    {
      id: 'wizard',
      name: 'Wizard',
      type: 'wizard',
      category: 'container',
      icon: <NodeIndexOutlined />,
      defaultProperties: { steps: [], currentStep: 0 },
      defaultSize: { width: 500, height: 400 },
      description: 'Step-by-step form container'
    },
    {
      id: 'button-group',
      name: 'Button Group',
      type: 'button-group',
      category: 'container',
      icon: <GroupOutlined />,
      defaultProperties: { buttons: [], direction: 'horizontal' },
      defaultSize: { width: 300, height: 50 },
      description: 'Group of buttons container'
    },
    {
      id: 'outcome-button-group',
      name: 'Outcome Button Group',
      type: 'outcome-button-group',
      category: 'container',
      icon: <GroupOutlined />,
      defaultProperties: { buttons: [], direction: 'horizontal' },
      defaultSize: { width: 300, height: 50 },
      description: 'Group of outcome buttons'
    },
    {
      id: 'subform',
      name: 'Subform',
      type: 'subform',
      category: 'container',
      icon: <FormOutlined />,
      defaultProperties: { formId: '', title: 'Subform' },
      defaultSize: { width: 400, height: 300 },
      description: 'Form within a form'
    },
    {
      id: 'iframe',
      name: 'Iframe',
      type: 'iframe',
      category: 'container',
      icon: <AppstoreOutlined />,
      defaultProperties: { src: '', title: 'Iframe' },
      defaultSize: { width: 400, height: 300 },
      description: 'Embedded external content'
    }
  ];

  const flowableWorkComponents: FormComponent[] = [
    {
      id: 'data-object-select',
      name: 'Data Object Select',
      type: 'data-object-select',
      category: 'flowable-work',
      icon: <DatabaseOutlined />,
      defaultProperties: { label: 'Data Object', required: false },
      defaultSize: { width: 200, height: 40 },
      description: 'Select data object from list'
    },
    {
      id: 'data-object-data-table',
      name: 'Data Object Data Table',
      type: 'data-object-data-table',
      category: 'flowable-work',
      icon: <DataTableOutlined />,
      defaultProperties: { columns: [], data: [] },
      defaultSize: { width: 400, height: 200 },
      description: 'Data table of objects'
    },
    {
      id: 'service-model-select',
      name: 'Service Model Select',
      type: 'service-model-select',
      category: 'flowable-work',
      icon: <SettingOutlined />,
      defaultProperties: { label: 'Service Model', required: false },
      defaultSize: { width: 200, height: 40 },
      description: 'Select service model'
    },
    {
      id: 'service-model-data-table',
      name: 'Service Model Data Table',
      type: 'service-model-data-table',
      category: 'flowable-work',
      icon: <DataTableOutlined />,
      defaultProperties: { columns: [], data: [] },
      defaultSize: { width: 400, height: 200 },
      description: 'Data table for service models'
    },
    {
      id: 'task-list',
      name: 'Task List',
      type: 'task-list',
      category: 'flowable-work',
      icon: <TaskListOutlined />,
      defaultProperties: { tasks: [], filter: 'all' },
      defaultSize: { width: 400, height: 200 },
      description: 'List of tasks for interaction'
    },
    {
      id: 'process-list',
      name: 'Process List',
      type: 'process-list',
      category: 'flowable-work',
      icon: <ProcessOutlined />,
      defaultProperties: { processes: [], filter: 'active' },
      defaultSize: { width: 400, height: 200 },
      description: 'List of active processes'
    },
    {
      id: 'case-list',
      name: 'Case List',
      type: 'case-list',
      category: 'flowable-work',
      icon: <RiseOutlined />,
      defaultProperties: { cases: [], filter: 'all' },
      defaultSize: { width: 400, height: 200 },
      description: 'List of cases for selection'
    },
    {
      id: 'chart',
      name: 'Chart',
      type: 'chart',
      category: 'flowable-work',
      icon: <BarChartOutlined />,
      defaultProperties: { type: 'bar', data: [], title: 'Chart' },
      defaultSize: { width: 400, height: 250 },
      description: 'Chart or graph display'
    },
    {
      id: 'action-button',
      name: 'Action Button',
      type: 'action-button',
      category: 'flowable-work',
      icon: <PlayCircleOutlined />,
      defaultProperties: { label: 'Action Button', action: '' },
      defaultSize: { width: 120, height: 40 },
      description: 'Button that triggers specific action'
    },
    {
      id: 'service-button',
      name: 'Service Button',
      type: 'service-button',
      category: 'flowable-work',
      icon: <CloudOutlined />,
      defaultProperties: { label: 'Service Button', service: '' },
      defaultSize: { width: 120, height: 40 },
      description: 'Button that calls service'
    },
    {
      id: 'ai-agent-button',
      name: 'AI Agent Button',
      type: 'ai-agent-button',
      category: 'flowable-work',
      icon: <RobotOutlined />,
      defaultProperties: { label: 'AI Agent Button', agent: '' },
      defaultSize: { width: 140, height: 40 },
      description: 'Button that invokes AI actions'
    },
    {
      id: 'create-instance-button',
      name: 'Create Instance Button',
      type: 'create-instance-button',
      category: 'flowable-work',
      icon: <PlusCircleOutlined />,
      defaultProperties: { label: 'Create Instance', instanceType: '' },
      defaultSize: { width: 140, height: 40 },
      description: 'Button that creates new instance'
    },
    {
      id: 'query-data-table',
      name: 'Query Data Table',
      type: 'query-data-table',
      category: 'flowable-work',
      icon: <SearchOutlined />,
      defaultProperties: { label: 'Query Data Table', query: '' },
      defaultSize: { width: 400, height: 200 },
      description: 'Button that triggers data query'
    },
    {
      id: 'abbyy-manual-review',
      name: 'Abbyy Manual Review',
      type: 'abbyy-manual-review',
      category: 'flowable-work',
      icon: <EyeOutlined />,
      defaultProperties: { label: 'Manual Review', document: '' },
      defaultSize: { width: 140, height: 40 },
      description: 'Manual review button for OCR'
    },
    {
      id: 'user-event-listener-button',
      name: 'User Event Listener Button',
      type: 'user-event-listener-button',
      category: 'flowable-work',
      icon: <EventOutlined />,
      defaultProperties: { label: 'Event Listener', event: '' },
      defaultSize: { width: 160, height: 40 },
      description: 'Button that triggers event listener'
    }
  ];

  const allComponents = [
    ...dataEntryComponents,
    ...selectionComponents,
    ...displayComponents,
    ...containerComponents,
    ...flowableWorkComponents
  ];

  const filteredComponents = allComponents.filter(component =>
    component.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
    component.description.toLowerCase().includes(searchQuery.toLowerCase())
  );

  const renderComponentGroup = (title: string, components: FormComponent[], icon: React.ReactNode) => {
    const filteredGroupComponents = components.filter(component =>
      component.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
      component.description.toLowerCase().includes(searchQuery.toLowerCase())
    );

    if (filteredGroupComponents.length === 0) return null;

    return (
      <div key={title}>
        <Divider orientation="left" style={{ margin: '16px 0 8px 0' }}>
          <Space>
            {icon}
            <Text strong>{title}</Text>
          </Space>
        </Divider>
        <Space direction="vertical" size="small" style={{ width: '100%' }}>
          {filteredGroupComponents.map(component => (
            <Tooltip key={component.id} title={component.description} placement="right">
              <Card
                size="small"
                hoverable
                style={{ cursor: 'grab' }}
                draggable
                onDragStart={(e) => {
                  // Create a serializable version of the component without React elements
                  const serializableComponent = {
                    id: component.id,
                    name: component.name,
                    type: component.type,
                    category: component.category,
                    defaultProperties: component.defaultProperties,
                    defaultSize: component.defaultSize,
                    description: component.description
                  };
                  e.dataTransfer.setData('application/json', JSON.stringify(serializableComponent));
                }}
                onClick={() => onAddElement(component)}
              >
                <Space>
                  {component.icon}
                  <Text>{component.name}</Text>
                </Space>
              </Card>
            </Tooltip>
          ))}
        </Space>
      </div>
    );
  };

  return (
    <div style={{ padding: '16px' }}>
      <Title level={4} style={{ marginBottom: '16px' }}>Components</Title>
      
      <Input
        placeholder="Search components..."
        value={searchQuery}
        onChange={(e) => setSearchQuery(e.target.value)}
        style={{ marginBottom: '16px' }}
        prefix={<SearchOutlined />}
      />

      <div style={{ height: 'calc(100vh - 200px)', overflow: 'auto' }}>
        {searchQuery ? (
          <Space direction="vertical" size="small" style={{ width: '100%' }}>
            {filteredComponents.map(component => (
              <Tooltip key={component.id} title={component.description} placement="right">
                <Card
                  size="small"
                  hoverable
                  style={{ cursor: 'grab' }}
                  draggable
                  onDragStart={(e) => {
                    e.dataTransfer.setData('application/json', JSON.stringify(component));
                  }}
                  onClick={() => onAddElement(component)}
                >
                  <Space>
                    {component.icon}
                    <Text>{component.name}</Text>
                  </Space>
                </Card>
              </Tooltip>
            ))}
          </Space>
        ) : (
          <>
            {renderComponentGroup('Data Entry', dataEntryComponents, <FontSizeOutlined />)}
            {renderComponentGroup('Selection', selectionComponents, <DotChartOutlined />)}
            {renderComponentGroup('Display', displayComponents, <TextOutlined />)}
            {renderComponentGroup('Container', containerComponents, <AppstoreOutlined />)}
            {renderComponentGroup('Flowable Work', flowableWorkComponents, <DatabaseOutlined />)}
          </>
        )}
      </div>
    </div>
  );
};

export default ComponentPalette;
