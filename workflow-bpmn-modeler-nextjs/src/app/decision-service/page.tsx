"use client";

import React, { useState, useEffect } from "react";
import { useSearchParams } from "next/navigation";
import { message, Spin } from "antd";
import DecisionServiceEditor from "@/components/DecisionServiceEditor";
import { SaveResult } from "@/types";
import { useGetModel, useGetModelSource, useModelSource } from "@/hooks";

export default function DecisionServiceEditorPage() {
  const searchParams = useSearchParams();
  const modelId = searchParams.get("modelId") || "decision-service-model-1";
  const modelName = searchParams.get("modelName") || "decision-service-1";
  const [zoom, setZoom] = useState(100);
  const [xml, setXml] = useState<string>("");
  const [lastSaveResult, setLastSaveResult] = useState<SaveResult | null>(null);

  // State for model data and loading
  const [modelData, setModelData] = useState<any>(null);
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

  // Load model data and source when component mounts
  useEffect(() => {
    const loadModelData = async () => {
      setIsLoading(true);

      try {
        // Load model metadata
        const modelResult = await getModel(modelId);
        if (modelResult.success) {
          setModelData(modelResult.data);
        } else {
          console.warn("Failed to load model data:", modelResult.error);
        }

        // Load model source (Decision Service XML)
        const sourceResult = await getModelSource(modelId);
        if (sourceResult.success && sourceResult.data) {
          setXml(sourceResult.data);
        } else {
          console.warn(
            "Failed to load model source, creating new decision service:",
            sourceResult.error
          );
          // Create a default decision service XML if model source not found
          const defaultDecisionServiceXml = createDefaultDecisionServiceXml(modelName);
          setXml(defaultDecisionServiceXml);
        }
      } catch (error) {
        console.error("Error loading model data:", error);
        message.error("Failed to load model data");
      } finally {
        setIsLoading(false);
      }
    };

    if (modelId) {
      loadModelData();
    }
  }, [modelId, modelName, getModel, getModelSource]);

  // Create a default decision service XML structure
  const createDefaultDecisionServiceXml = (name: string): string => {
    const timestamp = new Date().toISOString();
    return `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/DMN/" 
             xmlns:dmndi="https://www.omg.org/spec/DMN/20191111/DMNDI/" 
             xmlns:dc="http://www.omg.org/spec/DMN/20180521/DC/" 
             xmlns:di="http://www.omg.org/spec/DMN/20180521/DI/"
             id="${modelId}" 
             name="${name}" 
             namespace="http://www.flowable.org/dmn">
  
  <decisionService id="decisionService_${Date.now()}" name="${name}">
    <description>Decision service created on ${timestamp}</description>
    <outputDecision href="#decision_1"/>
    <encapsulatedDecision href="#decision_2"/>
  </decisionService>
  
  <decision id="decision_1" name="Main Decision">
    <description>Main decision output</description>
    <decisionTable id="decisionTable_1">
      <input id="input_1" label="Input">
        <inputExpression id="inputExpression_1" typeRef="string">
          <text>inputVariable</text>
        </inputExpression>
      </input>
      <output id="output_1" label="Result" name="result" typeRef="string"/>
      <rule id="rule_1">
        <inputEntry id="inputEntry_1">
          <text></text>
        </inputEntry>
        <outputEntry id="outputEntry_1">
          <text></text>
        </outputEntry>
      </rule>
    </decisionTable>
  </decision>
  
  <decision id="decision_2" name="Supporting Decision">
    <description>Supporting decision logic</description>
    <decisionTable id="decisionTable_2">
      <input id="input_2" label="Input">
        <inputExpression id="inputExpression_2" typeRef="string">
          <text>inputData</text>
        </inputExpression>
      </input>
      <output id="output_2" label="Output" name="output" typeRef="string"/>
      <rule id="rule_2">
        <inputEntry id="inputEntry_2">
          <text></text>
        </inputEntry>
        <outputEntry id="outputEntry_2">
          <text></text>
        </outputEntry>
      </rule>
    </decisionTable>
  </decision>
  
  <dmndi:DMNDI>
    <dmndi:DMNDiagram>
      <dmndi:DMNShape dmnElementRef="decisionService_${Date.now()}">
        <dc:Bounds height="200" width="300" x="100" y="100"/>
      </dmndi:DMNShape>
      <dmndi:DMNShape dmnElementRef="decision_1">
        <dc:Bounds height="80" width="180" x="160" y="120"/>
      </dmndi:DMNShape>
      <dmndi:DMNShape dmnElementRef="decision_2">
        <dc:Bounds height="80" width="180" x="160" y="220"/>
      </dmndi:DMNShape>
    </dmndi:DMNDiagram>
  </dmndi:DMNDI>
</definitions>`;
  };

  const handleSave = async (data: SaveResult) => {
    console.log("=== DECISION SERVICE SAVE DEBUG START ===");
    console.log("Save result received:", data);
    console.log("Model ID:", modelId);
    console.log("Model Data:", modelData);
    console.log("Model Name:", modelName);
    console.log("Save loading state:", saveLoading);
    console.log("Save error state:", saveError);
    setLastSaveResult(data);

    try {
      if (modelId && data.xml) {
        console.log("✅ Model ID and XML present, proceeding with save...");
        const filename = `${modelData?.name || modelName}.dmn`;
        console.log("📁 Filename:", filename);
        console.log("📄 XML content length:", data.xml.length);
        console.log("🔗 API Base URL:", process.env.NEXT_PUBLIC_API_BASE_URL);

        // Show loading message
        message.loading("Saving Decision Service model...", 0);

        // Save Decision Service XML to server using the model source hook
        const result = await saveModelSource(modelId, data.xml, filename);
        console.log("💾 Save API result:", result);

        // Hide loading message
        message.destroy();

        if (result.success) {
          console.log("✅ Save successful!");
          message.success("Decision Service model saved successfully");
        } else {
          console.log("❌ Save failed:", result.error);
          message.error(result.error || "Failed to save Decision Service model");
        }
      } else {
        console.warn("❌ Missing required data:");
        console.warn("Model ID:", modelId);
        console.warn("XML content:", data.xml ? "Present" : "Missing");
        console.warn("Data object:", data);
        message.warning("No model ID or XML content to save");
      }
    } catch (error) {
      console.error("💥 Save error caught:", error);
      console.error(
        "Error stack:",
        error instanceof Error ? error.stack : "No stack trace"
      );
      message.destroy(); // Hide loading message
      message.error("Failed to save Decision Service model");
    }
    console.log("=== DECISION SERVICE SAVE DEBUG END ===");
  };

  const handleZoomIn = () => {
    setZoom(prev => Math.min(prev + 25, 500));
  };

  const handleZoomOut = () => {
    setZoom(prev => Math.max(prev - 25, 25));
  };

  const handleFit = () => {
    setZoom(100);
  };

  const handleCenter = () => {
    // Center logic would be implemented in the editor component
    console.log("Center view requested");
  };

  // Show loading state while fetching model data
  if (isLoading) {
    return (
      <div
        style={{
          height: "100vh",
          display: "flex",
          justifyContent: "center",
          alignItems: "center",
          flexDirection: "column",
          gap: "16px",
        }}
      >
        <Spin size="large" />
        <div>Loading Decision Service model...</div>
      </div>
    );
  }

  return (
    <div
      style={{
        height: "100vh",
        backgroundColor: "#f5f5f5",
        display: "flex",
        flexDirection: "column",
        overflow: "hidden",
      }}
    >
      {/* Main Content - Decision Service Editor */}
      <div style={{ flex: 1, minHeight: 0 }}>
        <DecisionServiceEditor
          xml={xml}
          isView={false}
          onSave={handleSave}
          modelId={modelId}
          modelName={modelData?.name || modelName}
          modelData={modelData}
          zoom={zoom}
          onZoomIn={handleZoomIn}
          onZoomOut={handleZoomOut}
          onFit={handleFit}
          onCenter={handleCenter}
        />
      </div>
    </div>
  );
}