'use client';

import React, { useState } from 'react';
import { Button, Card, Input, Select, Space, Table, Tag, message, Modal, Form, Upload, Tabs } from 'antd';
import { PlusOutlined, SearchOutlined, EditOutlined, DeleteOutlined, DownloadOutlined, UploadOutlined } from '@ant-design/icons';
import { useModels, useModel } from '@/shared/hooks';
import { ModelRequest, QueryModelsParams } from '@/shared/types';

const { Option } = Select;
const { TextArea } = Input;
const { TabPane } = Tabs;

interface ModelManagerProps {
  className?: string;
}

const ModelManager: React.FC<ModelManagerProps> = ({ className }) => {
  const [searchText, setSearchText] = useState<string>('');
  const [category, setCategory] = useState<string>('');
  const [key, setKey] = useState<string>('');
  const [deployed, setDeployed] = useState<boolean | undefined>();
  const [isCreateModalVisible, setIsCreateModalVisible] = useState<boolean>(false);
  const [editingModel, setEditingModel] = useState<string | null>(null);
  const [form] = Form.useForm();

  // Use the models hook
  const {
    models,
    loading,
    error,
    total,
    refetch,
    createModel: createModelFromHook,
    queryModels
  } = useModels();

  // Use the single model hook for editing
  const {
    model: editingModelData,
    loading: editingLoading,
    updateModel,
    deleteModel,
    getModelSource,
    setModelSource,
    getModelSourceExtra,
    setModelSourceExtra
  } = useModel(editingModel || undefined);

  const handleSearch = () => {
    const params: QueryModelsParams = {};
    if (searchText) params.nameLike = searchText;
    if (category) params.category = category;
    if (key) params.key = key;
    if (deployed !== undefined) params.deployed = deployed;
    
    queryModels(params);
  };

  const handleCreateModel = async (values: ModelRequest) => {
    const result = await createModelFromHook(values);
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

  const handleDeleteModel = async (modelId: string) => {
    Modal.confirm({
      title: 'Are you sure you want to delete this model?',
      content: 'This action cannot be undone.',
      okText: 'Yes, delete it',
      okType: 'danger',
      cancelText: 'Cancel',
      onOk: async () => {
        const success = await deleteModel(modelId);
        if (success) {
          message.success('Model deleted successfully');
          refetch();
        } else {
          message.error('Failed to delete model');
        }
      },
    });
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

  const columns = [
    {
      title: 'ID',
      dataIndex: 'id',
      key: 'id',
      sorter: true,
    },
    {
      title: 'Name',
      dataIndex: 'name',
      key: 'name',
      sorter: true,
    },
    {
      title: 'Key',
      dataIndex: 'key',
      key: 'key',
      sorter: true,
    },
    {
      title: 'Category',
      dataIndex: 'category',
      key: 'category',
      sorter: true,
    },
    {
      title: 'Version',
      dataIndex: 'version',
      key: 'version',
      sorter: true,
    },
    {
      title: 'Deployed',
      dataIndex: 'deploymentId',
      key: 'deployed',
      render: (deploymentId: string) => (
        <Tag color={deploymentId ? 'green' : 'red'}>
          {deploymentId ? 'DEPLOYED' : 'NOT DEPLOYED'}
        </Tag>
      ),
    },
    {
      title: 'Created',
      dataIndex: 'createTime',
      key: 'createTime',
      render: (date: string) => date ? new Date(date).toLocaleDateString() : '-',
    },
    {
      title: 'Actions',
      key: 'actions',
      render: (_: any, record: any) => (
        <Space>
          <Button
            type="text"
            icon={<EditOutlined />}
            onClick={() => handleEditModel(record.id)}
          />
          <Button
            type="text"
            icon={<DownloadOutlined />}
            onClick={() => handleDownloadSource(record.id)}
          />
          <Button
            type="text"
            danger
            icon={<DeleteOutlined />}
            onClick={() => handleDeleteModel(record.id)}
          />
        </Space>
      ),
    },
  ];

  if (error) {
    return (
      <Card className={className}>
        <div style={{ textAlign: 'center', padding: '20px' }}>
          <h3>Error loading models</h3>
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
              placeholder="Search models by name..."
              value={searchText}
              onChange={(e) => setSearchText(e.target.value)}
              onPressEnter={handleSearch}
              style={{ width: 200 }}
              prefix={<SearchOutlined />}
            />
            <Input
              placeholder="Category"
              value={category}
              onChange={(e) => setCategory(e.target.value)}
              style={{ width: 120 }}
            />
            <Input
              placeholder="Key"
              value={key}
              onChange={(e) => setKey(e.target.value)}
              style={{ width: 120 }}
            />
            <Select
              placeholder="Deployment Status"
              value={deployed}
              onChange={setDeployed}
              style={{ width: 150 }}
              allowClear
            >
              <Option value={true}>Deployed</Option>
              <Option value={false}>Not Deployed</Option>
            </Select>
            <Button type="primary" onClick={handleSearch} loading={loading}>
              Search
            </Button>
            <Button onClick={() => { 
              setSearchText(''); 
              setCategory(''); 
              setKey(''); 
              setDeployed(undefined); 
              queryModels(); 
            }}>
              Clear
            </Button>
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => setIsCreateModalVisible(true)}
            >
              Create Model
            </Button>
          </Space>
        </div>

        <Table
          columns={columns}
          dataSource={models}
          loading={loading}
          rowKey="id"
          pagination={{
            total,
            showSizeChanger: true,
            showQuickJumper: true,
            showTotal: (total, range) => `${range[0]}-${range[1]} of ${total} models`,
          }}
        />
      </Card>

      {/* Create Model Modal */}
      <Modal
        title="Create New Model"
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
          onFinish={handleCreateModel}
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
            <TextArea rows={3} placeholder="Model meta information" />
          </Form.Item>
          
          <Form.Item
            name="tenantId"
            label="Tenant ID"
          >
            <Input placeholder="Tenant ID" />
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

      {/* Edit Model Modal */}
      <Modal
        title="Edit Model"
        open={!!editingModel}
        onCancel={() => setEditingModel(null)}
        footer={null}
        width={800}
      >
        {editingModelData && (
          <Tabs defaultActiveKey="details">
            <TabPane tab="Details" key="details">
              <Form
                layout="vertical"
                initialValues={{
                  name: editingModelData.name,
                  key: editingModelData.key,
                  category: editingModelData.category,
                  version: editingModelData.version,
                  metaInfo: editingModelData.metaInfo,
                  tenantId: editingModelData.tenantId,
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
                  <TextArea rows={3} placeholder="Model meta information" />
                </Form.Item>
                
                <Form.Item
                  name="tenantId"
                  label="Tenant ID"
                >
                  <Input placeholder="Tenant ID" />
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
            </TabPane>
            
            <TabPane tab="Source" key="source">
              <Space direction="vertical" style={{ width: '100%' }}>
                <div>
                  <Button
                    icon={<DownloadOutlined />}
                    onClick={() => handleDownloadSource(editingModelData.id)}
                    style={{ marginRight: '8px' }}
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
                </div>
                <div style={{ 
                  border: '1px solid #d9d9d9', 
                  borderRadius: '6px', 
                  padding: '12px',
                  backgroundColor: '#fafafa',
                  minHeight: '200px'
                }}>
                  <p>Source management for model: {editingModelData.name}</p>
                  <p>Model ID: {editingModelData.id}</p>
                  {editingModelData.sourceUrl && (
                    <p>Source URL: {editingModelData.sourceUrl}</p>
                  )}
                </div>
              </Space>
            </TabPane>
          </Tabs>
        )}
      </Modal>
    </div>
  );
};

export default ModelManager;