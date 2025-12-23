/**
 * DMN 1.3 XML Auto-Fixer for Flowable Decision Service
 * 
 * Analyzes and fixes DMN XML files to ensure:
 * 1. Decision Service semantics are correct
 * 2. All decisions have proper variable definitions
 * 3. Information requirements match decision dependencies
 * 4. DMNDI layout is clean and normalized
 * 5. All element IDs are globally unique
 * 
 * Preserves existing IDs as much as possible while ensuring uniqueness.
 */

interface DecisionInfo {
  id: string;
  name: string;
  incomingRequirements: string[]; // Source decision IDs
  outgoingRequirements: string[]; // Target decision IDs
  hasVariable: boolean;
}

interface InformationRequirementInfo {
  id: string;
  sourceDecisionId: string;
  targetDecisionId: string;
  requiredDecisionHref: string;
}

interface ValidationError {
  type: 'error' | 'warning';
  message: string;
}

class DmnAutoFixer {
  private xmlDoc: Document;
  private validationErrors: ValidationError[] = [];
  private usedIds: Set<string> = new Set();
  private decisionMap: Map<string, DecisionInfo> = new Map();
  private informationRequirements: InformationRequirementInfo[] = new Map();

  constructor(xmlString: string) {
    const parser = new DOMParser();
    this.xmlDoc = parser.parseFromString(xmlString, 'application/xml');
    
    if (this.xmlDoc.getElementsByTagName('parsererror').length > 0) {
      throw new Error('Invalid XML: Unable to parse DMN file');
    }

    this.collectUsedIds();
    this.buildDecisionMap();
    this.buildInformationRequirements();
  }

  /**
   * Collect all IDs currently in use
   */
  private collectUsedIds(): void {
    const allElements = this.xmlDoc.getElementsByTagName('*');
    for (let i = 0; i < allElements.length; i++) {
      const id = allElements[i].getAttribute('id');
      if (id) {
        this.usedIds.add(id);
      }
    }
  }

  /**
   * Build a map of all decisions with their properties
   */
  private buildDecisionMap(): void {
    const decisions = this.xmlDoc.getElementsByTagName('decision');
    
    for (let i = 0; i < decisions.length; i++) {
      const decElement = decisions[i];
      const id = decElement.getAttribute('id');
      const name = decElement.getAttribute('name');
      
      if (!id || !name) continue;

      const hasVariable = decElement.querySelector('variable') !== null;
      
      this.decisionMap.set(id, {
        id,
        name,
        incomingRequirements: [],
        outgoingRequirements: [],
        hasVariable,
      });
    }
  }

  /**
   * Build information requirements from XML
   */
  private buildInformationRequirements(): void {
    const requirements = this.xmlDoc.getElementsByTagName('informationRequirement');
    
    for (let i = 0; i < requirements.length; i++) {
      const reqElement = requirements[i];
      const reqId = reqElement.getAttribute('id');
      const targetDecision = reqElement.parentElement;
      const targetId = targetDecision?.getAttribute('id');
      
      const requiredDecisionEl = reqElement.querySelector('requiredDecision');
      const requiredDecisionHref = requiredDecisionEl?.getAttribute('href') || '';
      const sourceDecisionId = requiredDecisionHref.replace('#', '');

      if (!reqId || !targetId) continue;

      this.informationRequirements.push({
        id: reqId,
        sourceDecisionId,
        targetDecisionId: targetId,
        requiredDecisionHref,
      });

      // Update decision map
      const targetInfo = this.decisionMap.get(targetId);
      const sourceInfo = this.decisionMap.get(sourceDecisionId);
      
      if (targetInfo) {
        targetInfo.incomingRequirements.push(sourceDecisionId);
      }
      if (sourceInfo) {
        sourceInfo.outgoingRequirements.push(targetId);
      }
    }
  }

  /**
   * Generate a unique ID
   */
  private generateUniqueId(base: string): string {
    let candidate = base;
    let counter = 1;
    
    while (this.usedIds.has(candidate)) {
      candidate = `${base}_${counter}`;
      counter++;
    }
    
    this.usedIds.add(candidate);
    return candidate;
  }

  /**
   * Fix 1: Ensure all decisions have variable definitions
   */
  private fixDecisionVariables(): void {
    const decisions = this.xmlDoc.getElementsByTagName('decision');
    
    for (let i = 0; i < decisions.length; i++) {
      const decElement = decisions[i];
      const existingVar = decElement.querySelector('variable');
      
      if (!existingVar) {
        const name = decElement.getAttribute('name');
        const varName = name 
          ? `${name.toLowerCase().replace(/\s+/g, '')}Result`
          : `decision${i}Result`;
        
        const variable = this.xmlDoc.createElement('variable');
        variable.setAttribute('name', varName);
        variable.setAttribute('typeRef', 'string');
        
        // Insert after decision attributes, before informationRequirement
        const firstChild = decElement.firstElementChild;
        if (firstChild) {
          decElement.insertBefore(variable, firstChild);
        } else {
          decElement.appendChild(variable);
        }
        
        this.validationErrors.push({
          type: 'warning',
          message: `Added missing variable definition to decision "${name}": ${varName}`,
        });
      }
    }
  }

  /**
   * Fix 2: Update decision table input expressions to reference upstream decisions
   */
  private fixDecisionTableInputExpressions(): void {
    const decisions = this.xmlDoc.getElementsByTagName('decision');
    
    for (let i = 0; i < decisions.length; i++) {
      const decElement = decisions[i];
      const decId = decElement.getAttribute('id');
      const decInfo = this.decisionMap.get(decId!);
      
      if (!decInfo || decInfo.incomingRequirements.length === 0) continue;

      // Get the decision table
      const decisionTable = decElement.querySelector('decisionTable');
      if (!decisionTable) continue;

      // Get input columns
      const inputs = decisionTable.querySelectorAll('input');
      
      // Generate semantic input expressions for each incoming requirement
      for (let j = 0; j < inputs.length && j < decInfo.incomingRequirements.length; j++) {
        const input = inputs[j];
        const inputExpression = input.querySelector('inputExpression');
        
        if (inputExpression) {
          const textElement = inputExpression.querySelector('text');
          const sourceDecId = decInfo.incomingRequirements[j];
          const sourceDecInfo = this.decisionMap.get(sourceDecId);
          
          if (sourceDecInfo) {
            const semanticExpr = `${sourceDecInfo.name.toLowerCase().replace(/\s+/g, '')}Result`;
            
            if (textElement) {
              const oldText = textElement.textContent || '';
              if (oldText === 'input' || oldText === '') {
                textElement.textContent = semanticExpr;
                
                this.validationErrors.push({
                  type: 'warning',
                  message: `Updated input expression in "${decInfo.name}" from "${oldText}" to "${semanticExpr}"`,
                });
              }
            }
          }
        }
      }
    }
  }

  /**
   * Fix 3: Identify and correct output decision and encapsulated decisions
   */
  private fixDecisionService(): void {
    const service = this.xmlDoc.querySelector('decisionService');
    
    if (!service) {
      this.validationErrors.push({
        type: 'error',
        message: 'No decisionService element found in DMN',
      });
      return;
    }

    // Find the output decision: one with no outgoing requirements and max incoming
    let outputDecision: DecisionInfo | null = null;
    let maxIncoming = -1;

    for (const [decId, decInfo] of this.decisionMap.entries()) {
      if (decInfo.outgoingRequirements.length === 0 && decInfo.incomingRequirements.length > maxIncoming) {
        outputDecision = decInfo;
        maxIncoming = decInfo.incomingRequirements.length;
      }
    }

    if (!outputDecision) {
      // Fallback: pick the last decision
      const decisions = Array.from(this.decisionMap.values());
      if (decisions.length > 0) {
        outputDecision = decisions[decisions.length - 1];
      }
    }

    if (!outputDecision) {
      this.validationErrors.push({
        type: 'error',
        message: 'No output decision could be identified',
      });
      return;
    }

    // Update outputDecision in service
    let outputRef = service.querySelector('outputDecision');
    if (!outputRef) {
      outputRef = this.xmlDoc.createElement('outputDecision');
      service.insertBefore(outputRef, service.firstElementChild);
    }
    outputRef.setAttribute('href', `#${outputDecision.id}`);

    // Remove all existing encapsulatedDecision elements
    const oldEncapsulated = service.querySelectorAll('encapsulatedDecision');
    for (let i = oldEncapsulated.length - 1; i >= 0; i--) {
      oldEncapsulated[i].remove();
    }

    // Add encapsulated decisions (all except output)
    for (const [decId, decInfo] of this.decisionMap.entries()) {
      if (decId !== outputDecision.id) {
        const encapsulated = this.xmlDoc.createElement('encapsulatedDecision');
        encapsulated.setAttribute('href', `#${decInfo.id}`);
        service.appendChild(encapsulated);
      }
    }

    // Update service name to reflect output decision
    const serviceName = `${outputDecision.name}Service`;
    service.setAttribute('name', serviceName);

    this.validationErrors.push({
      type: 'warning',
      message: `Decision Service output decision set to "${outputDecision.name}", service named "${serviceName}"`,
    });
  }

  /**
   * Fix 4: Ensure DMNDI edges are clean and normalized
   */
  private fixDMNDI(): void {
    const dmndi = this.xmlDoc.querySelector('dmndi\\:DMNDI');
    if (!dmndi) return;

    const edges = dmndi.querySelectorAll('dmndi\\:DMNEdge');
    
    for (let i = 0; i < edges.length; i++) {
      const edge = edges[i] as Element;
      const waypoints = edge.querySelectorAll('dc\\:Point');
      
      if (waypoints.length < 2) {
        this.validationErrors.push({
          type: 'warning',
          message: `DMNEdge has less than 2 waypoints, removing`,
        });
        edge.remove();
        continue;
      }

      // Remove duplicate consecutive waypoints
      const uniqueWaypoints: { x: string; y: string }[] = [];
      for (let j = 0; j < waypoints.length; j++) {
        const x = waypoints[j].getAttribute('x') || '0';
        const y = waypoints[j].getAttribute('y') || '0';
        
        if (uniqueWaypoints.length === 0 || 
            uniqueWaypoints[uniqueWaypoints.length - 1].x !== x ||
            uniqueWaypoints[uniqueWaypoints.length - 1].y !== y) {
          uniqueWaypoints.push({ x, y });
        }
      }

      // Remove all waypoints and re-add unique ones
      for (let j = waypoints.length - 1; j >= 0; j--) {
        waypoints[j].remove();
      }

      for (const wp of uniqueWaypoints) {
        const point = this.xmlDoc.createElement('dc:Point');
        point.setAttribute('x', wp.x);
        point.setAttribute('y', wp.y);
        edge.appendChild(point);
      }
    }
  }

  /**
   * Fix 5: Ensure all element IDs are globally unique
   */
  private fixUniqueIds(): void {
    const idElements = this.xmlDoc.querySelectorAll('[id]');
    const seenIds = new Map<string, number>();

    for (let i = 0; i < idElements.length; i++) {
      const elem = idElements[i];
      const id = elem.getAttribute('id');
      
      if (!id) continue;

      const count = (seenIds.get(id) || 0) + 1;
      seenIds.set(id, count);

      if (count > 1) {
        const newId = this.generateUniqueId(id);
        elem.setAttribute('id', newId);
        
        // Update any href references
        const allElements = this.xmlDoc.querySelectorAll('[href]');
        for (let j = 0; j < allElements.length; j++) {
          const href = allElements[j].getAttribute('href');
          if (href === `#${id}`) {
            allElements[j].setAttribute('href', `#${newId}`);
          }
        }

        this.validationErrors.push({
          type: 'warning',
          message: `Duplicate ID "${id}" renamed to "${newId}"`,
        });
      }
    }
  }

  /**
   * Validate the fixed DMN
   */
  private validate(): void {
    // Check: All dmnElementRef attributes exist
    const allElements = this.xmlDoc.querySelectorAll('[dmnElementRef]');
    for (let i = 0; i < allElements.length; i++) {
      const ref = allElements[i].getAttribute('dmnElementRef');
      if (!this.xmlDoc.getElementById(ref!)) {
        this.validationErrors.push({
          type: 'error',
          message: `dmnElementRef "${ref}" references non-existent element`,
        });
      }
    }

    // Check: Every informationRequirement has a corresponding DMNEdge
    const edges = this.xmlDoc.querySelectorAll('dmndi\\:DMNEdge');
    const edgeIds = new Set<string>();
    for (let i = 0; i < edges.length; i++) {
      const sourceRef = edges[i].getAttribute('dmnElementRef');
      if (sourceRef) {
        edgeIds.add(sourceRef);
      }
    }

    const requirements = this.xmlDoc.querySelectorAll('informationRequirement');
    for (let i = 0; i < requirements.length; i++) {
      const reqId = requirements[i].getAttribute('id');
      if (reqId && !edgeIds.has(reqId)) {
        this.validationErrors.push({
          type: 'warning',
          message: `informationRequirement "${reqId}" has no corresponding DMNEdge`,
        });
      }
    }

    // Check: Decision Service contains exactly one output decision
    const service = this.xmlDoc.querySelector('decisionService');
    if (service) {
      const outputs = service.querySelectorAll('outputDecision');
      if (outputs.length !== 1) {
        this.validationErrors.push({
          type: 'error',
          message: `Decision Service must have exactly one outputDecision, found ${outputs.length}`,
        });
      }
    }

    // Check: No circular dependencies
    const visited = new Set<string>();
    const recStack = new Set<string>();

    const hasCycle = (nodeId: string): boolean => {
      visited.add(nodeId);
      recStack.add(nodeId);

      const decInfo = this.decisionMap.get(nodeId);
      if (decInfo) {
        for (const depId of decInfo.outgoingRequirements) {
          if (!visited.has(depId)) {
            if (hasCycle(depId)) return true;
          } else if (recStack.has(depId)) {
            return true;
          }
        }
      }

      recStack.delete(nodeId);
      return false;
    };

    for (const decId of this.decisionMap.keys()) {
      visited.clear();
      recStack.clear();
      if (hasCycle(decId)) {
        this.validationErrors.push({
          type: 'error',
          message: `Circular dependency detected involving decision "${decId}"`,
        });
      }
    }

    // Check: All dependent decisions consume upstream outputs
    for (const [decId, decInfo] of this.decisionMap.entries()) {
      if (decInfo.incomingRequirements.length > 0) {
        const decisionTable = this.xmlDoc.querySelector(`#${decId} decisionTable`);
        if (decisionTable) {
          const inputs = decisionTable.querySelectorAll('input');
          // Just warn if input count doesn't match requirement count
          if (inputs.length < decInfo.incomingRequirements.length) {
            this.validationErrors.push({
              type: 'warning',
              message: `Decision "${decInfo.name}" has ${decInfo.incomingRequirements.length} requirements but only ${inputs.length} inputs`,
            });
          }
        }
      }
    }
  }

  /**
   * Apply all fixes in order
   */
  fix(): { xml: string; errors: ValidationError[] } {
    this.fixDecisionVariables();
    this.fixDecisionTableInputExpressions();
    this.fixDecisionService();
    this.fixUniqueIds();
    this.fixDMNDI();
    this.validate();

    // Serialize fixed XML
    const serializer = new XMLSerializer();
    const fixedXml = serializer.serializeToString(this.xmlDoc);

    return {
      xml: this.formatXml(fixedXml),
      errors: this.validationErrors,
    };
  }

  /**
   * Format XML with proper indentation
   */
  private formatXml(xml: string): string {
    // Preserve XML declaration
    let result = '';
    let indent = 0;
    const lines: string[] = [];

    // Simple XML formatter
    const regex = /(<[^/>]*>)|(<\/\w[^>]*>)|(<[^/>]*\/>)/g;
    let lastIndex = 0;
    let match;

    while ((match = regex.exec(xml)) !== null) {
      const tag = match[0];

      // Add any text content between tags
      if (match.index > lastIndex) {
        const text = xml.substring(lastIndex, match.index).trim();
        if (text) {
          lines.push(`${' '.repeat(indent * 2)}${text}`);
        }
      }

      if (tag.startsWith('</')) {
        indent = Math.max(0, indent - 1);
        lines.push(`${' '.repeat(indent * 2)}${tag}`);
      } else if (tag.endsWith('/>')) {
        lines.push(`${' '.repeat(indent * 2)}${tag}`);
      } else if (tag.startsWith('<?')) {
        lines.push(tag);
      } else {
        lines.push(`${' '.repeat(indent * 2)}${tag}`);
        if (!tag.startsWith('<!')) {
          indent++;
        }
      }

      lastIndex = regex.lastIndex;
    }

    // Add any remaining text
    if (lastIndex < xml.length) {
      const text = xml.substring(lastIndex).trim();
      if (text && !text.startsWith('<?')) {
        lines.push(text);
      }
    }

    return lines.join('\n');
  }
}

export function fixDmnXml(xmlString: string): { xml: string; errors: ValidationError[] } {
  const fixer = new DmnAutoFixer(xmlString);
  return fixer.fix();
}

export type { ValidationError };
