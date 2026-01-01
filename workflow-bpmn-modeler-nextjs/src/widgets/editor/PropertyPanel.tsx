"use client";

import React, { useEffect, useState } from "react";
import { Form, Input, Select, Button, Modal, Table, Space, Spin } from "antd";
import { eventBus } from "@/shared/lib/eventBus";
import { EditorManager } from "@/shared/lib/editorManager";
import { Node } from "@/shared/lib/canvasEditor";
import { useModels } from "@/shared/hooks";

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
        // Log when node is selected
        const modelId = node.properties?.decisionServiceRef;
        const displayModelId = modelId || '""';
        const modelName = node.properties?.decisionServiceName || '(none)';
        const modelRole = node.properties?.decisionServiceRole || '(none)';
        
        console.log("\n" + "=".repeat(80));
        console.log("🖱️ NODE SELECTED");
        console.log("=".repeat(80));
        console.log(`Node Label: "${node.label}"`);
        console.log(`Node ID: ${node.id}`);
        console.log(`Node Type: ${node.type}`);
        console.log(`Node Properties:`, node.properties);
        console.log(`Model ID (decisionServiceRef): ${displayModelId}`);
        console.log(`Model Name (decisionServiceName): ${modelName}`);
        console.log(`Model Role (decisionServiceRole): ${modelRole}`);
        
        if (modelId) {
          console.log(`\n📌 This node references model: "${modelId}"`);
          console.log(`   Will fetch DMN from: /repository/models/${modelId}/source`);
        } else {
          console.log(`\n⚠️ This node has NO model reference`);
          console.log(`   Click "Browse" to select a decision table model`);
        }
        console.log("=".repeat(80) + "\n");
        
        form.setFieldsValue({
          id: node.id,
          type: node.type,
          label: node.label,
          x: node.position.x,
          y: node.position.y,
          properties: node.properties || {},
          // ✅ CRITICAL: Explicitly set decisionServiceName for nested form field
          ["properties"]: {
            ...(node.properties || {}),
            decisionServiceName: node.properties?.decisionServiceName || "",
          },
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

      console.log("\n" + "=".repeat(80));
      console.log("📦 Available DMN Models Loaded");
      console.log("=".repeat(80));
      dmnModels.forEach(model => {
        console.log(`\nModel:`);
        console.log(`  ID: "${model.id}"`);
        console.log(`  Name: "${model.name}"`);
        console.log(`  Category: "${model.category}"`);
        console.log(`  Key: "${model.key}"`);
        console.log(`  Full Model:`, model);
      });
      console.log("\n" + "=".repeat(80) + "\n");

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
        console.log("\n" + "=".repeat(80));
        console.log("🔗 Setting decisionServiceRef");
        console.log("=".repeat(80));
        console.log(`Node: "${selectedNode.label}" (${selectedNode.id})`);
        console.log(`Service ID: "${serviceId}"`);
        console.log(`Service Name: "${service.name}"`);
        console.log("=".repeat(80) + "\n");
        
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

      {/* Debug Info: Show current decisionServiceRef status */}
      {selectedNode && selectedNode.type === "decision" && (
        <div className="mb-4 p-3 bg-blue-50 border border-blue-200 rounded text-xs">
          <div className="font-semibold text-blue-900 mb-2">🖱️ Node Model Reference Info</div>
          <div className="text-blue-700 font-mono space-y-1">
            <div>
              <span className="font-bold">Model ID:</span> {selectedNode.properties?.decisionServiceRef ? `"${selectedNode.properties.decisionServiceRef}"` : '""'}
            </div>
            <div>
              <span className="font-bold">Model Name:</span> {selectedNode.properties?.decisionServiceName || "(none)"}
            </div>
            <div>
              <span className="font-bold">Role:</span> {selectedNode.properties?.decisionServiceRole || "(none)"}
            </div>
            {selectedNode.properties?.decisionServiceRef && (
              <div className="mt-2 pt-2 border-t border-blue-200 text-blue-600">
                ✅ Will fetch: /repository/models/{selectedNode.properties.decisionServiceRef}/source
              </div>
            )}
            {!selectedNode.properties?.decisionServiceRef && (
              <div className="mt-2 pt-2 border-t border-blue-200 text-orange-600">
                ⚠️ No model reference - Click "Browse" to select one
              </div>
            )}
          </div>
        </div>
      )}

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
                disabled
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
