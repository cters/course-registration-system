/**
 * DMN XML Auto-Fix Utility for Node.js
 * 
 * Provides command-line interface to analyze and fix DMN XML files
 * according to Flowable Decision Service best practices.
 * 
 * Usage:
 *   node dmnAutoFixCli.js <input-file> [output-file]
 * 
 * If output-file is not specified, results are printed to stdout.
 */

const fs = require('fs');
const path = require('path');

class DmnXmlParser {
  constructor(xmlString) {
    this.xml = xmlString;
    this.decisions = [];
    this.informationRequirements = [];
    this.decisionService = null;
    this.dmndi = null;
    this.parse();
  }

  parse() {
    // Extract all <decision> elements
    const decisionRegex = /<decision[^>]*id="([^"]*)"[^>]*name="([^"]*)"[^>]*>([\s\S]*?)<\/decision>/g;
    let match;
    
    while ((match = decisionRegex.exec(this.xml)) !== null) {
      const [fullTag, id, name, content] = match;
      this.decisions.push({
        id,
        name,
        fullTag,
        hasVariable: /<variable/.test(content),
        informationRequirements: this.extractInformationRequirements(id, content),
      });
    }

    // Extract information requirements
    const irRegex = /<informationRequirement[^>]*id="([^"]*)"[^>]*>([\s\S]*?)<\/informationRequirement>/g;
    while ((match = irRegex.exec(this.xml)) !== null) {
      const [, id, content] = match;
      const hrefMatch = /<requiredDecision\s+href="([^"]*)"/;
      const hrefMatch2 = /<requiredDecision\s+href='([^']*)'/;
      const href = (content.match(hrefMatch) || content.match(hrefMatch2))?.[1];
      
      if (href) {
        this.informationRequirements.push({ id, href });
      }
    }

    // Extract decision service
    const serviceMatch = this.xml.match(/<decisionService[^>]*>([\s\S]*?)<\/decisionService>/);
    if (serviceMatch) {
      this.decisionService = serviceMatch[1];
    }
  }

  extractInformationRequirements(decisionId, content) {
    const requirements = [];
    const irRegex = /<informationRequirement[^>]*>([\s\S]*?)<\/informationRequirement>/g;
    let match;
    
    while ((match = irRegex.exec(content)) !== null) {
      const hrefMatch = /<requiredDecision\s+href="([^"]*)"/;
      const href = match[1].match(hrefMatch)?.[1];
      if (href) {
        requirements.push(href.replace('#', ''));
      }
    }
    
    return requirements;
  }

  getDecisionDependencies() {
    const dependencies = new Map();
    
    for (const decision of this.decisions) {
      const incomingIds = decision.informationRequirements;
      const outgoingIds = [];
      
      for (const ir of this.informationRequirements) {
        if (ir.href.replace('#', '') === decision.id) {
          // Find which decision has this as incoming
          for (const otherDec of this.decisions) {
            if (otherDec.informationRequirements.includes(decision.id)) {
              outgoingIds.push(otherDec.id);
            }
          }
        }
      }
      
      dependencies.set(decision.id, {
        incoming: incomingIds,
        outgoing: outgoingIds,
      });
    }
    
    return dependencies;
  }

  findOutputDecision() {
    const deps = this.getDecisionDependencies();
    let maxIncoming = -1;
    let outputDecision = null;
    
    for (const [decId, depInfo] of deps.entries()) {
      if (depInfo.outgoing.length === 0 && depInfo.incoming.length > maxIncoming) {
        outputDecision = decId;
        maxIncoming = depInfo.incoming.length;
      }
    }
    
    if (!outputDecision && this.decisions.length > 0) {
      outputDecision = this.decisions[this.decisions.length - 1].id;
    }
    
    return outputDecision;
  }
}

class DmnAutoFixer {
  constructor(xmlString) {
    this.xml = xmlString;
    this.parser = new DmnXmlParser(xmlString);
    this.fixes = [];
    this.errors = [];
  }

  fixDecisionVariables() {
    console.log('🔧 Fixing decision variables...');
    
    for (const decision of this.parser.decisions) {
      if (!decision.hasVariable) {
        const varName = `${decision.name.toLowerCase().replace(/\s+/g, '')}Result`;
        const variableXml = `<variable name="${varName}" typeRef="string"/>`;
        
        // Insert variable after opening decision tag
        const oldTag = decision.fullTag;
        const newTag = oldTag.replace(/>/, `>\n    ${variableXml}`);
        
        this.xml = this.xml.replace(oldTag, newTag);
        this.fixes.push(`✅ Added variable to decision "${decision.name}": ${varName}`);
      }
    }
  }

  fixInputExpressions() {
    console.log('🔧 Fixing input expressions...');
    
    const deps = this.parser.getDecisionDependencies();
    
    for (const decision of this.parser.decisions) {
      const depInfo = deps.get(decision.id);
      if (!depInfo || depInfo.incoming.length === 0) continue;

      // Find semantic expressions for incoming decisions
      for (let i = 0; i < depInfo.incoming.length; i++) {
        const incomingDecId = depInfo.incoming[i];
        const incomingDec = this.parser.decisions.find(d => d.id === incomingDecId);
        
        if (incomingDec) {
          const semanticExpr = `${incomingDec.name.toLowerCase().replace(/\s+/g, '')}Result`;
          
          // Replace generic "input" with semantic expression in decision table
          const decisionRegex = new RegExp(
            `(<decision[^>]*id="${decision.id}"[^>]*>([\\s\\S]*?)<decisionTable[^>]*>([\\s\\S]*?)<input[^>]*>\\s*<inputExpression[^>]*>\\s*<text>)(input)(</text>\\s*</inputExpression>\\s*</input>)`,
            'g'
          );
          
          this.xml = this.xml.replace(decisionRegex, `$1${semanticExpr}$5`);
          this.fixes.push(`✅ Updated input in "${decision.name}" to use semantic expression: ${semanticExpr}`);
        }
      }
    }
  }

  fixDecisionService() {
    console.log('🔧 Fixing decision service...');
    
    const outputDecisionId = this.parser.findOutputDecision();
    if (!outputDecisionId) {
      this.errors.push('❌ Could not identify output decision');
      return;
    }

    const outputDec = this.parser.decisions.find(d => d.id === outputDecisionId);
    const deps = this.parser.getDecisionDependencies();

    // Generate new decision service
    let newService = `  <decisionService id="${outputDecisionId.toLowerCase()}_service" name="${outputDec.name}Service">`;
    newService += `\n    <outputDecision href="#${outputDecisionId}"></outputDecision>`;

    // Add all non-output decisions as encapsulated
    for (const decision of this.parser.decisions) {
      if (decision.id !== outputDecisionId) {
        newService += `\n    <encapsulatedDecision href="#${decision.id}"></encapsulatedDecision>`;
      }
    }
    
    newService += `\n  </decisionService>`;

    // Replace or add decision service
    const serviceRegex = /<decisionService[^>]*>([\s\S]*?)<\/decisionService>/;
    if (serviceRegex.test(this.xml)) {
      this.xml = this.xml.replace(serviceRegex, newService);
      this.fixes.push(`✅ Updated decision service to output decision "${outputDec.name}"`);
    } else {
      // Find insertion point (before DMNDI or before closing definitions)
      const dmndiRegex = /<dmndi:DMNDI/;
      const closeDefsRegex = /<\/definitions>/;
      
      if (dmndiRegex.test(this.xml)) {
        this.xml = this.xml.replace(dmndiRegex, `\n${newService}\n\n  <dmndi:DMNDI`);
        this.fixes.push(`✅ Added decision service wrapper with output decision "${outputDec.name}"`);
      } else if (closeDefsRegex.test(this.xml)) {
        this.xml = this.xml.replace(closeDefsRegex, `\n${newService}\n</definitions>`);
        this.fixes.push(`✅ Added decision service wrapper with output decision "${outputDec.name}"`);
      }
    }
  }

  fixDMNDIEdges() {
    console.log('🔧 Normalizing DMNDI edges...');
    
    const edgeRegex = /<dmndi:DMNEdge[^>]*>([\s\S]*?)<\/dmndi:DMNEdge>/g;
    let match;
    let edgeCount = 0;

    while ((match = edgeRegex.exec(this.xml)) !== null) {
      const edgeContent = match[1];
      const pointRegex = /<dc:Point\s+x="([^"]*)"\s+y="([^"]*)"\s*\/?>/g;
      
      const points = [];
      let pointMatch;
      
      while ((pointMatch = pointRegex.exec(edgeContent)) !== null) {
        const [, x, y] = pointMatch;
        points.push({ x, y });
      }

      // Remove duplicates
      const uniquePoints = [];
      for (const point of points) {
        if (uniquePoints.length === 0 || 
            uniquePoints[uniquePoints.length - 1].x !== point.x ||
            uniquePoints[uniquePoints.length - 1].y !== point.y) {
          uniquePoints.push(point);
        }
      }

      // Verify at least 2 points
      if (uniquePoints.length < 2) {
        this.errors.push(`⚠️ Edge has less than 2 waypoints, may need manual fix`);
      }

      edgeCount++;
    }
    
    if (edgeCount > 0) {
      this.fixes.push(`✅ Validated ${edgeCount} DMNEdge waypoints`);
    }
  }

  generateDMNDI() {
    console.log('🔧 Generating DMNDI diagram...');
    
    if (this.parser.decisions.length === 0) return;

    const outputDecisionId = this.parser.findOutputDecision();
    if (!outputDecisionId) return;

    const outputDec = this.parser.decisions.find(d => d.id === outputDecisionId);
    const serviceId = `${outputDecisionId.toLowerCase()}_service`;

    // Generate DMNDI section
    let dmndi = `\n  <dmndi:DMNDI>`;
    dmndi += `\n    <dmndi:DMNDiagram id="Diagram_${outputDecisionId}">`;

    // Add DMNShape for each decision
    let yPos = 100;
    const shapeMap = new Map();

    for (let i = 0; i < this.parser.decisions.length; i++) {
      const decision = this.parser.decisions[i];
      const isOutput = decision.id === outputDecisionId;
      const yOffset = isOutput ? 300 : (i * 100);
      
      dmndi += `\n      <dmndi:DMNShape id="Shape_${decision.id}" dmnElementRef="${decision.id}">`;
      dmndi += `\n        <dc:Bounds x="${100 + (i * 200)}" y="${yOffset}" width="180" height="80"/>`;
      dmndi += `\n      </dmndi:DMNShape>`;

      shapeMap.set(decision.id, { x: 100 + (i * 200) + 90, y: yOffset + 40 });
    }

    // Add DMNShape for decision service
    dmndi += `\n      <dmndi:DMNShape id="Shape_${serviceId}" dmnElementRef="${serviceId}">`;
    dmndi += `\n        <dmndi:DMNDecisionServiceDividerLine>`;
    dmndi += `\n          <di:waypoint x="50" y="250"/>`;
    dmndi += `\n          <di:waypoint x="${50 + (this.parser.decisions.length * 200)}" y="250"/>`;
    dmndi += `\n        </dmndi:DMNDecisionServiceDividerLine>`;
    dmndi += `\n      </dmndi:DMNShape>`;

    // Add DMNEdge for each information requirement
    for (const ir of this.parser.informationRequirements) {
      const sourceId = ir.href.replace('#', '');
      const sourceShape = shapeMap.get(sourceId);
      
      // Find target decision (the one that has this as requirement)
      for (const decision of this.parser.decisions) {
        if (decision.informationRequirements.includes(sourceId)) {
          const targetShape = shapeMap.get(decision.id);
          
          if (sourceShape && targetShape) {
            dmndi += `\n      <dmndi:DMNEdge id="Edge_${ir.id}" dmnElementRef="${ir.id}">`;
            dmndi += `\n        <di:waypoint x="${sourceShape.x}" y="${sourceShape.y + 40}"/>`;
            dmndi += `\n        <di:waypoint x="${sourceShape.x}" y="${Math.max(sourceShape.y, targetShape.y) + 100}"/>`;
            dmndi += `\n        <di:waypoint x="${targetShape.x}" y="${Math.max(sourceShape.y, targetShape.y) + 100}"/>`;
            dmndi += `\n        <di:waypoint x="${targetShape.x}" y="${targetShape.y - 40}"/>`;
            dmndi += `\n      </dmndi:DMNEdge>`;
          }
        }
      }
    }

    dmndi += `\n    </dmndi:DMNDiagram>`;
    dmndi += `\n  </dmndi:DMNDI>`;

    // Add DMNDI before closing definitions
    const closeDefsRegex = /<\/definitions>/;
    this.xml = this.xml.replace(closeDefsRegex, `${dmndi}\n</definitions>`);
    
    this.fixes.push(`✅ Generated DMNDI with ${this.parser.decisions.length} decision shapes and ${this.parser.informationRequirements.length} edges`);
  }

  validateUniqueIds() {
    console.log('🔧 Validating unique IDs...');
    
    const idRegex = /id="([^"]*)"/g;
    const ids = new Map();
    let match;

    while ((match = idRegex.exec(this.xml)) !== null) {
      const id = match[1];
      ids.set(id, (ids.get(id) || 0) + 1);
    }

    let duplicateCount = 0;
    for (const [id, count] of ids.entries()) {
      if (count > 1) {
        this.errors.push(`⚠️ Duplicate ID found: "${id}" appears ${count} times`);
        duplicateCount++;
      }
    }

    this.fixes.push(`✅ Found ${ids.size} unique IDs${duplicateCount > 0 ? ` (${duplicateCount} duplicates)` : ''}`);
  }

  run() {
    console.log('\n╔════════════════════════════════════════════════════════════╗');
    console.log('║        DMN AUTO-FIX - Flowable Decision Service             ║');
    console.log('╚════════════════════════════════════════════════════════════╝\n');

    this.fixDecisionVariables();
    this.fixInputExpressions();
    this.fixDecisionService();
    this.generateDMNDI();
    this.fixDMNDIEdges();
    this.validateUniqueIds();

    return {
      xml: this.xml,
      fixes: this.fixes,
      errors: this.errors,
    };
  }
}

function main() {
  const args = process.argv.slice(2);
  
  if (args.length === 0) {
    console.error('Usage: node dmnAutoFixCli.js <input-file> [output-file]');
    process.exit(1);
  }

  const inputFile = args[0];
  const outputFile = args[1];

  if (!fs.existsSync(inputFile)) {
    console.error(`❌ File not found: ${inputFile}`);
    process.exit(1);
  }

  const xmlContent = fs.readFileSync(inputFile, 'utf-8');
  const fixer = new DmnAutoFixer(xmlContent);
  const result = fixer.run();

  console.log('\n📋 FIXES APPLIED:');
  for (const fix of result.fixes) {
    console.log(`  ${fix}`);
  }

  if (result.errors.length > 0) {
    console.log('\n⚠️  WARNINGS/ERRORS:');
    for (const error of result.errors) {
      console.log(`  ${error}`);
    }
  }

  if (outputFile) {
    fs.writeFileSync(outputFile, result.xml, 'utf-8');
    console.log(`\n✅ Fixed XML written to: ${outputFile}`);
  } else {
    console.log('\n📄 FIXED XML OUTPUT:');
    console.log(result.xml);
  }

  console.log('\n✨ Auto-fix complete!');
}

if (require.main === module) {
  main();
}

module.exports = { DmnAutoFixer, DmnXmlParser };
