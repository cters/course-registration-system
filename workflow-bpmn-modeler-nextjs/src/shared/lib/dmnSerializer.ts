/**
 * DMN 1.3 XML Serializer for Decision Service Editor
 * Generates valid DMN documents compatible with Flowable DMN Modeler
 */

import { DecisionServiceModel } from "./editorManager";
import { Node, Connection, Group } from "./canvasEditor";
import { getDecisionTableTemplate, DecisionTableConfig } from "./decisionTableTemplates";

interface SerializationContext {
  model: DecisionServiceModel;
  namespaceId: string;
  exporterVersion: string;
  timestamp: string;
}

export class DmnSerializer {
  private context: SerializationContext;

  constructor(model: DecisionServiceModel) {
    this.context = {
      model,
      namespaceId: `http://flowable.org/dmn/${model.id}`,
      exporterVersion: "1.0.0",
      timestamp: new Date().toISOString(),
    };
  }

  /**
   * Generate complete DMN 1.3 XML document
   */
  serialize(): string {
    const xmlDeclaration = this.generateXmlDeclaration();
    const definitions = this.generateDefinitions();

    return xmlDeclaration + definitions;
  }

  /**
   * Generate XML declaration
   */
  private generateXmlDeclaration(): string {
    return `<?xml version="1.0" encoding="UTF-8"?>\n`;
  }

  /**
   * Generate root definitions element with all namespaces
   */
  private generateDefinitions(): string {
    const definitions: string[] = [];

    definitions.push(
      `<definitions id="def_${this.context.model.id}" ` +
      `name="${this.escapeXml(this.context.model.name)}" ` +
      `namespace="${this.context.namespaceId}" ` +
      `exporter="Flowable Open Source Modeler" ` +
      `exporterVersion="${this.context.exporterVersion}" ` +
      `xmlns="http://www.omg.org/spec/DMN/20151101/dmn.xsd" ` +
      `xmlns:dmndi="http://www.omg.org/spec/DMN/20151101/dmndi.xsd" ` +
      `xmlns:dc="http://www.omg.org/spec/DMN/20151101/dc.xsd" ` +
      `xmlns:di="http://www.omg.org/spec/DMN/20151101/di.xsd">`
    );

    // Generate semantic elements (decisions, decision service, information requirements)
    definitions.push(this.generateSemanticElements());

    // Generate DMNDI (diagram elements)
    definitions.push(this.generateDMNDI());

    definitions.push(`</definitions>`);

    return definitions.join("\n");
  }

  /**
   * Generate semantic elements (decisions, decision service, information requirements)
   */
  private generateSemanticElements(): string {
    const elements: string[] = [];

    // Generate decisions from nodes
    const decisions = this.context.model.nodes
      .filter((node: Node) => node.type === "decision")
      .map((node: Node) => this.generateDecision(node));

    elements.push(...decisions);

    // Generate decision service if there's a container
    const container = this.context.model.groups?.[0];
    if (container) {
      elements.push(this.generateDecisionService(container));
    }

    return elements.join("\n");
  }

  /**
   * Generate a decision element with its decision table
   */
  private generateDecision(node: Node): string {
    const decisionLines: string[] = [];

    decisionLines.push(
      `  <decision id="${this.escapeXml(node.id)}" name="${this.escapeXml(node.label)}">`
    );

    // Generate information requirements for this decision
    const incomingConnections = this.context.model.connections.filter(
      (conn: Connection) => conn.target === node.id
    );
    for (const conn of incomingConnections) {
      decisionLines.push(
        `    <informationRequirement id="ir_${this.escapeXml(conn.id)}">`
      );
      const sourceNode = this.context.model.nodes.find((n: Node) => n.id === conn.source);
      if (sourceNode) {
        decisionLines.push(
          `      <requiredDecision href="#${this.escapeXml(sourceNode.id)}"/>`
        );
      }
      decisionLines.push(`    </informationRequirement>`);
    }

    // Generate decision table for this decision
    decisionLines.push(this.generateDecisionTable(node));

    decisionLines.push(`  </decision>`);

    return decisionLines.join("\n");
  }

  /**
   * Generate decision table element
   */
  private generateDecisionTable(node: Node): string {
    const tableLines: string[] = [];

    // Try to get template for this decision node
    let template: DecisionTableConfig | null = null;
    
    // Match by node label/name
    const nodeName = node.label.replace(/\s+/g, "");
    template = getDecisionTableTemplate(nodeName);

    // If no template found, create default based on node name
    if (!template) {
      return this.generateDefaultDecisionTable(node);
    }

    // Generate table from template
    tableLines.push(
      `    <decisionTable id="dt_${this.escapeXml(node.id)}" hitPolicy="${
        template.hitPolicy || "FIRST"
      }">`
    );

    // Generate inputs from template
    for (const input of template.inputs) {
      tableLines.push(
        `      <input id="${this.escapeXml(input.id)}" label="${this.escapeXml(input.name)}">`
      );
      tableLines.push(
        `        <inputExpression id="ie_${this.escapeXml(input.id)}" typeRef="${input.typeRef}">`
      );
      tableLines.push(`          <text><![CDATA[${this.escapeXml(input.name)}]]></text>`);
      tableLines.push(`        </inputExpression>`);
      tableLines.push(`      </input>`);
    }

    // Generate outputs from template
    for (const output of template.outputs) {
      tableLines.push(
        `      <output id="${this.escapeXml(output.id)}" name="${this.escapeXml(output.name)}" typeRef="${output.typeRef}"/>`
      );
    }

    // Generate rules from template
    for (const rule of template.rules) {
      tableLines.push(`      <rule id="${this.escapeXml(rule.id)}">`);
      
      // Input entries
      for (let i = 0; i < rule.inputEntries.length; i++) {
        const input = template.inputs[i];
        tableLines.push(
          `        <inputEntry id="ie_${this.escapeXml(rule.id)}_${i + 1}">`
        );
        tableLines.push(
          `          <text><![CDATA[${this.escapeXml(rule.inputEntries[i])}]]></text>`
        );
        tableLines.push(`        </inputEntry>`);
      }
      
      // Output entries
      for (let i = 0; i < rule.outputEntries.length; i++) {
        const output = template.outputs[i];
        tableLines.push(
          `        <outputEntry id="oe_${this.escapeXml(rule.id)}_${i + 1}">`
        );
        tableLines.push(
          `          <text><![CDATA[${this.escapeXml(rule.outputEntries[i])}]]></text>`
        );
        tableLines.push(`        </outputEntry>`);
      }
      
      tableLines.push(`      </rule>`);
    }

    tableLines.push(`    </decisionTable>`);

    return tableLines.join("\n");
  }

  /**
   * Generate default decision table when no template is found
   */
  private generateDefaultDecisionTable(node: Node): string {
    const tableLines: string[] = [];

    tableLines.push(
      `    <decisionTable id="dt_${this.escapeXml(node.id)}" hitPolicy="FIRST">`
    );

    // Generate inputs
    tableLines.push(`      <input id="input_${this.escapeXml(node.id)}_1">`);
    tableLines.push(
      `        <inputExpression id="ie_${this.escapeXml(node.id)}_1" typeRef="string">`
    );
    tableLines.push(`          <text><![CDATA[input]]></text>`);
    tableLines.push(`        </inputExpression>`);
    tableLines.push(`      </input>`);

    // Generate outputs
    tableLines.push(
      `      <output id="output_${this.escapeXml(node.id)}_1" name="output" typeRef="string"/>`
    );

    // Generate default rule
    tableLines.push(`      <rule id="rule_${this.escapeXml(node.id)}_1">`);
    tableLines.push(`        <inputEntry id="ie_${this.escapeXml(node.id)}_1_1">`);
    tableLines.push(`          <text><![CDATA[-]]></text>`);
    tableLines.push(`        </inputEntry>`);
    tableLines.push(`        <outputEntry id="oe_${this.escapeXml(node.id)}_1_1">`);
    tableLines.push(`          <text><![CDATA[output]]></text>`);
    tableLines.push(`        </outputEntry>`);
    tableLines.push(`      </rule>`);

    tableLines.push(`    </decisionTable>`);

    return tableLines.join("\n");
  }

  /**
   * Generate decision service element
   */
  private generateDecisionService(container: Group): string {
    const serviceLines: string[] = [];

    serviceLines.push(
      `  <decisionService id="${this.escapeXml(container.id)}" name="${this.escapeXml(container.label)}">`
    );

    // Find the output decision (typically first decision in the output section)
    const outputDecision = this.context.model.nodes
      .filter((n: Node) => n.type === "decision")
      .find((n: Node) => n.position.y < container.height * 0.4);

    if (outputDecision) {
      serviceLines.push(
        `    <outputDecision href="#${this.escapeXml(outputDecision.id)}"/>`
      );
    }

    // Add encapsulated decisions (decisions in supporting section)
    const encapsulatedDecisions = this.context.model.nodes
      .filter((n: Node) => n.type === "decision")
      .filter((n: Node) => n.position.y >= container.height * 0.4);

    for (const decision of encapsulatedDecisions) {
      serviceLines.push(
        `    <encapsulatedDecision href="#${this.escapeXml(decision.id)}"/>`
      );
    }

    serviceLines.push(`  </decisionService>`);

    return serviceLines.join("\n");
  }

  /**
   * Generate DMNDI (diagram elements)
   */
  private generateDMNDI(): string {
    const dmndiLines: string[] = [];

    dmndiLines.push(`  <dmndi:DMNDI>`);
    dmndiLines.push(
      `    <dmndi:DMNDiagram id="dmndi_${this.context.model.id}">`
    );

    // Generate shapes for all decisions
    const decisions = this.context.model.nodes.filter((n: Node) => n.type === "decision");
    for (const decision of decisions) {
      dmndiLines.push(this.generateDMNShape(decision));
    }

    // Generate decision service container shape
    const container = this.context.model.groups?.[0];
    if (container) {
      dmndiLines.push(this.generateDecisionServiceShape(container));
    }

    // Generate edges for all connections
    const edges = this.context.model.connections.map((conn: Connection) =>
      this.generateDMNEdge(conn)
    );
    dmndiLines.push(...edges);

    dmndiLines.push(`    </dmndi:DMNDiagram>`);
    dmndiLines.push(`  </dmndi:DMNDI>`);

    return dmndiLines.join("\n");
  }

  /**
   * Generate a DMNShape for a decision node
   */
  private generateDMNShape(node: Node): string {
    const shapeLines: string[] = [];

    shapeLines.push(
      `    <dmndi:DMNShape id="dmnshape_${this.escapeXml(node.id)}" dmnElementRef="${this.escapeXml(node.id)}">`
    );

    shapeLines.push(
      `      <dc:Bounds x="${Math.round(node.position.x)}" y="${Math.round(node.position.y)}" ` +
      `width="${node.width}" height="${node.height}"/>`
    );

    shapeLines.push(`    </dmndi:DMNShape>`);

    return shapeLines.join("\n");
  }

  /**
   * Generate a DMNShape for the decision service container
   */
  private generateDecisionServiceShape(container: Group): string {
    const shapeLines: string[] = [];

    shapeLines.push(
      `    <dmndi:DMNShape id="dmnshape_${this.escapeXml(container.id)}" ` +
      `dmnElementRef="${this.escapeXml(container.id)}" isCollapsed="false">`
    );

    shapeLines.push(
      `      <dc:Bounds x="${Math.round(container.position.x)}" y="${Math.round(container.position.y)}" ` +
      `width="${container.width}" height="${container.height}"/>`
    );

    // Add divider line for the 40/60 split
    const dividerY = Math.round(container.position.y + container.height * 0.4);
    shapeLines.push(
      `      <dmndi:DMNDecisionServiceDividerLine>`
    );
    shapeLines.push(
      `        <di:waypoint x="${Math.round(container.position.x)}" y="${dividerY}"/>`
    );
    shapeLines.push(
      `        <di:waypoint x="${Math.round(container.position.x + container.width)}" y="${dividerY}"/>`
    );
    shapeLines.push(
      `      </dmndi:DMNDecisionServiceDividerLine>`
    );

    shapeLines.push(`    </dmndi:DMNShape>`);

    return shapeLines.join("\n");
  }

  /**
   * Generate a DMNEdge for a connection
   */
  private generateDMNEdge(connection: Connection): string {
    const edgeLines: string[] = [];

    const sourceNode = this.context.model.nodes.find((n) => n.id === connection.source);
    const targetNode = this.context.model.nodes.find((n) => n.id === connection.target);

    if (!sourceNode || !targetNode) return "";

    edgeLines.push(
      `    <dmndi:DMNEdge id="dmnedge_${this.escapeXml(connection.id)}" ` +
      `dmnElementRef="ir_${this.escapeXml(connection.id)}">`
    );

    // Calculate waypoints from source to target center
    const sourceX = Math.round(sourceNode.position.x + sourceNode.width / 2);
    const sourceY = Math.round(sourceNode.position.y + sourceNode.height / 2);
    const targetX = Math.round(targetNode.position.x + targetNode.width / 2);
    const targetY = Math.round(targetNode.position.y + targetNode.height / 2);

    edgeLines.push(`      <di:waypoint x="${sourceX}" y="${sourceY}"/>`);
    edgeLines.push(`      <di:waypoint x="${targetX}" y="${targetY}"/>`);

    edgeLines.push(`    </dmndi:DMNEdge>`);

    return edgeLines.join("\n");
  }

  /**
   * Escape XML special characters
   */
  private escapeXml(text: string): string {
    if (!text) return "";
    return text
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;")
      .replace(/'/g, "&apos;");
  }
}

/**
 * Helper function to generate DMN XML from a model
 */
export function generateDmnXml(model: DecisionServiceModel): string {
  const serializer = new DmnSerializer(model);
  return serializer.serialize();
}

/**
 * Helper function to download DMN XML as a file
 */
export function downloadDmnXml(model: DecisionServiceModel, filename?: string): void {
  const xml = generateDmnXml(model);
  const blob = new Blob([xml], { type: "application/xml" });
  const url = URL.createObjectURL(blob);
  const link = document.createElement("a");
  link.href = url;
  link.download = filename || `${model.name || "decision-service"}.dmn`;
  link.click();
  URL.revokeObjectURL(url);
}
