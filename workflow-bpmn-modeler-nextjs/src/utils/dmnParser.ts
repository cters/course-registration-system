/**
 * DMN Parser Utility
 * Parses DMN XML content and converts it to/from our internal decision table format
 * 
 * Enforces strict DMN 1.3 semantic validation:
 * ✅ Parsing order: MODEL (with validation) → DMNDI (optional)
 * ✅ Decision table ownership: exclusive binding to single decision
 * ✅ InformationRequirement semantics: result dependency only
 * ✅ DecisionService constraints: 1 output + N encapsulated
 * ✅ DMNDI numeric validation: reject malformed coordinates early
 * ✅ Edge validation: match to requirements, correct direction
 * ✅ Consistency checks: no orphans, no cycles, no undefined refs
 */

import { parseDMNFloat, parseDMNDimension } from './dmnFloatParser';
import { DmnValidationEngine, ParserValidationResult, ValidationError } from './dmnValidationEngine';
import { generateDmnElementId, generateDmnElementIdFromText, ensureSidPrefix } from './idGenerator';

export interface DmnInput {
  id: string;
  name: string;
  type: string;
  variableName?: string;
  expression?: string;
  allowedValues?: string[];
  customProperties?: { [key: string]: string };
}

export interface DmnOutput {
  id: string;
  name: string;
  type: string;
  variableName?: string;
  expression?: string;
  allowedValues?: string[];
  customProperties?: { [key: string]: string };
}

export interface DmnRule {
  id: string;
  inputs: { [key: string]: { value: string; operator: string } };
  outputs: { [key: string]: string };
}

export interface DmnDecisionTable {
  hitPolicy: 'F' | 'U' | 'A' | 'C' | 'O' | 'R';
  inputs: DmnInput[];
  outputs: DmnOutput[];
  rules: DmnRule[];
}

export interface DmnDecision {
  id: string;
  name: string;
  decisionTable: DmnDecisionTable;
}

export interface DmnDecisionService {
  id: string;
  name: string;
  description?: string;
  outputDecisions: string[]; // Decision IDs
  encapsulatedDecisions: string[]; // Decision IDs
}

export interface DmnDefinitions {
  id: string;
  name: string;
  decisions: DmnDecision[];
  decisionServices?: DmnDecisionService[]; // ✅ Added support for decision services
}

/**
 * Parser options for customizing validation behavior
 */
export interface DmnParserOptions {
  /**
   * If true, perform strict validation and report all errors/warnings
   * If false, attempt best-effort parsing (default)
   */
  strictValidation?: boolean;
  /**
   * If true, fail parsing if DMNDI contains invalid coordinates
   * If false, drop invalid DMNDI and continue with model (default)
   */
  requireValidDmndi?: boolean;
  /**
   * If true, log comprehensive debug information
   */
  debug?: boolean;
}

/**
 * Parser result with validation information
 */
export interface DmnParserResult {
  success: boolean;
  model: any | null;
  validation: ParserValidationResult | null;
}


/**
 * Parse DMN XML content and extract decision table information
 */
export function parseDmnXml(xmlContent: string): DmnDefinitions | null {
  try {
    const parser = new DOMParser();
    const xmlDoc = parser.parseFromString(xmlContent, 'text/xml');
    
    // Check for parsing errors
    const parseError = xmlDoc.querySelector('parsererror');
    if (parseError) {
      console.error('XML parsing error:', parseError.textContent);
      return null;
    }

    // Find the definitions element
    const definitions = xmlDoc.querySelector('definitions');
    if (!definitions) {
      console.error('No definitions element found in DMN XML');
      return null;
    }

    const definitionsId = definitions.getAttribute('id') || 'definitions';
    const definitionsName = definitions.getAttribute('name') || 'DMN Definitions';

    // Find all decision elements
    const decisionElements = definitions.querySelectorAll('decision');
    const decisions: DmnDecision[] = [];

    decisionElements.forEach((decisionEl, index) => {
      const decisionId = decisionEl.getAttribute('id') || `decision_${index}`;
      const decisionName = decisionEl.getAttribute('name') || `Decision ${index + 1}`;
      
      // Find decision table
      const decisionTableEl = decisionEl.querySelector('decisionTable');
      if (decisionTableEl) {
        const decisionTable = parseDecisionTable(decisionTableEl);
        if (decisionTable) {
          decisions.push({
            id: decisionId,
            name: decisionName,
            decisionTable
          });
        }
      }
    });

    // ✅ Parse decisionService elements (NEW)
    const decisionServiceElements = definitions.querySelectorAll('decisionService');
    const decisionServices: DmnDecisionService[] = [];

    decisionServiceElements.forEach((serviceEl, index) => {
      const serviceId = serviceEl.getAttribute('id') || `decisionService_${index}`;
      const serviceName = serviceEl.getAttribute('name') || `Decision Service ${index + 1}`;
      const descriptionEl = serviceEl.querySelector('description');
      const description = descriptionEl?.textContent?.trim();

      // Parse output decisions (main outputs)
      const outputDecisions: string[] = [];
      serviceEl.querySelectorAll('outputDecision').forEach((el) => {
        const href = el.getAttribute('href');
        if (href) {
          // href format: "#decision_1" - extract the ID part
          outputDecisions.push(href.replace('#', ''));
        }
      });

      // Parse encapsulated decisions (internal decisions)
      const encapsulatedDecisions: string[] = [];
      serviceEl.querySelectorAll('encapsulatedDecision').forEach((el) => {
        const href = el.getAttribute('href');
        if (href) {
          encapsulatedDecisions.push(href.replace('#', ''));
        }
      });

      decisionServices.push({
        id: serviceId,
        name: serviceName,
        description,
        outputDecisions,
        encapsulatedDecisions
      });
    });

    return {
      id: definitionsId,
      name: definitionsName,
      decisions,
      decisionServices: decisionServices.length > 0 ? decisionServices : undefined // ✅ Include if any exist
    };
  } catch (error) {
    console.error('Error parsing DMN XML:', error);
    return null;
  }
}

/**
 * Parse a decision table element
 */
function parseDecisionTable(decisionTableEl: Element): DmnDecisionTable | null {
  try {
    // Parse hit policy
    const dmnHitPolicy = decisionTableEl.getAttribute('hitPolicy') || 'FIRST';
    const hitPolicy = mapDmnToHitPolicy(dmnHitPolicy);

    // Parse inputs
    const inputs: DmnInput[] = [];
    const inputElements = decisionTableEl.querySelectorAll('input');
    inputElements.forEach((inputEl, index) => {
      const inputId = inputEl.getAttribute('id') || `input_${index}`;
      const inputName = getInputName(inputEl);
      const inputType = getInputType(inputEl);
      const variableName = getVariableName(inputEl);
      const expression = getExpression(inputEl);
      const allowedValues = getAllowedValues(inputEl);
      const customProperties = getCustomProperties(inputEl);

      inputs.push({
        id: inputId,
        name: inputName,
        type: inputType,
        variableName,
        expression,
        allowedValues,
        customProperties
      });
    });

    // Parse outputs
    const outputs: DmnOutput[] = [];
    const outputElements = decisionTableEl.querySelectorAll('output');
    outputElements.forEach((outputEl, index) => {
      const outputId = outputEl.getAttribute('id') || `output_${index}`;
      const outputName = getOutputName(outputEl);
      const outputType = getOutputType(outputEl);
      const variableName = getVariableName(outputEl);
      const expression = getExpression(outputEl);
      const allowedValues = getAllowedValues(outputEl);
      const customProperties = getCustomProperties(outputEl);

      outputs.push({
        id: outputId,
        name: outputName,
        type: outputType,
        variableName,
        expression,
        allowedValues,
        customProperties
      });
    });

    // Parse rules
    const rules: DmnRule[] = [];
    const ruleElements = decisionTableEl.querySelectorAll('rule');
    ruleElements.forEach((ruleEl, index) => {
      const ruleId = ruleEl.getAttribute('id') || `rule_${index}`;
      const ruleInputs: { [key: string]: { value: string; operator: string } } = {};
      const ruleOutputs: { [key: string]: string } = {};

      // Parse input entries
      const inputEntries = ruleEl.querySelectorAll('inputEntry');
      inputEntries.forEach((inputEntry, inputIndex) => {
        if (inputs[inputIndex]) {
          const inputId = inputs[inputIndex].id;
          const text = inputEntry.textContent?.trim() || '';
          const operator = getOperatorFromText(text);
          const value = getValueFromText(text);
          
          ruleInputs[inputId] = { value, operator };
        }
      });

      // Parse output entries
      const outputEntries = ruleEl.querySelectorAll('outputEntry');
      outputEntries.forEach((outputEntry, outputIndex) => {
        if (outputs[outputIndex]) {
          const outputId = outputs[outputIndex].id;
          const value = outputEntry.textContent?.trim() || '';
          ruleOutputs[outputId] = value;
        }
      });

      rules.push({
        id: ruleId,
        inputs: ruleInputs,
        outputs: ruleOutputs
      });
    });

    return {
      hitPolicy,
      inputs,
      outputs,
      rules
    };
  } catch (error) {
    console.error('Error parsing decision table:', error);
    return null;
  }
}

/**
 * Map internal hit policy codes to DMN standard values
 */
function mapHitPolicyToDmn(hitPolicy: string): string {
  const hitPolicyMap: { [key: string]: string } = {
    'F': 'FIRST',
    'U': 'UNIQUE', 
    'A': 'ANY',
    'C': 'COLLECT',
    'O': 'OUTPUT ORDER',
    'R': 'RULE ORDER'
  };
  return hitPolicyMap[hitPolicy] || 'FIRST';
}

/**
 * Map DMN standard hit policy values to internal codes
 */
function mapDmnToHitPolicy(dmnHitPolicy: string): 'F' | 'U' | 'A' | 'C' | 'O' | 'R' {
  const dmnMap: { [key: string]: 'F' | 'U' | 'A' | 'C' | 'O' | 'R' } = {
    'FIRST': 'F',
    'UNIQUE': 'U',
    'ANY': 'A', 
    'COLLECT': 'C',
    'OUTPUT ORDER': 'O',
    'RULE ORDER': 'R'
  };
  return dmnMap[dmnHitPolicy] || 'F';
}

/**
 * Escape XML special characters to prevent parsing errors
 */
function escapeXml(text: string): string {
  if (!text) return '';
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;');
}

/**
 * Helper functions to extract data from XML elements
 */
function getInputName(inputEl: Element): string {
  // First try to get the label attribute (this is the display name)
  const label = inputEl.getAttribute('label');
  if (label) return label;
  
  // Fall back to text content if no label
  const inputExpression = inputEl.querySelector('inputExpression');
  const text = inputExpression?.querySelector('text')?.textContent?.trim();
  return text || 'Input';
}

function getOutputName(outputEl: Element): string {
  // First try to get the label attribute (this is the display name)
  const label = outputEl.getAttribute('label');
  if (label) return label;
  
  // Fall back to outputValues if no label
  const outputValues = outputEl.querySelector('outputValues');
  const text = outputValues?.querySelector('text')?.textContent?.trim();
  return text || 'Output';
}

function getInputType(inputEl: Element): string {
  const inputExpression = inputEl.querySelector('inputExpression');
  const typeRef = inputExpression?.getAttribute('typeRef') || 'string';
  return typeRef;
}

function getOutputType(outputEl: Element): string {
  const typeRef = outputEl.getAttribute('typeRef') || 'string';
  return typeRef;
}

function getVariableName(element: Element): string | undefined {
  // For output elements, check the name attribute first
  if (element.tagName === 'output') {
    const nameAttr = element.getAttribute('name');
    if (nameAttr) return nameAttr;
  }
  
  // For input elements, try to get variable name from variable element
  const inputExpression = element.querySelector('inputExpression');
  const variable = inputExpression?.querySelector('variable');
  const variableName = variable?.getAttribute('name');
  if (variableName) return variableName;
  
  // Fall back to text content (this is where we store variable name during generation)
  const text = inputExpression?.querySelector('text')?.textContent?.trim();
  const label = element.getAttribute('label');
  
  // ✅ FIX: If text is different from label, use text as variable name (technical name)
  // If text equals label, it means XML from old system - return undefined to trigger generation
  if (text && text !== label) {
    return text;
  }
  
  return undefined;
}

function getExpression(element: Element): string | undefined {
  const inputExpression = element.querySelector('inputExpression');
  const text = inputExpression?.querySelector('text')?.textContent?.trim();
  return text || undefined;
}

function getAllowedValues(element: Element): string[] | undefined {
  const outputValues = element.querySelector('outputValues');
  if (outputValues) {
    const text = outputValues.querySelector('text')?.textContent?.trim();
    if (text) {
      // Split by comma and clean up
      return text.split(',').map(v => v.trim()).filter(v => v.length > 0);
    }
  }
  return undefined;
}

function getCustomProperties(element: Element): { [key: string]: string } | undefined {
  // This would need to be implemented based on your specific DMN structure
  // For now, return undefined
  return undefined;
}

function getOperatorFromText(text: string): string {
  // Common operators in DMN
  if (text.includes('==')) return '==';
  if (text.includes('!=')) return '!=';
  if (text.includes('<=')) return '<=';
  if (text.includes('>=')) return '>=';
  if (text.includes('<')) return '<';
  if (text.includes('>')) return '>';
  if (text.includes('in')) return 'IN';
  if (text.includes('not in')) return 'NOT IN';
  if (text.includes('any')) return 'ANY';
  if (text.includes('not any')) return 'NOT ANY';
  
  // Default to equals if no operator found
  return '==';
}

function getValueFromText(text: string): string {
  // Extract value from text, removing operators
  let value = text.trim();
  
  // Remove common operators
  value = value.replace(/^(==|!=|<=|>=|<|>|in|not in|any|not any)\s*/i, '');
  
  // Check if it's a date:toDate() function call and extract the date value
  const dateToDateMatch = value.match(/^date:toDate\s*\(\s*["']([^"']+)["']\s*\)$/);
  if (dateToDateMatch) {
    return dateToDateMatch[1]; // Return the date string without the date:toDate() wrapper
  }
  
  // Remove quotes if present
  value = value.replace(/^["']|["']$/g, '');
  
  return value;
}

/**
 * Convert our internal decision table format back to DMN XML
 * ✅ Flowable-compatible format with:
 *    - Flowable and design namespaces
 *    - CDATA-wrapped expressions
 *    - Camel-case ID format
 *    - DMNDI diagram section
 */
export function generateDmnXml(decisionTable: DmnDecisionTable, decisionName: string = 'Decision'): string {
  // Generate camelCase decision and decision table IDs
  const camelCaseDecisionName = decisionName.charAt(0).toLowerCase() + decisionName.slice(1);
  const decisionId = camelCaseDecisionName; // P0 FIX: Decision ID is the decision name
  const decisionTableId = `decisionTable_${camelCaseDecisionName}`;
  const definitionsId = `definition_${camelCaseDecisionName}`; // Use singular 'definition_' per Flowable standard
  
  // ✅ FIXED: Use Flowable-compatible namespace declaration
  // ✅ FIXED: Remove unnecessary namespaces (kie, feel, xsi) not used by Flowable
  // ✅ FIXED: Add flowable and design namespaces for Flowable compatibility
  const xml = `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/" 
             xmlns:dmndi="https://www.omg.org/spec/DMN/20191111/DMNDI/" 
             xmlns:dc="http://www.omg.org/spec/DMN/20180521/DC/" 
             xmlns:di="http://www.omg.org/spec/DMN/20180521/DI/" 
             xmlns:flowable="http://flowable.org/dmn"
             xmlns:design="http://flowable.org/design"
             id="${definitionsId}" 
             name="${escapeXml(decisionName)}" 
             namespace="http://www.flowable.org/dmn">
  <decision id="${decisionId}" name="${escapeXml(decisionName)}">
    <decisionTable id="${decisionTableId}" hitPolicy="${mapHitPolicyToDmn(decisionTable.hitPolicy)}">
      ${generateInputsXml(decisionTable.inputs)}
      ${generateOutputsXml(decisionTable.outputs)}
      ${generateRulesXml(decisionTable.rules, decisionTable.inputs, decisionTable.outputs)}
    </decisionTable>
  </decision>
  
  <!-- DMNDI section for diagram information -->
  <dmndi:DMNDI></dmndi:DMNDI>
</definitions>`;

  return xml;
}

function generateInputsXml(inputs: DmnInput[]): string {
  return inputs.map((input, index) => {
    // Generate inputExpression ID based on input index
    const inputExprId = `inputExpression_${index + 1}`;
    // Use variableName if provided, otherwise fall back to name
    const expressionText = input.variableName || input.name || input.id;
    // P1 FIX: Don't use CDATA for variable names - they are not FEEL expressions
    // Fixed Issue #3: Remove id attribute from <input> (Flowable standard)
    return `
      <input label="${escapeXml(input.name)}">
        <inputExpression id="${inputExprId}" typeRef="${escapeXml(input.type)}">
          <text>${escapeXml(expressionText)}</text>
        </inputExpression>
      </input>`;
  }).join('');
}

function generateOutputsXml(outputs: DmnOutput[]): string {
  return outputs.map((output, index) => {
    // Generate outputExpression ID based on output index
    const outputExprId = `outputExpression_${index + 1}`;
    // Include allowed values if they exist and are not empty
    const allowedValuesXml = output.allowedValues && output.allowedValues.length > 0 
      ? `<outputValues><text>${escapeXml(output.allowedValues.join(', '))}</text></outputValues>` 
      : '';
    
    // Use variableName if provided, otherwise fall back to name for the name attribute
    const outputName = output.variableName || output.name || output.id;
    
    // Fixed Issue #3: Proper output structure with outputExpression ID
    return `
      <output id="${outputExprId}" label="${escapeXml(output.name)}" name="${escapeXml(outputName)}" typeRef="${escapeXml(output.type)}">
        ${allowedValuesXml}
      </output>`;
  }).join('');
}

function generateRulesXml(rules: DmnRule[], inputs: DmnInput[], outputs: DmnOutput[]): string {
  // ✅ FIX: Skip the last empty row (used only for adding new rows in editor)
  let rulesToGenerate = rules;
  if (rules.length > 0) {
    const lastRule = rules[rules.length - 1];
    // Check if last rule is empty (all inputs and outputs are empty or "-")
    const isLastRuleEmpty = 
      Object.values(lastRule.inputs || {}).every(input => 
        !input.value || input.value.trim() === '-' || input.value.trim() === ''
      ) &&
      Object.values(lastRule.outputs || {}).every(output => 
        !output || output.trim() === '-' || output.trim() === ''
      );
    
    if (isLastRuleEmpty) {
      rulesToGenerate = rules.slice(0, -1);
    }
  }
  
  return rulesToGenerate.map((rule, ruleIndex) => {
    // Use provided ID or generate one
    const ruleId = rule.id || `rule_${ruleIndex + 1}`;
    
    // Generate input entries - wrap date values with date:toDate()
    const inputEntries = Object.entries(rule.inputs).map(([inputId, input], entryIndex) => {
      // Fixed Issue #1: InputEntry ID based on inputExpression ID and ruleIndex (Flowable standard)
      // inputExpression IDs are: inputExpression_1, inputExpression_2, etc.
      const inputExprIndex = entryIndex + 1;
      const entryId = `inputEntry_${inputExprIndex}_${ruleIndex + 1}`;
      const operator = input.operator || '==';
      const value = input.value || '';
      
      // Find the corresponding input definition to check its type
      const inputDef = inputs.find(inp => inp.id === inputId);
      const isDateType = inputDef?.type?.toLowerCase() === 'date';
      
      // If it's a date and has a value, wrap it with date:toDate()
      let formattedValue = value;
      if (isDateType && value.trim() && value.match(/^\d{4}-\d{2}-\d{2}$/)) {
        formattedValue = `date:toDate("${value}")`;
      }
      
      // ✅ FIX: Keep "-" as is (means any value / no condition)
      // For both string and boolean types, empty values should be "-"
      let entryText = '';
      if (value.trim() === '-') {
        // Dash means empty/any value - keep as dash
        entryText = '-';
      } else if (value.trim()) {
        // Non-empty value - use "operator value" format
        entryText = `${operator} ${formattedValue}`;
      } else {
        // Empty value - also use dash (for boolean and other types)
        entryText = '-';
      }
      
      // ✅ Wrap all text in CDATA to avoid XML parsing issues with special characters
      const cdataContent = entryText;
      return `<inputEntry id="${entryId}"><text><![CDATA[${cdataContent}]]></text></inputEntry>`;
    }).join('');
    
    // Generate output entries - wrap in CDATA as well
    const outputEntries = Object.entries(rule.outputs).map(([outputId, output], entryIndex) => {
      // Fixed Issue #2: OutputEntry ID based on outputExpression ID and ruleIndex (Flowable standard)
      // outputExpression IDs are: outputExpression_1, outputExpression_2, etc.
      const outputExprIndex = entryIndex + 1;
      const entryId = `outputEntry_${outputExprIndex}_${ruleIndex + 1}`;
      
      // ✅ FIX: Keep dash for output entries as well
      let outputText = output || '';
      if (outputText.trim() === '-') {
        // Dash means empty - keep as dash
        outputText = '-';
      }
      
      // ✅ Wrap all text in CDATA for consistency
      const cdataContent = outputText.trim();
      return `<outputEntry id="${entryId}"><text><![CDATA[${cdataContent}]]></text></outputEntry>`;
    }).join('');
    
    return `
      <rule id="${ruleId}">
        ${inputEntries}
        ${outputEntries}
      </rule>`;
  }).join('');
}

/**
 * ✅ NEW: Generate complete DMN XML with decision service structure
 * Combines multiple decisions into a decision service with output and encapsulated decisions
 * ✅ Flowable-compatible format with proper namespaces and CDATA wrapping
 */
export function generateDecisionServiceXml(
  decisionTables: { [decisionId: string]: DmnDecisionTable },
  decisionNames: { [decisionId: string]: string },
  serviceName: string = 'Decision Service',
  outputDecisionIds: string[] = [],
  encapsulatedDecisionIds: string[] = []
): string {
  // ✅ P2 FIX: Use lowercase service name as ID (no prefix, no suffix)
  const serviceId = serviceName.charAt(0).toLowerCase() + serviceName.slice(1);
  const definitionsId = `definitions_${serviceId}`;
  
  // Generate decision elements for all decisions
  const decisionsXml = Object.entries(decisionTables).map(([decisionId, decisionTable], index) => {
    const decisionName = decisionNames[decisionId] || decisionId;
    // P0 FIX: Decision ID is the camelCase decision name (not prefixed with "decision_")
    const camelCaseDecisionName = decisionName.charAt(0).toLowerCase() + decisionName.slice(1);
    const finalDecisionId = camelCaseDecisionName;
    const decisionTableId = `decisionTable_${camelCaseDecisionName}`;
    
    return `
  <decision id="${finalDecisionId}" name="${escapeXml(decisionName)}">
    <decisionTable id="${decisionTableId}" hitPolicy="${mapHitPolicyToDmn(decisionTable.hitPolicy)}">
      ${generateInputsXml(decisionTable.inputs)}
      ${generateOutputsXml(decisionTable.outputs)}
      ${generateRulesXml(decisionTable.rules, decisionTable.inputs, decisionTable.outputs)}
    </decisionTable>
  </decision>`;
  }).join('');

  // Generate decision service references
  const outputDecisionsXml = outputDecisionIds.map(id => {
    const camelCaseId = id.charAt(0).toLowerCase() + id.slice(1);
    return `    <outputDecision href="#${camelCaseId}"/>`;
  }).join('\n');
  
  const encapsulatedDecisionsXml = encapsulatedDecisionIds.map(id => {
    const camelCaseId = id.charAt(0).toLowerCase() + id.slice(1);
    return `    <encapsulatedDecision href="#${camelCaseId}"/>`;
  }).join('\n');

  // ✅ Generate complete decision service XML with Flowable-compatible namespaces and DMNDI
  const xml = `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/" 
             xmlns:dmndi="https://www.omg.org/spec/DMN/20191111/DMNDI/" 
             xmlns:dc="http://www.omg.org/spec/DMN/20180521/DC/" 
             xmlns:di="http://www.omg.org/spec/DMN/20180521/DI/" 
             xmlns:flowable="http://flowable.org/dmn"
             xmlns:design="http://flowable.org/design"
             id="${definitionsId}" 
             name="${escapeXml(serviceName)}" 
             namespace="http://www.flowable.org/dmn">
  
  <decisionService id="${serviceId}" name="${escapeXml(serviceName)}">
${outputDecisionsXml}
${encapsulatedDecisionsXml}
  </decisionService>
${decisionsXml}
  
  <!-- DMNDI section for diagram information -->
  <dmndi:DMNDI></dmndi:DMNDI>
</definitions>`;

  return xml;
}

/**
 * ✅ REQUIREMENT 1: Validate DMN XML before parsing
 * Performs strict semantic validation and reports all errors/warnings
 * 
 * @param xmlContent - Raw DMN XML string
 * @param debug - If true, also return comprehensive debug information
 * @returns Validation result with all errors and warnings
 */
export function validateDmnXml(xmlContent: string, debug: boolean = false): ParserValidationResult & { debugInfo?: any } {
  const engine = new DmnValidationEngine(xmlContent);
  const result = engine.validate();
  
  if (debug) {
    return {
      ...result,
      debugInfo: engine.getDebugInfo(),
    };
  }
  
  return result;
}

/**
 * ✅ REQUIREMENT 1: Parse DMN XML with strict validation
 * Validates XML FIRST, then parses to model
 * Follows parsing order: MODEL → DMNDI
 * 
 * @param xmlContent - Raw DMN XML string
 * @param modelId - Editor model ID
 * @param modelName - Editor model name
 * @param options - Parser options (strictValidation, requireValidDmndi, debug)
 * @returns Parser result with validation information
 */
export function dmnXmlToEditorModelWithValidation(
  xmlContent: string,
  modelId: string,
  modelName: string,
  options: DmnParserOptions = {}
): DmnParserResult {
  const { strictValidation = false, requireValidDmndi = false, debug = false } = options;

  try {
    // STEP 1: Validate XML structure and semantics (REQUIREMENT 1)
    const validation = validateDmnXml(xmlContent, debug);

    // Log validation results if debug enabled
    if (debug || strictValidation) {
      console.log('DMN Validation Result:', {
        valid: validation.valid,
        errorCount: validation.errors.filter(e => e.level === 'error').length,
        warningCount: validation.errors.filter(e => e.level === 'warning').length,
        summary: validation.summary,
      });

      if (validation.errors.length > 0) {
        console.log('Validation Errors:', validation.errors);
      }
    }

    // STEP 2: Check if we should fail on validation errors
    if (strictValidation && !validation.valid) {
      console.error('DMN XML validation failed in strict mode');
      return {
        success: false,
        model: null,
        validation,
      };
    }

    // STEP 3: Check if DMNDI is invalid and should block parsing
    const dmndiErrors = validation.errors.filter(e => e.code.startsWith('DMNDI_'));
    if (requireValidDmndi && dmndiErrors.length > 0) {
      console.error('Invalid DMNDI coordinates detected');
      return {
        success: false,
        model: null,
        validation,
      };
    }

    // STEP 4: Parse model (DMNDI errors are non-blocking by default)
    const model = dmnXmlToEditorModel(xmlContent, modelId, modelName);

    return {
      success: true,
      model,
      validation,
    };
  } catch (error) {
    console.error('DMN parsing error:', error);
    return {
      success: false,
      model: null,
      validation: null,
    };
  }
}

/**
 * ✅ NEW: Convert parsed DMN XML with information requirements to editor model format
 * Handles the new DMN V2 format with connections/dependencies
 * 
 * @param xmlContent - Raw DMN XML string with information requirements
 * @param modelId - Editor model ID
 * @param modelName - Editor model name
 * @returns DecisionServiceModel ready for editor
 */
export function dmnXmlToEditorModel(
  xmlContent: string,
  modelId: string,
  modelName: string
): any {
  const model: any = {
    id: modelId,
    name: modelName,
    description: `Decision service: ${modelName}`,
    version: "1.0",
    nodes: [],
    connections: [],
    metadata: {},
  };

  try {
    const parser = new DOMParser();
    const doc = parser.parseFromString(xmlContent, "application/xml");

    // Check for parser errors
    const parseError = doc.querySelector("parsererror");
    if (parseError) {
      console.warn("XML Parse Error:", parseError.textContent);
      return model;
    }

    // Get DMNDI information for positioning (if available)
    const dmndiShapes = new Map<string, { x: number; y: number }>();
    
    // Try different selector patterns for namespace variations
    const shapeSelectors = [
      "dmndi\\:DMNShape",
      "DMNShape",
      "[*|name='DMNShape']"
    ];
    
    for (const selector of shapeSelectors) {
      try {
        doc.querySelectorAll(selector).forEach((shape) => {
          const dmnElementRef = shape.getAttribute("dmnElementRef");
          
          // Try different selector patterns for bounds
          let bounds = shape.querySelector("dc\\:Bounds");
          if (!bounds) bounds = shape.querySelector("Bounds");
          if (!bounds) bounds = shape.querySelector("[*|name='Bounds']");
          
          if (dmnElementRef && bounds) {
            // ✅ Use sanitized parser to handle malformed DMNDI like "135.64.0"
            const x = parseDMNFloat(bounds.getAttribute("x") || "0");
            const y = parseDMNFloat(bounds.getAttribute("y") || "0");
            dmndiShapes.set(dmnElementRef, { x, y });
          }
        });
      } catch (e) {
        // Continue to next selector
      }
    }

    // Extract all decisions first
    const decisionElements = doc.querySelectorAll("decision");
    const decisionIdToLabel = new Map<string, string>();

    decisionElements.forEach((el, index) => {
      const decisionId = el.getAttribute("id") || `decision_${index}`;
      const decisionLabel = el.getAttribute("name") || `Decision ${index + 1}`;
      decisionIdToLabel.set(decisionId, decisionLabel);

      // Get position from DMNDI if available
      const dmndiPos = dmndiShapes.get(decisionId);
      const position = dmndiPos
        ? { x: dmndiPos.x, y: dmndiPos.y }
        : { x: 50 + index * 150, y: 50 };

      // ✅ DMN SEMANTICS FIX: Every decision has its own decisionTableId
      // Find the decision table element for this decision
      const decisionTableEl = el.querySelector("decisionTable");
      let decisionTableId = decisionTableEl?.getAttribute("id");
      
      // Generate one if missing (important for backward compatibility)
      if (!decisionTableId) {
        decisionTableId = `dt_${decisionId}`;
      }

      // ✅ FIX: Extract modelRef and modelName from description element
      // Description stores JSON metadata that was saved by the serializer
      // This is a valid DMN element and survives XML validation
      let modelRefExtension = "";
      let modelNameExtension = "";
      
      const descriptionEl = el.querySelector("description");
      if (descriptionEl && descriptionEl.textContent) {
        try {
          const metadata = JSON.parse(descriptionEl.textContent);
          modelRefExtension = metadata.modelRef || "";
          modelNameExtension = metadata.modelName || "";
        } catch (e) {
          // Description is not JSON, ignore it
        }
      }

      model.nodes.push({
        id: decisionId,
        type: "decision",
        label: decisionLabel,
        position,
        width: 100,
        height: 60,
        properties: {
          // ✅ Restore the model reference from description metadata
          decisionServiceRef: modelRefExtension,
          // ✅ Restore the Decision Table name for Decision Service generation
          decisionServiceName: modelNameExtension,
        },
        
        // ✅ Store the owned decision table ID
        decisionTableId,
        
        // ✅ requiredDecisionIds will be populated after all connections parsed
        requiredDecisionIds: [],
      });
    });

    // Extract input data nodes
    const inputElements = doc.querySelectorAll("inputData");
    inputElements.forEach((el, index) => {
      const inputId = el.getAttribute("id") || `input_${index}`;
      const inputLabel = el.getAttribute("name") || `Input Data ${index + 1}`;

      const dmndiPos = dmndiShapes.get(inputId);
      const position = dmndiPos
        ? { x: dmndiPos.x, y: dmndiPos.y }
        : { x: 50 + index * 150, y: 150 };

      model.nodes.push({
        id: inputId,
        type: "input-data",
        label: inputLabel,
        position,
        width: 100,
        height: 60,
        properties: {},
      });
    });

    // ✅ NEW: Extract decision service information and map decisions to services
    // Build a map of decision ID -> decision service info with role information
    const decisionToServiceMap = new Map<string, { serviceId: string; serviceName: string; role: string; referencedModelId: string }>();
    
    // ✅ Debug: Check if decisionService elements exist
    const decisionServices = doc.querySelectorAll("decisionService");
    console.log(`\n${"=".repeat(80)}`);
    console.log(`🔍 [dmnParser] Found ${decisionServices.length} decisionService elements in XML`);
    console.log(`${"=".repeat(80)}`);
    
    // Log all decision IDs that exist in the model
    console.log("\n📋 All Decision IDs in model.nodes:");
    model.nodes.forEach((node: any) => {
      if (node.type === "decision") {
        console.log(`  - "${node.id}" (label: "${node.label}")`);
      }
    });
    console.log("");
    
    doc.querySelectorAll("decisionService").forEach((serviceEl) => {
      const serviceId = serviceEl.getAttribute("id") || `service_${Math.random()}`;
      const serviceName = serviceEl.getAttribute("name") || "Unnamed Service";
      console.log(`🔍 [dmnParser] Read decisionService: id="${serviceId}", name="${serviceName}"`);

      // Map all encapsulated decisions to this service with role
      serviceEl.querySelectorAll("encapsulatedDecision").forEach((el) => {
        const href = el.getAttribute("href");
        if (href) {
          // Parse href format: [modelId#]decisionId or modelId:deploymentId#decisionId
          const match = href.match(/^(?:([^:#]+)(?::([^#]+))?#)?(.+)$/);
          const referencedModelId = match?.[1] || "";
          const decisionId = match?.[3] || href.replace("#", "").trim();
          
          console.log(`  📌 encapsulatedDecision href="${href}" → decisionId="${decisionId}"`);
          decisionToServiceMap.set(decisionId, { serviceId, serviceName, role: "encapsulated", referencedModelId });
        }
      });

      // Map all output decisions to this service with role
      serviceEl.querySelectorAll("outputDecision").forEach((el) => {
        const href = el.getAttribute("href");
        if (href) {
          // Parse href format: [modelId#]decisionId or modelId:deploymentId#decisionId
          const match = href.match(/^(?:([^:#]+)(?::([^#]+))?#)?(.+)$/);
          const referencedModelId = match?.[1] || "";
          const decisionId = match?.[3] || href.replace("#", "").trim();
          
          console.log(`  📌 outputDecision href="${href}" → decisionId="${decisionId}"`);
          decisionToServiceMap.set(decisionId, { serviceId, serviceName, role: "output", referencedModelId });
        }
      });
    });
    
    console.log(`\n📊 Decision to Service Map (${decisionToServiceMap.size} entries):`);
    decisionToServiceMap.forEach((value, key) => {
      console.log(`  "${key}" → role="${value.role}", serviceName="${value.serviceName}"`);
    });
    console.log(`${"=".repeat(80)}\n`);

    // ✅ Update decision nodes with decision service reference
    // Only decisions that are explicitly listed in decision services will have this populated
    console.log(`\n📋 Updating ${model.nodes.filter((n: any) => n.type === "decision").length} decision nodes with service info...`);
    model.nodes.forEach((node: any) => {
      if (node.type === "decision") {
        // ✅ FIX: Preserve the modelRef attribute value (from custom attribute on <decision> element)
        // This survives save/reload cycle
        const modelRefFromAttribute = node.properties?.decisionServiceRef || "";
        
        const serviceRef = decisionToServiceMap.get(node.id);
        
        // ✅ Always set role: prefer service role, fallback to "standalone" if not in service
        let roleToUse = "standalone"; // Default for decisions not in any service
        let modelIdToUse = modelRefFromAttribute;
        
        if (serviceRef) {
          // Use the decision's own name as the reference, not the service name
          const displayName = node.label;
          
          // ✅ FIX: Prefer modelRef from decision attribute (new persistent format)
          // Fall back to parsed referencedModelId from href only if no attribute exists
          modelIdToUse = modelRefFromAttribute || serviceRef.referencedModelId || "";
          roleToUse = serviceRef.role; // "output" or "encapsulated"
          
          console.log(`✅ Found in service! "${node.id}" (label="${node.label}"):`);
          console.log(`   role="${serviceRef.role}", serviceName="${serviceRef.serviceName}"`);
          
          node.properties = {
            ...node.properties,
            decisionServiceRef: modelIdToUse,  // ✅ From attribute or href, empty if neither
            decisionServiceName: displayName,
            decisionServiceRole: serviceRef.role,
          };
        } else {
          // Decision is not in any service - still populate role as "standalone"
          console.log(`⚠️  NOT in service (standalone): "${node.id}" (label="${node.label}")`);
          
          node.properties = {
            ...node.properties,
            decisionServiceRef: modelIdToUse,
            decisionServiceRole: "standalone",
          };
        }
      }
    });
    console.log(`${"=".repeat(80)}\n`);

    // ✅ Extract connections from informationRequirement elements (DMN V2 Format)
    // This is the key part that handles the new serialized format
    // CRITICAL: These are DEPENDENCY relationships ONLY, NOT table references
    doc.querySelectorAll("informationRequirement").forEach((reqEl) => {
      const requirementId = reqEl.getAttribute("id") || `conn_${Math.random()}`;

      // Find the parent decision (target)
      const parentDecision = reqEl.closest("decision");
      if (!parentDecision) return;

      const targetId = parentDecision.getAttribute("id");
      if (!targetId) return;

      // Find the source decision from requiredDecision href
      const requiredDecisionEl = reqEl.querySelector("requiredDecision");
      if (!requiredDecisionEl) return;

      const href = requiredDecisionEl.getAttribute("href");
      if (!href) return;

      // Extract ID from href format "#id" or "id"
      const sourceId = href.replace("#", "").trim();

      // Verify source node exists
      if (!decisionIdToLabel.has(sourceId)) {
        console.warn(`Source decision not found: ${sourceId}`);
        return;
      }

      // ✅ Add source to target's required decisions
      const targetNode = model.nodes.find((n: any) => n.id === targetId);
      if (targetNode && !targetNode.requiredDecisionIds.includes(sourceId)) {
        targetNode.requiredDecisionIds.push(sourceId);
      }

      // Create connection
      model.connections.push({
        id: requirementId,
        source: sourceId,
        target: targetId,
        label: "",
        properties: {},
      });
    });

    console.log("✅ DMN V2 XML converted to editor model:", {
      modelId,
      nodes: model.nodes.length,
      connections: model.connections.length,
    });
    console.log("🔍 [dmnParser] Final decisionToServiceMap:", Array.from(decisionToServiceMap.entries()));
    console.log("🔍 [dmnParser] Final node.properties for decisions:", model.nodes
      .filter((n: any) => n.type === "decision")
      .map((n: any) => ({
        nodeId: n.id,
        label: n.label,
        decisionServiceRef: n.properties?.decisionServiceRef,
        decisionServiceName: n.properties?.decisionServiceName,
        decisionServiceRole: n.properties?.decisionServiceRole,
      })));}
   catch (e) {
    console.warn("Failed to convert DMN XML to editor model:", e);
  }


  return model;
}
