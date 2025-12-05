"use client";

import React, { useEffect } from "react";
import FormToolbar from "./FormToolbar";
import FormPalette from "./FormPalette";
import FormCanvas from "./FormCanvas";
import PropertiesPanel from "./PropertiesPanel";
import { FormField, FormMetadata, PaletteElement } from "../types";
import {
  getFormModelSource,
  parseFormModelSource,
  convertToRepositoryFormat,
  updateFormModel,
} from "@/lib/formModelLoader";
import { flowableServiceApiClient } from "@/lib/api";

interface FormBuilderLayoutProps {
  paletteElements: PaletteElement[];
  fields: FormField[];
  metadata: FormMetadata;
  selectedFieldId: string | null;
  onFieldSelect: (fieldId: string | null) => void;
  onFieldUpdate: (fieldId: string, updates: Partial<FormField>) => void;
  onFieldsReorder: (fields: FormField[]) => void;
  onMetadataUpdate: (updates: Partial<FormMetadata>) => void;
  onFieldDelete: (fieldId: string) => void;
}

export default function FormBuilderLayout({
  paletteElements,
  fields,
  metadata,
  selectedFieldId,
  onFieldSelect,
  onFieldUpdate,
  onFieldsReorder,
  onMetadataUpdate,
  onFieldDelete,
}: FormBuilderLayoutProps) {
  const selectedField = fields.find((f) => f.id === selectedFieldId) || null;

  const handleFormNameChange = (name: string) => {
    onMetadataUpdate({ name });
  };

  const handleDocumentationChange = (doc: string) => {
    onMetadataUpdate({ description: doc });
  };

  const handleBack = () => {
    // Navigate back to forms list or previous page
    window.history.back();
  };

  const handleSave = async () => {
    console.log("FormBuilderLayout handleSave called");
    console.log("Form metadata:", metadata);
    console.log("Form fields count:", fields.length);

    try {
      // Validate form before saving (basic validation)
      if (fields.length === 0) {
        const { message } = await import("antd");
        message.warning(
          "Cannot save empty form. Please add at least one field."
        );
        return;
      }

      if (!metadata.name || metadata.name.trim().length === 0) {
        const { message } = await import("antd");
        message.error("Form name is required. Please provide a form name.");
        return;
      }

      console.log("Converting form to repository format...");
      const formSource = convertToRepositoryFormat(fields, metadata);

      console.log("Saving form source to repository...");
      console.log("Form source length:", formSource.length);
      console.log("Form source preview:", formSource.substring(0, 200));

      // Save form source to repository using correct API specification:
      // PUT /repository/models/{modelId}/source
      // Parameters: modelId (path), file (formData)

      const { getEndpointUrl, getFlowableAuthHeaders } = await import(
        "@/lib/api"
      );

      console.log(
        "Saving form using multipart/form-data with file parameter..."
      );

      // Create FormData with 'file' parameter as specified in API
      const formData = new FormData();
      formData.append(
        "file",
        new Blob([formSource], { type: "application/json" }),
        "form-definition.json"
      );

      const endpointUrl = getEndpointUrl("flowableService");
      const response = await fetch(
        `${endpointUrl}/repository/models/${metadata.id}/source`,
        {
          method: "PUT",
          headers: getFlowableAuthHeaders(false),
          body: formData,
        }
      );

      if (!response.ok) {
        const errorText = await response.text();
        console.error("Save failed. Status:", response.status);
        console.error("Error response:", errorText);
        throw new Error(
          `HTTP error! status: ${response.status}, message: ${errorText}`
        );
      }

      console.log("Form source saved successfully to repository");

      // Update model metadata if name or description changed
      await updateFormModel(metadata.id, {
        name: metadata.name,
        description: metadata.description,
      });

      // Show success message
      const { message } = await import("antd");
      message.success(`Form "${metadata.name}" saved successfully!`);

      // Update metadata with new timestamp
      onMetadataUpdate({ lastUpdated: new Date() });

      // Post message for iframe communication (similar to BPMN)
      if (window.parent !== window) {
        window.parent.postMessage(
          {
            type: "formSaved",
            modelId: metadata.id,
            source: formSource,
            metadata: metadata,
          },
          "*"
        );
      }
    } catch (error) {
      console.error("Error saving form:", error);

      const { message } = await import("antd");
      const errorMessage =
        error instanceof Error ? error.message : "Unknown error occurred";
      message.error(`Failed to save form: ${errorMessage}`);
    }
  };

  const handlePreview = () => {
    // Implement preview functionality
    console.log("Previewing form:", fields);

    // Create a simple preview window or modal
    const previewWindow = window.open("", "preview", "width=800,height=600");
    if (previewWindow) {
      const previewHtml = generateFormPreviewHTML(fields, metadata);
      previewWindow.document.write(previewHtml);
      previewWindow.document.close();
    }
  };

  const handleLoad = async () => {
    try {
      console.log("Loading form from repository...");

      // Get the model ID from URL or prompt user
      const urlParams = new URLSearchParams(window.location.search);
      let modelId = urlParams.get("modelId");

      if (!modelId) {
        modelId = prompt("Enter the form model ID to load:");
        if (!modelId) {
          return; // User cancelled
        }
      }

      console.log(`Loading form model: ${modelId}`);

      // Load form model source from repository (similar to BPMN)
      const modelSource = await getFormModelSource(modelId);

      if (!modelSource) {
        const { message } = await import("antd");
        message.error(`Form model "${modelId}" not found in repository`);
        return;
      }

      console.log("Form model source loaded:", modelSource);

      // Parse the form model source
      const parsedModel = parseFormModelSource(modelSource);

      if (!parsedModel) {
        const { message } = await import("antd");
        message.error("Failed to parse form model source");
        return;
      }

      console.log("Parsed form model:", parsedModel);

      // Update form builder with loaded data
      onMetadataUpdate(parsedModel.metadata);

      // Load fields - need to communicate this to parent component
      if (window.parent !== window) {
        window.parent.postMessage(
          {
            type: "loadForm",
            fields: parsedModel.fields,
            metadata: parsedModel.metadata,
            modelId: modelId,
          },
          "*"
        );
      }

      const { message } = await import("antd");
      message.success(
        `Loaded form "${parsedModel.metadata.name}" from repository`
      );
    } catch (error) {
      console.error("Error loading form from repository:", error);

      const { message } = await import("antd");
      const errorMessage =
        error instanceof Error ? error.message : "Unknown error occurred";
      message.error(`Failed to load form: ${errorMessage}`);
    }
  };

  // Generate HTML preview for form
  const generateFormPreviewHTML = (
    formFields: typeof fields,
    formMeta: typeof metadata
  ): string => {
    const fieldsHtml = formFields
      .map((field) => {
        let inputHtml = "";

        switch (field.type) {
          case "text":
          case "email":
          case "number":
          case "password":
            inputHtml = `<input type="${field.type}" name="${
              field.name
            }" placeholder="${field.placeholder || ""}" ${
              field.required ? "required" : ""
            } />`;
            break;
          case "textarea":
            inputHtml = `<textarea name="${field.name}" placeholder="${
              field.placeholder || ""
            }" ${field.required ? "required" : ""}></textarea>`;
            break;
          case "dropdown":
            const options =
              field.options
                ?.map((opt) => `<option value="${opt}">${opt}</option>`)
                .join("") || "";
            inputHtml = `<select name="${field.name}" ${
              field.required ? "required" : ""
            }><option value="">Select...</option>${options}</select>`;
            break;
          case "radio":
            inputHtml =
              field.options
                ?.map(
                  (opt, i) =>
                    `<label><input type="radio" name="${
                      field.name
                    }" value="${opt}" ${
                      field.required ? "required" : ""
                    } /> ${opt}</label>`
                )
                .join("<br>") || "";
            break;
          case "checkbox":
            inputHtml =
              field.options
                ?.map(
                  (opt) =>
                    `<label><input type="checkbox" name="${field.name}[]" value="${opt}" /> ${opt}</label>`
                )
                .join("<br>") || "";
            break;
          case "boolean":
            inputHtml = `<label><input type="checkbox" name="${field.name}" value="true" /> Yes</label>`;
            break;
          case "date":
            inputHtml = `<input type="date" name="${field.name}" ${
              field.required ? "required" : ""
            } />`;
            break;
          case "file":
            inputHtml = `<input type="file" name="${field.name}" ${
              field.required ? "required" : ""
            } />`;
            break;
          default:
            inputHtml = `<input type="text" name="${field.name}" placeholder="${
              field.placeholder || ""
            }" ${field.required ? "required" : ""} />`;
        }

        return `
        <div style="margin-bottom: 20px;">
          <label style="display: block; font-weight: bold; margin-bottom: 5px;">
            ${field.label}${field.required ? " *" : ""}
          </label>
          ${inputHtml}
          ${
            field.helpText
              ? `<small style="color: #666; display: block; margin-top: 2px;">${field.helpText}</small>`
              : ""
          }
        </div>
      `;
      })
      .join("");

    return `
      <!DOCTYPE html>
      <html>
      <head>
        <title>Form Preview: ${formMeta.name}</title>
        <style>
          body { font-family: Arial, sans-serif; padding: 20px; max-width: 600px; margin: 0 auto; }
          h1 { color: #333; border-bottom: 2px solid #1890ff; padding-bottom: 10px; }
          input, textarea, select { width: 100%; padding: 8px; border: 1px solid #ddd; border-radius: 4px; font-size: 14px; }
          textarea { height: 80px; resize: vertical; }
          button { background: #1890ff; color: white; padding: 10px 20px; border: none; border-radius: 4px; cursor: pointer; font-size: 16px; }
          button:hover { background: #40a9ff; }
          .required { color: #ff4d4f; }
          label input[type="radio"], label input[type="checkbox"] { width: auto; margin-right: 5px; }
        </style>
      </head>
      <body>
        <h1>${formMeta.name}</h1>
        ${formMeta.description ? `<p>${formMeta.description}</p>` : ""}
        <form>
          ${fieldsHtml}
          <button type="submit">Submit</button>
        </form>
      </body>
      </html>
    `;
  };

  const creationDate = metadata.lastUpdated
    ? metadata.lastUpdated.toLocaleDateString()
    : "";
  const modificationDate = metadata.lastUpdated
    ? metadata.lastUpdated.toLocaleString()
    : "";

  // Handle keyboard events for field deletion
  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      // Check if Delete or Backspace key is pressed and a field is selected
      if (
        (event.key === "Delete" || event.key === "Backspace") &&
        selectedFieldId
      ) {
        // First check if user is focused on an input element
        const activeElement = document.activeElement as HTMLElement;
        if (
          activeElement &&
          (activeElement.tagName === "INPUT" ||
            activeElement.tagName === "TEXTAREA" ||
            activeElement.tagName === "SELECT" ||
            (activeElement.contentEditable && activeElement.contentEditable === "true"))
        ) {
          return; // Don't delete field if user is typing in an input - let the default behavior happen
        }

        // Only prevent default and delete if not in an input field
        event.preventDefault();
        onFieldDelete(selectedFieldId);
        onFieldSelect(null); // Clear selection after deletion
      }
    };

    // Add event listener
    document.addEventListener("keydown", handleKeyDown);

    // Cleanup event listener on unmount
    return () => {
      document.removeEventListener("keydown", handleKeyDown);
    };
  }, [selectedFieldId, onFieldDelete, onFieldSelect]);

  return (
    <div className="h-screen flex flex-col bg-gray-50">
      {/* Toolbar */}
      <FormToolbar
        formName={metadata.name}
        formKey={metadata.key}
        documentation={metadata.description || ""}
        creationDate={creationDate}
        modificationDate={modificationDate}
        onPlay={handlePreview}
        onSave={handleSave}
        onLoad={handleLoad}
        onBack={handleBack}
        onFormNameChange={handleFormNameChange}
        onDocumentationChange={handleDocumentationChange}
        onModelTree={() => console.log("Model tree clicked")}
        onSettings={() => console.log("Settings clicked")}
        onDownload={() => console.log("Download clicked")}
        onUpload={() => console.log("Upload clicked")}
      />

      {/* Main Content Area - 3 columns */}
      <div className="flex-1 flex overflow-hidden">
        {/* Left: Palette (18%) */}
        <div className="w-[18%] min-w-[200px]">
          <FormPalette elements={paletteElements} />
        </div>

        {/* Center: Canvas (52%) */}
        <div className="flex-1 min-w-0">
          <FormCanvas
            metadata={metadata}
            fields={fields}
            selectedFieldId={selectedFieldId}
            onFieldSelect={onFieldSelect}
            onFieldsReorder={onFieldsReorder}
          />
        </div>

        {/* Right: Properties Panel (30%) */}
        <div className="w-[30%] min-w-[280px]">
          <PropertiesPanel
            selectedField={selectedField}
            metadata={metadata}
            onFieldUpdate={onFieldUpdate}
            onMetadataUpdate={onMetadataUpdate}
          />
        </div>
      </div>
    </div>
  );
}
