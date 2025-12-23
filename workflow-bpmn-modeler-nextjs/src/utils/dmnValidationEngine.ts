/**
 * DMN XML Validation Engine
 * 
 * Strict validation of DMN 1.3 XML to ensure semantic correctness before parsing
 * Enforces all requirements from the hardening spec:
 * 1. Parsing order (MODEL then DMNDI)
 * 2. Decision table ownership (exclusive binding)
 * 3. InformationRequirement semantics (result dependency only)
 * 4. DecisionService constraints (output + encapsulated, no logic propagation)
 * 5. DMNDI numeric validation (fail early on malformed coordinates)
 * 6. Edge/Arrow validation (correct direction and mapping)
 * 7. Post-parse consistency (no orphans, no undefined references)
 */

export interface ValidationError {
  level: 'error' | 'warning';
  code: string;
  message: string;
  location?: string;
  context?: {
    element?: string;
    id?: string;
    details?: string;
  };
}

export interface ParserValidationResult {
  valid: boolean;
  errors: ValidationError[];
  parseOrder: {
    modelValid: boolean;
    dmndiOptional: boolean;
  };
  summary: {
    decisionCount: number;
    decisionServiceCount: number;
    informationRequirementCount: number;
    dmndiCount: number;
    orphanEdgeCount: number;
  };
}

/**
 * Regex patterns for DMNDI validation (requirement 3.1)
 */
const DMNDI_NUMERIC_PATTERN = /^-?\d+(\.\d+)?$/;
const VALID_DMNDI_PATTERN = /^-?\d+(\.\d{1,3})?$/; // Optional: limit decimals to 3 places

/**
 * Core validation engine class
 */
export class DmnValidationEngine {
  private doc: Document;
  private errors: ValidationError[] = [];
  private warnings: ValidationError[] = [];

  private decisionMap = new Map<string, Element>(); // id -> element
  private decisionTableMap = new Map<string, string>(); // decisionTableId -> decisionId (parent)
  private informationRequirementMap = new Map<string, { target: string; source: string }>();
  private dmnEdgeMap = new Map<string, { source: string; target: string }>();
  private decisionServiceMap = new Map<string, Element>();

  constructor(xmlContent: string) {
    const parser = new DOMParser();
    this.doc = parser.parseFromString(xmlContent, 'application/xml');

    // Check for XML parse errors
    const parseError = this.doc.querySelector('parsererror');
    if (parseError) {
      this.addError('XML_PARSE_ERROR', 'XML parsing failed: ' + parseError.textContent, 'root');
    }
  }

  /**
   * Main validation entry point
   * Performs all validations in correct order and returns comprehensive result
   */
  public validate(): ParserValidationResult {
    // Phase 1: Parse MODEL structure (requirement 1)
    this.validateModelStructure();

    // Phase 2: Validate decision table ownership (requirement 2.1)
    this.validateDecisionTableOwnership();

    // Phase 3: Validate informationRequirement semantics (requirement 2.2)
    this.validateInformationRequirementSemantics();

    // Phase 4: Validate DecisionService constraints (requirement 2.3)
    this.validateDecisionServiceConstraints();

    // Phase 5: Validate DMNDI numeric data (requirement 3.1)
    this.validateDmndiNumericValues();

    // Phase 6: Validate edge/arrow mapping (requirement 4)
    this.validateEdgeAndArrowMapping();

    // Phase 7: Post-parse consistency checks (requirement 6)
    this.validateConsistency();

    // Build summary
    const summary = {
      decisionCount: this.decisionMap.size,
      decisionServiceCount: this.decisionServiceMap.size,
      informationRequirementCount: this.informationRequirementMap.size,
      dmndiCount: this.doc.querySelectorAll('[*|name="DMNEdge"], DMNEdge, [name="DMNEdge"]').length,
      orphanEdgeCount: this.countOrphanEdges(),
    };

    return {
      valid: this.errors.length === 0,
      errors: [...this.errors, ...this.warnings],
      parseOrder: {
        modelValid: this.errors.filter(e => e.level === 'error' && e.code.startsWith('MODEL_')).length === 0,
        dmndiOptional: true, // DMNDI errors don't block model parsing
      },
      summary,
    };
  }

  /**
   * Requirement 1: Validate parsing order (MODEL first)
   * Build decision and requirement maps
   */
  private validateModelStructure(): void {
    const definitions = this.doc.querySelector('definitions');
    if (!definitions) {
      this.addError('MODEL_STRUCTURE_MISSING_DEFINITIONS', 'No <definitions> element found', 'root');
      return;
    }

    // Extract all decisions
    const decisions = this.doc.querySelectorAll('decision');
    if (decisions.length === 0) {
      this.addWarning('MODEL_NO_DECISIONS', 'No decisions found in model', 'definitions');
      return;
    }

    decisions.forEach((decisionEl) => {
      const id = decisionEl.getAttribute('id');
      if (!id) {
        this.addError('MODEL_DECISION_MISSING_ID', 'Decision element missing required id attribute', 'decision');
        return;
      }

      if (this.decisionMap.has(id)) {
        this.addError('MODEL_DECISION_DUPLICATE_ID', `Duplicate decision id: ${id}`, `decision[id="${id}"]`);
        return;
      }

      this.decisionMap.set(id, decisionEl);
    });

    // Extract all decision services
    const decisionServices = this.doc.querySelectorAll('decisionService');
    decisionServices.forEach((serviceEl) => {
      const id = serviceEl.getAttribute('id');
      if (id) {
        this.decisionServiceMap.set(id, serviceEl);
      }
    });
  }

  /**
   * Requirement 2.1: Validate decision table ownership
   * Each decision MUST own at most ONE decisionTable
   * DecisionTable CANNOT be shared or referenced from multiple decisions
   */
  private validateDecisionTableOwnership(): void {
    this.decisionMap.forEach((decisionEl, decisionId) => {
      const decisionTables = decisionEl.querySelectorAll('decisionTable');

      // Check: at most one decisionTable per decision
      if (decisionTables.length > 1) {
        this.addError(
          'DECISION_TABLE_MULTIPLE_TABLES',
          `Decision "${decisionId}" contains ${decisionTables.length} decisionTables. Only 1 allowed per decision.`,
          `decision[id="${decisionId}"]`
        );
        return;
      }

      if (decisionTables.length === 1) {
        const tableEl = decisionTables[0];
        const tableId = tableEl.getAttribute('id');

        if (!tableId) {
          this.addWarning(
            'DECISION_TABLE_MISSING_ID',
            `DecisionTable in decision "${decisionId}" has no id attribute`,
            `decision[id="${decisionId}"] > decisionTable`
          );
        } else {
          // Verify this table is not already mapped to another decision
          if (this.decisionTableMap.has(tableId)) {
            const previousOwner = this.decisionTableMap.get(tableId);
            this.addError(
              'DECISION_TABLE_SHARED',
              `DecisionTable "${tableId}" is referenced by multiple decisions: "${previousOwner}" and "${decisionId}". Tables cannot be shared.`,
              `decisionTable[id="${tableId}"]`
            );
            return;
          }

          this.decisionTableMap.set(tableId, decisionId);
        }
      }
    });

    // CRITICAL: Check for any decisionTable elements outside decision elements (orphans)
    const allTables = this.doc.querySelectorAll('decisionTable');
    allTables.forEach((tableEl) => {
      const parentDecision = tableEl.closest('decision');
      if (!parentDecision) {
        const tableId = tableEl.getAttribute('id') || 'unknown';
        this.addError(
          'DECISION_TABLE_ORPHAN',
          `DecisionTable "${tableId}" found outside any decision element. Tables must be owned by decisions.`,
          `decisionTable[id="${tableId}"]`
        );
      }
    });
  }

  /**
   * Requirement 2.2: Validate informationRequirement semantics
   * Only valid semantics: requiredDecision → result dependency
   * Build map for later edge validation
   */
  private validateInformationRequirementSemantics(): void {
    const infoReqs = this.doc.querySelectorAll('informationRequirement');

    infoReqs.forEach((reqEl) => {
      const reqId = reqEl.getAttribute('id') || `ir_${Math.random()}`;

      // Find parent decision (this is the DEPENDENT/TARGET)
      const parentDecision = reqEl.closest('decision');
      if (!parentDecision) {
        this.addError(
          'INFORMATION_REQUIREMENT_ORPHAN',
          'InformationRequirement found outside any decision element',
          `informationRequirement[id="${reqId}"]`
        );
        return;
      }

      const targetId = parentDecision.getAttribute('id');
      if (!targetId) {
        this.addError(
          'INFORMATION_REQUIREMENT_TARGET_MISSING_ID',
          'Parent decision of informationRequirement has no id',
          `informationRequirement[id="${reqId}"]`
        );
        return;
      }

      // Find the required decision (source)
      const requiredDecisionEl = reqEl.querySelector('requiredDecision');
      if (!requiredDecisionEl) {
        this.addError(
          'INFORMATION_REQUIREMENT_NO_REQUIRED_DECISION',
          `InformationRequirement "${reqId}" has no requiredDecision element`,
          `informationRequirement[id="${reqId}"]`
        );
        return;
      }

      const href = requiredDecisionEl.getAttribute('href');
      if (!href) {
        this.addError(
          'INFORMATION_REQUIREMENT_REQUIRED_DECISION_NO_HREF',
          `RequiredDecision in informationRequirement "${reqId}" has no href attribute`,
          `informationRequirement[id="${reqId}"] > requiredDecision`
        );
        return;
      }

      // Extract source decision id from href
      const sourceId = href.replace(/^#/, '').trim();
      if (!sourceId) {
        this.addError(
          'INFORMATION_REQUIREMENT_INVALID_HREF',
          `RequiredDecision href is invalid: "${href}"`,
          `informationRequirement[id="${reqId}"] > requiredDecision`
        );
        return;
      }

      // Verify source decision exists
      if (!this.decisionMap.has(sourceId)) {
        this.addError(
          'INFORMATION_REQUIREMENT_SOURCE_NOT_FOUND',
          `InformationRequirement "${reqId}" references non-existent source decision: "${sourceId}"`,
          `informationRequirement[id="${reqId}"]`,
          { element: 'requiredDecision', id: sourceId, details: 'Source decision not found in model' }
        );
        return;
      }

      // Verify target and source are different (no self-loops)
      if (sourceId === targetId) {
        this.addError(
          'INFORMATION_REQUIREMENT_SELF_LOOP',
          `Decision "${targetId}" has self-loop informationRequirement. A decision cannot depend on itself.`,
          `informationRequirement[id="${reqId}"]`
        );
        return;
      }

      // ✅ Valid information requirement: result dependency
      this.informationRequirementMap.set(reqId, { target: targetId, source: sourceId });
    });

    // Check for forbidden elements that might indicate misuse
    const requiredInputs = this.doc.querySelectorAll('requiredInput');
    if (requiredInputs.length > 0) {
      this.addWarning(
        'INFORMATION_REQUIREMENT_HAS_REQUIRED_INPUT',
        `Found ${requiredInputs.length} requiredInput elements. These represent input data dependencies, not decision dependencies.`,
        'definitions'
      );
    }
  }

  /**
   * Requirement 2.3: Validate DecisionService constraints
   * - Exactly one outputDecision
   * - Zero or more encapsulatedDecisions
   * - Service contains no logic (logic is in individual decisions)
   * - Service does not modify dependencies
   */
  private validateDecisionServiceConstraints(): void {
    this.decisionServiceMap.forEach((serviceEl, serviceId) => {
      const serviceName = serviceEl.getAttribute('name') || serviceId;

      // Check: exactly one output decision
      const outputDecisions = serviceEl.querySelectorAll('outputDecision');
      if (outputDecisions.length === 0) {
        this.addError(
          'DECISION_SERVICE_NO_OUTPUT',
          `DecisionService "${serviceName}" has no outputDecision. Exactly one required.`,
          `decisionService[id="${serviceId}"]`
        );
      } else if (outputDecisions.length > 1) {
        this.addError(
          'DECISION_SERVICE_MULTIPLE_OUTPUTS',
          `DecisionService "${serviceName}" has ${outputDecisions.length} outputDecisions. Only one allowed.`,
          `decisionService[id="${serviceId}"]`
        );
      } else {
        // Validate the single output decision exists
        const outputHref = outputDecisions[0].getAttribute('href');
        if (outputHref) {
          const outputId = outputHref.replace(/^#/, '').trim();
          if (!this.decisionMap.has(outputId)) {
            this.addError(
              'DECISION_SERVICE_OUTPUT_NOT_FOUND',
              `DecisionService "${serviceName}" references non-existent output decision: "${outputId}"`,
              `decisionService[id="${serviceId}"] > outputDecision`
            );
          }
        }
      }

      // Check: zero or more encapsulated decisions
      const encapsulatedDecisions = serviceEl.querySelectorAll('encapsulatedDecision');
      encapsulatedDecisions.forEach((encapEl) => {
        const href = encapEl.getAttribute('href');
        if (href) {
          const encapId = href.replace(/^#/, '').trim();
          if (!this.decisionMap.has(encapId)) {
            this.addError(
              'DECISION_SERVICE_ENCAPSULATED_NOT_FOUND',
              `DecisionService "${serviceName}" references non-existent encapsulated decision: "${encapId}"`,
              `decisionService[id="${serviceId}"] > encapsulatedDecision`
            );
          }
        }
      });

      // CRITICAL: Verify DecisionService contains no logic elements
      // (It's a grouping/API boundary, not a logic container)
      const logicElements = serviceEl.querySelectorAll('decisionTable, businessKnowledgeModel, function');
      if (logicElements.length > 0) {
        this.addError(
          'DECISION_SERVICE_CONTAINS_LOGIC',
          `DecisionService "${serviceName}" contains logic elements (${logicElements.length}). Services are grouping constructs only.`,
          `decisionService[id="${serviceId}"]`
        );
      }
    });
  }

  /**
   * Requirement 3.1: Validate DMNDI numeric values
   * All coordinates must match regex: ^-?\d+(\.\d+)?$
   * Reject malformed values like "135.64.0", "329.31.0", etc.
   */
  private validateDmndiNumericValues(): void {
    const bounds = this.doc.querySelectorAll('[*|name="Bounds"], Bounds, [name="Bounds"]');
    const waypoints = this.doc.querySelectorAll('[*|name="waypoint"], waypoint, [name="waypoint"]');

    // Check all bounds coordinates
    bounds.forEach((boundEl) => {
      const x = boundEl.getAttribute('x');
      const y = boundEl.getAttribute('y');
      const width = boundEl.getAttribute('width');
      const height = boundEl.getAttribute('height');

      this.validateDMNDINumeric(x, 'x', boundEl);
      this.validateDMNDINumeric(y, 'y', boundEl);
      this.validateDMNDINumeric(width, 'width', boundEl);
      this.validateDMNDINumeric(height, 'height', boundEl);
    });

    // Check all waypoint coordinates
    waypoints.forEach((wpEl) => {
      const x = wpEl.getAttribute('x');
      const y = wpEl.getAttribute('y');

      this.validateDMNDINumeric(x, 'x', wpEl);
      this.validateDMNDINumeric(y, 'y', wpEl);
    });
  }

  /**
   * Helper: Validate a single DMNDI numeric value
   */
  private validateDMNDINumeric(value: string | null, attrName: string, element: Element): void {
    if (!value) return;

    if (!DMNDI_NUMERIC_PATTERN.test(value)) {
      this.addError(
        'DMNDI_INVALID_NUMERIC',
        `Invalid DMNDI numeric value for ${attrName}: "${value}". Must match pattern ^-?\\d+(\\.\\d+)?$. Layout data is corrupt.`,
        `${element.tagName}[${attrName}="${value}"]`,
        {
          element: element.tagName,
          details: `Malformed coordinate will break rendering. Examples of invalid: "135.64.0", "329.31.0", "NaN", "abc"`,
        }
      );
    }
  }

  /**
   * Requirement 4: Validate edge and arrow mapping
   * - Each DMNEdge must map to exactly one informationRequirement
   * - Arrow direction must be: requiredDecision → dependentDecision
   * - Arrow head must be on dependent decision side
   */
  private validateEdgeAndArrowMapping(): void {
    const edges = this.doc.querySelectorAll('[*|name="DMNEdge"], DMNEdge, [name="DMNEdge"]');

    edges.forEach((edgeEl) => {
      const edgeId = edgeEl.getAttribute('id');
      const sourceRef = edgeEl.getAttribute('sourceElement') || edgeEl.getAttribute('source');
      const targetRef = edgeEl.getAttribute('targetElement') || edgeEl.getAttribute('target');

      if (!sourceRef || !targetRef) {
        this.addWarning(
          'DMNDI_EDGE_MISSING_REFS',
          `DMNEdge "${edgeId}" missing sourceElement or targetElement`,
          `DMNEdge[id="${edgeId}"]`
        );
        return;
      }

      // Try to match to information requirement
      let matched = false;
      for (const [reqId, mapping] of this.informationRequirementMap) {
        // Direction validation: source should be requiredDecision, target should be dependent
        // In DMNDI: sourceElement → requiredDecision, targetElement → dependent decision
        if (
          (sourceRef === mapping.source && targetRef === mapping.target) ||
          (sourceRef.includes(mapping.source) && targetRef.includes(mapping.target))
        ) {
          this.dmnEdgeMap.set(edgeId, { source: mapping.source, target: mapping.target });
          matched = true;
          break;
        }
      }

      if (!matched) {
        this.addWarning(
          'DMNDI_EDGE_NO_MATCHING_REQUIREMENT',
          `DMNEdge "${edgeId}" has no matching informationRequirement. Orphan edge.`,
          `DMNEdge[id="${edgeId}"]`
        );
      }

      // Check arrow head direction (should be on target/dependent side)
      const arrowHeads = edgeEl.querySelectorAll('[*|name="arrowHead"], arrowHead, [name="arrowHead"]');
      if (arrowHeads.length === 0) {
        this.addWarning(
          'DMNDI_EDGE_NO_ARROWHEAD',
          `DMNEdge "${edgeId}" has no arrowHead element. Check direction mapping.`,
          `DMNEdge[id="${edgeId}"]`
        );
      }
    });
  }

  /**
   * Requirement 6: Post-parse consistency checks
   * - No orphan edges
   * - No cycles (unless explicitly allowed)
   * - Every informationRequirement has matching DMNEdge (if DI exists)
   */
  private validateConsistency(): void {
    // Check: informationRequirement ↔ DMNEdge correspondence
    const dmndiExists = this.doc.querySelectorAll('[*|name="DMNDiagram"], DMNDiagram').length > 0;

    if (dmndiExists) {
      // If DMNDI exists, verify 1:1 mapping with information requirements
      for (const reqId of this.informationRequirementMap.keys()) {
        const hasCorrespondingEdge = Array.from(this.dmnEdgeMap.values()).some(
          (edge) => {
            const mapping = this.informationRequirementMap.get(reqId);
            return mapping && edge.source === mapping.source && edge.target === mapping.target;
          }
        );

        if (!hasCorrespondingEdge) {
          this.addWarning(
            'CONSISTENCY_NO_DMNDI_EDGE',
            `InformationRequirement "${reqId}" has no corresponding DMNEdge in DMNDI`,
            `informationRequirement[id="${reqId}"]`
          );
        }
      }
    }

    // Check for cycles (simple cycle detection)
    this.detectCycles();

    // Verify all referenced decisions in information requirements exist
    for (const [reqId, mapping] of this.informationRequirementMap) {
      if (!this.decisionMap.has(mapping.source)) {
        this.addError(
          'CONSISTENCY_SOURCE_NOT_FOUND',
          `InformationRequirement "${reqId}" source decision not found: ${mapping.source}`,
          `informationRequirement[id="${reqId}"]`
        );
      }
      if (!this.decisionMap.has(mapping.target)) {
        this.addError(
          'CONSISTENCY_TARGET_NOT_FOUND',
          `InformationRequirement "${reqId}" target decision not found: ${mapping.target}`,
          `informationRequirement[id="${reqId}"]`
        );
      }
    }
  }

  /**
   * Detect cycles in the decision dependency graph
   * Used to validate consistency (cycles not allowed in decision models)
   */
  private detectCycles(): void {
    const adjacency = new Map<string, string[]>();

    // Build adjacency list
    for (const node of this.decisionMap.keys()) {
      adjacency.set(node, []);
    }

    for (const [, mapping] of this.informationRequirementMap) {
      const neighbors = adjacency.get(mapping.target) || [];
      neighbors.push(mapping.source);
      adjacency.set(mapping.target, neighbors);
    }

    // DFS cycle detection
    const visited = new Set<string>();
    const recursionStack = new Set<string>();

    const hasCycle = (node: string): boolean => {
      visited.add(node);
      recursionStack.add(node);

      const neighbors = adjacency.get(node) || [];
      for (const neighbor of neighbors) {
        if (!visited.has(neighbor)) {
          if (hasCycle(neighbor)) return true;
        } else if (recursionStack.has(neighbor)) {
          return true; // Back edge found = cycle
        }
      }

      recursionStack.delete(node);
      return false;
    };

    for (const node of adjacency.keys()) {
      if (!visited.has(node)) {
        if (hasCycle(node)) {
          this.addError(
            'CONSISTENCY_CYCLE_DETECTED',
            `Cycle detected in decision dependencies. Decision models cannot have cycles.`,
            'definitions'
          );
          break;
        }
      }
    }
  }

  /**
   * Count orphan edges (edges with no matching information requirement)
   */
  private countOrphanEdges(): number {
    let orphanCount = 0;
    for (const edge of this.dmnEdgeMap.values()) {
      let matched = false;
      for (const mapping of this.informationRequirementMap.values()) {
        if (edge.source === mapping.source && edge.target === mapping.target) {
          matched = true;
          break;
        }
      }
      if (!matched) orphanCount++;
    }
    return orphanCount;
  }

  /**
   * Helper: Add error to validation results
   */
  private addError(
    code: string,
    message: string,
    location?: string,
    context?: { element?: string; id?: string; details?: string }
  ): void {
    this.errors.push({
      level: 'error',
      code,
      message,
      location,
      context,
    });
  }

  /**
   * Helper: Add warning to validation results
   */
  private addWarning(
    code: string,
    message: string,
    location?: string,
    context?: { element?: string; id?: string; details?: string }
  ): void {
    this.warnings.push({
      level: 'warning',
      code,
      message,
      location,
      context,
    });
  }

  /**
   * Get detailed debug information (requirement 7️⃣ - optional debug mode)
   */
  public getDebugInfo(): {
    decisions: Map<string, string>;
    decisionTableOwnership: Map<string, string>;
    informationRequirements: Map<string, { target: string; source: string }>;
    dmnEdges: Map<string, { source: string; target: string }>;
    decisionServices: Map<string, { outputDecisions: string[]; encapsulatedDecisions: string[] }>;
  } {
    const services = new Map<string, { outputDecisions: string[]; encapsulatedDecisions: string[] }>();

    this.decisionServiceMap.forEach((serviceEl, serviceId) => {
      const outputs: string[] = [];
      const encapsulated: string[] = [];

      serviceEl.querySelectorAll('outputDecision').forEach((el) => {
        const href = el.getAttribute('href');
        if (href) outputs.push(href.replace(/^#/, ''));
      });

      serviceEl.querySelectorAll('encapsulatedDecision').forEach((el) => {
        const href = el.getAttribute('href');
        if (href) encapsulated.push(href.replace(/^#/, ''));
      });

      services.set(serviceId, { outputDecisions: outputs, encapsulatedDecisions: encapsulated });
    });

    return {
      decisions: this.decisionMap as any,
      decisionTableOwnership: this.decisionTableMap,
      informationRequirements: this.informationRequirementMap,
      dmnEdges: this.dmnEdgeMap,
      decisionServices: services,
    };
  }
}
