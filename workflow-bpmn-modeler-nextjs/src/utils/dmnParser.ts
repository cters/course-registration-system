/**
 * DMN Parser Utility
 * Parses DMN XML content and converts it to/from our internal decision table format
 */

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

export interface DmnDefinitions {
  id: string;
  name: string;
  decisions: DmnDecision[];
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

    return {
      id: definitionsId,
      name: definitionsName,
      decisions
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
  if (text && text !== element.getAttribute('label')) {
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
 */
export function generateDmnXml(decisionTable: DmnDecisionTable, decisionName: string = 'Decision'): string {
  // Generate a valid ID from the decision name
  // Convert to lowercase, replace spaces and special chars with underscores
  const decisionId = decisionName
    .toLowerCase()
    .replace(/[^a-z0-9_]/g, '_')
    .replace(/^[0-9]/, '_$&') // Ensure it doesn't start with a number
    .replace(/_+/g, '_') // Replace multiple underscores with single
    .replace(/^_|_$/g, ''); // Remove leading/trailing underscores
  
  const finalDecisionId = decisionId || 'decision';
  
  const xml = `<?xml version="1.0" encoding="UTF-8"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/" 
             xmlns:dmndi="https://www.omg.org/spec/DMN/20191111/DMNDI/" 
             xmlns:dc="http://www.omg.org/spec/DMN/20180521/DC/" 
             xmlns:di="http://www.omg.org/spec/DMN/20180521/DI/" 
             xmlns:kie="http://www.drools.org/kie/dmn/1.2" 
             xmlns:feel="http://www.omg.org/spec/DMN/20180521/FEEL/" 
             xmlns:dmndi11="https://www.omg.org/spec/DMN/20191111/DMNDI/" 
             xmlns:di11="https://www.omg.org/spec/DMN/20191111/DI/" 
             xmlns:dc11="https://www.omg.org/spec/DMN/20191111/DC/" 
             id="definitions" 
             name="DMN" 
             namespace="https://www.drools.org/kie/dmn/1.2">
  <decision id="${escapeXml(finalDecisionId)}" name="${escapeXml(decisionName)}">
    <decisionTable id="${escapeXml(finalDecisionId)}_table" hitPolicy="${mapHitPolicyToDmn(decisionTable.hitPolicy)}">
      ${generateInputsXml(decisionTable.inputs)}
      ${generateOutputsXml(decisionTable.outputs)}
      ${generateRulesXml(decisionTable.rules, decisionTable.inputs, decisionTable.outputs)}
    </decisionTable>
  </decision>
</definitions>`;

  return xml;
}

function generateInputsXml(inputs: DmnInput[]): string {
  return inputs.map(input => {
    // Use variableName if provided, otherwise fall back to name
    const expressionText = input.variableName || input.name || input.id;
    return `
      <input id="${escapeXml(input.id)}" label="${escapeXml(input.name)}">
        <inputExpression id="${escapeXml(input.id)}_expression" typeRef="${escapeXml(input.type)}">
          <text>${escapeXml(expressionText)}</text>
        </inputExpression>
      </input>`;
  }).join('');
}

function generateOutputsXml(outputs: DmnOutput[]): string {
  return outputs.map(output => {
    // Include allowed values if they exist and are not empty
    const allowedValuesXml = output.allowedValues && output.allowedValues.length > 0 
      ? `<outputValues><text>${escapeXml(output.allowedValues.join(', '))}</text></outputValues>` 
      : '';
    
    // Use variableName if provided, otherwise fall back to name for the name attribute
    const outputName = output.variableName || output.name || output.id;
    
    return `
      <output id="${escapeXml(output.id)}" label="${escapeXml(output.name)}" name="${escapeXml(outputName)}" typeRef="${escapeXml(output.type)}">
        ${allowedValuesXml}
      </output>`;
  }).join('');
}

function generateRulesXml(rules: DmnRule[], inputs: DmnInput[], outputs: DmnOutput[]): string {
  return rules.map(rule => {
    // Generate input entries - wrap date values with date:toDate()
    const inputEntries = Object.entries(rule.inputs).map(([inputId, input]) => {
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
      
      const entryText = value.trim() ? `${operator} ${formattedValue}` : '';
      return `<inputEntry><text>${escapeXml(entryText)}</text></inputEntry>`;
    }).join('');
    
    // Generate output entries - keep as plain text (no wrapper for outputs)
    const outputEntries = Object.entries(rule.outputs).map(([outputId, output]) => {
      const outputText = output || '';
      
      return `<outputEntry><text>${escapeXml(outputText)}</text></outputEntry>`;
    }).join('');
    
    return `
      <rule id="${escapeXml(rule.id)}">
        ${inputEntries}
        ${outputEntries}
      </rule>`;
  }).join('');
}
