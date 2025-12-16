'use client';

import React, { useState, useEffect } from 'react';
import {
  Modal,
  Input,
  List,
  Radio,
  Tag,
  Space,
  Empty,
  Spin,
  Select,
  Button,
  Tooltip,
} from 'antd';
import {
  SearchOutlined,
  CheckCircleOutlined,
  LoadingOutlined,
} from '@ant-design/icons';

interface DecisionTableInfo {
  id: string;
  name: string;
  modelId: string;
  modelName: string;
  version: number;
  deploymentId?: string;
  lastUpdateTime?: string;
  tenantId?: string;
  category?: string;
}

interface SelectDecisionTableModalProps {
  visible: boolean;
  onFinish: (selection: DecisionTableInfo) => void;
  onCancel: () => void;
  currentSelection?: string;
  availableTables?: DecisionTableInfo[];
  loading?: boolean;
}

export const SelectDecisionTableModal: React.FC<SelectDecisionTableModalProps> = ({
  visible,
  onFinish,
  onCancel,
  currentSelection,
  availableTables = [],
  loading = false,
}) => {
  const [searchText, setSearchText] = useState('');
  const [selectedTable, setSelectedTable] = useState<DecisionTableInfo | undefined>();
  const [filteredTables, setFilteredTables] = useState<DecisionTableInfo[]>([]);
  const [workspace, setWorkspace] = useState<string>('all');

  // Initialize modal
  useEffect(() => {
    if (visible && currentSelection) {
      const current = availableTables.find((m) => m.id === currentSelection);
      if (current) {
        setSelectedTable(current);
      }
    }
  }, [visible, currentSelection, availableTables]);

  // Filter tables based on search and workspace
  useEffect(() => {
    let filtered = availableTables.filter((m) => {
      const matchesSearch = !searchText ||
        m.name?.toLowerCase().includes(searchText.toLowerCase()) ||
        m.id?.toLowerCase().includes(searchText.toLowerCase());

      const matchesWorkspace = workspace === 'all' || m.tenantId === workspace;

      return matchesSearch && matchesWorkspace;
    });

    setFilteredTables(filtered);
  }, [availableTables, searchText, workspace]);

  const handleFinish = () => {
    if (selectedTable) {
      onFinish(selectedTable);
      setSelectedTable(undefined);
      setSearchText('');
    }
  };

  const handleCancel = () => {
    setSelectedTable(undefined);
    setSearchText('');
    onCancel();
  };

  const workspaces = [
    { label: 'All Workspaces', value: 'all' },
    ...Array.from(new Set(availableTables.map((m) => m.tenantId))).map((ws) => ({
      label: ws || 'Default',
      value: ws || 'default',
    })),
  ];

  return (
    <Modal
      title="Select Decision Table Reference"
      open={visible}
      onCancel={handleCancel}
      onOk={handleFinish}
      width={800}
      okText="Finish"
      cancelText="Cancel"
      okButtonProps={{ disabled: !selectedTable }}
      centered
      destroyOnClose
    >
      <Spin spinning={loading} indicator={<LoadingOutlined />}>
        {/* Filters */}
        <Space style={{ marginBottom: '16px', width: '100%', display: 'flex' }}>
          <Input
            prefix={<SearchOutlined />}
            placeholder="Search by name or key..."
            value={searchText}
            onChange={(e) => setSearchText(e.target.value)}
            style={{ flex: 1 }}
            allowClear
          />
          <Select
            style={{ width: '180px' }}
            value={workspace}
            onChange={setWorkspace}
            options={workspaces}
          />
        </Space>

        {/* Decision Table List */}
        {filteredTables.length > 0 ? (
          <List
            dataSource={filteredTables}
            renderItem={(table) => (
              <List.Item
                key={table.id}
                onClick={() => setSelectedTable(table)}
                style={{
                  padding: '12px',
                  cursor: 'pointer',
                  border: '1px solid #f0f0f0',
                  borderRadius: '4px',
                  marginBottom: '8px',
                  backgroundColor:
                    selectedTable?.id === table.id ? '#e6f7ff' : '#fafafa',
                  transition: 'all 0.3s ease',
                }}
                onMouseEnter={(e) => {
                  (e.currentTarget as HTMLElement).style.backgroundColor =
                    selectedTable?.id === table.id ? '#e6f7ff' : '#f5f5f5';
                  (e.currentTarget as HTMLElement).style.borderColor = '#1890ff';
                }}
                onMouseLeave={(e) => {
                  (e.currentTarget as HTMLElement).style.backgroundColor =
                    selectedTable?.id === table.id ? '#e6f7ff' : '#fafafa';
                  (e.currentTarget as HTMLElement).style.borderColor = '#f0f0f0';
                }}
              >
                <Radio
                  checked={selectedTable?.id === table.id}
                  onChange={() => setSelectedTable(table)}
                  style={{ marginRight: '12px' }}
                />
                <div style={{ flex: 1 }}>
                  <div style={{ fontWeight: 500, color: '#262626' }}>
                    {table.name}
                    {selectedTable?.id === table.id && (
                      <CheckCircleOutlined
                        style={{ marginLeft: '8px', color: '#52c41a' }}
                      />
                    )}
                  </div>
                  <div style={{ fontSize: '12px', color: '#8c8c8c', marginTop: '4px' }}>
                    <Space>
                      <span>Model: <strong>{table.modelName}</strong></span>
                      <span>v{table.version}</span>
                      {table.deploymentId && (
                        <Tag color="green" style={{ marginRight: 0 }}>Deployed</Tag>
                      )}
                      {!table.deploymentId && (
                        <Tag color="orange" style={{ marginRight: 0 }}>Draft</Tag>
                      )}
                      {table.lastUpdateTime && (
                        <span>
                          {new Date(table.lastUpdateTime).toLocaleDateString()}
                        </span>
                      )}
                    </Space>
                  </div>
                </div>
              </List.Item>
            )}
          />
        ) : (
          <Empty
            description={searchText ? 'No matching Decision Tables found' : 'No Decision Tables available'}
            style={{ marginTop: '32px', marginBottom: '32px' }}
          />
        )}

        {/* Info Message */}
        <div
          style={{
            padding: '12px',
            backgroundColor: '#e6f7ff',
            border: '1px solid #91d5ff',
            borderRadius: '4px',
            marginTop: '16px',
            fontSize: '12px',
            color: '#0050b3',
          }}
        >
          <div style={{ marginBottom: '4px' }}>
            <strong>💡 Note:</strong> Only Decision Table models (DMN) are displayed.
          </div>
          <div>
            Make sure the selected table is compatible with your Decision element's input/output variables.
          </div>
        </div>
      </Spin>
    </Modal>
  );
};

export default SelectDecisionTableModal;
