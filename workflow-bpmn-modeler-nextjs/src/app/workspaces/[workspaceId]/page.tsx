'use client';

import React, { useState, useEffect, use } from 'react';
import { useRouter } from 'next/navigation';
import { 
  SearchOutlined, 
  PlusOutlined, 
  UserOutlined, 
  DownOutlined,
  FilterOutlined,
  MoreOutlined,
  EditOutlined,
  CopyOutlined,
  DeleteOutlined
} from '@ant-design/icons';
import { Input, Button, Card, Avatar, Space, Row, Col, Dropdown, Modal, message } from 'antd';
import { 
  useFlowableAppDefinitions, 
  useModel,
  useModels,
  useFlowableAppVariables 
} from '@/hooks';
import { 
  AppDefinitionResponse, 
  AppDeploymentResponse,
  AppDefinitionActionRequest 
} from '@/types/flowable';
import { App, AppCreateRequest, AppUpdateRequest } from '@/types/app';
import CreateAppModal from '@/components/CreateAppModal';
import EditAppModal from '@/components/EditAppModal';

const { Search } = Input;

// Helper functions to map between Flowable API and App types
const mapAppDefinitionToApp = (appDef: AppDefinitionResponse): App => ({
  id: appDef.id,
  name: appDef.name,
  key: appDef.key,
  description: appDef.description,
  workspaceId: 'workspace-1', // Default workspace for now
  createdAt: new Date().toISOString(),
  updatedAt: new Date().toISOString(),
  status: 'active' as const,
  metadata: {
    category: appDef.category,
    version: appDef.version,
    deploymentId: appDef.deploymentId,
    tenantId: appDef.tenantId
  }
});

const mapAppToAppDefinitionAction = (app: App): AppDefinitionActionRequest => ({
  category: app.metadata?.category || 'default'
});


export default function WorkspaceDetailPage({ params }: { params: Promise<{ workspaceId: string }> }) {
  const router = useRouter();
  const resolvedParams = use(params);
  const [searchValue, setSearchValue] = useState('');
  const [filterValue, setFilterValue] = useState('');
  const [activeTab, setActiveTab] = useState('apps');
  const [isCreateModalVisible, setIsCreateModalVisible] = useState(false);
  const [isEditModalVisible, setIsEditModalVisible] = useState(false);
  const [editingApp, setEditingApp] = useState<App | null>(null);
  const [deleteModalVisible, setDeleteModalVisible] = useState(false);
  const [appToDelete, setAppToDelete] = useState<App | null>(null);

  // Helper function to convert models to apps for display
  const mapModelToApp = (model: any): App => ({
    id: model.id,
    name: model.name || 'Unnamed App',
    key: model.key || model.id,
    description: model.metaInfo || '',
    workspaceId: resolvedParams.workspaceId,
    createdAt: model.createTime || new Date().toISOString(),
    updatedAt: model.lastUpdateTime || new Date().toISOString(),
    status: 'active' as const,
    metadata: {
      category: model.category,
      version: model.version,
      deploymentId: model.deploymentId,
      tenantId: model.tenantId
    }
  });

  // Use Flowable hooks for managing apps
  const {
    appDefinitions,
    loading: appsLoading,
    error: appsError,
    fetchAppDefinitions,
    getAppDefinition,
    executeAppDefinitionAction
  } = useFlowableAppDefinitions();


  const {
    model: app,
    loading: appLoading,
    error: appError,
    createModel: createApp,
    updateModel: updateApp,
    deleteModel: deleteApp
  } = useModel();

  const {
    models: appModels,
    loading: modelsLoading,
    error: modelsError,
    queryModels: fetchAppModels
  } = useModels({
    category: 'app',
    tenantId: resolvedParams.workspaceId
  });

  // Store the original parameters to ensure consistent filtering
  const appModelParams = {
    category: 'app',
    tenantId: resolvedParams.workspaceId
  };

  // Convert models with category 'app' to apps for display
  const apps = appModels.map(mapModelToApp);

  // Load apps when component mounts
  useEffect(() => {
    fetchAppModels(appModelParams);
  }, [fetchAppModels, resolvedParams.workspaceId]);

  const handleCreateApp = () => {
    setIsCreateModalVisible(true);
  };

  const handleCreateAppSubmit = async (values: AppCreateRequest): Promise<boolean> => {
    try {
        const result = await createApp({
          name: values.name,
          key: values.key,
          category: 'app',
          metaInfo: values.description,
          tenantId: resolvedParams.workspaceId
        });
      
      if (result) {
        message.success('App created successfully');
        setIsCreateModalVisible(false);
        
        // Refresh the app models
        fetchAppModels(appModelParams);
        return true;
      } else {
        message.error('Failed to create app');
        return false;
      }
    } catch (error) {
      console.error('Error creating app:', error);
      message.error('Failed to create app');
      return false;
    }
  };

  const handleEditApp = (app: App) => {
    setEditingApp(app);
    setIsEditModalVisible(true);
  };

  const handleUpdateApp = async (values: AppUpdateRequest) => {
    if (!editingApp) return false;
    
    try {
      // Update app using the useModel hook (treating apps as models)
      const result = await updateApp(editingApp.id, {
        name: values.name,
        category: values.metadata?.category || 'default',
        metaInfo: values.description
      });
      
      if (result) {
        message.success('App updated successfully');
        setIsEditModalVisible(false);
        setEditingApp(null);
        
        // Try to update the app definition category using Flowable API
        // This is optional and won't fail the entire operation if it fails
        try {
          const action: AppDefinitionActionRequest = {
            category: values.metadata?.category || 'default'
          };
          
          await executeAppDefinitionAction(editingApp.id, action);
          console.log('App definition updated successfully');
        } catch (flowableError) {
          // Log the error but don't fail the entire operation
          console.warn('Failed to update Flowable app definition:', flowableError);
          
          // Check if it's a "not found" error and provide more specific guidance
          const errorMessage = flowableError instanceof Error ? flowableError.message : String(flowableError);
          if (errorMessage.includes('not found')) {
            console.log('App definition not found in Flowable - this is normal for local-only apps');
          } else {
            // Show a warning message for other types of errors
            message.warning('App updated locally, but Flowable sync may have failed');
          }
        }
        
        // Refresh the app models
        fetchAppModels(appModelParams);
        return true;
      } else {
        message.error('Failed to update app');
        return false;
      }
    } catch (error) {
      console.error('Error updating app:', error);
      message.error('Failed to update app');
      return false;
    }
  };

  const handleDuplicateApp = async (app: App) => {
    try {
      // Create a new app with similar properties (duplicate using useModel)
      const result = await createApp({
        name: `${app.name} (Copy)`,
        key: `${app.key}-copy-${Date.now()}`,
        category: 'app',
        metaInfo: app.description,
        tenantId: resolvedParams.workspaceId
      });
      
      if (result) {
        message.success('App duplicated successfully');
        fetchAppModels(appModelParams);
      } else {
        message.error('Failed to duplicate app');
      }
    } catch (error) {
      console.error('Error duplicating app:', error);
      message.error('Failed to duplicate app');
    }
  };

  const handleDeleteApp = (app: App) => {
    setAppToDelete(app);
    setDeleteModalVisible(true);
  };

  const confirmDelete = async () => {
    if (!appToDelete) return;
    
    try {
      // Delete the app using the useModel hook (treating apps as models)
      const success = await deleteApp(appToDelete.id);
      
      if (success) {
        message.success('App deleted successfully');
        fetchAppModels(appModelParams);
      } else {
        message.error('Failed to delete app');
      }
    } catch (error) {
      console.error('Delete error:', error);
      message.error('Failed to delete app');
    } finally {
      setDeleteModalVisible(false);
      setAppToDelete(null);
    }
  };

  const cancelDelete = () => {
    setDeleteModalVisible(false);
    setAppToDelete(null);
  };

  const handleAppClick = (appId: string) => {
    router.push(`/workspaces/${resolvedParams.workspaceId}/${appId}`);
  };

  const workspaceMenu = [
    {
      key: 'set-default',
      label: 'Set as default'
    }
  ];

  const appMenu = (app: App) => [
    {
      key: 'edit',
      label: 'Edit',
      icon: <EditOutlined />,
      onClick: () => handleEditApp(app)
    },
    {
      key: 'duplicate',
      label: 'Duplicate',
      icon: <CopyOutlined />,
      onClick: () => handleDuplicateApp(app)
    },
    {
      key: 'delete',
      label: 'Delete',
      icon: <DeleteOutlined />,
      danger: true,
      onClick: () => handleDeleteApp(app)
    }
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
            <span style={{ fontSize: '14px', color: '#8c8c8c' }}>Workspaces</span>
            <span style={{ fontSize: '14px', color: '#8c8c8c' }}>→</span>
            <Dropdown menu={{ items: workspaceMenu }} trigger={['click']}>
              <div style={{ 
                display: 'flex', 
                alignItems: 'center', 
                gap: '4px',
                cursor: 'pointer',
                padding: '4px 8px',
                borderRadius: '4px',
                backgroundColor: '#f5f5f5'
              }}>
                <span style={{ fontSize: '14px', color: '#262626' }}>My workspace</span>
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
              onClick={() => setActiveTab('apps')}
              style={{
                background: 'none',
                border: 'none',
                padding: '8px 16px',
                fontSize: '14px',
                fontWeight: activeTab === 'apps' ? '600' : '400',
                color: activeTab === 'apps' ? '#ff4d4f' : '#8c8c8c',
                cursor: 'pointer',
                borderBottom: activeTab === 'apps' ? '2px solid #ff4d4f' : '2px solid transparent'
              }}
            >
              Apps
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

      {/* Filter & Action Section */}
      <div style={{ 
        display: 'flex', 
        alignItems: 'center', 
        justifyContent: 'space-between',
        marginBottom: '32px'
      }}>
        {/* Filter Input */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
          <FilterOutlined style={{ color: '#8c8c8c' }} />
          <Input
            placeholder="Filter by name"
            value={filterValue}
            onChange={(e) => setFilterValue(e.target.value)}
            style={{ width: '200px' }}
            size="small"
          />
        </div>

        {/* Create Button */}
        <Button 
          type="primary" 
          icon={<PlusOutlined />}
          onClick={handleCreateApp}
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

      {/* Main Content: App Grid */}
      <Row gutter={[24, 24]}>
        {/* Dynamic App Cards */}
        {apps.map((app) => (
          <Col xs={24} sm={12} md={8} lg={6} key={app.id}>
            <Card
              hoverable
              onClick={() => handleAppClick(app.id)}
              style={{
                borderRadius: '12px',
                border: '1px solid #f0f0f0',
                height: '160px',
                position: 'relative',
                boxShadow: '0 2px 8px rgba(0, 0, 0, 0.06)'
              }}
              styles={{
                body: {
                  padding: '20px',
                  height: '100%',
                  display: 'flex',
                  flexDirection: 'column',
                  alignItems: 'center',
                  justifyContent: 'center'
                }
              }}
            >
              {/* Three-dot menu */}
              <Dropdown menu={{ items: appMenu(app) }} trigger={['click']}>
                <div 
                  style={{
                    position: 'absolute',
                    top: '12px',
                    right: '12px',
                    cursor: 'pointer',
                    padding: '4px'
                  }}
                  onClick={(e) => {
                    e.stopPropagation();
                  }}
                >
                  <MoreOutlined style={{ color: '#8c8c8c' }} />
                </div>
              </Dropdown>

              {/* App Icon */}
              <div style={{
                width: '48px',
                height: '48px',
                backgroundColor: '#1890ff',
                borderRadius: '50%',
                display: 'flex',
                alignItems: 'center',
                justifyContent: 'center',
                marginBottom: '16px'
              }}>
                <div style={{
                  width: '24px',
                  height: '24px',
                  color: 'white',
                  fontSize: '20px',
                  fontWeight: 'bold',
                  display: 'flex',
                  alignItems: 'center',
                  justifyContent: 'center'
                }}>
                  {app.name.charAt(0).toUpperCase()}
                </div>
              </div>

              {/* App Name */}
              <h3 style={{ 
                margin: '0',
                fontSize: '16px',
                fontWeight: '500',
                textAlign: 'center',
                color: '#262626'
              }}>
                {app.name}
              </h3>
            </Card>
          </Col>
        ))}

        {/* Add New App Card */}
        <Col xs={24} sm={12} md={8} lg={6}>
          <Card
            hoverable
            onClick={handleCreateApp}
            style={{
              borderRadius: '12px',
              border: '2px dashed #d9d9d9',
              height: '160px',
              backgroundColor: '#fafafa'
            }}
            styles={{
              body: {
                padding: '20px',
                height: '100%',
                display: 'flex',
                flexDirection: 'column',
                alignItems: 'center',
                justifyContent: 'center'
              }
            }}
          >
            {/* Plus Icon */}
            <div style={{
              width: '48px',
              height: '48px',
              backgroundColor: '#f0f0f0',
              borderRadius: '50%',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              marginBottom: '16px'
            }}>
              <PlusOutlined style={{ fontSize: '24px', color: '#8c8c8c' }} />
            </div>

            {/* Text */}
            <span style={{ 
              fontSize: '14px',
              color: '#8c8c8c',
              textAlign: 'center'
            }}>
              Create new app
            </span>
          </Card>
        </Col>
      </Row>

      {/* Modals */}
      <CreateAppModal
        visible={isCreateModalVisible}
        workspaceId="workspace-1"
        onCancel={() => setIsCreateModalVisible(false)}
        onCreate={handleCreateAppSubmit}
        loading={appsLoading || appLoading || modelsLoading}
      />

      <EditAppModal
        visible={isEditModalVisible}
        app={editingApp}
        onCancel={() => {
          setIsEditModalVisible(false);
          setEditingApp(null);
        }}
        onSave={handleUpdateApp}
        loading={appsLoading}
      />

      <Modal
        title="Delete App"
        open={deleteModalVisible}
        onOk={confirmDelete}
        onCancel={cancelDelete}
        okText="Delete"
        cancelText="Cancel"
        okButtonProps={{ danger: true }}
      >
        <p>Are you sure you want to delete the app "{appToDelete?.name}"?</p>
        <p style={{ color: '#ff4d4f', fontSize: '14px' }}>
          This action cannot be undone.
        </p>
      </Modal>
    </div>
  );
}
