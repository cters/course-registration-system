// Model table widget
'use client';

import React from 'react';
import { Table, Tag, Space, Button, Dropdown } from 'antd';
import { MoreOutlined, EditOutlined, DeleteOutlined, DownloadOutlined } from '@ant-design/icons';
import { Model } from '@/entities/model';
import { categorizeModel, getModelEditorPath } from '@/shared/utils/model';
import { CATEGORY_LABELS, CATEGORY_COLORS } from '@/shared/constants/models';

export interface ModelTableProps {
  models: Model[];
  loading?: boolean;
  onEdit?: (modelId: string) => void;
  onDelete?: (modelId: string) => void;
  onDownload?: (modelId: string) => void;
  onRowClick?: (model: Model) => void;
}

export function ModelTable({
  models,
  loading = false,
  onEdit,
  onDelete,
  onDownload,
  onRowClick,
}: ModelTableProps) {
  const columns = [
    {
      title: 'MODEL',
      dataIndex: 'name',
      key: 'name',
      render: (text: string, record: Model) => {
        const category = categorizeModel(record.name, record.key, record.category);
        const color = CATEGORY_COLORS[category] || '#1890ff';

        return (
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            <div
              style={{
                width: '24px',
                height: '24px',
                backgroundColor: color,
                borderRadius: '4px',
              }}
            />
            <a
              style={{ color: '#1890ff', cursor: 'pointer' }}
              onClick={() => onRowClick?.(record)}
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
      render: (text: string) => <span style={{ color: '#8c8c8c' }}>{text || '-'}</span>,
    },
    {
      title: 'VERSION',
      dataIndex: 'version',
      key: 'version',
      render: (version: number) => <Tag color="blue">v{version || 1}</Tag>,
    },
    {
      title: 'DEPLOYED',
      dataIndex: 'deploymentId',
      key: 'deployed',
      render: (deploymentId: string | undefined) => {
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
      render: (record: Model) => (
        <Dropdown
          menu={{
            items: [
              {
                key: 'edit',
                icon: <EditOutlined />,
                label: 'Edit',
                onClick: () => onEdit?.(record.id),
              },
              {
                key: 'download',
                icon: <DownloadOutlined />,
                label: 'Download Source',
                onClick: () => onDownload?.(record.id),
              },
              {
                key: 'delete',
                icon: <DeleteOutlined />,
                label: 'Delete',
                onClick: () => onDelete?.(record.id),
              },
            ],
          }}
          trigger={['click']}
        >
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
    <Table
      columns={columns}
      dataSource={models}
      rowKey="id"
      loading={loading}
      pagination={{
        total: models.length,
        showSizeChanger: true,
        showQuickJumper: true,
        showTotal: (total, range) => `${range[0]}-${range[1]} of ${total} models`,
      }}
      locale={{
        emptyText: loading ? 'Loading models...' : 'No models found. Create your first model to get started.',
      }}
      style={{
        backgroundColor: '#ffffff',
        borderRadius: '8px',
        border: '1px solid #f0f0f0',
      }}
    />
  );
}
