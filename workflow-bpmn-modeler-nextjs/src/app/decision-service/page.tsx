"use client";

import React, { useState, useEffect } from "react";
import { useSearchParams, useRouter } from "next/navigation";
import { message, Spin } from "antd";
import { DecisionServiceEditorClient } from "@/widgets/editor/DecisionServiceEditorClient";
import {
  DecisionServiceModel,
  StencilSet,
} from "@/shared/lib/editorManager";
import { useGetModel, useGetModelSource, useModelSource } from "@/shared/hooks";
import { dmnXmlToEditorModel } from "@/shared/utils/dmnParser";

export default function DecisionServiceEditorPage() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const modelId = searchParams.get("modelId") || "decision-service-model-1";
  const modelName = searchParams.get("modelName") || "decision-service-1";

  // State for model data and loading
  const [model, setModel] = useState<DecisionServiceModel | null>(null);
  const [stencilSet, setStencilSet] = useState<StencilSet | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  // Use hooks for getting model data and source
  const { getModel, loading: modelLoading, error: modelError } = useGetModel();
  const {
    getModelSource,
    loading: sourceLoading,
    error: sourceError,
  } = useGetModelSource();
  const {
    saveModelSource,
    loading: saveLoading,
    error: saveError,
  } = useModelSource();

  // Load model data and source when component mounts (Bootstrap flow)
  useEffect(() => {
    const loadModelData = async () => {
      setIsLoading(true);

      try {
        console.log("🔄 [Bootstrap] Loading model data for ID:", modelId);

        // 1. Fetch model metadata
        const modelResult = await getModel(modelId);
        if (!modelResult.success) {
          throw new Error(`Failed to load model metadata: ${modelResult.error}`);
        }
        console.log("✅ Model metadata loaded:", modelResult.data);

        // 2. Fetch model source (optional for new models)
        let sourceData = '';
        const sourceResult = await getModelSource(modelId);
        if (sourceResult.success && sourceResult.data) {
          sourceData = sourceResult.data;
          console.log("✅ Model source loaded");
        } else {
          console.log("ℹ️ No existing source found, creating new model");
        }

        // 3. Parse model from XML/JSON or create default
        const parsedModel = parseModelFromSource(
          sourceData,
          modelId,
          modelResult.data?.name || modelName
        );

        // 4. Load stencil set (default stencil set for decision service)
        const defaultStencilSet: StencilSet = {
          nodeTypes: [
            {
              type: "decision",
              label: "Decision",
              icon: "📋",
              width: 100,
              height: 80,
            },
            {
              type: "input-data",
              label: "Input Data",
              icon: "📥",
              width: 100,
              height: 60,
            },
            {
              type: "knowledge-source",
              label: "Knowledge Source",
              icon: "📚",
              width: 100,
              height: 60,
            },
          ],
        };
        setStencilSet(defaultStencilSet);

        // 5. Set model
        setModel(parsedModel);
        console.log("✅ [Bootstrap] Model initialized successfully");
      } catch (error) {
        const errorMessage = error instanceof Error ? error.message : "Unknown error";
        console.error("💥 [Bootstrap] Error loading model data:", error);
        message.error(`Failed to load model: ${errorMessage}`);
      } finally {
        setIsLoading(false);
      }
    };

    if (modelId) {
      loadModelData();
    }
  }, [modelId, modelName, getModel, getModelSource]);

  /**
   * Parse model from XML/JSON source
   * Supports both legacy format and new DMN V2 format with information requirements
   */
  const parseModelFromSource = (
    source: string,
    id: string,
    name: string
  ): DecisionServiceModel => {
    // Try to parse as JSON first
    try {
      const parsed = JSON.parse(source);
      if (parsed.id && parsed.nodes && Array.isArray(parsed.nodes)) {
        return parsed as DecisionServiceModel;
      }
    } catch (e) {
      // Not JSON, try XML
    }

    // If source is XML, use the specialized DMN V2 parser
    if (source.includes("<?xml") || source.includes("<definitions")) {
      try {
        // Use the new DMN V2 parser that handles information requirements
        const model = dmnXmlToEditorModel(source, id, name);
        if (model && model.nodes && model.nodes.length > 0) {
          return model as DecisionServiceModel;
        }
      } catch (e) {
        console.warn("Failed to parse DMN V2 XML:", e);
      }
    }

    // Fallback to empty model if nothing works
    const model: DecisionServiceModel = {
      id,
      name,
      description: `Decision service: ${name}`,
      version: "1.0",
      nodes: [],
      connections: [],
      metadata: {},
    };

    return model;
  };

  /**
   * Handle model save
   */
  const handleSave = async (savedModel: DecisionServiceModel, xmlContent: string) => {
    try {
      console.log("💾 ==================== SAVE OPERATION START ====================");
      
      // Log input model details
      console.log("📋 MODEL DETAILS:");
      console.log("  - ID:", savedModel.id);
      console.log("  - Name:", savedModel.name);
      console.log("  - Nodes count:", savedModel.nodes?.length || 0);
      console.log("  - Connections count:", savedModel.connections?.length || 0);
      console.log("  - Nodes:", savedModel.nodes?.map(n => ({ id: n.id, type: n.type, label: n.label })));
      console.log("  - Connections:", savedModel.connections?.map(c => ({ 
        id: c.id, 
        source: c.source, 
        target: c.target,
        label: c.label 
      })));

      // Log XML content details
      console.log("📄 XML CONTENT:");
      console.log("  - Total length:", xmlContent.length, "characters");
      console.log("  - Contains <decision>:", xmlContent.includes("<decision"));
      console.log("  - Contains <decisionService>:", xmlContent.includes("<decisionService"));
      console.log("  - Contains <informationRequirement>:", xmlContent.includes("<informationRequirement"));
      console.log("  - Contains <DMNDI>:", xmlContent.includes("<DMNDI"));
      console.log("\n🔍 FULL XML CONTENT:");
      console.log(xmlContent);

      // Prepare save parameters
      const filename = `${savedModel.name}.dmn`;
      console.log("📦 SAVE PARAMETERS:");
      console.log("  - Model ID:", modelId);
      console.log("  - Filename:", filename);
      console.log("  - XML size:", xmlContent.length, "bytes");

      // Call save API
      console.log("🔄 Calling saveModelSource API...");
      const result = await saveModelSource(modelId, xmlContent, filename);

      // Log API response
      console.log("📥 API RESPONSE:");
      console.log("  - Success:", result.success);
      console.log("  - Full response:", JSON.stringify(result, null, 2));

      if (result.success) {
        console.log("✅ Model saved successfully");
        console.log("🎉 ==================== SAVE OPERATION SUCCESS ====================");
        message.success("Decision Service saved successfully");
      } else {
        console.error("❌ Save failed:", result.error);
        console.error("❌ ==================== SAVE OPERATION FAILED ====================");
        message.error(`Failed to save: ${result.error}`);
      }
    } catch (error) {
      console.error("💥 ==================== SAVE OPERATION ERROR ====================");
      console.error("💥 Save error caught:");
      console.error("  - Error type:", error instanceof Error ? error.constructor.name : typeof error);
      console.error("  - Error message:", error instanceof Error ? error.message : String(error));
      if (error instanceof Error) {
        console.error("  - Error stack:", error.stack);
      }
      console.error("  - Full error object:", error);
      console.error("💥 ==================== END ERROR ====================");
      message.error("Failed to save Decision Service");
    }
  };

  /**
   * Handle navigation to another Decision Service
   */
  const handleNavigateToDecisionService = (serviceId: string) => {
    // Navigation guard will handle unsaved changes
    router.push(
      `/decision-service?modelId=${serviceId}&modelName=${serviceId}`
    );
  };

  // Show loading state
  if (isLoading || !model || !stencilSet) {
    return (
      <div className="flex items-center justify-center h-screen w-screen flex-col gap-4">
        <Spin size="large" />
        <div>Loading Decision Service model...</div>
      </div>
    );
  }

  return (
    <DecisionServiceEditorClient
      model={model}
      stencilSet={stencilSet}
      getModelSourceFn={async (modelId: string) => {
        const result = await getModelSource(modelId);
        if (result.success && result.data) {
          return result.data;
        }
        throw new Error(result.error || "Failed to fetch model source");
      }}
      onSave={handleSave}
      onNavigateToDecisionService={handleNavigateToDecisionService}
    />
  );
}