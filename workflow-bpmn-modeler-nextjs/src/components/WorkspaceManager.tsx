'use client';

import React, { useState } from 'react';
import { Button, Card, Input, Select, Space, Table, Tag, message, Modal, Form } from 'antd';
import { PlusOutlined, SearchOutlined, EditOutlined, DeleteOutlined } from '@ant-design/icons';
import { useWorkspaces, useWorkspace } from '../hooks';
import { WorkspaceCreateRequest, QueryWorkspacesParams } from '../types';

const { Option } = Select;
const { TextArea } = Input;

interface WorkspaceManagerProps {
  className?: string;
}

const WorkspaceManager: React.FC<WorkspaceManagerProps> = ({ className }) => {
  const [searchText, setSearchText] = useState<string>('');
  const [allowedPackageType, setAllowedPackageType] = useState<'app' | 'plugin' | undefined>();
  const [isCreateModalVisible, setIsCreateModalVisible] = useState<boolean>(false);
  const [editingWorkspace, setEditingWorkspace] = useState<string | null>(null);
  const [form] = Form.useForm();

  // Use the workspaces hook
  const {
    workspaces,
    loading,
    error,
    total,
    refetch,
    createWorkspace: createWorkspaceFromHook,
    queryWorkspaces
  } = useWorkspaces();

  // Use the single workspace hook for editing
  const {
    workspace: editingWorkspaceData,
    loading: editingLoading,
    updateWorkspace,
    deleteWorkspace
  } = useWorkspace(editingWorkspace || undefined);

  const handleSearch = () => {
    const params: QueryWorkspacesParams = {};
    if (searchText) params.searchText = searchText;
    if (allowedPackageType) params.allowedPackageType = allowedPackageType;
    
    queryWorkspaces(params);
  };

  const handleCreateWorkspace = async (values: WorkspaceCreateRequest) => {
    const result = await createWorkspaceFromHook(values);
    if (result) {
      message.success('Workspace created successfully');
      setIsCreateModalVisible(false);
      form.resetFields();
      refetch();
    } else {
      message.error('Failed to create workspace');
    }
  };

  const handleEditWorkspace = (workspaceId: string) => {
    setEditingWorkspace(workspaceId);
  };

  const handleUpdateWorkspace = async (values: Partial<WorkspaceCreateRequest>) => {
    if (!editingWorkspace) return;
    
    const result = await updateWorkspace(editingWorkspace, values);
    if (result) {
      message.success('Workspace updated successfully');
      setEditingWorkspace(null);
      refetch();
    } else {
      message.error('Failed to update workspace');
    }
  };

  const handleDeleteWorkspace = async (workspaceId: string) => {
    Modal.confirm({
      title: 'Are you sure you want to delete this workspace?',
      content: 'This action cannot be undone.',
      okText: 'Yes, delete it',
      okType: 'danger',
      cancelText: 'Cancel',
      onOk: async () => {
        const success = await deleteWorkspace(workspaceId);
        if (success) {
          message.success('Workspace deleted successfully');
          refetch();
        } else {
          message.error('Failed to delete workspace');
        }
      },
    });
  };

  const columns = [
    {
      title: 'Key',
      dataIndex: 'key',
      key: 'key',
      sorter: true,
    },
    {
      title: 'Name',
      dataIndex: 'name',
      key: 'name',
      sorter: true,
    },
    {
      title: 'Description',
      dataIndex: 'description',
      key: 'description',
      ellipsis: true,
    },
    {
      title: 'Visibility',
      dataIndex: 'visibility',
      key: 'visibility',
      render: (visibility: string) => (
        <Tag color={visibility === 'public' ? 'green' : 'orange'}>
          {visibility?.toUpperCase() || 'PUBLIC'}
        </Tag>
      ),
    },
    {
      title: 'Package Type',
      dataIndex: 'allowedPackageType',
      key: 'allowedPackageType',
      render: (type: string) => (
        <Tag color={type === 'app' ? 'blue' : 'purple'}>
          {type?.toUpperCase() || 'APP'}
        </Tag>
      ),
    },
    {
      title: 'Created',
      dataIndex: 'createdAt',
      key: 'createdAt',
      render: (date: string) => new Date(date).toLocaleDateString(),
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_: any, record: any) => (
        <Space>
          <Button
            type="text"
            icon={<EditOutlined />}
            onClick={() => handleEditWorkspace(record.id)}
          />
          <Button
            type="text"
            danger
            icon={<DeleteOutlined />}
            onClick={() => handleDeleteWorkspace(record.id)}
          />
        </Space>
      ),
    },
  ];

  if (error) {
    return (
      <Card className={className}>
        <div style={{ textAlign: 'center', padding: '20px' }}>
          <h3>Error loading workspaces</h3>
          <p>{error.message}</p>
          <Button onClick={refetch}>Retry</Button>
        </div>
      </Card>
    );
  }

  return (
    <div className={className}>
      <Card>
        <div style={{ marginBottom: '16px' }}>
          <Space wrap>
            <Input
              placeholder="Search workspaces..."
              value={searchText}
              onChange={(e) => setSearchText(e.target.value)}
              onPressEnter={handleSearch}
              style={{ width: 200 }}
              prefix={<SearchOutlined />}
            />
            <Select
              placeholder="Package Type"
              value={allowedPackageType}
              onChange={setAllowedPackageType}
              style={{ width: 120 }}
              allowClear
            >
              <Option value="app">App</Option>
              <Option value="plugin">Plugin</Option>
            </Select>
            <Button type="primary" onClick={handleSearch} loading={loading}>
              Search
            </Button>
            <Button onClick={() => { setSearchText(''); setAllowedPackageType(undefined); queryWorkspaces(); }}>
              Clear
            </Button>
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => setIsCreateModalVisible(true)}
            >
              Create Workspace
            </Button>
          </Space>
        </div>

        <Table
          columns={columns}
          dataSource={workspaces}
          loading={loading}
          rowKey="id"
          pagination={{
            total,
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (total, range) => `${range[0]}-${range[1]} of ${total} workspaces`,
          }}
        />
      </Card>

      {/* Create Workspace Modal */}
      <Modal
        title="Create New Workspace"
        open={isCreateModalVisible}
        onCancel={() => {
          setIsCreateModalVisible(false);
          form.resetFields();
        }}
        footer={null}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={handleCreateWorkspace}
        >
          <Form.Item
            name="key"
            label="Key"
            rules={[{ required: true, message: 'Please enter workspace key' }]}
          >
            <Input placeholder="workspace-key" />
          </Form.Item>
          
          <Form.Item
            name="name"
            label="Name"
          >
            <Input placeholder="Workspace Name" />
          </Form.Item>
          
          <Form.Item
            name="description"
            label="Description"
          >
            <TextArea rows={3} placeholder="Workspace description" />
          </Form.Item>
          
          <Form.Item
            name="allowedPackageType"
            label="Package Type"
          >
            <Select placeholder="Select package type">
              <Option value="app">App</Option>
              <Option value="plugin">Plugin</Option>
            </Select>
          </Form.Item>
          
          <Form.Item
            name="visibility"
            label="Visibility"
          >
            <Select placeholder="Select visibility">
              <Option value="public">Public</Option>
              <Option value="private">Private</Option>
            </Select>
          </Form.Item>
          
          <Form.Item>
            <Space>
              <Button type="primary" htmlType="submit" loading={loading}>
                Create
              </Button>
              <Button onClick={() => {
                setIsCreateModalVisible(false);
                form.resetFields();
              }}>
                Cancel
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>

      {/* Edit Workspace Modal */}
      <Modal
        title="Edit Workspace"
        open={!!editingWorkspace}
        onCancel={() => setEditingWorkspace(null)}
        footer={null}
      >
        {editingWorkspaceData && (
          <Form
            layout="vertical"
            initialValues={{
              key: editingWorkspaceData.key,
              name: editingWorkspaceData.name,
              description: editingWorkspaceData.description,
              allowedPackageType: editingWorkspaceData.allowedPackageType,
              visibility: editingWorkspaceData.visibility,
            }}
            onFinish={handleUpdateWorkspace}
          >
            <Form.Item
              name="key"
              label="Key"
              rules={[{ required: true, message: 'Please enter workspace key' }]}
            >
              <Input placeholder="workspace-key" />
            </Form.Item>
            
            <Form.Item
              name="name"
              label="Name"
            >
              <Input placeholder="Workspace Name" />
            </Form.Item>
            
            <Form.Item
              name="description"
              label="Description"
            >
              <TextArea rows={3} placeholder="Workspace description" />
            </Form.Item>
            
            <Form.Item
              name="allowedPackageType"
              label="Package Type"
            >
              <Select placeholder="Select package type">
                <Option value="app">App</Option>
                <Option value="plugin">Plugin</Option>
              </Select>
            </Form.Item>
            
            <Form.Item
              name="visibility"
              label="Visibility"
            >
              <Select placeholder="Select visibility">
                <Option value="public">Public</Option>
                <Option value="private">Private</Option>
              </Select>
            </Form.Item>
            
            <Form.Item>
              <Space>
                <Button type="primary" htmlType="submit" loading={editingLoading}>
                  Update
                </Button>
                <Button onClick={() => setEditingWorkspace(null)}>
                  Cancel
                </Button>
              </Space>
            </Form.Item>
          </Form>
        )}
      </Modal>
    </div>
  );
};

export default WorkspaceManager;
