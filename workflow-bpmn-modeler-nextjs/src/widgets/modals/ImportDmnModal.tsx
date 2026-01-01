'use client';

import React, { useState, useRef } from 'react';
import {
  Modal,
  Form,
  Input,
  Button,
  Space,
  message,
  Upload,
  Row,
  Col,
  Card,
  Divider,
  Spin,
  Alert,
  Steps,
  Progress,
  Tag,
} from 'antd';
import {
  UploadOutlined,
  InboxOutlined,
  FileTextOutlined,
  CheckCircleOutlined,
  LoadingOutlined,
  ExclamationCircleOutlined,
} from '@ant-design/icons';
import type { UploadFile } from 'antd/es/upload/interface';
import {
  validateDmnXml,
  extractModelNameFromFilename,
  generateModelKey,
  generateUniqueModelKey,
  readFileAsText,
  importDmnFile,
  isDuplicateKeyError,
  formatDuplicateKeyMessage,
  detectDmnCategory,
} from '@/shared/lib/dmnImportService';

interface ImportDmnModalProps {
  visible: boolean;
  onCancel: () => void;
  onSuccess?: (modelId: string, modelName: string) => void;
  onBeforeClose?: () => void;
}

type UploadStatus = 'idle' | 'validating' | 'creating' | 'uploading' | 'success' | 'error';

export const ImportDmnModal: React.FC<ImportDmnModalProps> = ({
  visible,
  onCancel,
  onSuccess,
  onBeforeClose,
}) => {
  const [form] = Form.useForm();
  const [fileList, setFileList] = useState<UploadFile[]>([]);
  const [xmlContent, setXmlContent] = useState<string>('');
  const [uploadStatus, setUploadStatus] = useState<UploadStatus>('idle');
  const [statusMessage, setStatusMessage] = useState<string>('');
  const [errorMessage, setErrorMessage] = useState<string>('');
  const [isDuplicateKeyErrorState, setIsDuplicateKeyErrorState] = useState(false);
  const [currentStep, setCurrentStep] = useState<number>(0);
  const [detectedCategory, setDetectedCategory] = useState<'dmn' | 'decisionservice'>('dmn');
  const fileInputRef = useRef<HTMLInputElement>(null);

  // Reset form when modal opens/closes
  React.useEffect(() => {
    if (visible) {
      form.resetFields();
      setFileList([]);
      setXmlContent('');
      setUploadStatus('idle');
      setStatusMessage('');
      setErrorMessage('');
      setIsDuplicateKeyErrorState(false);
      setCurrentStep(0);
      setDetectedCategory('dmn');
    }
  }, [visible, form]);

  const handleFileSelect = async (file: File) => {
    try {
      setUploadStatus('validating');
      setStatusMessage('Validating XML file...');
      setErrorMessage('');

      // Check file extension
      const fileName = file.name.toLowerCase();
      if (!fileName.endsWith('.dmn') && !fileName.endsWith('.xml')) {
        setErrorMessage('Please select a .dmn or .xml file');
        setUploadStatus('error');
        return false;
      }

      // Read file content
      const content = await readFileAsText(file);
      setXmlContent(content);

      // Validate XML content
      const validation = validateDmnXml(content);
      if (!validation.isValid) {
        setErrorMessage(validation.error || 'Invalid DMN XML');
        setUploadStatus('error');
        return false;
      }

      // Extract model name from filename
      const modelName = extractModelNameFromFilename(file.name);
      const modelKey = generateModelKey(modelName);

      // Detect category (dmn or decisionservice)
      const category = detectDmnCategory(content);
      setDetectedCategory(category);

      // Set form values
      form.setFieldsValue({
        modelName,
        modelKey,
      });

      // Set file list
      setFileList([file as any]);
      setUploadStatus('idle');
      setStatusMessage('File validated successfully');
      setCurrentStep(1);

      return false; // Prevent default upload behavior
    } catch (error) {
      const errorMsg = error instanceof Error ? error.message : 'Failed to process file';
      setErrorMessage(errorMsg);
      setUploadStatus('error');
      return false;
    }
  };

  const handleSubmit = async (values: any) => {
    try {
      if (!xmlContent) {
        message.error('Please select a DMN file first');
        return;
      }

      setUploadStatus('creating');
      setStatusMessage('Creating DMN model...');
      setCurrentStep(1);

      const fileName = fileList[0]?.name || 'model.dmn';

      // Import the DMN file (2-step process)
      const createdModel = await importDmnFile({
        xmlContent,
        modelName: values.modelName,
        modelKey: values.modelKey,
        description: values.description || undefined,
        filename: fileName,
      });

      setUploadStatus('success');
      setStatusMessage('DMN model imported successfully!');
      setCurrentStep(2);

      // Show success message
      message.success(`Model "${values.modelName}" imported successfully`);

      // Callback to parent component
      if (onSuccess) {
        setTimeout(() => {
          onSuccess(createdModel.id, createdModel.name);
        }, 500);
      }

      // Close modal after delay
      setTimeout(() => {
        handleClose();
      }, 1000);
    } catch (error) {
      const errorMsg = error instanceof Error ? error.message : 'Import failed';
      setErrorMessage(errorMsg);
      setUploadStatus('error');
      setCurrentStep(1);
      
      // Check if it's a duplicate key error
      if (error instanceof Error && (error as any).isDuplicateKey) {
        setIsDuplicateKeyErrorState(true);
      }
      
      message.error(errorMsg);
    }
  };

  const handleAutoFixKey = () => {
    // Generate a unique key by appending timestamp
    const currentKey = form.getFieldValue('modelKey');
    const uniqueKey = generateUniqueModelKey(currentKey);
    form.setFieldsValue({ modelKey: uniqueKey });
    setIsDuplicateKeyErrorState(false);
    setErrorMessage('');
    message.info(`Key updated to: ${uniqueKey}`);
  };

  const handleClose = () => {
    if (onBeforeClose) {
      onBeforeClose();
    }
    onCancel();
  };

  const isLoading = uploadStatus === 'validating' || uploadStatus === 'creating' || uploadStatus === 'uploading';

  return (
    <Modal
      title="Import DMN Model"
      open={visible}
      onCancel={handleClose}
      width={600}
      footer={null}
      centered
    >
      <Spin spinning={isLoading} tip={statusMessage}>
        <Form
          form={form}
          layout="vertical"
          onFinish={handleSubmit}
          autoComplete="off"
        >
          {/* Status Alert */}
          {statusMessage && uploadStatus !== 'error' && (
            <Alert
              message={statusMessage}
              type="info"
              icon={uploadStatus === 'success' ? <CheckCircleOutlined /> : <LoadingOutlined />}
              showIcon
              style={{ marginBottom: 16 }}
            />
          )}

          {errorMessage && (
            <Alert
              message={isDuplicateKeyErrorState ? 'Duplicate Model Key' : 'Error'}
              description={
                <div>
                  <p>{errorMessage}</p>
                  {isDuplicateKeyErrorState && (
                    <div style={{ marginTop: 12 }}>
                      <p style={{ marginBottom: 8, fontSize: 12 }}>
                        <strong>Suggested actions:</strong>
                      </p>
                      <Space direction="vertical" style={{ width: '100%' }}>
                        <Button
                          size="small"
                          type="primary"
                          onClick={handleAutoFixKey}
                          style={{ width: '100%' }}
                        >
                          Auto-Generate Unique Key
                        </Button>
                        <div style={{ fontSize: 12, color: '#666' }}>
                          Or manually edit the "Model Key" field below to use a different key
                        </div>
                      </Space>
                    </div>
                  )}
                </div>
              }
              type="error"
              icon={<ExclamationCircleOutlined />}
              showIcon
              closable
              onClose={() => {
                setErrorMessage('');
                setIsDuplicateKeyErrorState(false);
              }}
              style={{ marginBottom: 16 }}
            />
          )}

          {/* File Upload Area */}
          {uploadStatus !== 'success' && (
            <>
              <Form.Item label="Select DMN File">
                <Upload.Dragger
                  name="file"
                  maxCount={1}
                  fileList={fileList}
                  beforeUpload={handleFileSelect}
                  disabled={uploadStatus !== 'idle' && uploadStatus !== 'error'}
                  accept=".dmn,.xml"
                >
                  <p className="ant-upload-drag-icon">
                    {uploadStatus === 'validating' ? (
                      <LoadingOutlined />
                    ) : (
                      <InboxOutlined />
                    )}
                  </p>
                  <p className="ant-upload-text">
                    Click or drag a DMN file to this area
                  </p>
                  <p className="ant-upload-hint">
                    Supports .dmn or .xml files only
                  </p>
                </Upload.Dragger>
              </Form.Item>

              {fileList.length > 0 && (
                <>
                  <Divider />

                  {/* Detected Category */}
                  <div style={{ marginBottom: 16, padding: '8px 12px', backgroundColor: '#f5f5f5', borderRadius: '4px' }}>
                    <span style={{ fontSize: 12, color: '#666' }}>Detected Type: </span>
                    {detectedCategory === 'decisionservice' ? (
                      <Tag color="purple" style={{ marginLeft: 4 }}>Decision Service</Tag>
                    ) : (
                      <Tag color="blue" style={{ marginLeft: 4 }}>DMN Decision Table</Tag>
                    )}
                  </div>

                  {/* Model Name */}
                  <Form.Item
                    label="Model Name"
                    name="modelName"
                    rules={[
                      { required: true, message: 'Please enter model name' },
                      { min: 1, message: 'Model name is required' },
                    ]}
                  >
                    <Input
                      placeholder="e.g., Loan Decision"
                      disabled={isLoading}
                    />
                  </Form.Item>

                  {/* Model Key */}
                  <Form.Item
                    label="Model Key"
                    name="modelKey"
                    tooltip="Unique identifier for the model (lowercase, no spaces)"
                    rules={[
                      { required: true, message: 'Please enter model key' },
                      {
                        pattern: /^[a-z0-9\-_]+$/,
                        message: 'Key must contain only lowercase letters, numbers, hyphens, and underscores',
                      },
                    ]}
                  >
                    <Input
                      placeholder="e.g., loan-decision"
                      disabled={isLoading}
                    />
                  </Form.Item>

                  {/* Description (Optional) */}
                  <Form.Item
                    label="Description (Optional)"
                    name="description"
                  >
                    <Input.TextArea
                      placeholder="Add a description for this model..."
                      rows={3}
                      disabled={isLoading}
                    />
                  </Form.Item>

                  <Divider />

                  {/* Form Actions */}
                  <Form.Item>
                    <Space style={{ width: '100%', justifyContent: 'flex-end' }}>
                      <Button onClick={handleClose} disabled={isLoading}>
                        Cancel
                      </Button>
                      <Button
                        type="primary"
                        htmlType="submit"
                        loading={isLoading}
                        disabled={uploadStatus === 'error' || uploadStatus === 'success'}
                      >
                        {uploadStatus === 'creating' ? 'Importing...' : 'Import'}
                      </Button>
                    </Space>
                  </Form.Item>
                </>
              )}
            </>
          )}

          {/* Success State */}
          {uploadStatus === 'success' && (
            <Card style={{ textAlign: 'center' }}>
              <div style={{ marginBottom: 24 }}>
                <CheckCircleOutlined style={{ fontSize: 48, color: '#52c41a' }} />
              </div>
              <p style={{ fontSize: 16, fontWeight: 'bold', marginBottom: 8 }}>
                {form.getFieldValue('modelName')} imported successfully!
              </p>
              <p style={{ color: '#666', marginBottom: 16 }}>
                The DMN model is ready to use. Opening editor...
              </p>
            </Card>
          )}
        </Form>
      </Spin>
    </Modal>
  );
};

export default ImportDmnModal;
