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
    const hitPolicy = (decisionTableEl.getAttribute('hitPolicy') || 'F') as 'F' | 'U' | 'A' | 'C' | 'O' | 'R';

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
 * Helper functions to extract data from XML elements
 */
function getInputName(inputEl: Element): string {
  const inputExpression = inputEl.querySelector('inputExpression');
  if (inputEl) {
    const text = inputExpression?.querySelector('text')?.textContent?.trim();
    if (text) return text;
  }
  return inputEl.getAttribute('label') || 'Input';
}

function getOutputName(outputEl: Element): string {
  const outputValues = outputEl.querySelector('outputValues');
  if (outputValues) {
    const text = outputValues.querySelector('text')?.textContent?.trim();
    if (text) return text;
  }
  return outputEl.getAttribute('label') || 'Output';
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
  const inputExpression = element.querySelector('inputExpression');
  const variable = inputExpression?.querySelector('variable');
  return variable?.getAttribute('name') || undefined;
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
  
  // Remove quotes if present
  value = value.replace(/^["']|["']$/g, '');
  
  return value;
}

/**
 * Convert our internal decision table format back to DMN XML
 */
export function generateDmnXml(decisionTable: DmnDecisionTable, decisionName: string = 'Decision'): string {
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
  <decision id="decision" name="${decisionName}">
    <decisionTable id="decisionTable" hitPolicy="${decisionTable.hitPolicy}">
      ${generateInputsXml(decisionTable.inputs)}
      ${generateOutputsXml(decisionTable.outputs)}
      ${generateRulesXml(decisionTable.rules)}
    </decisionTable>
  </decision>
</definitions>`;

  return xml;
}

function generateInputsXml(inputs: DmnInput[]): string {
  return inputs.map(input => `
      <input id="${input.id}" label="${input.name}">
        <inputExpression id="${input.id}_expression" typeRef="${input.type}">
          <text>${input.expression || input.variableName || input.name}</text>
        </inputExpression>
      </input>`).join('');
}

function generateOutputsXml(outputs: DmnOutput[]): string {
  return outputs.map(output => `
      <output id="${output.id}" label="${output.name}" typeRef="${output.type}">
        ${output.allowedValues ? `<outputValues><text>${output.allowedValues.join(', ')}</text></outputValues>` : ''}
      </output>`).join('');
}

function generateRulesXml(rules: DmnRule[]): string {
  return rules.map(rule => `
      <rule id="${rule.id}">
        ${Object.values(rule.inputs).map(input => `<inputEntry><text>${input.operator} ${input.value}</text></inputEntry>`).join('')}
        ${Object.values(rule.outputs).map(output => `<outputEntry><text>${output}</text></outputEntry>`).join('')}
      </rule>`).join('');
}
