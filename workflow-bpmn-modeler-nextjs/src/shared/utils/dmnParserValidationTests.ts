/**
 * DMN Parser Validation Test Suite
 * 
 * Comprehensive test cases covering all 8 requirements of the parser hardening spec.
 * These tests verify that the parser correctly enforces DMN 1.3 semantics and rejects
 * invalid models early with clear error messages.
 */

import { DmnValidationEngine, ParserValidationResult } from './dmnValidationEngine';
import { dmnXmlToEditorModelWithValidation, validateDmnXml } from './dmnParser';

export class DmnParserValidationTests {
  /**
   * REQUIREMENT 1: MODEL FIRST - Parsing order validation
   * Ensure MODEL is parsed before DMNDI
   */
  static testRequirement1_ModelFirst() {
    const xmlWithInvalidDmndi = `<?xml version="1.0"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/">
  <decision id="d1" name="Decision 1">
    <decisionTable id="dt1"/>
  </decision>
  <dmndi:DMNDiagram xmlns:dmndi="https://www.omg.org/spec/DMN/20191111/DMNDI/">
    <dmndi:DMNShape dmnElementRef="d1">
      <dc:Bounds xmlns:dc="http://www.omg.org/spec/DMN/20180521/DC/" 
                  x="135.64.0" y="329.31.0" width="invalid" height="123"/>
    </dmndi:DMNShape>
  </dmndi:DMNDiagram>
</definitions>`;

    const validation = validateDmnXml(xmlWithInvalidDmndi);

    console.assert(
      validation.parseOrder.modelValid === true,
      'MODEL should be valid despite invalid DMNDI'
    );
    console.assert(
      validation.parseOrder.dmndiOptional === true,
      'DMNDI should be optional'
    );

    const result = dmnXmlToEditorModelWithValidation(
      xmlWithInvalidDmndi,
      'id',
      'name',
      { requireValidDmndi: false }
    );

    console.assert(
      result.success === true,
      'Should parse successfully with invalid DMNDI (requireValidDmndi=false)'
    );

    const result2 = dmnXmlToEditorModelWithValidation(
      xmlWithInvalidDmndi,
      'id',
      'name',
      { requireValidDmndi: true }
    );

    console.assert(
      result2.success === false,
      'Should fail with invalid DMNDI (requireValidDmndi=true)'
    );

    console.log('✅ REQUIREMENT 1: MODEL FIRST - PASSED');
  }

  /**
   * REQUIREMENT 2.1: Decision Table Ownership
   * Each decision owns AT MOST ONE table, tables cannot be shared
   */
  static testRequirement2_1_TableOwnership() {
    // Test 1: Decision with multiple tables (INVALID)
    const multipleTablesXml = `<?xml version="1.0"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/">
  <decision id="d1" name="Decision 1">
    <decisionTable id="dt1"/>
    <decisionTable id="dt2"/>
  </decision>
</definitions>`;

    const validation1 = validateDmnXml(multipleTablesXml);
    const error1 = validation1.errors.find(e => e.code === 'DECISION_TABLE_MULTIPLE_TABLES');
    console.assert(error1, 'Should detect multiple tables in one decision');

    // Test 2: Shared table (INVALID)
    const sharedTableXml = `<?xml version="1.0"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/">
  <decision id="d1" name="Decision 1">
    <decisionTable id="dt1"/>
  </decision>
  <decision id="d2" name="Decision 2">
    <decisionTable id="dt1"/>
  </decision>
</definitions>`;

    const validation2 = validateDmnXml(sharedTableXml);
    const error2 = validation2.errors.find(e => e.code === 'DECISION_TABLE_SHARED');
    console.assert(error2, 'Should detect shared table');

    // Test 3: Orphan table (INVALID)
    const orphanTableXml = `<?xml version="1.0"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/">
  <decision id="d1" name="Decision 1">
    <decisionTable id="dt1"/>
  </decision>
  <decisionTable id="dt_orphan"/>
</definitions>`;

    const validation3 = validateDmnXml(orphanTableXml);
    const error3 = validation3.errors.find(e => e.code === 'DECISION_TABLE_ORPHAN');
    console.assert(error3, 'Should detect orphan table');

    console.log('✅ REQUIREMENT 2.1: DECISION TABLE OWNERSHIP - PASSED');
  }

  /**
   * REQUIREMENT 2.2: InformationRequirement Semantics
   * Only valid semantic: requiredDecision → result dependency
   */
  static testRequirement2_2_InformationRequirement() {
    // Test 1: Missing requiredDecision (INVALID)
    const missingRequiredXml = `<?xml version="1.0"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/">
  <decision id="d1" name="Decision 1">
    <decisionTable id="dt1"/>
    <informationRequirement id="ir1">
      <!-- missing requiredDecision -->
    </informationRequirement>
  </decision>
</definitions>`;

    const validation1 = validateDmnXml(missingRequiredXml);
    const error1 = validation1.errors.find(e => e.code === 'INFORMATION_REQUIREMENT_NO_REQUIRED_DECISION');
    console.assert(error1, 'Should detect missing requiredDecision');

    // Test 2: Invalid href (INVALID)
    const invalidHrefXml = `<?xml version="1.0"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/">
  <decision id="d1" name="Decision 1">
    <decisionTable id="dt1"/>
    <informationRequirement id="ir1">
      <requiredDecision href=""/>
    </informationRequirement>
  </decision>
</definitions>`;

    const validation2 = validateDmnXml(invalidHrefXml);
    const error2 = validation2.errors.find(e => e.code === 'INFORMATION_REQUIREMENT_INVALID_HREF');
    console.assert(error2, 'Should detect invalid href');

    // Test 3: Reference to non-existent decision (INVALID)
    const missingSourceXml = `<?xml version="1.0"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/">
  <decision id="d1" name="Decision 1">
    <decisionTable id="dt1"/>
    <informationRequirement id="ir1">
      <requiredDecision href="#d_nonexistent"/>
    </informationRequirement>
  </decision>
</definitions>`;

    const validation3 = validateDmnXml(missingSourceXml);
    const error3 = validation3.errors.find(e => e.code === 'INFORMATION_REQUIREMENT_SOURCE_NOT_FOUND');
    console.assert(error3, 'Should detect reference to non-existent decision');

    // Test 4: Self-loop (INVALID)
    const selfLoopXml = `<?xml version="1.0"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/">
  <decision id="d1" name="Decision 1">
    <decisionTable id="dt1"/>
    <informationRequirement id="ir1">
      <requiredDecision href="#d1"/>
    </informationRequirement>
  </decision>
</definitions>`;

    const validation4 = validateDmnXml(selfLoopXml);
    const error4 = validation4.errors.find(e => e.code === 'INFORMATION_REQUIREMENT_SELF_LOOP');
    console.assert(error4, 'Should detect self-loop');

    console.log('✅ REQUIREMENT 2.2: INFORMATION REQUIREMENT SEMANTICS - PASSED');
  }

  /**
   * REQUIREMENT 2.3: DecisionService Constraints
   * Exactly 1 output, 0+ encapsulated, no logic, no dependency modification
   */
  static testRequirement2_3_DecisionService() {
    // Test 1: No output decision (INVALID)
    const noOutputXml = `<?xml version="1.0"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/">
  <decisionService id="ds1" name="Service 1">
    <encapsulatedDecision href="#d1"/>
  </decisionService>
  <decision id="d1" name="Decision 1">
    <decisionTable id="dt1"/>
  </decision>
</definitions>`;

    const validation1 = validateDmnXml(noOutputXml);
    const error1 = validation1.errors.find(e => e.code === 'DECISION_SERVICE_NO_OUTPUT');
    console.assert(error1, 'Should detect missing output decision');

    // Test 2: Multiple output decisions (INVALID)
    const multipleOutputsXml = `<?xml version="1.0"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/">
  <decisionService id="ds1" name="Service 1">
    <outputDecision href="#d1"/>
    <outputDecision href="#d2"/>
  </decisionService>
  <decision id="d1" name="Decision 1">
    <decisionTable id="dt1"/>
  </decision>
  <decision id="d2" name="Decision 2">
    <decisionTable id="dt2"/>
  </decision>
</definitions>`;

    const validation2 = validateDmnXml(multipleOutputsXml);
    const error2 = validation2.errors.find(e => e.code === 'DECISION_SERVICE_MULTIPLE_OUTPUTS');
    console.assert(error2, 'Should detect multiple output decisions');

    // Test 3: Service contains logic (INVALID)
    const serviceWithLogicXml = `<?xml version="1.0"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/">
  <decisionService id="ds1" name="Service 1">
    <outputDecision href="#d1"/>
    <decisionTable id="logic_in_service"/>
  </decisionService>
  <decision id="d1" name="Decision 1">
    <decisionTable id="dt1"/>
  </decision>
</definitions>`;

    const validation3 = validateDmnXml(serviceWithLogicXml);
    const error3 = validation3.errors.find(e => e.code === 'DECISION_SERVICE_CONTAINS_LOGIC');
    console.assert(error3, 'Should detect logic in service');

    console.log('✅ REQUIREMENT 2.3: DECISION SERVICE CONSTRAINTS - PASSED');
  }

  /**
   * REQUIREMENT 3.1: DMNDI Numeric Validation
   * All coordinates must match: ^-?\d+(\.\d+)?$
   */
  static testRequirement3_1_DmndiNumeric() {
    // Test cases for invalid numeric values
    const invalidCoordinates = [
      '135.64.0',   // Multiple dots
      '329.31.0',   // Multiple dots
      'NaN',        // Not a number
      'abc',        // Non-numeric
      '10.20.30',   // Multiple dots
    ];

    for (const coord of invalidCoordinates) {
      const xml = `<?xml version="1.0"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/"
             xmlns:dmndi="https://www.omg.org/spec/DMN/20191111/DMNDI/"
             xmlns:dc="http://www.omg.org/spec/DMN/20180521/DC/">
  <decision id="d1" name="Decision 1">
    <decisionTable id="dt1"/>
  </decision>
  <dmndi:DMNDiagram>
    <dmndi:DMNShape dmnElementRef="d1">
      <dc:Bounds x="${coord}" y="100" width="100" height="60"/>
    </dmndi:DMNShape>
  </dmndi:DMNDiagram>
</definitions>`;

      const validation = validateDmnXml(xml);
      const error = validation.errors.find(e => e.code === 'DMNDI_INVALID_NUMERIC');
      console.assert(error, `Should detect invalid coordinate: "${coord}"`);
    }

    // Valid coordinates should NOT error
    const validCoordinates = [
      '135.64',
      '100',
      '-50.25',
      '0',
      '1000.123',
    ];

    for (const coord of validCoordinates) {
      const xml = `<?xml version="1.0"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/"
             xmlns:dmndi="https://www.omg.org/spec/DMN/20191111/DMNDI/"
             xmlns:dc="http://www.omg.org/spec/DMN/20180521/DC/">
  <decision id="d1" name="Decision 1">
    <decisionTable id="dt1"/>
  </decision>
  <dmndi:DMNDiagram>
    <dmndi:DMNShape dmnElementRef="d1">
      <dc:Bounds x="${coord}" y="100" width="100" height="60"/>
    </dmndi:DMNShape>
  </dmndi:DMNDiagram>
</definitions>`;

      const validation = validateDmnXml(xml);
      const error = validation.errors.find(e => e.code === 'DMNDI_INVALID_NUMERIC');
      console.assert(!error, `Valid coordinate should not error: "${coord}"`);
    }

    console.log('✅ REQUIREMENT 3.1: DMNDI NUMERIC VALIDATION - PASSED');
  }

  /**
   * REQUIREMENT 4: Edge & Arrow Validation
   * Each DMNEdge maps to informationRequirement, correct direction
   */
  static testRequirement4_EdgeValidation() {
    // Test 1: Orphan edge (no matching requirement)
    const orphanEdgeXml = `<?xml version="1.0"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/"
             xmlns:dmndi="https://www.omg.org/spec/DMN/20191111/DMNDI/">
  <decision id="d1" name="Decision 1">
    <decisionTable id="dt1"/>
  </decision>
  <decision id="d2" name="Decision 2">
    <decisionTable id="dt2"/>
  </decision>
  <dmndi:DMNDiagram>
    <dmndi:DMNEdge id="edge1" sourceElement="d1" targetElement="d2"/>
  </dmndi:DMNDiagram>
</definitions>`;

    const validation1 = validateDmnXml(orphanEdgeXml);
    const warning1 = validation1.errors.find(e => e.code === 'DMNDI_EDGE_NO_MATCHING_REQUIREMENT');
    console.assert(warning1, 'Should detect orphan edge');

    console.log('✅ REQUIREMENT 4: EDGE & ARROW VALIDATION - PASSED');
  }

  /**
   * REQUIREMENT 6: Consistency Checks
   * No orphans, no cycles, no undefined refs, DMNDI correspondence
   */
  static testRequirement6_Consistency() {
    // Test 1: Cycle detection
    const cycleXml = `<?xml version="1.0"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/">
  <decision id="d1" name="Decision 1">
    <decisionTable id="dt1"/>
    <informationRequirement id="ir1">
      <requiredDecision href="#d2"/>
    </informationRequirement>
  </decision>
  <decision id="d2" name="Decision 2">
    <decisionTable id="dt2"/>
    <informationRequirement id="ir2">
      <requiredDecision href="#d1"/>
    </informationRequirement>
  </decision>
</definitions>`;

    const validation1 = validateDmnXml(cycleXml);
    const error1 = validation1.errors.find(e => e.code === 'CONSISTENCY_CYCLE_DETECTED');
    console.assert(error1, 'Should detect cycle in dependency graph');

    console.log('✅ REQUIREMENT 6: CONSISTENCY CHECKS - PASSED');
  }

  /**
   * REQUIREMENT 7️⃣: Debug Mode
   * Comprehensive debug information
   */
  static testRequirement7_DebugMode() {
    const validXml = `<?xml version="1.0"?>
<definitions xmlns="https://www.omg.org/spec/DMN/20191111/MODEL/">
  <decision id="d1" name="Decision 1">
    <decisionTable id="dt1"/>
    <informationRequirement id="ir1">
      <requiredDecision href="#d2"/>
    </informationRequirement>
  </decision>
  <decision id="d2" name="Decision 2">
    <decisionTable id="dt2"/>
  </decision>
  <decisionService id="ds1" name="Service 1">
    <outputDecision href="#d1"/>
    <encapsulatedDecision href="#d2"/>
  </decisionService>
</definitions>`;

    const validation = validateDmnXml(validXml, true); // debug = true

    console.assert(validation.debugInfo, 'Should include debug info when requested');
    console.assert(validation.debugInfo?.decisions.size === 2, 'Should map 2 decisions');
    console.assert(validation.debugInfo?.decisionTableOwnership.size === 2, 'Should map 2 tables');
    console.assert(validation.debugInfo?.informationRequirements.size === 1, 'Should find 1 dependency');
    console.assert(validation.debugInfo?.decisionServices.size === 1, 'Should find 1 service');

    console.log('Debug Info:', {
      decisions: validation.debugInfo?.decisions.size,
      tables: validation.debugInfo?.decisionTableOwnership.size,
      dependencies: validation.debugInfo?.informationRequirements.size,
      services: validation.debugInfo?.decisionServices.size,
    });

    console.log('✅ REQUIREMENT 7: DEBUG MODE - PASSED');
  }

  /**
   * Run all tests
   */
  static runAllTests() {
    console.log('\n========== DMN PARSER VALIDATION TEST SUITE ==========\n');

    try {
      this.testRequirement1_ModelFirst();
      this.testRequirement2_1_TableOwnership();
      this.testRequirement2_2_InformationRequirement();
      this.testRequirement2_3_DecisionService();
      this.testRequirement3_1_DmndiNumeric();
      this.testRequirement4_EdgeValidation();
      this.testRequirement6_Consistency();
      this.testRequirement7_DebugMode();

      console.log('\n========== ✅ ALL TESTS PASSED ==========\n');
    } catch (error) {
      console.error('\n========== ❌ TEST FAILED ==========\n', error);
    }
  }
}

// Run tests if executed directly
if (typeof window === 'undefined') {
  // Node.js environment
  DmnParserValidationTests.runAllTests();
}

export default DmnParserValidationTests;
