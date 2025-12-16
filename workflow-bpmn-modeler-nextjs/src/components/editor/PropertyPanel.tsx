"use client";

import React, { useEffect, useState } from "react";
import { Form, Input, Select, Button, Modal, Table, Space, Spin } from "antd";
import { eventBus } from "@/lib/eventBus";
import { EditorManager } from "@/lib/editorManager";
import { Node } from "@/lib/canvasEditor";
import { useModels } from "@/hooks";

interface PropertyPanelProps {
  editor: EditorManager | null;
  onDecisionServiceReferenceSelect?: (reference: string) => void;
}

/**
 * Property panel that listens to SELECTION_CHANGE events
 * Supports Decision Service Reference property
 */
export const PropertyPanel: React.FC<PropertyPanelProps> = ({
  editor,
  onDecisionServiceReferenceSelect,
}) => {
  const [selectedNode, setSelectedNode] = useState<Node | null>(null);
  const [form] = Form.useForm();
  const [isModalOpen, setIsModalOpen] = useState(false);
  const [availableServices, setAvailableServices] = useState<
    { id: string; name: string }[]
  >([]);
  const [loadingServices, setLoadingServices] = useState(false);

  // Use models hook to fetch DMN models
  const { models, loading: modelsLoading } = useModels();

  // Subscribe to selection changes
  useEffect(() => {
    const handleSelectionChange = (event: any) => {
      const node = event.payload.node;
      setSelectedNode(node);

      if (node) {
        form.setFieldsValue({
          id: node.id,
          type: node.type,
          label: node.label,
          x: node.position.x,
          y: node.position.y,
          properties: node.properties || {},
        });
      } else {
        form.resetFields();
      }
    };

    eventBus.on("SELECTION_CHANGE", handleSelectionChange);

    return () => {
      eventBus.off("SELECTION_CHANGE", handleSelectionChange);
    };
  }, [form]);

  const handlePropertyChange = (fieldName: string, value: any) => {
    if (editor && selectedNode) {
      if (fieldName === "label") {
        editor.updateNodeProperty(selectedNode.id, "label", value);
      } else if (fieldName.startsWith("properties.")) {
        const propName = fieldName.split(".")[1];
        const updatedProps = {
          ...selectedNode.properties,
          [propName]: value,
        };
        editor.updateNodeProperty(selectedNode.id, "properties", updatedProps);
      }
    }
  };

  const handleOpenDecisionServiceModal = () => {
    setIsModalOpen(true);
    loadAvailableServices();
  };

  const loadAvailableServices = async () => {
    setLoadingServices(true);
    try {
      // Filter for DMN models (decision tables)
      const dmnModels = models.filter(model => {
        const category = model.category?.toLowerCase() || '';
        return category === 'dmn' || category === 'decision';
      });

      // Map to available services
      const services = dmnModels.map(model => ({
        id: model.id || '',
        name: model.name || 'Unnamed Model',
      }));

      setAvailableServices(services);
    } catch (error) {
      console.error("Failed to load services:", error);
    } finally {
      setLoadingServices(false);
    }
  };

  const handleSelectService = (serviceId: string) => {
    if (editor && selectedNode) {
      const service = availableServices.find((s) => s.id === serviceId);
      if (service) {
        // Update node properties in editor
        editor.updateNodeProperty(
          selectedNode.id,
          "properties",
          {
            ...selectedNode.properties,
            decisionServiceRef: serviceId,
            decisionServiceName: service.name,
          }
        );
        
        // Update form to show the selected service name
        form.setFieldsValue({
          properties: {
            ...form.getFieldValue("properties"),
            decisionServiceRef: serviceId,
            decisionServiceName: service.name,
          }
        });
        
        // Update selected node state
        setSelectedNode({
          ...selectedNode,
          properties: {
            ...selectedNode.properties,
            decisionServiceRef: serviceId,
            decisionServiceName: service.name,
          }
        });
        
        if (onDecisionServiceReferenceSelect) {
          onDecisionServiceReferenceSelect(serviceId);
        }
      }
    }
    setIsModalOpen(false);
  };

  if (!selectedNode) {
    return (
      <div className="p-4 bg-gray-50 h-full border-l border-gray-200">
        <p className="text-gray-500 text-center py-8">
          Select a node to view properties
        </p>
      </div>
    );
  }

  return (
    <div className="p-4 bg-gray-50 h-full border-l border-gray-200 overflow-y-auto">
      <h3 className="text-lg font-semibold mb-4">Properties</h3>

      <Form
        form={form}
        layout="vertical"
        size="small"
        onValuesChange={(changedValues) => {
          for (const [key, value] of Object.entries(changedValues)) {
            handlePropertyChange(key, value);
          }
        }}
      >
        <Form.Item label="ID" name="id">
          <Input disabled />
        </Form.Item>

        <Form.Item label="Type" name="type">
          <Input disabled />
        </Form.Item>

        <Form.Item label="Label" name="label">
          <Input />
        </Form.Item>

        <Form.Item label="X Position" name="x">
          <Input type="number" disabled />
        </Form.Item>

        <Form.Item label="Y Position" name="y">
          <Input type="number" disabled />
        </Form.Item>

        {selectedNode.type === "decision" && (
          <>
            <Form.Item
              label="Decision Service Reference"
              name={["properties", "decisionServiceName"]}
            >
              <Input
                placeholder="Select a decision service"
                readOnly
                addonAfter={
                  <Button
                    type="text"
                    size="small"
                    onClick={handleOpenDecisionServiceModal}
                  >
                    Browse
                  </Button>
                }
              />
            </Form.Item>
          </>
        )}
      </Form>

      {/* Decision Service Reference Modal */}
      <Modal
        title="Select Decision Service"
        open={isModalOpen}
        onCancel={() => setIsModalOpen(false)}
        width={600}
        footer={null}
      >
        <Spin spinning={loadingServices}>
          <Table
            columns={[
              {
                title: "Name",
                dataIndex: "name",
                key: "name",
              },
              {
                title: "Action",
                key: "action",
                width: 100,
                render: (_, record) => (
                  <Button
                    type="primary"
                    size="small"
                    onClick={() => handleSelectService(record.id)}
                  >
                    Select
                  </Button>
                ),
              },
            ]}
            dataSource={availableServices}
            rowKey="id"
            pagination={false}
            size="small"
          />
        </Spin>
      </Modal>
    </div>
  );
};
