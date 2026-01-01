import React, { useState } from 'react';
import {
  Modal,
  Form,
  Input,
  Button,
  Space,
  Alert,
  Spin,
  Result,
  message,
  Divider,
  Tooltip,
  Select,
  DatePicker,
} from 'antd';
import {
  RocketOutlined,
  CheckCircleOutlined,
  ExclamationCircleOutlined,
  CopyOutlined,
} from '@ant-design/icons';
import { useDeployDecisionService } from '@/shared/hooks/useDeployDecisionService';
import type { DecisionServiceModel } from '@/shared/lib/editorManager';

interface DeployDecisionServiceModalProps {
  visible: boolean;
  onCancel: () => void;
  onSuccess?: (deploymentId: string) => void;
  model: DecisionServiceModel;
  xmlContent: string;
}

type DeploymentStep = 'input' | 'deploying' | 'success' | 'error';

/**
 * Modal component for deploying decision service models
 * Provides UI for deployment configuration and status tracking
 */
export const DeployDecisionServiceModal: React.FC<DeployDecisionServiceModalProps> = ({
  visible,
  onCancel,
  onSuccess,
  model,
  xmlContent,
}) => {
  const [form] = Form.useForm();
  const { deploy, deploying, error: deployError } = useDeployDecisionService();
  const [deploymentStep, setDeploymentStep] = useState<DeploymentStep>('input');
  const [deploymentResult, setDeploymentResult] = useState<any>(null);
  const [deploymentConfig, setDeploymentConfig] = useState({
    deploymentName: `${model.name}-${new Date().toISOString().slice(0, 10)}`,
    deploymentKey: model.id,
    description: model.description || `Decision service: ${model.name}`,
    tenantId: '',
  });

  const handleDeploy = async () => {
    try {
      // Validate form
      await form.validateFields();

      setDeploymentStep('deploying');

      const result = await deploy(
        deploymentConfig.deploymentName,
        xmlContent
      );

      if (result.success) {
        setDeploymentResult(result);
        setDeploymentStep('success');
        message.success('Decision service deployed successfully!');

        // Call success callback
        if (onSuccess && result.deploymentId) {
          onSuccess(result.deploymentId);
        }
      } else {
        setDeploymentResult(result);
        setDeploymentStep('error');
        message.error(`Deployment failed: ${result.error}`);
      }
    } catch (err) {
      console.error('Deployment error:', err);
      const errorMessage = err instanceof Error ? err.message : 'Deployment failed';
      setDeploymentResult({ error: errorMessage });
      setDeploymentStep('error');
      message.error(errorMessage);
    }
  };

  const handleReset = () => {
    setDeploymentStep('input');
    setDeploymentResult(null);
    form.resetFields();
    setDeploymentConfig({
      deploymentName: `${model.name}-${new Date().toISOString().slice(0, 10)}`,
      deploymentKey: model.id,
      description: model.description || `Decision service: ${model.name}`,
      tenantId: '',
    });
  };

  const handleClose = () => {
    handleReset();
    onCancel();
  };

  const copyToClipboard = (text: string) => {
    navigator.clipboard.writeText(text);
    message.success('Copied to clipboard!');
  };

  return (
    <Modal
      title={
        <Space>
          <RocketOutlined style={{ fontSize: '20px', color: '#1890ff' }} />
          <span>Deploy Decision Service</span>
        </Space>
      }
      open={visible}
      onCancel={handleClose}
      width={700}
      footer={null}
      closeIcon={true}
      destroyOnClose
    >
      {deploymentStep === 'input' && (
        <Form
          form={form}
          layout="vertical"
          onFinish={handleDeploy}
          initialValues={deploymentConfig}
        >
          <Alert
            message="Deploy Decision Service"
            description={`This will deploy the decision service "${model.name}" to the backend. Make sure all changes are saved before deploying.`}
            type="info"
            showIcon
            style={{ marginBottom: '16px' }}
          />

          <Divider orientation="left" plain>
            Model Information
          </Divider>

          <Form.Item label="Model ID" required>
            <Input
              value={model.id}
              disabled
              addonAfter={
                <Tooltip title="Copy ID">
                  <CopyOutlined
                    onClick={() => copyToClipboard(model.id)}
                    style={{ cursor: 'pointer' }}
                  />
                </Tooltip>
              }
            />
          </Form.Item>

          <Form.Item label="Model Name" required>
            <Input value={model.name} disabled />
          </Form.Item>

          <Form.Item label="Model Description">
            <Input.TextArea value={model.description} disabled rows={2} />
          </Form.Item>

          <Divider orientation="left" plain>
            Deployment Configuration
          </Divider>

          <Form.Item
            name="deploymentName"
            label="Deployment Name"
            required
            rules={[
              { required: true, message: 'Deployment name is required' },
              { min: 3, message: 'Deployment name must be at least 3 characters' },
            ]}
            tooltip="A unique name for this deployment version"
          >
            <Input
              placeholder="e.g., decision-service-2024-01-15"
              onChange={(e) =>
                setDeploymentConfig({ ...deploymentConfig, deploymentName: e.target.value })
              }
            />
          </Form.Item>

          <Form.Item
            name="deploymentKey"
            label="Deployment Key"
            required
            rules={[{ required: true, message: 'Deployment key is required' }]}
            tooltip="A unique key to identify this deployment"
          >
            <Input
              placeholder="e.g., course-approval"
              onChange={(e) =>
                setDeploymentConfig({ ...deploymentConfig, deploymentKey: e.target.value })
              }
            />
          </Form.Item>

          <Form.Item
            name="description"
            label="Deployment Description"
            tooltip="Optional description for this deployment"
          >
            <Input.TextArea
              placeholder="Describe the purpose of this deployment..."
              rows={3}
              onChange={(e) =>
                setDeploymentConfig({ ...deploymentConfig, description: e.target.value })
              }
            />
          </Form.Item>

          <Form.Item
            name="tenantId"
            label="Tenant ID (Optional)"
            tooltip="Specify a tenant if this is a multi-tenant deployment"
          >
            <Input
              placeholder="Leave empty for default tenant"
              onChange={(e) =>
                setDeploymentConfig({ ...deploymentConfig, tenantId: e.target.value })
              }
            />
          </Form.Item>

          <Divider />

          <Form.Item>
            <Space style={{ width: '100%', justifyContent: 'flex-end' }}>
              <Button onClick={handleClose}>Cancel</Button>
              <Button type="primary" htmlType="submit" loading={deploying} icon={<RocketOutlined />}>
                Deploy Decision Service
              </Button>
            </Space>
          </Form.Item>
        </Form>
      )}

      {deploymentStep === 'deploying' && (
        <div style={{ textAlign: 'center', padding: '48px 0' }}>
          <Spin size="large" tip="Deploying decision service..." />
          <div style={{ marginTop: '24px', color: '#666' }}>
            Please wait while your decision service is being deployed...
          </div>
        </div>
      )}

      {deploymentStep === 'success' && deploymentResult && (
        <div>
          <Result
            status="success"
            title="Deployment Successful"
            subTitle={`Your decision service "${model.name}" has been deployed successfully.`}
            extra={[
              <Button type="primary" key="close" onClick={handleClose}>
                Close
              </Button>,
            ]}
          />

          <Divider />

          <div style={{ backgroundColor: '#f5f5f5', padding: '16px', borderRadius: '4px' }}>
            <div style={{ marginBottom: '8px' }}>
              <strong>Deployment Details:</strong>
            </div>
            <div style={{ fontSize: '12px', color: '#666', lineHeight: '1.8' }}>
              <div>
                <strong>Deployment ID:</strong>{' '}
                <code style={{ backgroundColor: '#fff' }}>{deploymentResult.deploymentId}</code>
              </div>
              <div>
                <strong>Timestamp:</strong> {deploymentResult.timestamp}
              </div>
              <div>
                <strong>Model Name:</strong> {model.name}
              </div>
              <div>
                <strong>Model ID:</strong> {model.id}
              </div>
            </div>
          </div>
        </div>
      )}

      {deploymentStep === 'error' && deploymentResult && (
        <div>
          <Result
            status="error"
            title="Deployment Failed"
            subTitle="There was an error deploying your decision service. Please check the details below."
            extra={[
              <Button type="primary" key="retry" onClick={handleReset}>
                Try Again
              </Button>,
              <Button key="close" onClick={handleClose}>
                Close
              </Button>,
            ]}
          />

          <Divider />

          <Alert
            message="Error Details"
            description={deploymentResult.error || deployError || 'Unknown error occurred'}
            type="error"
            showIcon
            style={{ marginTop: '16px' }}
          />
        </div>
      )}
    </Modal>
  );
};

export default DeployDecisionServiceModal;
