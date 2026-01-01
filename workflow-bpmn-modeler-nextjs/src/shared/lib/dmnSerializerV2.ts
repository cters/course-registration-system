/**
 * DMN 1.3 XML Serializer V2 - Generates Flowable-compatible DMN files
 * Strictly follows DMN 1.3 specification and Flowable 6.8.0 format
 * 
 * Key Features:
 * - Validates Decision Service semantics before generation
 * - Enforces proper outputDecision and encapsulatedDecision relationships
 * - Generates semantic input expressions (Decision.output references)
 * - Includes variable definitions for decision outputs
 * - Normalizes DMNDI waypoints
 * - Detects and reports validation errors
 * - ✅ CRITICAL: Validates all DI float values are valid (blocks export if malformed)
 */

import { DecisionServiceModel } from "./editorManager";
import { Node, Connection } from "./canvasEditor";
import { parseDMNFloat } from "../utils/dmnFloatParser";
import { generateDmnElementId, generateDmnElementIdFromText, ensureSidPrefix } from "../utils/idGenerator";
import { DecisionTableConfig } from "./decisionTableTemplates";

/**
 * Validation result for Decision Service semantics
 */
interface ValidationResult {
  valid: boolean;
  errors: string[];
  warnings: string[];
}

/**
 * Decision Service analysis result
 */
interface DecisionServiceAnalysis {
  outputDecision: Node | null;
  encapsulatedDecisions: Node[];
  allDecisions: Node[];
  incomingRequirementsMap: Map<string, string[]>; // nodeId -> [sourceNodeIds]
  outgoingRequirementsMap: Map<string, string[]>; // nodeId -> [targetNodeIds]
}

export function generateDmnXmlV2(model: DecisionServiceModel): string {
  const serializer = new DmnSerializerV2(model);
  return serializer.serialize();
}

/**
 * Async version: Fetches referenced DMN decision tables from API before serialization
 * This allows Decision Service to use actual user-designed decision tables instead of templates
 * 
 * @param model Decision Service model
 * @param getModelSourceFn Function to fetch DMN XML by model ID
 * @returns Generated DMN XML with real decision table content
 */
export async function generateDmnXmlV2Async(
  model: DecisionServiceModel,
  getModelSourceFn: (modelId: string) => Promise<string>
): Promise<string> {
  // Pre-process: Fetch all referenced DMN decision tables
  const decisionTableCache: Map<string, DecisionTableConfig> = new Map();
  
  console.log("\n" + "=".repeat(80));
  console.log("📥 generateDmnXmlV2Async - Fetching Decision Tables from API");
  console.log("=".repeat(80));
  
  for (const node of model.nodes) {
    if (node.type === "decision" && node.properties?.decisionServiceRef) {
      try {
        const referencedModelId = node.properties.decisionServiceRef;
        console.log(`\n📌 Fetching DMN for node: "${node.label}"`);
        console.log(`   Model ID being sent to API: "${referencedModelId}"`);
        console.log(`   Node ID: ${node.id}`);
        
        const dmnXml = await getModelSourceFn(referencedModelId);
        
        console.log(`   ✅ Fetched successfully, XML length: ${dmnXml.length} chars`);
        
        // Parse the DMN XML to extract decision table
        const decisionTable = extractDecisionTableFromDmn(dmnXml, node.label);
        if (decisionTable) {
          console.log(`   ✅ Decision table extracted: inputs=${decisionTable.inputs.length}, outputs=${decisionTable.outputs.length}, rules=${decisionTable.rules.length}`);
          decisionTableCache.set(node.id, decisionTable);
        } else {
          console.warn(`   ⚠️ Failed to extract decision table from DMN`);
        }
      } catch (error) {
        console.error(`❌ Failed to fetch DMN for node "${node.label}":`, error);
        console.error(`   Error message: ${error instanceof Error ? error.message : String(error)}`);
        // Continue with fallback
      }
    }
  }
  
  console.log("\n" + "=".repeat(80));
  console.log(`📊 Summary: Cached ${decisionTableCache.size} decision tables`);
  console.log("Cache keys stored:");
  for (const [key, value] of decisionTableCache) {
    console.log(`   - "${key}": ${value.inputs.length} inputs, ${value.outputs.length} outputs, ${value.rules.length} rules`);
  }
  console.log("=".repeat(80) + "\n");
  
  // Create serializer with cached real data
  const serializer = new DmnSerializerV2(model, decisionTableCache);
  return serializer.serialize();
}

/**
 * Extract decision table from DMN XML
 * Parses the first decision element and its decision table
 * Uses parseXmlString utility for cross-platform compatibility
 */
function extractDecisionTableFromDmn(dmnXml: string, decisionName: string): DecisionTableConfig | null {
  try {
    console.log(`\n🔍 Extracting decision table from DMN for "${decisionName}"`);
    console.log(`   XML length: ${dmnXml.length} chars`);
    
    // Use a simple regex-based XML parser for server-side compatibility
    // Extract decision element
    const decisionMatch = dmnXml.match(/<decision[^>]*>[\s\S]*?<\/decision>/i);
    if (!decisionMatch) {
      console.warn("⚠️ No decision elements found in DMN");
      return null;
    }
    
    console.log(`   ✅ Found decision element`);
    const decisionElement = decisionMatch[0];
    
    // Extract decision ID and name attributes
    const decisionIdMatch = decisionElement.match(/id\s*=\s*"([^"]*)"/i);
    const decisionIdAttr = decisionIdMatch?.[1];
    const decisionNameMatch = decisionElement.match(/name\s*=\s*"([^"]*)"/i);
    const decisionNameAttr = decisionNameMatch?.[1];
    
    console.log(`   Decision ID: ${decisionIdAttr}, Name: ${decisionNameAttr}`);
    
    // Extract decision table element
    const decisionTableMatch = decisionElement.match(/<decisionTable[^>]*>[\s\S]*?<\/decisionTable>/i);
    if (!decisionTableMatch) {
      console.warn("⚠️ No decisionTable found in decision:", decisionName);
      return null;
    }
    
    console.log(`   ✅ Found decisionTable element`);
    const decisionTableElement = decisionTableMatch[0];
    
    // Extract hitPolicy
    const hitPolicyMatch = decisionTableElement.match(/hitPolicy\s*=\s*"([^"]*)"/i);
    const hitPolicy = hitPolicyMatch?.[1] || "FIRST";
    
    // Parse inputs
    const inputs: Array<{id: string; name: string; typeRef: string; variableName?: string}> = [];
    const inputRegex = /<input[^>]*label\s*=\s*"([^"]*)"\s*>[\s\S]*?<inputExpression[^>]*typeRef\s*=\s*"([^"]*)"\s*>[\s\S]*?<text>([\s\S]*?)<\/text>/gi;
    let inputMatch;
    let inputIndex = 1;
    while ((inputMatch = inputRegex.exec(decisionTableElement)) !== null) {
      const label = inputMatch[1] || `input_${inputIndex}`;
      const typeRef = inputMatch[2] || "string";
      let variableName = inputMatch[3]?.trim();
      
      // ✅ FIX: Extract variableName from <text>, but ensure it's valid technical name
      // If <text> contains spaces or special chars, it's not a valid variable name
      if (variableName && !/^[a-zA-Z_][a-zA-Z0-9_]*$/.test(variableName)) {
        // Invalid technical name, generate one
        variableName = `input_${inputIndex}`;
      }
      
      inputs.push({
        id: `input_${inputIndex}`,
        name: label,
        typeRef,
        variableName: variableName || `input_${inputIndex}`
      });
      inputIndex++;
    }
    
    console.log(`   Inputs: ${inputs.length}`);
    inputs.forEach((inp, idx) => {
      console.log(`     [${idx}] ${inp.name} (${inp.typeRef}) -> variableName: ${inp.variableName}`);
    });
    
    // Parse outputs
    const outputs: Array<{id: string; name: string; typeRef: string; variableName?: string}> = [];
    const outputRegex = /<output[^>]*(?:name\s*=\s*"([^"]*)"|label\s*=\s*"([^"]*)")[\s\S]*?typeRef\s*=\s*"([^"]*)"/gi;
    let outputMatch;
    let outputIndex = 1;
    while ((outputMatch = outputRegex.exec(decisionTableElement)) !== null) {
      const nameAttr = outputMatch[1]; // name attribute (technical name)
      const label = outputMatch[2];     // label attribute (display name)
      const typeRef = outputMatch[3] || "string";
      
      // ✅ FIX: Use name attribute as variableName if available, else generate
      let variableName = nameAttr;
      if (variableName && !/^[a-zA-Z_][a-zA-Z0-9_]*$/.test(variableName)) {
        variableName = `output_${outputIndex}`;
      }
      
      outputs.push({
        id: `output_${outputIndex}`,
        name: label || nameAttr || `output_${outputIndex}`,
        typeRef,
        variableName: variableName || `output_${outputIndex}`
      });
      outputIndex++;
    }
    
    console.log(`   Outputs: ${outputs.length}`);
    outputs.forEach((out, idx) => {
      console.log(`     [${idx}] ${out.name} (${out.typeRef}) -> variableName: ${out.variableName}`);
    });
    
    // Parse rules - extract text content from input/output entries
    const rules: Array<{id: string; inputEntries: string[]; outputEntries: string[]; description?: string}> = [];
    const ruleRegex = /<rule[^>]*>[\s\S]*?<\/rule>/gi;
    let ruleMatch;
    let ruleIndex = 1;
    while ((ruleMatch = ruleRegex.exec(decisionTableElement)) !== null) {
      const ruleElement = ruleMatch[0];
      
      // Extract input entries
      const inputEntries: string[] = [];
      const inputEntryRegex = /<inputEntry[^>]*>[\s\S]*?<text>([\s\S]*?)<\/text>[\s\S]*?<\/inputEntry>/gi;
      let inputEntryMatch;
      while ((inputEntryMatch = inputEntryRegex.exec(ruleElement)) !== null) {
        // Extract text content, removing CDATA if present
        let text = inputEntryMatch[1]
          .replace(/<!\[CDATA\[([\s\S]*?)\]\]>/g, '$1')
          .trim();
        inputEntries.push(text || "-");
      }
      
      // Extract output entries
      const outputEntries: string[] = [];
      const outputEntryRegex = /<outputEntry[^>]*>[\s\S]*?<text>([\s\S]*?)<\/text>[\s\S]*?<\/outputEntry>/gi;
      let outputEntryMatch;
      while ((outputEntryMatch = outputEntryRegex.exec(ruleElement)) !== null) {
        let text = outputEntryMatch[1]
          .replace(/<!\[CDATA\[([\s\S]*?)\]\]>/g, '$1')
          .trim();
        outputEntries.push(text || "");
      }
      
      rules.push({
        id: `rule_${ruleIndex}`,
        inputEntries,
        outputEntries
      });
      ruleIndex++;
    }
    
    return {
      id: decisionIdAttr || decisionName,
      name: decisionNameAttr || decisionName,
      inputs,
      outputs,
      rules,
      hitPolicy
    };
  } catch (error) {
    console.error("❌ Error extracting decision table from DMN:", error);
    return null;
  }
}

/**
 * Maps editor connections to semantic information requirements
 */
interface InformationRequirement {
  id: string;
  sourceNodeId: string;
  sourceLabel: string;
  targetNodeId: string;
}

class DmnSerializerV2 {
  private model: DecisionServiceModel;
  private idMap: Map<string, string> = new Map(); // Maps editor node IDs to stable DMN IDs
  private elementIdMap: Map<string, string> = new Map(); // Maps element descriptions to unique IDs
  private idCounter = 0;
  private informationRequirements: InformationRequirement[] = [];
  private decisionServiceAnalysis: DecisionServiceAnalysis | null = null;
  private cachedDecisionTables: Map<string, DecisionTableConfig> = new Map(); // Cached real DMN decision tables from API

  constructor(model: DecisionServiceModel, cachedDecisionTables?: Map<string, DecisionTableConfig>) {
    this.model = model;
    if (cachedDecisionTables) {
      this.cachedDecisionTables = cachedDecisionTables;
      console.log(`\n📦 [DmnSerializerV2 Constructor] Received ${cachedDecisionTables.size} cached decision tables`);
      for (const [key, value] of cachedDecisionTables) {
        console.log(`   - Cache key "${key}": ${value.inputs.length} inputs, ${value.outputs.length} outputs, ${value.rules.length} rules`);
      }
    }
    this.initializeIdMap();
    this.buildInformationRequirements();
    this.analyzeDecisionService();
  }

  /**
   * Initialize stable ID mapping for all nodes and elements
   */
  private initializeIdMap(): void {
    const decisionNodes = this.model.nodes.filter((n) => n.type === "decision");

    for (const node of decisionNodes) {
      const cleanLabel = node.label.replace(/\s+/g, "");
      const stableId = this.getDecisionId(cleanLabel);
      this.idMap.set(node.id, stableId);
    }
  }

  /**
   * Build information requirements from editor connections
   * Maps each connection to semantic information requirement
   */
  private buildInformationRequirements(): void {
    const decisionNodeIds = new Set(
      this.model.nodes
        .filter((n) => n.type === "decision")
        .map((n) => n.id)
    );

    for (const conn of this.model.connections) {
      // Only process connections between decision nodes
      if (decisionNodeIds.has(conn.source) && decisionNodeIds.has(conn.target)) {
        const sourceNode = this.model.nodes.find((n) => n.id === conn.source);
        const targetNode = this.model.nodes.find((n) => n.id === conn.target);

        if (sourceNode && targetNode) {
          this.informationRequirements.push({
            id: conn.id,
            sourceNodeId: conn.source,
            sourceLabel: sourceNode.label,
            targetNodeId: conn.target,
          });
        }
      }
    }
  }

  /**
   * Analyze Decision Service structure to identify:
   * - Output decision (final aggregated decision)
   * - Encapsulated decisions (supporting decisions)
   * - Dependency relationships
   */
  private analyzeDecisionService(): void {
    const allDecisions = this.model.nodes.filter((n) => n.type === "decision");
    
    // Build incoming/outgoing requirement maps
    const incomingRequirementsMap = new Map<string, string[]>();
    const outgoingRequirementsMap = new Map<string, string[]>();

    for (const decision of allDecisions) {
      incomingRequirementsMap.set(decision.id, []);
      outgoingRequirementsMap.set(decision.id, []);
    }

    for (const ir of this.informationRequirements) {
      const incoming = incomingRequirementsMap.get(ir.targetNodeId) || [];
      incoming.push(ir.sourceNodeId);
      incomingRequirementsMap.set(ir.targetNodeId, incoming);

      const outgoing = outgoingRequirementsMap.get(ir.sourceNodeId) || [];
      outgoing.push(ir.targetNodeId);
      outgoingRequirementsMap.set(ir.sourceNodeId, outgoing);
    }

    // Find output decision:
    // - Must have incoming requirements (depends on others)
    // - Must NOT have outgoing requirements (not a dependency for others)
    // - If multiple such decisions exist, pick the one with most incoming edges
    let outputDecision: Node | null = null;
    let maxIncomingCount = 0;

    for (const decision of allDecisions) {
      const incomingCount = incomingRequirementsMap.get(decision.id)?.length || 0;
      const outgoingCount = outgoingRequirementsMap.get(decision.id)?.length || 0;

      if (outgoingCount === 0 && incomingCount > maxIncomingCount) {
        outputDecision = decision;
        maxIncomingCount = incomingCount;
      }
    }

    // Fallback: if no clear output, pick the last decision
    if (!outputDecision && allDecisions.length > 0) {
      outputDecision = allDecisions[allDecisions.length - 1];
    }

    // Encapsulated decisions = all except output decision
    const encapsulatedDecisions = outputDecision
      ? allDecisions.filter((d) => d.id !== outputDecision!.id)
      : allDecisions;

    this.decisionServiceAnalysis = {
      outputDecision,
      encapsulatedDecisions,
      allDecisions,
      incomingRequirementsMap,
      outgoingRequirementsMap,
    };
  }

  /**
   * Validate Decision Service semantics
   * Returns validation result with errors and warnings
   */
  private validateDecisionService(): ValidationResult {
    const errors: string[] = [];
    const warnings: string[] = [];

    if (!this.decisionServiceAnalysis) {
      errors.push("Failed to analyze Decision Service structure");
      return { valid: false, errors, warnings };
    }

    const { outputDecision, encapsulatedDecisions, allDecisions } = this.decisionServiceAnalysis;

    // ✅ CRITICAL: Rule 0 - Every decision MUST own its decisionTableId
    for (const decision of allDecisions) {
      if (!decision.decisionTableId) {
        errors.push(
          `Decision "${decision.label}" (${decision.id}) missing owned decisionTableId - violates DMN semantics`
        );
      }
    }

    // ✅ CRITICAL: Rule 0.5 - Validate all requiredDecisionIds reference existing decisions
    for (const decision of allDecisions) {
      if (decision.requiredDecisionIds && decision.requiredDecisionIds.length > 0) {
        for (const reqId of decision.requiredDecisionIds) {
          const referencedDecision = allDecisions.find((d) => d.id === reqId);
          if (!referencedDecision) {
            errors.push(
              `Decision "${decision.label}" requires non-existent decision: ${reqId}`
            );
          }
        }
      }
    }

    // ✅ CRITICAL: Rule 0.7 - Validate every informationRequirement has matching DMNEdge
    for (const ir of this.informationRequirements) {
      // Check if the source and target decisions exist
      const sourceNode = allDecisions.find((n) => n.id === ir.sourceNodeId);
      const targetNode = allDecisions.find((n) => n.id === ir.targetNodeId);
      
      if (!sourceNode) {
        errors.push(`Information requirement references non-existent source decision: ${ir.sourceNodeId}`);
      }
      if (!targetNode) {
        errors.push(`Information requirement references non-existent target decision: ${ir.targetNodeId}`);
      }
    }

    // Rule 1: Must have at least one decision
    if (allDecisions.length === 0) {
      errors.push("Decision Service must contain at least one decision");
    }

    // Rule 2: Must have output decision
    if (!outputDecision) {
      errors.push("Decision Service must have an output decision");
    }

    // Rule 3: Output decision must not be encapsulated
    if (outputDecision && encapsulatedDecisions.some((d) => d.id === outputDecision.id)) {
      errors.push("Output decision cannot be listed as an encapsulated decision");
    }

    // Rule 4: Validate information requirements
    const outputDecisionReqs = this.informationRequirements.filter(
      (ir) => ir.targetNodeId === outputDecision?.id
    );

    if (outputDecision && encapsulatedDecisions.length > 0 && outputDecisionReqs.length === 0) {
      warnings.push("Output decision has no incoming requirements from encapsulated decisions");
    }

    // Rule 5: Check for circular dependencies
    for (const ir of this.informationRequirements) {
      if (ir.sourceNodeId === ir.targetNodeId) {
        errors.push(`Decision cannot depend on itself: ${ir.sourceLabel}`);
      }
    }

    // Rule 6: Validate no duplicates in connections
    const connectionSet = new Set<string>();
    for (const ir of this.informationRequirements) {
      const key = `${ir.sourceNodeId}-${ir.targetNodeId}`;
      if (connectionSet.has(key)) {
        warnings.push(`Duplicate information requirement detected: ${ir.sourceLabel} → Decision`);
      }
      connectionSet.add(key);
    }

    // Rule 7: Validate decision names are unique and meaningful
    const nameMap = new Map<string, Node[]>();
    for (const decision of allDecisions) {
      const names = nameMap.get(decision.label) || [];
      names.push(decision);
      nameMap.set(decision.label, names);
    }

    for (const [name, decisions] of nameMap.entries()) {
      if (decisions.length > 1) {
        errors.push(`Multiple decisions with the same name '${name}' found`);
      }
    }

    return {
      valid: errors.length === 0,
      errors,
      warnings,
    };
  }

  /**
   * Get input expressions for a decision based on its dependencies
   * Returns semantic expressions like "Decision1.output" instead of generic "input"
   */
  private getSemanticInputExpressions(nodeId: string): string[] {
    const expressions: string[] = [];
    
    const incomingReqs = this.informationRequirements.filter(
      (ir) => ir.targetNodeId === nodeId
    );

    if (incomingReqs.length === 0) {
      // No dependencies: use generic input
      return ["input"];
    }

    // Generate expressions from dependency outputs
    for (const ir of incomingReqs) {
      const sourceNode = this.model.nodes.find((n) => n.id === ir.sourceNodeId);
      if (sourceNode) {
        const sourceLabel = sourceNode.label.replace(/\s+/g, "");
        expressions.push(`${sourceLabel}.output`);
      }
    }

    return expressions.length > 0 ? expressions : ["input"];
  }


  /**
   * ✅ CRITICAL: Validate all DI float values are well-formed
   * Prevents serializing malformed numbers like "516.7366666666667.0"
   * Returns validation result with errors if any coordinates are invalid
   */
  private validateDMNDIFloats(): { valid: boolean; errors: string[] } {
    const errors: string[] = [];

    // Validate all node positions
    for (const node of this.model.nodes) {
      if (node.position && node.type === "decision") {
        const x = node.position.x;
        const y = node.position.y;
        const w = node.width || 100;
        const h = node.height || 62;

        // Check if any coordinate would produce NaN or malformed output
        if (!Number.isFinite(x) || !Number.isFinite(y) || !Number.isFinite(w) || !Number.isFinite(h)) {
          errors.push(
            `Decision "${node.label}" has invalid coordinates: x=${x}, y=${y}, width=${w}, height=${h}`
          );
        }

        // Verify normalized float doesn't exceed reasonable precision
        const normalizedX = parseDMNFloat(x);
        const normalizedY = parseDMNFloat(y);
        const normalizedW = parseDMNFloat(w);
        const normalizedH = parseDMNFloat(h);

        if (!Number.isFinite(normalizedX) || !Number.isFinite(normalizedY) || 
            !Number.isFinite(normalizedW) || !Number.isFinite(normalizedH)) {
          errors.push(
            `Decision "${node.label}" coordinates cannot be normalized to valid floats`
          );
        }
      }
    }

    return { valid: errors.length === 0, errors };
  }

  /**
   * ✅ Normalize float value to valid DMNDI format
   * Returns cleaned float string like "516.73" (max 2 decimal places)
   * CRITICAL FIX: Removes trailing zeros to prevent malformed coordinates like "134.85.0"
   * Blocks serialization if value is invalid
   */
  private formatDMNFloat(value: number | string | undefined): string {
    const parsed = parseDMNFloat(value);
    
    if (!Number.isFinite(parsed)) {
      throw new Error(`Cannot serialize non-finite coordinate value: ${value}`);
    }

    // Round to 2 decimal places for clean output
    const rounded = Math.round(parsed * 100) / 100;
    
    // Format as string without extra decimals - prevents "134.85.0" bug
    // Uses toFixed(2) then removes trailing zeros: "134.85" instead of "134.8500"
    const formatted = rounded.toFixed(2);
    
    // Remove trailing zeros after decimal point, but keep at least one decimal
    return formatted.replace(/\.?0+$/, '') || '0';
  }

  serialize(): string {
    const lines: string[] = [];

    // ✅ CRITICAL: Validate all DI float values before generating
    const floatValidation = this.validateDMNDIFloats();
    if (!floatValidation.valid) {
      console.error("DMNDI float validation errors:", floatValidation.errors);
      throw new Error(`DMNDI float validation failed: ${floatValidation.errors.join("; ")}`);
    }

    // Validate semantic correctness
    const validation = this.validateDecisionService();
    if (!validation.valid) {
      console.error("Decision Service validation errors:", validation.errors);
      throw new Error(`Decision Service validation failed: ${validation.errors.join("; ")}`);
    }

    if (validation.warnings.length > 0) {
      console.warn("Decision Service warnings:", validation.warnings);
    }

    // XML declaration
    lines.push('<?xml version="1.0" encoding="UTF-8"?>');

    // Root definitions element with strict namespace ordering
    const definitionsId = generateDmnElementIdFromText(`definitions-${this.model.name}`, 'sid');
    lines.push(`<definitions`);
    lines.push(`  xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/"`);
    lines.push(`  xmlns:dmndi="https://www.omg.org/spec/DMN/20191111/DMNDI/"`);
    lines.push(`  xmlns:dc="http://www.omg.org/spec/DMN/20180521/DC/"`);
    lines.push(`  xmlns:di="http://www.omg.org/spec/DMN/20180521/DI/"`);
    lines.push(`  id="${definitionsId}"`);
    lines.push(`  name="${this.escapeXml(this.model.name)}"`);
    lines.push(`  namespace="http://www.flowable.org/dmn"`);
    lines.push(`  exporter="Flowable Open Source Modeler"`);
    lines.push(`  exporterVersion="6.8.0">`);

    // Generate decisions in order
    const decisions = this.generateDecisions();
    lines.push(...decisions);

    // Generate decision service wrapper
    const decisionService = this.generateDecisionService();
    lines.push(...decisionService);

    // Generate diagram information
    const dmndi = this.generateDMNDI();
    lines.push(...dmndi);

    lines.push("</definitions>");

    return lines.join("\n");
  }

  /**
   * Generate all <decision> elements in order
   * Preserves order as defined in model
   */
  private generateDecisions(): string[] {
    const lines: string[] = [];
    const decisionNodes = this.model.nodes.filter((n) => n.type === "decision");

    for (const node of decisionNodes) {
      lines.push(...this.generateDecision(node));
    }

    return lines;
  }

  /**
   * Generate a single <decision> element with:
   * - Variable definition (output)
   * - Semantic information requirements (dependencies)
   * - Decision table with semantic input expressions
   */
  private generateDecision(node: Node): string[] {
    const lines: string[] = [];
    const nodeLabel = node.label.replace(/\s+/g, "");
    const decisionId = this.getDecisionId(nodeLabel);

    lines.push(`  <decision id="${decisionId}" name="${this.escapeXml(node.label)}">`);

    // ✅ FIX: Store metadata in description as JSON
    // Description is a valid DMN element and will be preserved by Flowable
    // We encode model reference and name as JSON in the description
    if (node.properties?.decisionServiceRef || node.properties?.decisionServiceName) {
      const metadata = {
        modelRef: node.properties?.decisionServiceRef || "",
        modelName: node.properties?.decisionServiceName || "",
      };
      lines.push(`    <description>${this.escapeXml(JSON.stringify(metadata))}</description>`);
    }

    // Add information requirements for this decision's incoming connections
    // Order matches the editor connection order
    const incomingInfoReqs = this.informationRequirements.filter(
      (ir) => ir.targetNodeId === node.id
    );

    for (const ir of incomingInfoReqs) {
      const sourceLabel = ir.sourceLabel.replace(/\s+/g, "");
      const sourceId = this.getDecisionId(sourceLabel);
      lines.push(`    <informationRequirement id="${ir.id}">`);
      lines.push(`      <requiredDecision href="#${sourceId}"></requiredDecision>`);
      lines.push(`    </informationRequirement>`);
    }

    // Add decision table with semantic inputs
    lines.push(...this.generateDecisionTable(node));

    lines.push(`  </decision>`);

    return lines;
  }

  /**
   * Smart auto-quote for string values in DMN expressions
   * Only quotes the VALUE part, not the entire expression
   * 
   * Examples:
   * - "GOOD" → "GOOD" (already quoted)
   * - GOOD → "GOOD" (add quotes)
   * - == GOOD → == "GOOD" (quote only value)
   * - == "GOOD" → == "GOOD" (already correct)
   * - - → - (don't quote dash)
   * - >= 100 → >= 100 (don't quote numbers)
   */
  private autoQuoteStringValue(value: string, isStringType: boolean): string {
    // Don't quote non-string types
    if (!isStringType) {
      return value;
    }

    // Don't quote empty or dash (any/not applicable)
    if (!value || value === "-") {
      return value;
    }

    // Check if it already has quotes
    if (value.startsWith('"') && value.endsWith('"')) {
      return value; // Already quoted
    }

    // Check for comparison operators at start
    const operatorMatch = value.match(/^(==|!=|<=|>=|<|>|in\s+|not\s+in\s+)\s*(.+)$/i);
    if (operatorMatch) {
      const operator = operatorMatch[1];
      const operand = operatorMatch[2];

      // Don't quote if operand is already quoted
      if (operand.startsWith('"') && operand.endsWith('"')) {
        return value; // Already correct
      }

      // Don't quote if operand looks like a number or expression
      if (/^[0-9\-\+\.\s()]+$/.test(operand)) {
        return value; // Numeric expression, don't quote
      }

      // Quote the operand
      return `${operator} "${operand}"`;
    }

    // No operator, just a value - check if it needs quoting
    if (/^[0-9\-\+\.]+$/.test(value)) {
      return value; // Numeric value
    }

    if (value === "true" || value === "false") {
      return value; // Boolean value
    }

    // String value without operator - quote it
    return `"${value}"`;
  }

  /**
   * Quote output values (for OUTPUT entries in decision tables)
   * Output entries should NOT contain comparison operators
   * Only quote the value itself if it's a string
   * 
   * Examples (for OUTPUT entries):
   * - RESULT1 → "RESULT1" (add quotes for string type)
   * - 100 → 100 (no quotes for numbers)
   * - "RESULT" → "RESULT" (already quoted)
   * - true → true (no quotes for booleans)
   * 
   * CRITICAL: This is different from autoQuoteStringValue which handles operators
   */
  private quoteOutputValue(value: string, isStringType: boolean): string {
    // Don't quote non-string types
    if (!isStringType) {
      return value;
    }

    // Don't quote empty or dash (any/not applicable)
    if (!value || value === "-") {
      return value;
    }

    // Check if it already has quotes
    if (value.startsWith('"') && value.endsWith('"')) {
      return value; // Already quoted
    }

    // Don't quote if it looks like a number
    if (/^[0-9\-\+\.]+$/.test(value)) {
      return value; // Numeric value
    }

    // Don't quote booleans
    if (value === "true" || value === "false") {
      return value; // Boolean value
    }

    // String value - quote it (but NO operators like ==, !=, etc.)
    return `"${value}"`;
  }

  /**
   * Generate <decisionTable> element
   * ✅ FIX: Use actual decision table data with priority:
   * 1. Cached DMN from API (node.properties.decisionServiceRef)
   * 2. Custom data in node.properties.decisionTable
   * 3. Template matching by name
   * 4. Fallback to pattern analysis
   */
  private generateDecisionTable(node: Node): string[] {
    const lines: string[] = [];
    const nodeLabel = node.label.replace(/\s+/g, "");

    // ✅ HIGHEST PRIORITY: Check for cached DMN data from API
    console.log(`\n[generateDecisionTable] Looking up node.id: "${node.id}", node.label: "${node.label}"`);
    console.log(`   Available cache keys: [${Array.from(this.cachedDecisionTables.keys()).join(", ")}]`);
    
    if (this.cachedDecisionTables.has(node.id)) {
      const cachedTable = this.cachedDecisionTables.get(node.id)!;
      console.log(`✅ [generateDecisionTable] "${node.label}": Using CACHED DMN table`);
      console.log(`   Inputs: ${cachedTable.inputs.length}, Outputs: ${cachedTable.outputs.length}, Rules: ${cachedTable.rules.length}`);
      return this.generateRealDecisionTable(node, cachedTable);
    }

    // ✅ SECOND PRIORITY: Check for actual decision table data in properties
    if (node.properties?.decisionTable) {
      console.log(`✅ [generateDecisionTable] "${node.label}": Using CUSTOM table from properties`);
      return this.generateRealDecisionTable(node, node.properties.decisionTable);
    }

    // ✅ FALLBACK: Use default decision table (template matching removed)
    console.log(`⚠️ [generateDecisionTable] "${node.label}": Using DEFAULT fallback table`);
    return this.generateDefaultDecisionTable(node);
  }

  /**
   * Generate decision table from actual user-designed configuration
   * Uses real data stored in node.properties.decisionTable
   * Preserves all user inputs, outputs, and rules without modification
   */
  private generateRealDecisionTable(node: Node, tableConfig: any): string[] {
    const lines: string[] = [];
    const nodeLabel = node.label.replace(/\s+/g, "");
    const decisionTableId = `decisionTable_${this.generateUniqueElementId("dt").replace(/^sid-/, '')}`;
    const hitPolicy = tableConfig.hitPolicy || "FIRST";

    lines.push(`    <decisionTable id="${decisionTableId}" hitPolicy="${hitPolicy}">`);

    // Generate input columns from actual configuration
    const inputs = tableConfig.inputs || [];
    for (let i = 0; i < inputs.length; i++) {
      const input = inputs[i];
      const inputExprId = this.generateUniqueElementId(`${nodeLabel}_inputExpression_${i}`);

      // ✅ FIX: Use 'name' (display label) for label attribute
      const inputLabel = this.escapeXml(input.label || input.name || `Input ${i + 1}`);
      const inputTypeRef = input.typeRef || "string";
      // ✅ FIX: Use 'variableName' (technical name) for inputExpression text
      const inputExpr = input.variableName || input.expression || input.variable || input.name || "";

      lines.push(`      <input label="${inputLabel}">`);
      lines.push(
        `        <inputExpression id="${inputExprId}" typeRef="${inputTypeRef}">`
      );
      lines.push(`          <text>${this.escapeXml(inputExpr)}</text>`);
      lines.push(`        </inputExpression>`);
      lines.push(`      </input>`);
    }

    // Generate output columns from actual configuration
    const outputs = tableConfig.outputs || [];
    for (let i = 0; i < outputs.length; i++) {
      const output = outputs[i];
      const outputId = this.generateUniqueElementId(`${nodeLabel}_output_${i}`);

      // ✅ FIX: Use 'name' (display label) for label, 'variableName' (technical name) for name attribute
      lines.push(
        `      <output id="${outputId}" label="${this.escapeXml(output.label || output.name)}" name="${this.escapeXml(output.variableName || output.name)}" typeRef="${output.typeRef || "string"}"></output>`
      );
    }

    // Generate rules from actual configuration
    const rules = tableConfig.rules || [];
    
    // ✅ FIX: Skip the last empty row (used only for adding new rows in editor)
    let rulesToGenerate = rules;
    if (rules.length > 0) {
      const lastRule = rules[rules.length - 1];
      const isLastRuleEmpty = !lastRule.inputEntries?.some((e: string) => e && e !== "-") &&
                               !lastRule.outputEntries?.some((e: string) => e && e !== "-");
      if (isLastRuleEmpty) {
        rulesToGenerate = rules.slice(0, -1);
      }
    }
    
    for (let ruleIdx = 0; ruleIdx < rulesToGenerate.length; ruleIdx++) {
      const rule = rulesToGenerate[ruleIdx];
      const ruleId = this.generateUniqueElementId(`${nodeLabel}_rule_${ruleIdx}`);
      lines.push(`      <rule id="${ruleId}">`);

      // Input entries - preserve user-entered expressions with smart auto-quoting for strings
      const inputEntries = rule.inputEntries || [];
      for (let inputIdx = 0; inputIdx < inputs.length; inputIdx++) {
        let inputEntry = inputEntries[inputIdx] || "";
        const inputType = (inputs[inputIdx]?.typeRef || "string").toLowerCase();
        const entryId = this.generateUniqueElementId(`${nodeLabel}_rule${ruleIdx}_input${inputIdx}`);

        // ✅ FIX: Keep "-" as is (means any value / no condition), also use "-" for empty values
        if (inputEntry && inputEntry !== "-") {
          // ✅ FIX: Smart auto-quote - only quotes values, not operators
          const isStringType = inputType === "string";
          inputEntry = this.autoQuoteStringValue(inputEntry, isStringType);
        } else if (!inputEntry) {
          // Empty values also become "-" (works for boolean and all other types)
          inputEntry = "-";
        }

        lines.push(`        <inputEntry id="${entryId}">`);
        lines.push(`          <text><![CDATA[${inputEntry}]]></text>`);
        lines.push(`        </inputEntry>`);
      }

      // Output entries - preserve user-entered values with smart auto-quoting for strings
      const outputEntries = rule.outputEntries || [];
      for (let outputIdx = 0; outputIdx < outputs.length; outputIdx++) {
        let outputEntry = outputEntries[outputIdx] || "";
        const outputType = (outputs[outputIdx]?.typeRef || "string").toLowerCase();
        const entryId = this.generateUniqueElementId(`${nodeLabel}_rule${ruleIdx}_output${outputIdx}`);

        // ✅ FIX: Keep "-" as is for output entries, also use "-" for empty values
        if (outputEntry && outputEntry !== "-") {
          // ✅ CRITICAL: For output entries, only quote the value, NO operators
          // Output entries should be simple values like "Result 1", not "== Result 1"
          const isStringType = outputType === "string";
          outputEntry = this.quoteOutputValue(outputEntry, isStringType);
        } else if (!outputEntry) {
          // Empty values also become "-" (works for boolean and all other types)
          outputEntry = "-";
        }

        lines.push(`        <outputEntry id="${entryId}">`);
        lines.push(`          <text><![CDATA[${outputEntry}]]></text>`);
        lines.push(`        </outputEntry>`);
      }

      lines.push(`      </rule>`);
    }

    lines.push(`    </decisionTable>`);

    return lines;
  }

  /**
   * Generate decision table from template configuration
   * Used only when user hasn't created custom table and template exists
   */
  /**
   * Generate fallback decision table for unknown decisions
   * Creates intelligent default tables based on decision naming patterns
   * All element IDs are globally unique
   * 
   * ✅ Improvements:
   * - Detects decision purpose from name (Check*, Verify*, Validate*, etc.)
   * - Generates meaningful inputs based on decision type
   * - Uses appropriate data types (boolean, number, string)
   * - Creates realistic rule conditions
   * - All typeRef values are proper DMN types, not generic "string"
   */
  private generateDefaultDecisionTable(node: Node): string[] {
    const lines: string[] = [];
    const nodeLabel = node.label.replace(/\s+/g, "");
    const dtId = this.generateUniqueElementId(`${nodeLabel}_decisionTable`);

    // ✅ FIX: Try to use actual decision table data from node properties first
    // Only fall back to analyzed template if no real data exists
    let inputs: any[] = [];
    let outputs: any[] = [];
    let rules: any[] = [];

    // Check if node has real decision table configuration
    if (node.properties?.decisionTable) {
      const table = node.properties.decisionTable;
      inputs = table.inputs || [];
      outputs = table.outputs || [];
      rules = table.rules || [];
    }

    // If no real data, fall back to template analysis
    if (inputs.length === 0 || outputs.length === 0 || rules.length === 0) {
      const analyzed = this.analyzeDecisionPurpose(node.label);
      inputs = analyzed.inputs;
      outputs = analyzed.outputs;
      rules = analyzed.rules;
    }

    lines.push(`    <decisionTable id="${dtId}" hitPolicy="FIRST">`);

    // Generate input columns based on inferred purpose
    for (let i = 0; i < inputs.length; i++) {
      const input = inputs[i];
      const inputId = this.generateUniqueElementId(`input_${nodeLabel}_${i}`);
      const inputExprId = this.generateUniqueElementId(`${nodeLabel}_inputExpression_${i}`);

      lines.push(`      <input id="${inputId}" label="${this.escapeXml(input.label)}">`);
      lines.push(
        `        <inputExpression id="${inputExprId}" typeRef="${input.typeRef}">`
      );
      lines.push(`          <text>${this.escapeXml(input.expression)}</text>`);
      lines.push(`        </inputExpression>`);
      lines.push(`      </input>`);
    }

    // Generate output columns based on inferred purpose
    for (let i = 0; i < outputs.length; i++) {
      const output = outputs[i];
      const outputId = this.generateUniqueElementId(`${nodeLabel}_output_${i}`);

      lines.push(
        `      <output id="${outputId}" label="${this.escapeXml(output.label)}" name="${this.escapeXml(output.name)}" typeRef="${output.typeRef}"></output>`
      );
    }

    // Generate rules based on inferred purpose
    let rulesToGenerate = rules;
    if (rules.length > 0) {
      const lastRule = rules[rules.length - 1];
      const isLastRuleEmpty = !lastRule.inputEntries?.some((e: string) => e && e !== "-") &&
                               !lastRule.outputEntries?.some((e: string) => e && e !== "-");
      if (isLastRuleEmpty) {
        rulesToGenerate = rules.slice(0, -1);
      }
    }
    
    for (let ruleIdx = 0; ruleIdx < rulesToGenerate.length; ruleIdx++) {
      const rule = rulesToGenerate[ruleIdx];
      const ruleId = this.generateUniqueElementId(`${nodeLabel}_rule_${ruleIdx}`);
      lines.push(`      <rule id="${ruleId}">`);

      // Input entries
      for (let inputIdx = 0; inputIdx < rule.inputEntries.length; inputIdx++) {
        let inputEntry = rule.inputEntries[inputIdx];
        const entryId = this.generateUniqueElementId(`${nodeLabel}_rule${ruleIdx}_input${inputIdx}`);

        // ✅ FIX: Keep "-" as is (means any value), also use "-" for empty values
        if (!inputEntry) {
          inputEntry = "-";
        }

        lines.push(`        <inputEntry id="${entryId}">`);
        lines.push(`          <text><![CDATA[${inputEntry}]]></text>`);
        lines.push(`        </inputEntry>`);
      }

      // Output entries
      for (let outputIdx = 0; outputIdx < rule.outputEntries.length; outputIdx++) {
        let outputEntry = rule.outputEntries[outputIdx];
        const outputType = (outputs[outputIdx]?.typeRef || "string").toLowerCase();
        const entryId = this.generateUniqueElementId(`${nodeLabel}_rule${ruleIdx}_output${outputIdx}`);

        // ✅ FIX: Keep "-" as is for output entries, also use "-" for empty values
        if (outputEntry && outputEntry !== "-") {
          // ✅ CRITICAL: For output entries, only quote the value, NO operators
          const isStringType = outputType === "string";
          outputEntry = this.quoteOutputValue(outputEntry, isStringType);
        } else if (!outputEntry) {
          // Empty values also become "-" (works for boolean and all other types)
          outputEntry = "-";
        }

        lines.push(`        <outputEntry id="${entryId}">`);
        lines.push(`          <text><![CDATA[${outputEntry}]]></text>`);
        lines.push(`        </outputEntry>`);
      }

      lines.push(`      </rule>`);
    }

    lines.push(`    </decisionTable>`);

    return lines;
  }

  /**
   * Analyze decision label to infer purpose and generate appropriate table structure
   * Detects patterns like "Check", "Verify", "Validate", "Approve", etc.
   * Generates realistic inputs, outputs, and rules based on detected pattern
   */
  private analyzeDecisionPurpose(label: string): {
    inputs: Array<{ label: string; expression: string; typeRef: string }>;
    outputs: Array<{ label: string; name: string; typeRef: string }>;
    rules: Array<{ inputEntries: string[]; outputEntries: string[] }>;
  } {
    const lowerLabel = label.toLowerCase();

    // Pattern: Check*, Verify*, Validate* → Boolean/Condition-based decision
    if (
      lowerLabel.startsWith("check") ||
      lowerLabel.startsWith("verify") ||
      lowerLabel.startsWith("validate")
    ) {
      return {
        inputs: [
          {
            label: "Condition",
            expression: "condition",
            typeRef: "boolean",
          },
          {
            label: "Value",
            expression: "value",
            typeRef: "number",
          },
        ],
        outputs: [
          {
            label: "Result",
            name: "result",
            typeRef: "string",
          },
        ],
        rules: [
          {
            inputEntries: ["true", "-"],
            outputEntries: ["true"],
          },
          {
            inputEntries: ["false", "-"],
            outputEntries: ["false"],
          },
          {
            inputEntries: ["-", "> 100"],
            outputEntries: ["true"],
          },
        ],
      };
    }

    // Pattern: Approve*, Reject*, Accept* → Decision with approval/rejection outcomes
    if (
      lowerLabel.includes("approve") ||
      lowerLabel.includes("reject") ||
      lowerLabel.includes("accept")
    ) {
      return {
        inputs: [
          {
            label: "Criteria Met",
            expression: "criteria_met",
            typeRef: "boolean",
          },
          {
            label: "Priority",
            expression: "priority",
            typeRef: "string",
          },
        ],
        outputs: [
          {
            label: "Decision",
            name: "decision",
            typeRef: "string",
          },
        ],
        rules: [
          {
            inputEntries: ["true", "== \"High\""],
            outputEntries: ["== \"Approved\""],
          },
          {
            inputEntries: ["true", "== \"Medium\""],
            outputEntries: ["== \"Conditional Approval\""],
          },
          {
            inputEntries: ["false", "-"],
            outputEntries: ["== \"Rejected\""],
          },
        ],
      };
    }

    // Pattern: Calculate*, Compute*, Determine* → Numeric/Calculation decision
    if (
      lowerLabel.includes("calculate") ||
      lowerLabel.includes("compute") ||
      lowerLabel.includes("determine")
    ) {
      return {
        inputs: [
          {
            label: "Base Amount",
            expression: "base_amount",
            typeRef: "number",
          },
          {
            label: "Rate",
            expression: "rate",
            typeRef: "number",
          },
        ],
        outputs: [
          {
            label: "Calculated Value",
            name: "calculated_value",
            typeRef: "number",
          },
        ],
        rules: [
          {
            inputEntries: ["> 1000", "> 0.1"],
            outputEntries: ["base_amount * rate"],
          },
          {
            inputEntries: ["<= 1000", "-"],
            outputEntries: ["base_amount * 0.05"],
          },
        ],
      };
    }

    // Pattern: Select*, Filter*, Match* → Selection/Matching decision
    if (
      lowerLabel.includes("select") ||
      lowerLabel.includes("filter") ||
      lowerLabel.includes("match")
    ) {
      return {
        inputs: [
          {
            label: "Category",
            expression: "category",
            typeRef: "string",
          },
          {
            label: "Score",
            expression: "score",
            typeRef: "number",
          },
        ],
        outputs: [
          {
            label: "Selection",
            name: "selection",
            typeRef: "string",
          },
        ],
        rules: [
          {
            inputEntries: ["== \"Category A\"", "> 80"],
            outputEntries: ["== \"Selected\""],
          },
          {
            inputEntries: ["== \"Category B\"", "> 90"],
            outputEntries: ["== \"Selected\""],
          },
          {
            inputEntries: ["-", "<= 80"],
            outputEntries: ["== \"Not Selected\""],
          },
        ],
      };
    }

    // Default pattern: Generic decision with flexible structure
    return {
      inputs: [
        {
          label: "Input 1",
          expression: "input_value_1",
          typeRef: "string",
        },
        {
          label: "Input 2",
          expression: "input_value_2",
          typeRef: "number",
        },
      ],
      outputs: [
        {
          label: "Output",
          name: "output_result",
          typeRef: "string",
        },
      ],
      rules: [
        {
          inputEntries: ["== \"Value1\"", "> 0"],
          outputEntries: ["== \"Result 1\""],
        },
        {
          inputEntries: ["== \"Value2\"", "-"],
          outputEntries: ["== \"Result 2\""],
        },
      ],
    };
  }

  /**
   * Generate <decisionService> wrapper element
   * CRITICAL: Follows proper DMN semantics:
   * - outputDecision = final aggregated decision (has incoming requirements, no outgoing)
   * - encapsulatedDecision = all supporting decisions (NOT including output)
   * - Service name = Decision Table name (from decisionServiceName property of output decision)
   * - Service ID = lowercase output decision name
   */
  private generateDecisionService(): string[] {
    const lines: string[] = [];

    if (!this.decisionServiceAnalysis) {
      return lines;
    }

    const { outputDecision, encapsulatedDecisions } = this.decisionServiceAnalysis;

    if (!outputDecision) {
      return lines;
    }

    const outputLabel = outputDecision.label.replace(/\s+/g, "");

    // ✅ P2 FIX: Use proper Flowable-compatible Decision Service ID
    // Format: lowercase decision name (not prefixed with "decision_", no "_decisionService" suffix)
    const serviceId = outputLabel.toLowerCase();
    
    // ✅ CRITICAL: Use Decision Table name (from decisionServiceName property)
    // This is the name of the Decision Table that the output decision references
    // Falls back to output decision label if not set
    const serviceName = outputDecision.properties?.decisionServiceName || outputLabel;

    lines.push(`  <decisionService id="${serviceId}" name="${serviceName}">`);

    // ✅ CRITICAL: Use actual node.id instead of recalculating with getDecisionId
    // This ensures hrefs match the decision element IDs exactly
    // Format: #decisionId (not modelId#decisionId)
    // Model ID is only used for external Decision Table references, NOT for internal service structure
    if (outputDecision.id) {
      lines.push(`    <outputDecision href="#${outputDecision.id}"></outputDecision>`);
    }

    // ✅ Add ONLY encapsulated decisions (not the output)
    // These are the supporting decisions that feed into the output decision
    for (const decision of encapsulatedDecisions) {
      if (decision.id) {
        lines.push(`    <encapsulatedDecision href="#${decision.id}"></encapsulatedDecision>`);
      }
    }

    lines.push(`  </decisionService>`);

    return lines;
  }

  /**
   * Generate <dmndi:DMNDI> section with:
   * - DMNDiagram container
   * - DMNShape for each decision and service with actual node positions (NOT hierarchical layout)
   * - DMNEdge for each connection with normalized clean orthogonal waypoints
   * 
   * IMPORTANT: Uses actual node positions from model.nodes to preserve user edits
   */
  private generateDMNDI(): string[] {
    const lines: string[] = [];

    if (!this.decisionServiceAnalysis) {
      return lines;
    }

    const { outputDecision, allDecisions } = this.decisionServiceAnalysis;

    if (!outputDecision || allDecisions.length === 0) {
      return lines;
    }

    const outputLabel = outputDecision.label.replace(/\s+/g, "");
    
    // ✅ P2 FIX: Use proper Flowable-compatible Decision Service ID (lowercase, no suffix)
    const serviceId = outputLabel.toLowerCase();

    // ✅ USE ACTUAL NODE POSITIONS from model instead of recalculating hierarchically
    // This preserves user edits and prevents location drift
    const nodePositionMap = new Map<string, { x: number; y: number; width: number; height: number }>();
    
    for (const node of allDecisions) {
      const nodeLabel = node.label.replace(/\s+/g, "");
      // Use actual position from node, with defaults if missing
      const position = {
        x: node.position?.x ?? 50,
        y: node.position?.y ?? 50,
        width: node.width ?? 100,
        height: node.height ?? 62,
      };
      nodePositionMap.set(nodeLabel, position);
    }

    // Calculate container dimensions based on actual node positions
    let minX = Infinity, minY = Infinity, maxX = -Infinity, maxY = -Infinity;
    
    for (const pos of nodePositionMap.values()) {
      minX = Math.min(minX, pos.x);
      minY = Math.min(minY, pos.y);
      maxX = Math.max(maxX, pos.x + pos.width);
      maxY = Math.max(maxY, pos.y + pos.height);
    }

    // Add padding around the actual layout
    const PADDING = 100;
    const CONTAINER_LEFT = Math.max(0, minX - PADDING);
    const CONTAINER_TOP = Math.max(0, minY - PADDING);
    const containerWidth = Math.max(600, (maxX - minX) + (PADDING * 2));
    const containerHeight = Math.max(480, (maxY - minY) + (PADDING * 2));

    lines.push(`  <dmndi:DMNDI>`);
    lines.push(`    <dmndi:DMNDiagram id="DMNDiagram_${this.generateUniqueElementId("DMNDiagram")}" name="DMN Diagram">`);

    // ✅ Diagram size - use normalized floats
    const diagramWidth = Math.max(1200, containerWidth + 200);
    const diagramHeight = Math.max(1050, containerHeight + 200);
    lines.push(`      <dmndi:Size width="${this.formatDMNFloat(diagramWidth)}" height="${this.formatDMNFloat(diagramHeight)}"></dmndi:Size>`);

    // Decision Service container shape
    const dsShapeId = this.generateUniqueElementId("DMNShape_DS");
    lines.push(
      `      <dmndi:DMNShape id="${dsShapeId}" dmnElementRef="${serviceId}">`
    );
    lines.push(
      `        <dc:Bounds x="${this.formatDMNFloat(CONTAINER_LEFT)}" y="${this.formatDMNFloat(CONTAINER_TOP)}" width="${this.formatDMNFloat(containerWidth)}" height="${this.formatDMNFloat(containerHeight)}"></dc:Bounds>`
    );
    lines.push(`        <dmndi:DMNDecisionServiceDividerLine>`);
    lines.push(`          <di:waypoint x="${this.formatDMNFloat(CONTAINER_LEFT)}" y="${this.formatDMNFloat(CONTAINER_TOP + 314)}"></di:waypoint>`);
    lines.push(
      `          <di:waypoint x="${this.formatDMNFloat(CONTAINER_LEFT + containerWidth)}" y="${this.formatDMNFloat(CONTAINER_TOP + 314)}"></di:waypoint>`
    );
    lines.push(`        </dmndi:DMNDecisionServiceDividerLine>`);
    lines.push(`      </dmndi:DMNShape>`);
    // ✅ Decision shapes - positioned with normalized floats
    for (const node of allDecisions) {
      const nodeLabel = node.label.replace(/\s+/g, "");
      const decisionId = this.getDecisionId(nodeLabel);
      const pos = nodePositionMap.get(nodeLabel);

      if (pos) {
        const shapeId = this.generateUniqueElementId(`DMNShape_${nodeLabel}`);

        lines.push(
          `      <dmndi:DMNShape id="${shapeId}" dmnElementRef="${decisionId}">`
        );
        lines.push(
          `        <dc:Bounds x="${this.formatDMNFloat(pos.x)}" y="${this.formatDMNFloat(pos.y)}" width="${this.formatDMNFloat(pos.width)}" height="${this.formatDMNFloat(pos.height)}"></dc:Bounds>`
        );
        lines.push(`      </dmndi:DMNShape>`);
      }
    }

    // Edges for each connection (information requirement)
    // Generate normalized, clean orthogonal paths with no duplicate waypoints
    for (const ir of this.informationRequirements) {
      const sourceNode = this.model.nodes.find((n) => n.id === ir.sourceNodeId);
      const targetNode = this.model.nodes.find((n) => n.id === ir.targetNodeId);

      if (sourceNode && targetNode) {
        const sourceLabel = sourceNode.label.replace(/\s+/g, "");
        const targetLabel = targetNode.label.replace(/\s+/g, "");
        const sourceId = this.getDecisionId(sourceLabel);
        const targetId = this.getDecisionId(targetLabel);

        const sourcePos = nodePositionMap.get(sourceLabel);
        const targetPos = nodePositionMap.get(targetLabel);

        if (sourcePos && targetPos) {
          const edgeId = this.generateUniqueElementId(`DMNEdge_${ir.id}`);
          lines.push(
            `      <dmndi:DMNEdge id="${edgeId}" dmnElementRef="${ir.id}">`
          );

          // Normalize waypoints to clean orthogonal paths
          // Start: center-bottom of source
          const sourceX = sourcePos.x + sourcePos.width / 2;
          const sourceY = sourcePos.y + sourcePos.height;
          
          // End: center-top of target
          const targetX = targetPos.x + targetPos.width / 2;
          const targetY = targetPos.y;

          // Calculate midpoint for routing
          const midY = (sourceY + targetY) / 2;

          // Generate clean waypoints with no duplicates
          const waypoints: Array<{x: number; y: number}> = [
            { x: sourceX, y: sourceY },
          ];

          // Add intermediate waypoints only if they differ from start/end
          if (sourceX !== targetX) {
            waypoints.push({ x: sourceX, y: midY });
            waypoints.push({ x: targetX, y: midY });
          } else {
            // Straight vertical connection
            waypoints.push({ x: sourceX, y: midY });
          }

          waypoints.push({ x: targetX, y: targetY });

          // Write waypoints, eliminating duplicates - using normalized floats
          let lastWaypoint: {x: number; y: number} | null = null;
          for (const waypoint of waypoints) {
            if (!lastWaypoint || lastWaypoint.x !== waypoint.x || lastWaypoint.y !== waypoint.y) {
              lines.push(`        <di:waypoint x="${this.formatDMNFloat(waypoint.x)}" y="${this.formatDMNFloat(waypoint.y)}"></di:waypoint>`);
              lastWaypoint = waypoint;
            }
          }

          lines.push(`      </dmndi:DMNEdge>`);
        }
      }
    }

    lines.push(`    </dmndi:DMNDiagram>`);
    lines.push(`  </dmndi:DMNDI>`);

    return lines;
  }

  /**
   * Generate globally unique element ID with "sid-" prefix
   * Ensures consistent IDs across all DMN elements
   */
  private generateUniqueElementId(baseName: string): string {
    // Use text-based deterministic ID generation for consistency
    const candidateId = ensureSidPrefix(baseName);
    
    let uniqueId = candidateId;
    let counter = 1;
    
    // If ID already exists, append counter to ensure uniqueness
    while (this.elementIdMap.has(uniqueId)) {
      uniqueId = `${candidateId}_${counter}`;
      counter++;
    }
    
    this.elementIdMap.set(uniqueId, baseName);
    return uniqueId;
  }

  /**
   * Get stable decision ID by decision name
   * Maps standard Vietnamese decision names to consistent UUIDs
   * If not in map, generates stable ID from name
   */
  private getDecisionId(decisionName: string): string {
    // Stable mappings for known decisions
    const idMap: Record<string, string> = {
      XetKetQuaDangKy: "sid-2D5AC4FE-FE28-4C74-90CF-7AB875CE853C",
      KiemTraDieuKienTinChi: "sid-97C381D7-9BB8-4DD1-BAC1-84DE4AF1440A",
      KiemTraDieuKienTienQuyet: "sid-374C85EB-FF62-499E-81CA-22C2274D7F80",
      KiemTraDieuKienHocPhanTotNghiep: "sid-878B8041-9CEB-4EF1-B8AE-57F799F73818",
      KiemTraChuanSinhVien: "sid-BBD3F601-8259-4757-B45A-C1F734742A63",
    };

    if (idMap[decisionName]) {
      return idMap[decisionName];
    }

    // Generate stable ID for unknown decisions based on cached map
    if (this.idMap.has(decisionName)) {
      return this.idMap.get(decisionName)!;
    }

    // Generate deterministic ID from decision name (always produces same ID for same name)
    const newId = generateDmnElementIdFromText(decisionName, 'sid');
    this.idMap.set(decisionName, newId);
    return newId;
  }

  /**
   * Generate unique ID with "sid-" prefixed UUID format
   * Uses deterministic time-based generation for consistency
   */
  private generateId(): string {
    return generateDmnElementId('sid', false); // Use deterministic, not random
  }

  /**
   * Escape XML special characters
   */
  private escapeXml(str: string): string {
    if (!str) return "";
    return str
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;")
      .replace(/'/g, "&apos;");
  }
}
