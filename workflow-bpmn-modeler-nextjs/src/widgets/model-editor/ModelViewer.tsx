import React, { useState } from 'react';
import { Button, Card, Spin, Alert, Descriptions, Tag, Space } from 'antd';
import { useGetModel } from '@/shared/hooks';

interface ModelViewerProps {
  modelId?: string;
}

const ModelViewer: React.FC<ModelViewerProps> = ({ modelId }) => {
  const [currentModelId, setCurrentModelId] = useState(modelId || '');
  const { getModel, loading, error } = useGetModel();
  const [modelData, setModelData] = useState<any>(null);

  const handleGetModel = async () => {
    if (!currentModelId.trim()) {
      return;
    }

    const result = await getModel(currentModelId);
    if (result.success) {
      setModelData(result.data);
    }
  };

  return (
    <div style={{ padding: '24px' }}>
      <Card title="Model Viewer" style={{ marginBottom: '16px' }}>
        <Space direction="vertical" style={{ width: '100%' }}>
          <div>
            <input
              type="text"
              value={currentModelId}
              onChange={(e) => setCurrentModelId(e.target.value)}
              placeholder="Enter Model ID"
              style={{ 
                padding: '8px 12px', 
                marginRight: '8px', 
                border: '1px solid #d9d9d9',
                borderRadius: '4px',
                width: '200px'
              }}
            />
            <Button 
              type="primary" 
              onClick={handleGetModel}
              loading={loading}
              disabled={!currentModelId.trim()}
            >
              Get Model
            </Button>
          </div>

          {error && (
            <Alert
              message="Error"
              description={error}
              type="error"
              showIcon
            />
          )}

          {loading && (
            <div style={{ textAlign: 'center', padding: '20px' }}>
              <Spin size="large" />
            </div>
          )}

          {modelData && (
            <Card title="Model Details" size="small">
              <Descriptions column={1} size="small">
                <Descriptions.Item label="ID">
                  {modelData.id || '-'}
                </Descriptions.Item>
                <Descriptions.Item label="Name">
                  {modelData.name || '-'}
                </Descriptions.Item>
                <Descriptions.Item label="Key">
                  {modelData.key || '-'}
                </Descriptions.Item>
                <Descriptions.Item label="Category">
                  <Tag color="blue">{modelData.category || '-'}</Tag>
                </Descriptions.Item>
                <Descriptions.Item label="Version">
                  <Tag color="green">{modelData.version || '-'}</Tag>
                </Descriptions.Item>
                <Descriptions.Item label="Deployment ID">
                  {modelData.deploymentId ? (
                    <Tag color="green">{modelData.deploymentId}</Tag>
                  ) : (
                    <Tag color="red">Not Deployed</Tag>
                  )}
                </Descriptions.Item>
                <Descriptions.Item label="Tenant ID">
                  {modelData.tenantId || 'Default'}
                </Descriptions.Item>
                <Descriptions.Item label="Create Time">
                  {modelData.createTime ? new Date(modelData.createTime).toLocaleString() : '-'}
                </Descriptions.Item>
                <Descriptions.Item label="Last Update Time">
                  {modelData.lastUpdateTime ? new Date(modelData.lastUpdateTime).toLocaleString() : '-'}
                </Descriptions.Item>
                <Descriptions.Item label="Meta Info">
                  {modelData.metaInfo || '-'}
                </Descriptions.Item>
                <Descriptions.Item label="URL">
                  <a href={modelData.url} target="_blank" rel="noopener noreferrer">
                    {modelData.url}
                  </a>
                </Descriptions.Item>
                {modelData.deploymentUrl && (
                  <Descriptions.Item label="Deployment URL">
                    <a href={modelData.deploymentUrl} target="_blank" rel="noopener noreferrer">
                      {modelData.deploymentUrl}
                    </a>
                  </Descriptions.Item>
                )}
                {modelData.sourceUrl && (
                  <Descriptions.Item label="Source URL">
                    <a href={modelData.sourceUrl} target="_blank" rel="noopener noreferrer">
                      {modelData.sourceUrl}
                    </a>
                  </Descriptions.Item>
                )}
                {modelData.sourceExtraUrl && (
                  <Descriptions.Item label="Source Extra URL">
                    <a href={modelData.sourceExtraUrl} target="_blank" rel="noopener noreferrer">
                      {modelData.sourceExtraUrl}
                    </a>
                  </Descriptions.Item>
                )}
              </Descriptions>
            </Card>
          )}
        </Space>
      </Card>
    </div>
  );
};

export default ModelViewer;
