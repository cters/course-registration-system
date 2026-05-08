/**
 * JSON Schema to Fact Dictionary Converter
 * 
 * Converts JSON Schema (from API) into FactDictionary format for UI display
 */

import type { FactDictionary, FactCategory, FactVariable, FactDataType } from '@/lib/types/fact-dictionary.types';

/**
 * JSON Schema property definition
 */
interface JsonSchemaProperty {
  type?: string | string[];
  description?: string;
  enum?: string[];
  items?: {
    type?: string;
  };
  properties?: Record<string, JsonSchemaProperty>;
}

/**
 * JSON Schema structure from API
 */
interface JsonSchema {
  type?: string;
  properties?: Record<string, JsonSchemaProperty>;
  required?: string[];
}

/**
 * Map JSON Schema type to FactDataType
 */
function mapJsonSchemaTypeToFactType(
  schemaType: string | string[] | undefined,
  items?: { type?: string }
): FactDataType {
  if (Array.isArray(schemaType)) {
    schemaType = schemaType.find(t => t !== 'null') || 'string';
  }

  switch (schemaType) {
    case 'string':
      return 'string';
    case 'number':
    case 'integer':
      return 'number';
    case 'boolean':
      return 'boolean';
    case 'array':
      if (items?.type === 'string') {
        return 'array<string>';
      }
      return 'string'; // fallback
    default:
      return 'string';
  }
}

/**
 * Generate example value based on type
 */
function generateExampleValue(
  type: FactDataType,
  enumValues?: string[]
): string | number | boolean | string[] | undefined {
  if (enumValues && enumValues.length > 0) {
    return enumValues[0];
  }

  switch (type) {
    case 'string':
      return 'example_value';
    case 'number':
      return 0;
    case 'boolean':
      return true;
    case 'array<string>':
      return ['item1', 'item2'];
    default:
      return undefined;
  }
}

/**
 * Convert JSON Schema to FactDictionary
 * 
 * @param inputSchema - Input JSON Schema from API
 * @param outputSchema - Output JSON Schema from API
 * @param domain - Domain name (default: 'Decision Input/Output')
 * @returns FactDictionary structure for UI
 */
export function jsonSchemaToFactDictionary(
  inputSchema: Record<string, unknown>,
  outputSchema: Record<string, unknown>,
  domain: string = 'Decision Input/Output'
): FactDictionary {
  const categories: FactCategory[] = [];

  // Convert input schema to "Input" category
  if (inputSchema && typeof inputSchema === 'object') {
    const schema = inputSchema as JsonSchema;
    if (schema.properties) {
      const variables: FactVariable[] = [];

      Object.entries(schema.properties).forEach(([key, prop]) => {
        const type = mapJsonSchemaTypeToFactType(prop.type, prop.items);
        variables.push({
          name: key,
          type,
          description: prop.description || key,
          example: generateExampleValue(type, prop.enum),
          enumValues: prop.enum,
        });
      });

      if (variables.length > 0) {
        categories.push({
          name: 'Input',
          prefix: 'input',
          icon: 'inbox',
          description: 'Input variables for the decision',
          variables,
        });
      }
    }
  }

  // Convert output schema to "Output" category
  if (outputSchema && typeof outputSchema === 'object') {
    const schema = outputSchema as JsonSchema;
    if (schema.properties) {
      const variables: FactVariable[] = [];

      Object.entries(schema.properties).forEach(([key, prop]) => {
        const type = mapJsonSchemaTypeToFactType(prop.type, prop.items);
        variables.push({
          name: key,
          type,
          description: prop.description || key,
          example: generateExampleValue(type, prop.enum),
          enumValues: prop.enum,
        });
      });

      if (variables.length > 0) {
        categories.push({
          name: 'Output',
          prefix: 'output',
          icon: 'box',
          description: 'Expected output variables from the decision',
          variables,
        });
      }
    }
  }

  return {
    version: '1.0.0',
    domain,
    categories,
  };
}

/**
 * Merge two FactDictionaries (useful for combining input/output)
 */
export function mergeFactDictionaries(
  dict1: FactDictionary,
  dict2: FactDictionary
): FactDictionary {
  return {
    version: dict1.version,
    domain: dict1.domain,
    categories: [...dict1.categories, ...dict2.categories],
  };
}

/**
 * Check if a FactDictionary is empty
 */
export function isFactDictionaryEmpty(dict: FactDictionary | null): boolean {
  return !dict || dict.categories.length === 0;
}
