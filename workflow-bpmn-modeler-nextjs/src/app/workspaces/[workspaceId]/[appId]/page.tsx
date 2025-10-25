'use client';

import React, { useState, use, useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { 
  SearchOutlined, 
  PlusOutlined, 
  UserOutlined, 
  DownOutlined,
  FilterOutlined,
  MoreOutlined,
  FileTextOutlined,
  BranchesOutlined,
  FolderOutlined,
  AppstoreOutlined,
  SettingOutlined,
  FormOutlined,
  TableOutlined,
  NodeIndexOutlined,
  EditOutlined,
  DeleteOutlined,
  DownloadOutlined,
  UploadOutlined
} from '@ant-design/icons';
import { Input, Button, Table, Avatar, Space, Row, Col, Dropdown, Menu, Card, Tag, Form, Upload, message, Modal } from 'antd';
import { useModels, useModel } from '@/hooks';
import { ModelRequest, QueryModelsParams } from '@/types';
import { App } from '@/types/app';
import CreateModelModal from '@/components/CreateModelModal';

const { Search } = Input;

interface Model {
  id: string;
  name: string;
  modified: string;
  author: string;
  workspace: string;
}

export default function AppOverviewPage({ params }: { params: Promise<{ workspaceId: string; appId: string }> }) {
  // Unwrap the params Promise using React.use()
  const resolvedParams = use(params);
  const router = useRouter();
  const [searchValue, setSearchValue] = useState('');
  const [filterValue, setFilterValue] = useState('');
  const [activeTab, setActiveTab] = useState('main-models');
  const [isCreateModalVisible, setIsCreateModalVisible] = useState<boolean>(false);
  const [editingModel, setEditingModel] = useState<string | null>(null);
  const [deleteModalVisible, setDeleteModalVisible] = useState<boolean>(false);
  const [modelToDelete, setModelToDelete] = useState<string | null>(null);
  const [form] = Form.useForm();
  const [appInfo, setAppInfo] = useState<App | null>(null);

  // Use the models hook with filtering for specific categories
  const {
    models,
    loading,
    error,
    total,
    refetch,
    createModel: createModelFromHook,
    deleteModel,
    queryModels
  } = useModels({
    tenantId: resolvedParams.workspaceId
  });

  // Get app information
  const {
    model: appModel,
    loading: appLoading
  } = useModel(resolvedParams.appId);


  // Load app information when appModel changes
  useEffect(() => {
    if (appModel) {
      setAppInfo({
        id: appModel.id,
        name: appModel.name || 'Unnamed App',
        key: appModel.key || appModel.id,
        description: appModel.metaInfo || '',
        workspaceId: resolvedParams.workspaceId,
        createdAt: appModel.createTime || new Date().toISOString(),
        updatedAt: appModel.lastUpdateTime || new Date().toISOString(),
        status: 'active' as const,
        metadata: {
          category: appModel.category,
          version: appModel.version,
          deploymentId: appModel.deploymentId,
          tenantId: appModel.tenantId
        }
      });
    } else if (!appLoading) {
      // Set default app info if no app model is found
      setAppInfo({
        id: resolvedParams.appId,
        name: 'App',
        key: resolvedParams.appId,
        description: '',
        workspaceId: resolvedParams.workspaceId,
        createdAt: new Date().toISOString(),
        updatedAt: new Date().toISOString(),
        status: 'active' as const,
        metadata: {}
      });
    }
  }, [appModel, appLoading, resolvedParams.appId, resolvedParams.workspaceId]);

  // Load models when component mounts
  useEffect(() => {
    refetch();
  }, [refetch]);

  // Filter models to show only specific categories (dmn, bpmn, form, cmmn)
  const filteredModels = models.filter(model => {
    const category = model.category?.toLowerCase() || '';
    return category === 'dmn' || 
           category === 'bpmn' || 
           category === 'form' || 
           category === 'cmmn' ||
           category === 'decision' || // Alternative for dmn
           category === 'process' ||  // Alternative for bpmn
           category === 'case';       // Alternative for cmmn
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

  const handleCreateModelSubmit = async (values: ModelRequest) => {
    // Add tenantId to the model request
    const modelData = {
      ...values,
      tenantId: resolvedParams.workspaceId
    };
    
    const result = await createModelFromHook(modelData);
    if (result) {
      message.success('Model created successfully');
      setIsCreateModalVisible(false);
      form.resetFields();
      refetch();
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
      message.success('Model updated successfully');
      setEditingModel(null);
      refetch();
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
        refetch();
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
      const blob = new Blob([source.data], { type: source.contentType });
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `model-${modelId}-source.xml`;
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
      refetch();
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
    
    // Check for DMN models
    if (modelName.includes('dmn') || 
        modelKey.includes('dmn') || 
        modelCategory.includes('decision') ||
        modelCategory.includes('dmn')) {
        router.push(`/workspaces/${resolvedParams.workspaceId}/${resolvedParams.appId}/dmn?modelId=${record.id}&modelName=${encodeURIComponent(record.name || record.key || 'dmn1')}`);
      return;
    }
    
    // Check for Form models
    if (modelName.includes('form') || 
        modelKey.includes('form') || 
        modelCategory.includes('form')) {
        router.push(`/workspaces/${resolvedParams.workspaceId}/${resolvedParams.appId}/form?modelId=${record.id}&modelName=${encodeURIComponent(record.name || record.key || 'form1')}`);
      return;
    }
    
    // Check for Case models (CMMN)
    if (modelName.includes('case') || 
        modelKey.includes('case') || 
        modelCategory.includes('case') ||
        modelCategory.includes('cmmn')) {
        router.push(`/workspaces/${resolvedParams.workspaceId}/${resolvedParams.appId}/case?modelId=${record.id}&modelName=${encodeURIComponent(record.name || record.key || 'case1')}`);
      return;
    }
    
    // Default to BPMN Process editor for all other models
    router.push(`/workspaces/${resolvedParams.workspaceId}/${resolvedParams.appId}/bpmn?modelId=${record.id}&modelName=${encodeURIComponent(record.name || record.key || 'bpmn1')}`);
  };

  const handleSearch = () => {
    const params: QueryModelsParams = {
      tenantId: resolvedParams.workspaceId
    };
    if (filterValue) params.nameLike = filterValue;
    queryModels(params);
  };

  const appMenu = (
    <Menu>
      <Menu.Item key="settings">Publish app model</Menu.Item>
      <Menu.Item key="duplicate">Create a revision</Menu.Item>
      <Menu.Item key="delete">Export app</Menu.Item>
      <Menu.Item key="delete">Move app</Menu.Item>
      <Menu.Item key="delete">Unlock models in app</Menu.Item>
      <Menu.Item key="delete">Delete</Menu.Item>
      <Menu.Item key="delete">Export translations</Menu.Item>
      <Menu.Item key="delete">Import translations</Menu.Item>
      <Menu.Item key="delete">Export variables summary</Menu.Item>
      <Menu.Item key="delete">Export model properties</Menu.Item>
    </Menu>
  );

  const modelMenu = (modelId: string) => (
    <Menu>
      <Menu.Item key="edit" icon={<EditOutlined />} onClick={() => handleEditModel(modelId)}>
        Edit
      </Menu.Item>
      <Menu.Item key="download" icon={<DownloadOutlined />} onClick={() => handleDownloadSource(modelId)}>
        Download Source
      </Menu.Item>
      <Menu.Item key="duplicate">Duplicate</Menu.Item>
      <Menu.Item key="delete" icon={<DeleteOutlined />} onClick={() => handleDeleteModel(modelId)}>
        Delete
      </Menu.Item>
    </Menu>
  );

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
        let iconSymbol = '*';
        
        if (modelName.includes('dmn') || modelKey.includes('dmn') || modelCategory.includes('decision') || modelCategory.includes('dmn')) {
          iconColor = '#722ed1';
          iconSymbol = '📊';
        } else if (modelName.includes('form') || modelKey.includes('form') || modelCategory.includes('form')) {
          iconColor = '#fa8c16';
          iconSymbol = '📝';
        } else if (modelName.includes('case') || modelKey.includes('case') || modelCategory.includes('case') || modelCategory.includes('cmmn')) {
          iconColor = '#52c41a';
          iconSymbol = '📋';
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
              {iconSymbol}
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
      render: (version: number) => (
        <Tag color="blue">{version || 1}</Tag>
      ),
    },
    {
      title: 'DEPLOYED',
      dataIndex: 'deploymentId',
      key: 'deployed',
      render: (deploymentId: string) => (
        <Tag color={deploymentId ? 'green' : 'red'}>
          {deploymentId ? 'DEPLOYED' : 'NOT DEPLOYED'}
        </Tag>
      ),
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
        <Dropdown overlay={modelMenu(record.id)} trigger={['click']}>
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
        {/* Left: Logo and Breadcrumbs */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '24px' }}>
          {/* HCMUT Design Logo */}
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
              HCMUT
            </span>
          </div>

          {/* Breadcrumb Navigation */}
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            <span 
              style={{ fontSize: '14px', color: '#1890ff', cursor: 'pointer' }}
              onClick={() => router.push('/workspaces')}
            >
              Workspaces
            </span>
            <span style={{ fontSize: '14px', color: '#8c8c8c' }}>→</span>
            <span 
              style={{ fontSize: '14px', color: '#1890ff', cursor: 'pointer' }}
              onClick={() => router.push(`/workspaces/${resolvedParams.workspaceId}`)}
            >
              My workspace
            </span>
            <span style={{ fontSize: '14px', color: '#8c8c8c' }}>→</span>
            <Dropdown overlay={appMenu} trigger={['click']}>
              <div style={{ 
                display: 'flex', 
                alignItems: 'center', 
                gap: '4px',
                cursor: 'pointer',
                padding: '4px 8px',
                borderRadius: '4px',
                backgroundColor: '#f5f5f5'
              }}>
                <div style={{
                  width: '16px',
                  height: '16px',
                  backgroundColor: '#1890ff',
                  borderRadius: '50%',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center',
                  color: 'white',
                  fontSize: '10px'
                }}>
                  *
                </div>
                <span style={{ fontSize: '14px', color: '#262626' }}>{appInfo?.name || 'App'}</span>
                <DownOutlined style={{ fontSize: '12px', color: '#8c8c8c' }} />
              </div>
            </Dropdown>
          </div>
        </div>

        {/* Center: Search Bar */}
        <div style={{ flex: 1, maxWidth: '400px', margin: '0 32px' }}>
          <Search
            placeholder="Search for apps, models and more"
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

        {/* Right: Navigation Tabs and User Profile */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '24px' }}>
          {/* Navigation Tabs */}
          <div style={{ display: 'flex', gap: '16px' }}>
            <button
              onClick={() => setActiveTab('overview')}
              style={{
                background: 'none',
                border: 'none',
                padding: '8px 16px',
                fontSize: '14px',
                fontWeight: activeTab === 'overview' ? '600' : '400',
                color: activeTab === 'overview' ? '#ff4d4f' : '#8c8c8c',
                cursor: 'pointer',
                borderBottom: activeTab === 'overview' ? '2px solid #ff4d4f' : '2px solid transparent'
              }}
            >
              Overview
            </button>
            <button
              onClick={() => setActiveTab('models')}
              style={{
                background: 'none',
                border: 'none',
                padding: '8px 16px',
                fontSize: '14px',
                fontWeight: activeTab === 'models' ? '600' : '400',
                color: activeTab === 'models' ? '#ff4d4f' : '#8c8c8c',
                cursor: 'pointer',
                borderBottom: activeTab === 'models' ? '2px solid #ff4d4f' : '2px solid transparent'
              }}
            >
              Models
            </button>
            <button
              onClick={() => setActiveTab('editing')}
              style={{
                background: 'none',
                border: 'none',
                padding: '8px 16px',
                fontSize: '14px',
                fontWeight: activeTab === 'editing' ? '600' : '400',
                color: activeTab === 'editing' ? '#ff4d4f' : '#8c8c8c',
                cursor: 'pointer',
                borderBottom: activeTab === 'editing' ? '2px solid #ff4d4f' : '2px solid transparent'
              }}
            >
              Editing
            </button>
          </div>

          {/* User Profile */}
          <Avatar 
            icon={<UserOutlined />} 
            style={{ 
              backgroundColor: '#f0f0f0',
              color: '#8c8c8c'
            }}
          />
        </div>
      </div>

      {/* App Content Area */}
      <div style={{ marginBottom: '32px' }}>
        {/* App Title and Control Section */}
        <div style={{ 
          display: 'flex', 
          alignItems: 'center', 
          justifyContent: 'space-between',
          marginBottom: '24px'
        }}>
          {/* App Title */}
          <h1 style={{ 
            fontSize: '32px', 
            fontWeight: '600', 
            color: '#262626',
            margin: '0'
          }}>
            {appInfo?.name || 'Loading...'}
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
        {/* First Column: Main Content + Info Panels */}
        <Col xs={24} lg={20}>
          <Row gutter={[24, 24]}>
            {/* First Sub-column: Model Table Section */}
            <Col xs={24} lg={16}>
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

            {/* Second Sub-column: Info Panels */}
            <Col xs={24} lg={8}>
              <div style={{ display: 'flex', flexDirection: 'column', gap: '16px' }}>
                {/* Pages Panel */}
                <Card
                  style={{
                    borderRadius: '8px',
                    border: '1px solid #f0f0f0',
                    backgroundColor: '#fafafa'
                  }}
                  styles={{ body: { padding: '16px' } }}
                >
                  <div style={{ display: 'flex', alignItems: 'center', gap: '12px', marginBottom: '12px' }}>
                    <FileTextOutlined style={{ fontSize: '16px', color: '#8c8c8c' }} />
                    <h4 style={{ margin: 0, fontSize: '14px', fontWeight: '600', color: '#262626' }}>
                      Pages
                    </h4>
                  </div>
                  <p style={{ margin: '0 0 8px 0', fontSize: '12px', color: '#8c8c8c' }}>
                    Pages are disabled for this app.
                  </p>
                  <a style={{ fontSize: '12px', color: '#1890ff' }}>Edit settings to enable.</a>
                </Card>

                {/* Revisions Panel */}
                <Card
                  style={{
                    borderRadius: '8px',
                    border: '1px solid #f0f0f0',
                    backgroundColor: '#fafafa'
                  }}
                  styles={{ body: { padding: '16px' } }}
                >
                  <div style={{ display: 'flex', alignItems: 'center', gap: '12px', marginBottom: '12px' }}>
                    <BranchesOutlined style={{ fontSize: '16px', color: '#8c8c8c' }} />
                    <h4 style={{ margin: 0, fontSize: '14px', fontWeight: '600', color: '#262626' }}>
                      Revisions
                    </h4>
                  </div>
                  <p style={{ margin: '0 0 8px 0', fontSize: '12px', color: '#8c8c8c' }}>
                    No revisions have been added yet.
                  </p>
                  <a style={{ fontSize: '12px', color: '#1890ff' }}>Create a new one.</a>
                </Card>

                {/* Documents Panel */}
                <Card
                  style={{
                    borderRadius: '8px',
                    border: '1px solid #f0f0f0',
                    backgroundColor: '#fafafa'
                  }}
                  styles={{ body: { padding: '16px' } }}
                >
                  <div style={{ display: 'flex', alignItems: 'center', gap: '12px', marginBottom: '12px' }}>
                    <FolderOutlined style={{ fontSize: '16px', color: '#8c8c8c' }} />
                    <h4 style={{ margin: 0, fontSize: '14px', fontWeight: '600', color: '#262626' }}>
                      Documents
                    </h4>
                  </div>
                  <p style={{ margin: '0 0 8px 0', fontSize: '12px', color: '#8c8c8c' }}>
                    No documents have been added yet.
                  </p>
                  <a style={{ fontSize: '12px', color: '#1890ff' }}>Upload a new one.</a>
                </Card>
              </div>
            </Col>
          </Row>
        </Col>

        {/* Second Column: Right Sidebar Toolbar */}
        <Col xs={24} lg={4}>
          <div style={{
            backgroundColor: '#ffffff',
            borderRadius: '8px',
            padding: '16px',
            border: '1px solid #f0f0f0',
            height: 'fit-content',
            position: 'sticky',
            top: '24px'
          }}>
            <div style={{
              display: 'flex',
              flexDirection: 'column',
              gap: '8px'
            }}>
              <Button 
                type="text" 
                icon={<AppstoreOutlined />} 
                style={{ color: '#8c8c8c', textAlign: 'left', justifyContent: 'flex-start' }}
                title="Models"
              >
                Models
              </Button>
              <Button 
                type="text" 
                icon={<FormOutlined />} 
                style={{ color: '#8c8c8c', textAlign: 'left', justifyContent: 'flex-start' }}
                title="Forms"
              >
                Forms
              </Button>
              <Button 
                type="text" 
                icon={<TableOutlined />} 
                style={{ color: '#8c8c8c', textAlign: 'left', justifyContent: 'flex-start' }}
                title="Decision Tables"
              >
                Decision Tables
              </Button>
              <Button 
                type="text" 
                icon={<NodeIndexOutlined />} 
                style={{ color: '#8c8c8c', textAlign: 'left', justifyContent: 'flex-start' }}
                title="Processes"
              >
                Processes
              </Button>
              <Button 
                type="text" 
                icon={<SettingOutlined />} 
                style={{ color: '#8c8c8c', textAlign: 'left', justifyContent: 'flex-start' }}
                title="Settings"
              >
                Settings
              </Button>
            </div>
          </div>
        </Col>
      </Row>


      {/* Floating Decorative Elements */}
      <div style={{
        position: 'fixed',
        bottom: '24px',
        right: '24px',
        zIndex: 1000
      }}>
        {/* Mascot/Help Assistant */}
        <div style={{
          width: '80px',
          height: '80px',
          backgroundColor: '#fff2e8',
          borderRadius: '50%',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          border: '2px solid #ffd591',
          boxShadow: '0 4px 12px rgba(0, 0, 0, 0.1)'
        }}>
          <div style={{
            width: '40px',
            height: '40px',
            backgroundColor: '#ff7875',
            borderRadius: '50%',
            display: 'flex',
            alignItems: 'center',
            justifyContent: 'center',
            position: 'relative'
          }}>
            {/* Simple character representation */}
            <div style={{
              width: '20px',
              height: '20px',
              backgroundColor: '#fff',
              borderRadius: '50%',
              position: 'absolute',
              top: '8px'
            }} />
            <div style={{
              width: '8px',
              height: '8px',
              backgroundColor: '#fff',
              borderRadius: '50%',
              position: 'absolute',
              top: '12px',
              left: '8px'
            }} />
            <div style={{
              width: '8px',
              height: '8px',
              backgroundColor: '#fff',
              borderRadius: '50%',
              position: 'absolute',
              top: '12px',
              right: '8px'
            }} />
            {/* Pencil */}
            <div style={{
              width: '2px',
              height: '20px',
              backgroundColor: '#ff4d4f',
              position: 'absolute',
              bottom: '-10px',
              right: '8px',
              transform: 'rotate(15deg)'
            }} />
          </div>
        </div>
      </div>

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
        tenantId={resolvedParams.workspaceId}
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
