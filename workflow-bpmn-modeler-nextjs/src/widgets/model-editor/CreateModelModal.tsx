'use client';

import React, { useState } from 'react';
import { Modal, Tabs, Form, Input, Select, Button, Space, message, Upload } from 'antd';
import { 
  PlusOutlined, 
  UploadOutlined, 
  LinkOutlined, 
  ThunderboltOutlined,
  InfoCircleOutlined,
  BoldOutlined,
  ItalicOutlined,
  CodeOutlined
} from '@ant-design/icons';
import { useModels } from '@/shared/hooks';
import { ModelRequest } from '@/shared/types';

const { TabPane } = Tabs;
const { TextArea } = Input;
const { Option } = Select;

interface CreateModelModalProps {
  visible: boolean;
  onCancel: () => void;
  onSuccess?: () => void;
  tenantId?: string;
}

interface ModelType {
  value: string;
  label: string;
  icon: React.ReactNode;
  paletteType: string;
}

const modelTypes: ModelType[] = [
  {
    value: 'process',
    label: 'Process',
    icon: <div style={{ width: '16px', height: '16px', backgroundColor: '#1890ff', borderRadius: '2px' }}>⚡</div>,
    paletteType: 'Flowable Work BPMN'
  },
  {
    value: 'case',
    label: 'Case',
    icon: <div style={{ width: '16px', height: '16px', backgroundColor: '#52c41a', borderRadius: '2px' }}>📋</div>,
    paletteType: 'Flowable Work CMMN'
  },
  {
    value: 'form',
    label: 'Form',
    icon: <div style={{ width: '16px', height: '16px', backgroundColor: '#fa8c16', borderRadius: '2px' }}>📝</div>,
    paletteType: 'Flowable Work Form'
  },
  {
    value: 'decision',
    label: 'Decision Table',
    icon: <div style={{ width: '16px', height: '16px', backgroundColor: '#722ed1', borderRadius: '2px' }}>📊</div>,
    paletteType: 'Flowable Work DMN'
  },
  {
    value: 'decisionService',
    label: 'Decision Service',
    icon: <div style={{ width: '16px', height: '16px', backgroundColor: '#9254de', borderRadius: '2px' }}>🏛️</div>,
    paletteType: 'Flowable Work Decision Service'
  }
];

const tags = [
  'Business Process',
  'Approval Workflow',
  'Customer Service',
  'HR Process',
  'Finance',
  'Marketing',
  'Sales',
  'IT Process',
  'Compliance',
  'Emergency'
];

const templates = [
  'Empty Template',
  'Basic Process',
  'Approval Workflow',
  'User Task Process',
  'Service Task Process',
  'Event Subprocess',
  'Call Activity Process'
];

const CreateModelModal: React.FC<CreateModelModalProps> = ({ visible, onCancel, onSuccess, tenantId }) => {
  const [form] = Form.useForm();
  const [activeTab, setActiveTab] = useState('create');
  const [selectedModelType, setSelectedModelType] = useState<string>('case');
  const [selectedTags, setSelectedTags] = useState<string[]>([]);
  const [description, setDescription] = useState('');

  const { createModel, loading } = useModels();

  const handleModelTypeChange = (value: string) => {
    console.log('Model type changed to:', value); // Debug log
    setSelectedModelType(value);
    const modelType = modelTypes.find(type => type.value === value);
    if (modelType) {
      console.log('Setting form fields:', { modelType: value, paletteType: modelType.paletteType }); // Debug log
      form.setFieldsValue({ 
        modelType: value,
        paletteType: modelType.paletteType 
      });
    }
  };

  const handleNameChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const name = e.target.value;
    // Auto-generate key from name
    const key = name.toLowerCase().replace(/[^a-z0-9]/g, '-').replace(/-+/g, '-').replace(/^-|-$/g, '');
    form.setFieldsValue({ key });
  };

  const handleCreate = async (values: any) => {
    try {
      console.log('Form values received:', values); // Debug log
      
      // Map model type to category
      const getCategoryFromModelType = (modelType: string) => {
        console.log('Model type for category mapping:', modelType); // Debug log
        switch (modelType) {
          case 'process':
            return 'bpmn';
          case 'case':
            return 'cmmn';
          case 'form':
            return 'form';
          case 'decision':
            return 'dmn';
          case 'decisionService':
            return 'decisionService';
          default:
            return 'dmn'; // Default to DMN for decision tables
        }
      };

      // Use selectedModelType state instead of form values to ensure we get the current selection
      const modelTypeToUse = selectedModelType || values.modelType || 'decision';
      console.log('Using model type:', modelTypeToUse); // Debug log
      
      const category = getCategoryFromModelType(modelTypeToUse);
      console.log('Generated category:', category); // Debug log

      if (!values.name || !values.key) {
        message.error('Name and Key are required');
        return;
      }

      const modelData: ModelRequest = {
        name: values.name,
        key: values.key,
        category: category,
        metaInfo: values.description,
        tenantId: tenantId
      };
      
      console.log('Model data being sent:', modelData); // Debug log

      const result = await createModel(modelData);
      if (result) {
        message.success('Model created successfully');
        form.resetFields();
        setSelectedTags([]);
        setDescription('');
        onSuccess?.();
        onCancel();
      } else {
        message.error('Failed to create model');
      }
    } catch (error) {
      message.error('Failed to create model');
    }
  };

  const handleImport = (file: File) => {
    // Handle file import logic here
    console.log('Import file:', file);
    message.info('Import functionality will be implemented');
    return false; // Prevent default upload
  };

  const selectedModelTypeData = modelTypes.find(type => type.value === selectedModelType);

  return (
    <Modal
      title="Open or create a new model"
      open={visible}
      onCancel={onCancel}
      width={750}
      footer={null}
      style={{ top: 20 }}
    >
      <div style={{ display: 'flex', gap: '24px', minHeight: '400px' }}>
        {/* Main Content Area */}
        <div style={{ flex: 1 }}>
          <Tabs 
            activeKey={activeTab} 
            onChange={setActiveTab}
            style={{ marginBottom: '24px' }}
          >
            <TabPane 
              tab={
                <span>
                  <PlusOutlined style={{ marginRight: '8px' }} />
                  Create
                </span>
              } 
              key="create"
            >
              <Form
                form={form}
                layout="vertical"
                onFinish={(values) => {
                  console.log('Form onFinish called with values:', values); // Debug log
                  handleCreate(values);
                }}
                initialValues={{
                  modelType: 'case',
                  paletteType: 'Flowable Work CMMN'
                }}
              >
                {/* Model Type */}
                <Form.Item
                  name="modelType"
                  label="Model Type"
                  rules={[{ required: true, message: 'Please select a model type' }]}
                >
                  <Select
                    placeholder="Select model type"
                    onChange={handleModelTypeChange}
                    style={{ width: '100%' }}
                  >
                    {modelTypes.map(type => (
                      <Option key={type.value} value={type.value}>
                        <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
                          {type.icon}
                          {type.label}
                        </div>
                      </Option>
                    ))}
                  </Select>
                </Form.Item>

                {/* Two Column Layout */}
                <div style={{ display: 'flex', gap: '16px' }}>
                  {/* Left Column: Name, Palette Type, Description */}
                  <div style={{ flex: 1 }}>
                    <Form.Item
                      name="name"
                      label="Name"
                      rules={[{ required: true, message: 'Please enter model name' }]}
                    >
                      <Input 
                        placeholder="Enter model name"
                        onChange={handleNameChange}
                      />
                    </Form.Item>

                    <Form.Item
                      name="paletteType"
                      label="Palette type"
                    >
                      <Input 
                        value={selectedModelTypeData?.paletteType}
                        disabled
                        style={{ backgroundColor: '#f5f5f5' }}
                      />
                    </Form.Item>

                    <Form.Item
                      name="description"
                      label="Description"
                    >
                      <div>
                        <div style={{ marginBottom: '8px', display: 'flex', gap: '8px' }}>
                          <Button 
                            type="text" 
                            size="small" 
                            icon={<BoldOutlined />}
                            style={{ padding: '4px 8px' }}
                          />
                          <Button 
                            type="text" 
                            size="small" 
                            icon={<ItalicOutlined />}
                            style={{ padding: '4px 8px' }}
                          />
                          <Button 
                            type="text" 
                            size="small" 
                            icon={<CodeOutlined />}
                            style={{ padding: '4px 8px' }}
                          />
                        </div>
                        <TextArea
                          rows={2}
                          placeholder="Enter model description"
                          value={description}
                          onChange={(e) => setDescription(e.target.value)}
                        />
                      </div>
                    </Form.Item>
                  </div>

                  {/* Right Column: Key, Tags, Template */}
                  <div style={{ flex: 1 }}>
                    <Form.Item
                      name="key"
                      label="Key"
                      rules={[{ required: true, message: 'Please enter model key' }]}
                    >
                      <Input placeholder="Enter model key" />
                    </Form.Item>

                    <Form.Item
                      name="tags"
                      label="Tags"
                    >
                      <Select
                        mode="multiple"
                        placeholder="Select tags"
                        value={selectedTags}
                        onChange={setSelectedTags}
                        style={{ width: '100%' }}
                      >
                        {tags.map(tag => (
                          <Option key={tag} value={tag}>
                            {tag}
                          </Option>
                        ))}
                      </Select>
                    </Form.Item>

                    <Form.Item
                      name="template"
                      label="Template"
                    >
                      <Select placeholder="Select template" style={{ width: '100%' }}>
                        {templates.map(template => (
                          <Option key={template} value={template}>
                            {template}
                          </Option>
                        ))}
                      </Select>
                    </Form.Item>
                  </div>
                </div>

                {/* Action Buttons */}
                <div style={{ display: 'flex', justifyContent: 'flex-end', gap: '12px', marginTop: '24px' }}>
                  <Button onClick={onCancel}>
                    Cancel
                  </Button>
                  <Button 
                    type="primary" 
                    htmlType="submit"
                    loading={loading}
                    style={{ backgroundColor: '#13c2c2', borderColor: '#13c2c2' }}
                  >
                    Create
                  </Button>
                </div>
              </Form>
            </TabPane>

            <TabPane 
              tab={
                <span>
                  <UploadOutlined style={{ marginRight: '8px' }} />
                  Import
                </span>
              } 
              key="import"
            >
              <div style={{ textAlign: 'center', padding: '40px 20px' }}>
                <Upload.Dragger
                  beforeUpload={handleImport}
                  accept=".bpmn,.cmmn,.dmn,.xml"
                  style={{ marginBottom: '20px' }}
                >
                  <p className="ant-upload-drag-icon">
                    <UploadOutlined style={{ fontSize: '48px', color: '#1890ff' }} />
                  </p>
                  <p className="ant-upload-text">Click or drag file to this area to upload</p>
                  <p className="ant-upload-hint">
                    Support for BPMN, CMMN, DMN, Decision Service, and XML files
                  </p>
                </Upload.Dragger>
              </div>
            </TabPane>

            <TabPane 
              tab={
                <span>
                  <LinkOutlined style={{ marginRight: '8px' }} />
                  Include
                </span>
              } 
              key="include"
            >
              <div style={{ textAlign: 'center', padding: '40px 20px' }}>
                <p>Include existing models from other sources</p>
                <Button type="primary" icon={<LinkOutlined />}>
                  Browse Models
                </Button>
              </div>
            </TabPane>

            <TabPane 
              tab={
                <span>
                  <ThunderboltOutlined style={{ marginRight: '8px' }} />
                  Generate
                </span>
              } 
              key="generate"
            >
              <div style={{ textAlign: 'center', padding: '40px 20px' }}>
                <p>Generate models from templates or AI assistance</p>
                <Button type="primary" icon={<ThunderboltOutlined />}>
                  Generate Model
                </Button>
              </div>
            </TabPane>
          </Tabs>
        </div>

        {/* Right Information Panel */}
        <div style={{ 
          width: '250px', 
          backgroundColor: '#f0f9ff', 
          padding: '16px', 
          borderRadius: '8px',
          border: '1px solid #e6f7ff'
        }}>
          <div style={{ display: 'flex', alignItems: 'center', marginBottom: '16px' }}>
            <InfoCircleOutlined style={{ color: '#1890ff', marginRight: '8px' }} />
            <h4 style={{ margin: 0, color: '#1890ff' }}>Information</h4>
          </div>
          
          <div style={{ fontSize: '14px', lineHeight: '1.6', color: '#666' }}>
            <p>
              You can create a new model by choosing the type of model and giving it a name. 
              Its key can be auto-generated from its name or you can specify one yourself. 
              You also have the option to import a model by uploading files in the accepted formats.
            </p>
            
            <p>
              For models that are designed with a palette and canvas, the palette type can be 
              chosen when multiple palettes are installed in the system. This palette determines 
              which Flowable product the model will be publishable to.
            </p>
            
            <p>
              Models can also be tagged for easier querying later on and can get a free-form 
              description to provide more details about it.
            </p>
          </div>
        </div>
      </div>
    </Modal>
  );
};

export default CreateModelModal;
