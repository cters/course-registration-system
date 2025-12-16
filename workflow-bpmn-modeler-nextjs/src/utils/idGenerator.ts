/**
 * ID Generator Utility for DMN Elements
 * Generates consistent "sid-" prefixed UUIDs for DMN XML elements
 * Compatible with OMG DMN 1.3 and Flowable Engine 6.8.0
 * 
 * Format: sid-XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX
 * Where X is a hex digit (0-9, a-f)
 */

/**
 * Generate a deterministic UUID-like string using a seeded approach
 * This ensures IDs are stable and consistent across multiple generations
 * 
 * @param seed Optional seed value to ensure deterministic output
 * @returns UUID-like string in format "XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX"
 */
function generateDeterministicUUID(seed?: number): string {
  let s = seed || Math.random();
  
  // Generate segments with consistent format
  const segment1 = Math.floor((s *= 0x10000000) % 0x100000000).toString(16).padStart(8, '0');
  const segment2 = Math.floor((s *= 0x10000000) % 0x10000).toString(16).padStart(4, '0');
  const segment3 = Math.floor((s *= 0x10000000) % 0x10000).toString(16).padStart(4, '0');
  const segment4 = Math.floor((s *= 0x10000000) % 0x10000).toString(16).padStart(4, '0');
  const segment5 = Math.floor((s *= 0x10000000) % 0x1000000000000).toString(16).padStart(12, '0');
  
  return `${segment1}-${segment2}-${segment3}-${segment4}-${segment5}`;
}

/**
 * Generate a deterministic UUID from a string seed
 * This ensures that the same string always produces the same UUID
 * 
 * @param text String to hash and use as seed
 * @returns UUID-like string
 */
export function hashStringToUUID(text: string): string {
  // Simple hash function to convert string to seed
  let hash = 0;
  for (let i = 0; i < text.length; i++) {
    const char = text.charCodeAt(i);
    hash = (hash << 5) - hash + char;
    hash = hash & hash; // Convert to 32-bit integer
  }
  
  // Normalize to 0-1 range for seeded UUID generation
  const seed = Math.abs(hash) / 0x7fffffff;
  return generateDeterministicUUID(seed);
}

/**
 * Generate a random UUID in the correct format
 * This creates a new random UUID each time
 * 
 * @returns UUID-like string
 */
export function generateRandomUUID(): string {
  return generateDeterministicUUID();
}

/**
 * Generate a "sid-" prefixed ID for DMN elements
 * This is the primary function used throughout the application
 * 
 * @param prefix Optional prefix (default: 'sid')
 * @param randomize If true, generate random UUID; if false, use time-based deterministic UUID
 * @returns ID string like "sid-XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX"
 */
export function generateDmnElementId(prefix: string = 'sid', randomize: boolean = false): string {
  const uuid = randomize ? generateRandomUUID() : generateTimeBasedUUID();
  return `${prefix}-${uuid}`;
}

/**
 * Generate a time-based deterministic UUID
 * Uses current timestamp as seed for deterministic behavior
 * 
 * @returns UUID-like string
 */
export function generateTimeBasedUUID(): string {
  // Use high-resolution timestamp for seed
  const timestamp = Date.now() + performance.now();
  return generateDeterministicUUID(timestamp % 1);
}

/**
 * Generate a "sid-" prefixed ID from a given text
 * Ensures that the same text always produces the same ID
 * Useful for decision names, input/output names, etc.
 * 
 * @param text Text to hash
 * @param prefix Optional prefix (default: 'sid')
 * @returns ID string like "sid-XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX"
 */
export function generateDmnElementIdFromText(text: string, prefix: string = 'sid'): string {
  const uuid = hashStringToUUID(text);
  return `${prefix}-${uuid}`;
}

/**
 * Mapping of common DMN element types to their standard ID prefixes
 */
export const DMN_ELEMENT_PREFIXES = {
  definition: 'sid-def',
  decision: 'sid-dec',
  decisionTable: 'sid-dt',
  decisionService: 'sid-ds',
  input: 'sid-in',
  inputExpression: 'sid-inexp',
  output: 'sid-out',
  outputValues: 'sid-outval',
  rule: 'sid-rule',
  inputEntry: 'sid-ine',
  outputEntry: 'sid-oute',
  informationRequirement: 'sid-ir',
  shape: 'sid-shape',
  edge: 'sid-edge',
  waypoint: 'sid-wp',
};

/**
 * Generate a typed DMN element ID
 * 
 * @param elementType Type of DMN element (e.g., 'decision', 'decisionTable')
 * @param nameOrIndex Name or index of the element
 * @returns ID string with appropriate prefix
 */
export function generateTypedDmnId(
  elementType: keyof typeof DMN_ELEMENT_PREFIXES,
  nameOrIndex: string | number = ''
): string {
  const prefix = DMN_ELEMENT_PREFIXES[elementType] || 'sid';
  
  if (typeof nameOrIndex === 'string' && nameOrIndex.length > 0) {
    return generateDmnElementIdFromText(nameOrIndex, prefix);
  }
  
  return generateDmnElementId(prefix);
}

/**
 * Validate if an ID follows the correct "sid-" format
 * IDs can be either:
 * 1. "sid-" followed by a UUID (XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX)
 * 2. "sid-" followed by any valid identifier (letters, numbers, hyphens, underscores)
 * 
 * @param id ID to validate
 * @returns true if ID is in correct format
 */
export function isValidDmnId(id: string): boolean {
  // Check if ID starts with "sid-"
  if (!id.startsWith('sid-')) {
    return false;
  }
  
  const idPart = id.substring(4); // Remove "sid-" prefix
  
  // Allow UUID format (XXXXXXXX-XXXX-XXXX-XXXX-XXXXXXXXXXXX)
  const uuidRegex = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;
  if (uuidRegex.test(idPart)) {
    return true;
  }
  
  // Allow any valid identifier (alphanumeric, hyphens, underscores)
  const identifierRegex = /^[a-zA-Z0-9_-]+$/;
  return identifierRegex.test(idPart);
}

/**
 * Convert a legacy ID (without "sid-" prefix) to the new format
 * 
 * @param legacyId Old ID format
 * @returns New ID with "sid-" prefix
 */
export function upgradeLegacyId(legacyId: string): string {
  // If already has "sid-" prefix, return as-is
  if (legacyId.startsWith('sid-')) {
    return legacyId;
  }
  
  // If it looks like a UUID, add prefix
  if (/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i.test(legacyId)) {
    return `sid-${legacyId}`;
  }
  
  // Otherwise, generate new ID from the legacy ID
  return generateDmnElementIdFromText(legacyId);
}

/**
 * Extract UUID part from a DMN ID (removes "sid-" prefix)
 * 
 * @param id DMN ID with "sid-" prefix
 * @returns UUID part without prefix
 */
export function extractUUIDFromDmnId(id: string): string {
  if (id.startsWith('sid-')) {
    return id.substring(4);
  }
  return id;
}

/**
 * Add "sid-" prefix if not already present
 * 
 * @param id ID to process
 * @returns ID with "sid-" prefix
 */
export function ensureSidPrefix(id: string): string {
  if (id.startsWith('sid-')) {
    return id;
  }
  return `sid-${id}`;
}

/**
 * Generate multiple unique DMN IDs
 * 
 * @param count Number of IDs to generate
 * @param prefix Optional prefix (default: 'sid')
 * @returns Array of unique ID strings
 */
export function generateMultipleDmnIds(count: number, prefix: string = 'sid'): string[] {
  const ids: string[] = [];
  for (let i = 0; i < count; i++) {
    ids.push(generateDmnElementId(prefix));
  }
  return ids;
}

/**
 * Create a reusable ID generator for a session
 * Ensures consistency of IDs within a scope
 */
export class DmnIdGenerator {
  private idMap: Map<string, string> = new Map();
  private prefix: string;
  
  constructor(prefix: string = 'sid') {
    this.prefix = prefix;
  }
  
  /**
   * Get or generate an ID for a given key
   * Same key always returns same ID (within session)
   */
  getId(key: string): string {
    if (!this.idMap.has(key)) {
      const newId = generateDmnElementId(this.prefix);
      this.idMap.set(key, newId);
    }
    return this.idMap.get(key)!;
  }
  
  /**
   * Get or generate ID from text hash
   * Same text always produces same ID (globally)
   */
  getIdFromText(text: string): string {
    return generateDmnElementIdFromText(text, this.prefix);
  }
  
  /**
   * Get stored mapping of all generated IDs
   */
  getMapping(): Map<string, string> {
    return new Map(this.idMap);
  }
  
  /**
   * Clear all stored mappings
   */
  clear(): void {
    this.idMap.clear();
  }
}
