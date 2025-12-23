'use client';

import React, { useState, useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { 
  SearchOutlined, 
  PlusOutlined, 
  UserOutlined, 
  FilterOutlined,
  MoreOutlined,
  EditOutlined,
  DeleteOutlined,
  DownloadOutlined,
  UploadOutlined,
  NodeIndexOutlined,
  TableOutlined,
  FormOutlined,
  FileTextOutlined,
  ImportOutlined
} from '@ant-design/icons';
import { Input, Button, Table, Avatar, Space, Row, Col, Dropdown, Tag, Form, Upload, message, Modal } from 'antd';
import { useModels, useModel } from '@/hooks';
import { ModelRequest, QueryModelsParams } from '@/types';
import CreateModelModal from '@/components/CreateModelModal';
import { ImportDmnModal } from '@/components/modals/ImportDmnModal';

const { Search } = Input;

export default function HomePage() {
  const router = useRouter();
  const [searchValue, setSearchValue] = useState('');
  const [filterValue, setFilterValue] = useState('');
  const [activeTab, setActiveTab] = useState('main-models');
  const [isCreateModalVisible, setIsCreateModalVisible] = useState<boolean>(false);
  const [isImportModalVisible, setIsImportModalVisible] = useState<boolean>(false);
  const [editingModel, setEditingModel] = useState<string | null>(null);
  const [deleteModalVisible, setDeleteModalVisible] = useState<boolean>(false);
  const [modelToDelete, setModelToDelete] = useState<string | null>(null);
  const [form] = Form.useForm();

  // Use the models hook
  const {
    models,
    loading,
    error,
    total,
    refetch,
    createModel: createModelFromHook,
    deleteModel,
    queryModels
  } = useModels();

  // Load models when component mounts
  useEffect(() => {
    refetch();
  }, []);

  // Filter models to show only specific categories (dmn, bpmn, form, cmmn, decision-service)
  const filteredModels = models.filter(model => {
    const category = model.category?.toLowerCase() || '';
    const name = model.name?.toLowerCase() || '';
    const key = model.key?.toLowerCase() || '';
    
    return category === 'dmn' || 
           category === 'bpmn' || 
           category === 'form' || 
           category === 'cmmn' ||
           category === 'decision' || // Alternative for dmn
           category === 'decisionservice' || // Decision service category
           category === 'process' ||  // Alternative for bpmn
           category === 'case' ||     // Alternative for cmmn
           name.includes('decisionservice') || // Check name
           key.includes('decisionservice');   // Check key
  });

  // Use filtered models from API
  const displayModels = filteredModels;

  // Use the single model hook for editing
  const {
    model: editingModelData,
    loading: editingLoading,
    updateModel,
    getModelSource,
    setModelSource
  } = useModel(editingModel || undefined);

  const handleCreateModel = () => {
    setIsCreateModalVisible(true);
  };

  const handleImportModel = () => {
    setIsImportModalVisible(true);
  };

  const handleImportSuccess = (modelId: string, modelName: string) => {
    // Refetch models and navigate to DMN editor
    refetch();
    router.push(`/dmn?modelId=${modelId}&modelName=${encodeURIComponent(modelName)}`);
  };

  const handleCreateModelSubmit = async (values: ModelRequest) => {
    const modelData = {
      ...values,
      tenantId: 'default'
    };
    
    const result = await createModelFromHook(modelData);
    if (result) {
      message.success(`Model created successfully (v${result.version || 1})`);
      setIsCreateModalVisible(false);
      form.resetFields();
      // Refetch to ensure we have the latest data from API
      await refetch();
    } else {
      message.error('Failed to create model');
    }
  };

  const handleEditModel = (modelId: string) => {
    setEditingModel(modelId);
  };

  const handleUpdateModel = async (values: Partial<ModelRequest>) => {
    if (!editingModel) return;
    
    const result = await updateModel(editingModel, values);
    if (result) {
      message.success(`Model updated successfully (v${result.version || 1})`);
      setEditingModel(null);
      // Refetch to ensure we have the latest data from API
      await refetch();
    } else {
      message.error('Failed to update model');
    }
  };

  const handleDeleteModel = (modelId: string) => {
    setModelToDelete(modelId);
    setDeleteModalVisible(true);
  };

  const confirmDelete = async () => {
    if (!modelToDelete) return;
    
    try {
      const success = await deleteModel(modelToDelete);
      if (success) {
        message.success('Model deleted successfully');
        // Refetch to ensure we have the latest data from API
        await refetch();
      } else {
        message.error('Failed to delete model');
      }
    } catch (error) {
      console.error('Delete error:', error);
      message.error('Failed to delete model');
    } finally {
      setDeleteModalVisible(false);
      setModelToDelete(null);
    }
  };

  const cancelDelete = () => {
    setDeleteModalVisible(false);
    setModelToDelete(null);
  };

  const handleDownloadSource = async (modelId: string) => {
    const source = await getModelSource(modelId);
    if (source) {
      // Find the model to get its category/type
      const model = models.find(m => m.id === modelId);
      const category = model?.category?.toLowerCase() || 'xml';
      
      // Determine file extension based on category
      let fileExtension = 'xml';
      if (category === 'dmn' || category === 'decision' || category === 'decisionService') {
        fileExtension = 'dmn';
      } else if (category === 'bpmn' || category === 'process') {
        fileExtension = 'bpmn';
      } else if (category === 'cmmn' || category === 'case') {
        fileExtension = 'cmmn';
      } else if (category === 'form') {
        fileExtension = 'form';
      }
      
      const blob = new Blob([source.data], { type: source.contentType });
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `${model?.name || `model-${modelId}`}.${fileExtension}`;
      document.body.appendChild(a);
      a.click();
      window.URL.revokeObjectURL(url);
      document.body.removeChild(a);
      message.success('Source downloaded successfully');
    } else {
      message.error('Failed to download source');
    }
  };

  const handleUploadSource = async (modelId: string, file: File) => {
    const success = await setModelSource(modelId, file);
    if (success) {
      message.success('Source uploaded successfully');
      // Refetch to ensure we have the latest data from API
      await refetch();
    } else {
      message.error('Failed to upload source');
    }
  };

  const handleModelClick = (record: any) => {
    console.log(`Navigate to model ${record.id}`, record);
    
    // Determine model type based on category, name, or key
    const modelName = record.name?.toLowerCase() || '';
    const modelKey = record.key?.toLowerCase() || '';
    const modelCategory = record.category?.toLowerCase() || '';
    
    // Check for Decision Service models
    if (modelName.includes('decisionservice') || 
        modelKey.includes('decisionservice') ||
        modelCategory.includes('decisionservice')) {
        router.push(`/decision-service?modelId=${record.id}&modelName=${encodeURIComponent(record.name || record.key || 'decisionService1')}`);
      return;
    }
    
    // Check for DMN models (single decision tables)
    if (modelName.includes('dmn') || 
        modelKey.includes('dmn') || 
        modelCategory.includes('decision') ||
        modelCategory.includes('dmn')) {
        router.push(`/dmn?modelId=${record.id}&modelName=${encodeURIComponent(record.name || record.key || 'dmn1')}`);
      return;
    }
    
    // Check for Form models
    if (modelName.includes('form') || 
        modelKey.includes('form') || 
        modelCategory.includes('form')) {
        router.push(`/form?modelId=${record.id}&modelName=${encodeURIComponent(record.name || record.key || 'form1')}`);
      return;
    }
    
    // Check for Case models (CMMN)
    if (modelName.includes('case') || 
        modelKey.includes('case') || 
        modelCategory.includes('case') ||
        modelCategory.includes('cmmn')) {
        router.push(`/case?modelId=${record.id}&modelName=${encodeURIComponent(record.name || record.key || 'case1')}`);
      return;
    }
    
    // Default to BPMN Process editor for all other models
    router.push(`/bpmn?modelId=${record.id}&modelName=${encodeURIComponent(record.name || record.key || 'bpmn1')}`);
  };

  const handleSearch = () => {
    const params: QueryModelsParams = {};
    if (filterValue) params.nameLike = filterValue;
    queryModels(params);
  };

  const getModelMenuItems = (modelId: string) => [
    {
      key: 'edit',
      icon: <EditOutlined />,
      label: 'Edit',
      onClick: () => handleEditModel(modelId)
    },
    {
      key: 'download',
      icon: <DownloadOutlined />,
      label: 'Download Source',
      onClick: () => handleDownloadSource(modelId)
    },
    {
      key: 'delete',
      icon: <DeleteOutlined />,
      label: 'Delete',
      onClick: () => handleDeleteModel(modelId)
    }
  ];

  const tabs = [
    { key: 'main-models', label: 'Main models' },
    { key: 'starred', label: 'Starred' },
    { key: 'modified', label: 'Modified' },
    { key: 'modified-by-me', label: 'Modified by me' },
    { key: 'my-locked', label: 'My locked models' },
    { key: 'all-models', label: 'All models' }
  ];

  const columns = [
    {
      title: 'MODEL',
      dataIndex: 'name',
      key: 'name',
      render: (text: string, record: any) => {
        // Determine model type and icon
        const modelName = record.name?.toLowerCase() || '';
        const modelKey = record.key?.toLowerCase() || '';
        const modelCategory = record.category?.toLowerCase() || '';
        
        let iconColor = '#1890ff';
        let IconComponent = NodeIndexOutlined;
        
        if (modelName.includes('decisionservice') || 
            modelKey.includes('decisionservice') ||
            modelCategory.includes('decisionservice')) {
          iconColor = '#9254de';
          IconComponent = TableOutlined; // Using table icon with different color for decision services
        } else if (modelName.includes('dmn') || modelKey.includes('dmn') || modelCategory.includes('decision') || modelCategory.includes('dmn')) {
          iconColor = '#722ed1';
          IconComponent = TableOutlined;
        } else if (modelName.includes('form') || modelKey.includes('form') || modelCategory.includes('form')) {
          iconColor = '#fa8c16';
          IconComponent = FormOutlined;
        } else if (modelName.includes('case') || modelKey.includes('case') || modelCategory.includes('case') || modelCategory.includes('cmmn')) {
          iconColor = '#52c41a';
          IconComponent = FileTextOutlined;
        }
        
        return (
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            <div style={{
              width: '24px',
              height: '24px',
              backgroundColor: iconColor,
              borderRadius: '4px',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              color: 'white',
              fontSize: '12px'
            }}>
              <IconComponent style={{ fontSize: '14px' }} />
            </div>
            <a 
              onClick={() => handleModelClick(record)}
              style={{ color: '#1890ff', cursor: 'pointer' }}
            >
              {text || record.key || 'Unnamed Model'}
            </a>
          </div>
        );
      },
    },
    {
      title: 'CATEGORY',
      dataIndex: 'category',
      key: 'category',
      render: (text: string) => (
        <span style={{ color: '#8c8c8c' }}>{text || '-'}</span>
      ),
    },
    {
      title: 'VERSION',
      dataIndex: 'version',
      key: 'version',
      render: (version: number | undefined, record: any) => {
        // Use version from API response, fallback to 1
        const displayVersion = version ?? 1;
        return (
          <Tag color="blue">v{displayVersion}</Tag>
        );
      },
    },
    {
      title: 'DEPLOYED',
      dataIndex: 'deploymentId',
      key: 'deployed',
      render: (deploymentId: string | undefined, record: any) => {
        // Check if model has a valid deploymentId
        const isDeployed = !!deploymentId && deploymentId.trim().length > 0;
        return (
          <Tag color={isDeployed ? 'green' : 'red'}>
            {isDeployed ? '✓ DEPLOYED' : '✗ NOT DEPLOYED'}
          </Tag>
        );
      },
    },
    {
      title: 'MODIFIED',
      dataIndex: 'lastUpdateTime',
      key: 'modified',
      render: (date: string) => (
        <div>
          <div style={{ fontSize: '14px', color: '#262626' }}>
            {date ? new Date(date).toLocaleDateString() : '-'}
          </div>
          <div style={{ fontSize: '12px', color: '#8c8c8c' }}>
            {date ? new Date(date).toLocaleTimeString() : ''}
          </div>
        </div>
      ),
    },
    {
      title: '',
      key: 'actions',
      render: (record: any) => (
        <Dropdown menu={{ items: getModelMenuItems(record.id) }} trigger={['click']}>
          <Button 
            type="text" 
            icon={<MoreOutlined />} 
            style={{ color: '#8c8c8c' }}
          />
        </Dropdown>
      ),
    },
  ];

  return (
    <div style={{ 
      minHeight: '100vh', 
      backgroundColor: '#ffffff',
      padding: '24px'
    }}>
      {/* Header Section */}
      <div style={{ 
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between',
        marginBottom: '32px'
      }}>
        {/* Left: Logo */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
          <div style={{
            width: '32px',
            height: '32px',
            backgroundColor: '#ff4d4f',
            borderRadius: '4px',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            color: 'white',
            fontSize: '16px',
            fontWeight: 'bold'
          }}>
            ↑
          </div>
          <span style={{ 
            fontSize: '18px', 
            fontWeight: '600',
            color: '#262626'
          }}>
            Workflow Modeler
          </span>
        </div>

        {/* Center: Search Bar */}
        <div style={{ flex: 1, maxWidth: '400px', margin: '0 32px' }}>
          <Search
            placeholder="Search for models"
            value={searchValue}
            onChange={(e) => setSearchValue(e.target.value)}
            style={{ width: '100%' }}
            prefix={<SearchOutlined style={{ color: '#8c8c8c' }} />}
            suffix={
              <span style={{ 
                fontSize: '12px', 
                color: '#8c8c8c',
                backgroundColor: '#f5f5f5',
                padding: '2px 6px',
                borderRadius: '4px'
              }}>
                Ctrl + K
              </span>
            }
          />
        </div>

        {/* Right: User Profile */}
        <Avatar 
          icon={<UserOutlined />} 
          style={{ 
            backgroundColor: '#f0f0f0',
            color: '#8c8c8c'
          }}
        />
      </div>

      {/* Content Area */}
      <div style={{ marginBottom: '32px' }}>
        {/* Title and Control Section */}
        <div style={{ 
          display: 'flex', 
          alignItems: 'center', 
          justifyContent: 'space-between',
          marginBottom: '24px'
        }}>
          {/* Title */}
          <h1 style={{ 
            fontSize: '32px', 
            fontWeight: '600', 
            color: '#262626',
            margin: '0'
          }}>
            Models
          </h1>

          {/* Control Section */}
          <div style={{ 
            display: 'flex', 
            alignItems: 'center', 
            gap: '16px'
          }}>
            <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
              <FilterOutlined style={{ color: '#8c8c8c' }} />
              <Input
                placeholder="Filter by name"
                value={filterValue}
                onChange={(e) => setFilterValue(e.target.value)}
                onPressEnter={handleSearch}
                style={{ width: '200px' }}
                size="small"
              />
          <Button 
                type="primary" 
                size="small"
                onClick={handleSearch}
                loading={loading}
              >
                Search
          </Button>
            </div>
            <Button 
              type="default"
              icon={<ImportOutlined />}
              onClick={handleImportModel}
              style={{
                borderRadius: '20px',
                height: '32px',
                paddingLeft: '16px',
                paddingRight: '16px'
              }}
              title="Import DMN model"
            >
              Import
            </Button>
          <Button 
            type="primary" 
              icon={<PlusOutlined />}
              onClick={handleCreateModel}
              style={{
                backgroundColor: '#ff4d4f',
                borderColor: '#ff4d4f',
                borderRadius: '20px',
                height: '32px',
                paddingLeft: '16px',
                paddingRight: '16px'
              }}
            >
              Create
          </Button>
          </div>
        </div>

        {/* Tab Navigation */}
        <div style={{ display: 'flex', gap: '24px', borderBottom: '1px solid #f0f0f0' }}>
          {tabs.map((tab) => (
            <button
              key={tab.key}
              onClick={() => setActiveTab(tab.key)}
              style={{
                background: 'none',
                border: 'none',
                padding: '12px 0',
                fontSize: '14px',
                fontWeight: activeTab === tab.key ? '600' : '400',
                color: activeTab === tab.key ? '#13c2c2' : '#8c8c8c',
                cursor: 'pointer',
                borderBottom: activeTab === tab.key ? '2px solid #13c2c2' : '2px solid transparent',
                marginBottom: '-1px'
              }}
            >
              {tab.label}
            </button>
          ))}
        </div>
      </div>

      {/* Main Content */}
      <Row gutter={[24, 24]}>
        <Col xs={24}>
          {/* Model Table */}
          <Table
            columns={columns}
            dataSource={displayModels}
            rowKey="id"
            loading={loading}
            pagination={{
              total: displayModels.length,
              showSizeChanger: true,
              showQuickJumper: true,
              showTotal: (total, range) => `${range[0]}-${range[1]} of ${total} models`,
            }}
            locale={{
              emptyText: loading ? 'Loading models...' : 'No models found. Create your first model to get started.'
            }}
            style={{
              backgroundColor: '#ffffff',
              borderRadius: '8px',
              border: '1px solid #f0f0f0'
            }}
          />
        </Col>
      </Row>

      {/* Create Model Modal */}
      <CreateModelModal
        visible={isCreateModalVisible}
        onCancel={() => {
          setIsCreateModalVisible(false);
          form.resetFields();
        }}
        onSuccess={() => {
          refetch();
        }}
        tenantId="default"
      />

      {/* Import DMN Modal */}
      <ImportDmnModal
        visible={isImportModalVisible}
        onCancel={() => setIsImportModalVisible(false)}
        onSuccess={handleImportSuccess}
        onBeforeClose={() => {
          setIsImportModalVisible(false);
        }}
      />

      {/* Delete Confirmation Modal */}
      <Modal
        title="Delete Model"
        open={deleteModalVisible}
        onOk={confirmDelete}
        onCancel={cancelDelete}
        okText="Yes, delete it"
        cancelText="Cancel"
        okType="danger"
      >
        <p>Are you sure you want to delete this model?</p>
        <p>This action cannot be undone.</p>
      </Modal>

      {/* Edit Model Modal */}
      <Modal
        title="Edit Model"
        open={!!editingModel}
        onCancel={() => setEditingModel(null)}
        footer={null}
        width={600}
      >
        {editingModelData && (
          <div>
            <Form
              layout="vertical"
              initialValues={{
                name: editingModelData.name,
                key: editingModelData.key,
                category: editingModelData.category,
                version: editingModelData.version,
                metaInfo: editingModelData.metaInfo,
              }}
              onFinish={handleUpdateModel}
            >
              <Form.Item
                name="name"
                label="Name"
              >
                <Input placeholder="Model Name" />
              </Form.Item>
              
              <Form.Item
                name="key"
                label="Key"
              >
                <Input placeholder="model-key" />
              </Form.Item>
              
              <Form.Item
                name="category"
                label="Category"
              >
                <Input placeholder="Model Category" />
              </Form.Item>
              
              <Form.Item
                name="version"
                label="Version"
              >
                <Input type="number" placeholder="1" />
              </Form.Item>
              
              <Form.Item
                name="metaInfo"
                label="Meta Info"
              >
                <Input.TextArea rows={3} placeholder="Model meta information" />
              </Form.Item>
              
              <Form.Item>
                <Space>
                  <Button type="primary" htmlType="submit" loading={editingLoading}>
                    Update
                  </Button>
                  <Button onClick={() => setEditingModel(null)}>
                    Cancel
                  </Button>
                </Space>
              </Form.Item>
            </Form>

            {/* Source Management Section */}
            <div style={{ marginTop: '24px', paddingTop: '24px', borderTop: '1px solid #f0f0f0' }}>
              <h4>Source Management</h4>
              <Space>
                <Button
                  icon={<DownloadOutlined />}
                  onClick={() => handleDownloadSource(editingModelData.id)}
                >
                  Download Source
                </Button>
                <Upload
                  beforeUpload={(file) => {
                    handleUploadSource(editingModelData.id, file);
                    return false; // Prevent default upload
                  }}
                  showUploadList={false}
                >
                  <Button icon={<UploadOutlined />}>
                    Upload Source
                  </Button>
                </Upload>
              </Space>
            </div>
          </div>
        )}
      </Modal>
        </div>
  );
}
