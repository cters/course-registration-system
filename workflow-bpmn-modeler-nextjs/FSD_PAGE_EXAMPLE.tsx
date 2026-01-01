'use client';

import React, { useState, useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { Button, Space, Row, Col, Input, Avatar, message, Modal, Form, Upload } from 'antd';
import { SearchOutlined, PlusOutlined, UserOutlined, FilterOutlined, UploadOutlined, ImportOutlined } from '@ant-design/icons';
import { ModelTable } from '@/widgets/model-table';
import { useCreateModel } from '@/features/create-model';
import { useEditModel } from '@/features/edit-model';
import { useDeleteModel } from '@/features/delete-model';
import { useImportModel } from '@/features/import-model';
import { Model, modelApi } from '@/entities/model';
import { categorizeModel, getModelEditorPath, getFileExtension } from '@/shared/utils/model';

const { Search } = Input;

export default function HomePage() {
  const router = useRouter();
  const [models, setModels] = useState<Model[]>([]);
  const [loading, setLoading] = useState(false);
  const [searchValue, setSearchValue] = useState('');
  const [filterValue, setFilterValue] = useState('');
  const [activeTab, setActiveTab] = useState('main-models');

  // Use feature hooks
  const createFeature = useCreateModel();
  const editFeature = useEditModel();
  const deleteFeature = useDeleteModel();
  const importFeature = useImportModel();

  // Modal states
  const [isCreateModalVisible, setIsCreateModalVisible] = useState(false);
  const [isImportModalVisible, setIsImportModalVisible] = useState(false);
  const [editingModel, setEditingModel] = useState<Model | null>(null);
  const [deleteModalVisible, setDeleteModalVisible] = useState(false);
  const [modelToDelete, setModelToDelete] = useState<Model | null>(null);

  const [form] = Form.useForm();

  // Load models
  const loadModels = async () => {
    setLoading(true);
    try {
      const response = await modelApi.list();
      setModels(response.data || []);
    } catch (error: any) {
      message.error('Failed to load models');
      console.error(error);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadModels();
  }, []);

  // Handle model selection to navigate to editor
  const handleModelClick = (model: Model) => {
    const category = categorizeModel(model.name, model.key, model.category);
    const path = getModelEditorPath(category, model.id, model.name);
    router.push(path);
  };

  // Create model
  const handleCreateModel = async (values: any) => {
    try {
      await createFeature.createModel({
        name: values.name,
        key: values.key,
        category: values.category,
        metaInfo: values.metaInfo,
        tenantId: 'default',
      });
      message.success('Model created successfully');
      setIsCreateModalVisible(false);
      form.resetFields();
      await loadModels();
    } catch (error: any) {
      message.error(createFeature.error || 'Failed to create model');
    }
  };

  // Edit model
  const handleEditModel = (modelId: string) => {
    const model = models.find(m => m.id === modelId);
    if (!model) return;
    setEditingModel(model);
    form.setFieldsValue(model);
  };

  const handleUpdateModel = async (values: any) => {
    if (!editingModel) return;
    try {
      await editFeature.updateModel(editingModel.id, {
        name: values.name,
        key: values.key,
        category: values.category,
        metaInfo: values.metaInfo,
      });
      message.success('Model updated successfully');
      setEditingModel(null);
      await loadModels();
    } catch (error: any) {
      message.error(editFeature.error || 'Failed to update model');
    }
  };

  // Delete model
  const handleDeleteModel = (modelId: string) => {
    const model = models.find(m => m.id === modelId);
    if (!model) return;
    setModelToDelete(model);
    setDeleteModalVisible(true);
  };

  const confirmDelete = async () => {
    if (!modelToDelete) return;
    try {
      await deleteFeature.deleteModel(modelToDelete.id);
      message.success('Model deleted successfully');
      setDeleteModalVisible(false);
      setModelToDelete(null);
      await loadModels();
    } catch (error: any) {
      message.error(deleteFeature.error || 'Failed to delete model');
    }
  };

  // Download source
  const handleDownloadSource = async (modelId: string) => {
    try {
      const model = models.find(m => m.id === modelId);
      const source = await modelApi.getSource(modelId);
      const extension = getFileExtension(model?.category || 'xml');
      
      const blob = new Blob([source], { type: 'application/xml' });
      const url = window.URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = `${model?.name || `model-${modelId}`}.${extension}`;
      document.body.appendChild(a);
      a.click();
      window.URL.revokeObjectURL(url);
      document.body.removeChild(a);
      message.success('Source downloaded successfully');
    } catch (error: any) {
      message.error('Failed to download source');
    }
  };

  const tabs = [
    { key: 'main-models', label: 'Main models' },
    { key: 'starred', label: 'Starred' },
    { key: 'modified', label: 'Modified' },
    { key: 'modified-by-me', label: 'Modified by me' },
    { key: 'my-locked', label: 'My locked models' },
    { key: 'all-models', label: 'All models' },
  ];

  return (
    <div style={{ minHeight: '100vh', backgroundColor: '#ffffff', padding: '24px' }}>
      {/* Header */}
      <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: '32px' }}>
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
            fontWeight: 'bold',
          }}>
            ↑
          </div>
          <span style={{ fontSize: '18px', fontWeight: '600', color: '#262626' }}>
            Workflow Modeler
          </span>
        </div>

        <div style={{ flex: 1, maxWidth: '400px', margin: '0 32px' }}>
          <Search
            placeholder="Search for models"
            value={searchValue}
            onChange={(e) => setSearchValue(e.target.value)}
            style={{ width: '100%' }}
            prefix={<SearchOutlined style={{ color: '#8c8c8c' }} />}
          />
        </div>

        <Avatar icon={<UserOutlined />} style={{ backgroundColor: '#f0f0f0', color: '#8c8c8c' }} />
      </div>

      {/* Content */}
      <div style={{ marginBottom: '32px' }}>
        <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between', marginBottom: '24px' }}>
          <h1 style={{ fontSize: '32px', fontWeight: '600', color: '#262626', margin: '0' }}>Models</h1>

          <div style={{ display: 'flex', alignItems: 'center', gap: '16px' }}>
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
            <Button
              type="default"
              icon={<ImportOutlined />}
              onClick={() => setIsImportModalVisible(true)}
              style={{ borderRadius: '20px', height: '32px', paddingLeft: '16px', paddingRight: '16px' }}
              title="Import model"
            >
              Import
            </Button>
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => setIsCreateModalVisible(true)}
              style={{
                backgroundColor: '#ff4d4f',
                borderColor: '#ff4d4f',
                borderRadius: '20px',
                height: '32px',
                paddingLeft: '16px',
                paddingRight: '16px',
              }}
            >
              Create
            </Button>
          </div>
        </div>

        {/* Tabs */}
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
                marginBottom: '-1px',
              }}
            >
              {tab.label}
            </button>
          ))}
        </div>
      </div>

      {/* Model Table */}
      <Row gutter={[24, 24]}>
        <Col xs={24}>
          <ModelTable
            models={models}
            loading={loading}
            onEdit={handleEditModel}
            onDelete={handleDeleteModel}
            onDownload={handleDownloadSource}
            onRowClick={handleModelClick}
          />
        </Col>
      </Row>

      {/* Create Model Modal */}
      <Modal
        title="Create New Model"
        open={isCreateModalVisible}
        onCancel={() => {
          setIsCreateModalVisible(false);
          form.resetFields();
        }}
        footer={null}
        width={600}
      >
        <Form
          layout="vertical"
          form={form}
          onFinish={handleCreateModel}
        >
          <Form.Item name="name" label="Name" rules={[{ required: true }]}>
            <Input placeholder="Model Name" />
          </Form.Item>
          <Form.Item name="key" label="Key" rules={[{ required: true }]}>
            <Input placeholder="model-key" />
          </Form.Item>
          <Form.Item name="category" label="Category" rules={[{ required: true }]}>
            <Input placeholder="bpmn, dmn, cmmn" />
          </Form.Item>
          <Form.Item name="metaInfo" label="Meta Info">
            <Input.TextArea rows={3} placeholder="Model meta information" />
          </Form.Item>
          <Form.Item>
            <Space>
              <Button type="primary" htmlType="submit" loading={createFeature.loading}>
                Create
              </Button>
              <Button onClick={() => setIsCreateModalVisible(false)}>Cancel</Button>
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
        width={600}
      >
        <Form layout="vertical" form={form} onFinish={handleUpdateModel}>
          <Form.Item name="name" label="Name">
            <Input placeholder="Model Name" />
          </Form.Item>
          <Form.Item name="key" label="Key">
            <Input placeholder="model-key" />
          </Form.Item>
          <Form.Item name="metaInfo" label="Meta Info">
            <Input.TextArea rows={3} placeholder="Model meta information" />
          </Form.Item>
          <Form.Item>
            <Space>
              <Button type="primary" htmlType="submit" loading={editFeature.loading}>
                Update
              </Button>
              <Button onClick={() => setEditingModel(null)}>Cancel</Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>

      {/* Delete Confirmation Modal */}
      <Modal
        title="Delete Model"
        open={deleteModalVisible}
        onOk={confirmDelete}
        onCancel={() => {
          setDeleteModalVisible(false);
          setModelToDelete(null);
        }}
        okText="Yes, delete it"
        cancelText="Cancel"
        okType="danger"
        confirmLoading={deleteFeature.loading}
      >
        <p>Are you sure you want to delete this model?</p>
        <p>This action cannot be undone.</p>
      </Modal>
    </div>
  );
}
