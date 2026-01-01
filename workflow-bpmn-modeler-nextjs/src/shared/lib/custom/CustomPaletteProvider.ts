/*
  Custom palette provider to expose a comprehensive set of BPMN elements
  organized by categories. This complements the default palette.
*/

export default function CustomPaletteModule() {
  // no-op placeholder module, real wiring is done via module export below
}

// Element type mappings for Flowable-specific elements
const ELEMENT_TYPE_MAPPINGS: Record<string, { type: string; options?: Record<string, any> }> = {
  // Start Events
  'StartEvent': { type: 'bpmn:StartEvent' },
  'StartTimerEvent': { type: 'bpmn:StartEvent', options: { eventDefinitionType: 'bpmn:TimerEventDefinition' } },
  'StartSignalEvent': { type: 'bpmn:StartEvent', options: { eventDefinitionType: 'bpmn:SignalEventDefinition' } },
  'StartMessageEvent': { type: 'bpmn:StartEvent', options: { eventDefinitionType: 'bpmn:MessageEventDefinition' } },
  'StartErrorEvent': { type: 'bpmn:StartEvent', options: { eventDefinitionType: 'bpmn:ErrorEventDefinition' } },
  'StartEventRegistryEvent': { type: 'bpmn:StartEvent', options: { eventDefinitionType: 'flowable:EventRegistryEventDefinition' } },
  'StartVariableListenerEvent': { type: 'bpmn:StartEvent', options: { eventDefinitionType: 'flowable:VariableListenerEventDefinition' } },

  // Activities
  'UserTask': { type: 'bpmn:UserTask' },
  'CaseTask': { type: 'bpmn:UserTask', options: { 'flowable:type': 'case' } },
  'ServiceTask': { type: 'bpmn:ServiceTask' },
  'ScriptTask': { type: 'bpmn:ScriptTask' },
  'BusinessRuleTask': { type: 'bpmn:BusinessRuleTask' },
  'ReceiveTask': { type: 'bpmn:ReceiveTask' },
  'ManualTask': { type: 'bpmn:ManualTask' },
  'EmailTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'mail' } },
  'CamelTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'camel' } },
  'ShellTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'shell' } },
  'HttpTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'http' } },
  'MuleTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'mule' } },
  'DmnTask': { type: 'bpmn:BusinessRuleTask', options: { 'flowable:type': 'dmn' } },
  'SendEventTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'sendEvent' } },
  'ReceiveEventTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'receiveEvent' } },
  'SendAndReceiveEventTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'sendAndReceiveEvent' } },
  'ExternalWorkerTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'externalWorker' } },
  'RpaFrameworkTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'rpaFramework' } },
  'AgentTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'agent' } },
  'TriggerIntentEvaluationTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'triggerIntentEvaluation' } },
  'VariableActivity': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'variable' } },
  'GenerateDocumentTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'generateDocument' } },
  'CreateDocumentTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'createDocument' } },
  'ABBYYServiceTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'abbyy' } },
  'PowerAutomateServiceTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'powerAutomate' } },
  'MergeDocumentTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'mergeDocument' } },
  'ConvertDocumentToPDFTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'convertDocumentToPDF' } },
  'ServiceRegistryTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'serviceRegistry' } },
  'AuditTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'audit' } },
  'DataObjectCreateTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'dataObjectCreate' } },
  'DataObjectLookupTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'dataObjectLookup' } },
  'DataObjectUpdateTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'dataObjectUpdate' } },
  'DataObjectDeleteTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'dataObjectDelete' } },
  'DataObjectSearchTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'dataObjectSearch' } },
  'HousekeepingTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'housekeeping' } },
  'GenerateSequenceTask': { type: 'bpmn:ServiceTask', options: { 'flowable:type': 'generateSequence' } },

  // Structural
  'ExpandedSubProcess': { type: 'bpmn:SubProcess', options: { isExpanded: true } },
  'CallActivity': { type: 'bpmn:CallActivity' },
  'AdhocSubProcess': { type: 'bpmn:SubProcess', options: { 'flowable:type': 'adhoc' } },
  'CollapsedSubprocess': { type: 'bpmn:SubProcess', options: { isExpanded: false } },
  'EventSubprocess': { type: 'bpmn:SubProcess', options: { 'flowable:type': 'eventSubprocess' } },

  // Gateways
  'Exclusive_Databased_Gateway': { type: 'bpmn:ExclusiveGateway', options: { 'flowable:type': 'databased' } },
  'ParallelGateway': { type: 'bpmn:ParallelGateway' },
  'InclusiveGateway': { type: 'bpmn:InclusiveGateway' },
  'EventbasedGateway': { type: 'bpmn:EventBasedGateway' },

  // End Events
  'EndNoneEvent': { type: 'bpmn:EndEvent' },
  'EndErrorEvent': { type: 'bpmn:EndEvent', options: { eventDefinitionType: 'bpmn:ErrorEventDefinition' } },
  'EndCancelEvent': { type: 'bpmn:EndEvent', options: { eventDefinitionType: 'bpmn:CancelEventDefinition' } },
  'EndTerminateEvent': { type: 'bpmn:EndEvent', options: { eventDefinitionType: 'bpmn:TerminateEventDefinition' } },

  // Boundary Events
  'IntermediateTimerEventBoundary': { type: 'bpmn:BoundaryEvent', options: { eventDefinitionType: 'bpmn:TimerEventDefinition' } },
  'IntermediateErrorEventBoundary': { type: 'bpmn:BoundaryEvent', options: { eventDefinitionType: 'bpmn:ErrorEventDefinition' } },
  'IntermediateSignalEventBoundary': { type: 'bpmn:BoundaryEvent', options: { eventDefinitionType: 'bpmn:SignalEventDefinition' } },
  'IntermediateMessageEventBoundary': { type: 'bpmn:BoundaryEvent', options: { eventDefinitionType: 'bpmn:MessageEventDefinition' } },
  'IntermediateCancelEventBoundary': { type: 'bpmn:BoundaryEvent', options: { eventDefinitionType: 'bpmn:CancelEventDefinition' } },
  'IntermediateCompensationEventBoundary': { type: 'bpmn:BoundaryEvent', options: { eventDefinitionType: 'bpmn:CompensateEventDefinition' } },
  'IntermediateEventRegistryEventBoundary': { type: 'bpmn:BoundaryEvent', options: { eventDefinitionType: 'flowable:EventRegistryEventDefinition' } },
  'IntermediateVariableListenerEventBoundary': { type: 'bpmn:BoundaryEvent', options: { eventDefinitionType: 'flowable:VariableListenerEventDefinition' } },

  // Intermediate Catching
  'IntermediateTimerEvent': { type: 'bpmn:IntermediateCatchEvent', options: { eventDefinitionType: 'bpmn:TimerEventDefinition' } },
  'IntermediateSignalEventCatching': { type: 'bpmn:IntermediateCatchEvent', options: { eventDefinitionType: 'bpmn:SignalEventDefinition' } },
  'IntermediateMessageEventCatching': { type: 'bpmn:IntermediateCatchEvent', options: { eventDefinitionType: 'bpmn:MessageEventDefinition' } },
  'IntermediateEventRegistryEventCatching': { type: 'bpmn:IntermediateCatchEvent', options: { eventDefinitionType: 'flowable:EventRegistryEventDefinition' } },
  'IntermediateVariableListenerEventCatching': { type: 'bpmn:IntermediateCatchEvent', options: { eventDefinitionType: 'flowable:VariableListenerEventDefinition' } },

  // Intermediate Throwing
  'IntermediateThrowingEvent': { type: 'bpmn:IntermediateThrowEvent' },
  'IntermediateSignalEventThrowing': { type: 'bpmn:IntermediateThrowEvent', options: { eventDefinitionType: 'bpmn:SignalEventDefinition' } },
  'IntermediateCompensationThrowing': { type: 'bpmn:IntermediateThrowEvent', options: { eventDefinitionType: 'bpmn:CompensateEventDefinition' } },

  // Swimlanes
  'Pool': { type: 'bpmn:Participant' },
  'Lane': { type: 'bpmn:Lane' },

  // Artifacts
  'TextAnnotation': { type: 'bpmn:TextAnnotation' },
  'DataObject': { type: 'bpmn:DataObject' },
  'DataStore': { type: 'bpmn:DataStore' }
};

// Category definitions
const CATEGORIES = [
  {
    category: 'quick-draw',
    elements: [
      'StartEvent',
      'UserTask',
      'ExpandedSubProcess',
      'CallActivity',
      'CaseTask',
      'Exclusive_Databased_Gateway',
      'IntermediateTimerEventBoundary',
      'Pool',
      'Lane',
      'EndNoneEvent',
      'ServiceTask',
    ],
  },
  {
    category: 'start-events',
    elements: [
      'StartEvent',
      'StartTimerEvent',
      'StartSignalEvent',
      'StartMessageEvent',
      'StartErrorEvent',
      'StartEventRegistryEvent',
      'StartVariableListenerEvent',
    ],
  },
  {
    category: 'activities',
    elements: [
      'UserTask',
      'CaseTask',
      'ServiceTask',
      'ScriptTask',
      'BusinessRuleTask',
      'ReceiveTask',
      'ManualTask',
      'EmailTask',
      'CamelTask',
      'ShellTask',
      'HttpTask',
      'MuleTask',
      'DmnTask',
      'SendEventTask',
      'ReceiveEventTask',
      'SendAndReceiveEventTask',
      'ExternalWorkerTask',
      'RpaFrameworkTask',
      'AgentTask',
      'TriggerIntentEvaluationTask',
      'VariableActivity',
      'GenerateDocumentTask',
      'CreateDocumentTask',
      'ABBYYServiceTask',
      'PowerAutomateServiceTask',
      'MergeDocumentTask',
      'ConvertDocumentToPDFTask',
      'ServiceRegistryTask',
      'AuditTask',
      'DataObjectCreateTask',
      'DataObjectLookupTask',
      'DataObjectUpdateTask',
      'DataObjectDeleteTask',
      'DataObjectSearchTask',
      'HousekeepingTask',
      'GenerateSequenceTask',
    ],
  },
  {
    category: 'structural',
    elements: [
      'ExpandedSubProcess',
      'CallActivity',
      'AdhocSubProcess',
      'CollapsedSubprocess',
      'EventSubprocess',
    ],
  },
  {
    category: 'gateways',
    elements: [
      'Exclusive_Databased_Gateway',
      'ParallelGateway',
      'InclusiveGateway',
      'EventbasedGateway',
    ],
  },
  {
    category: 'end-events',
    elements: [
      'EndNoneEvent',
      'EndErrorEvent',
      'EndCancelEvent',
      'EndTerminateEvent',
    ],
  },
  {
    category: 'boundary-events',
    elements: [
      'IntermediateTimerEventBoundary',
      'IntermediateErrorEventBoundary',
      'IntermediateSignalEventBoundary',
      'IntermediateMessageEventBoundary',
      'IntermediateCancelEventBoundary',
      'IntermediateCompensationEventBoundary',
      'IntermediateEventRegistryEventBoundary',
      'IntermediateVariableListenerEventBoundary',
    ],
  },
  {
    category: 'intermediate-catching',
    elements: [
      'IntermediateTimerEvent',
      'IntermediateSignalEventCatching',
      'IntermediateMessageEventCatching',
      'IntermediateEventRegistryEventCatching',
      'IntermediateVariableListenerEventCatching',
    ],
  },
  {
    category: 'intermediate-throwing',
    elements: [
      'IntermediateThrowingEvent',
      'IntermediateSignalEventThrowing',
      'IntermediateCompensationThrowing',
    ],
  },
  {
    category: 'swimlanes',
    elements: ['Pool', 'Lane'],
  },
  {
    category: 'artifacts',
    elements: ['TextAnnotation', 'DataObject', 'DataStore'],
  },
];

class CustomPaletteProvider {
  private create: any;
  private elementFactory: any;
  private translate: any;

  static $inject = ['create', 'elementFactory', 'translate'];

  constructor(create: any, elementFactory: any, translate: any) {
    this.create = create;
    this.elementFactory = elementFactory;
    this.translate = translate;
  }

  getPaletteEntries() {
    const createAction = (
      elementName: string,
      group: string,
      title: string
    ) => {
      const elementConfig = ELEMENT_TYPE_MAPPINGS[elementName];
      if (!elementConfig) {
        console.warn(`Unknown element: ${elementName}`);
        return null;
      }

      const dragStartListener = (event: unknown) => {
        const shape = this.elementFactory.createShape({ 
          type: elementConfig.type, 
          ...elementConfig.options 
        });
        this.create.start(event, shape);
      };

      // For click, we can either start drag mode or disable it to force drag-only behavior
      const clickListener = (event: any) => {
        // Option 1: Start drag mode on click (restored functionality)
        const shape = this.elementFactory.createShape({ 
          type: elementConfig.type, 
          ...elementConfig.options 
        });
        this.create.start(event, shape);
        
        // Option 2: Disable click and force drag-only behavior
        // event.preventDefault?.();
        // return false;
      };

      return {
        group,
        className: this.getIconClass(elementName, elementConfig.type),
        title: this.translate(title),
        action: {
          dragstart: dragStartListener,
          click: clickListener
        }
      } as const;
    };

    const entries: Record<string, any> = {};

    // Generate entries for each category
    CATEGORIES.forEach(category => {
      // Add separator for each category
      entries[`${category.category}-sep`] = {
        group: category.category,
        className: 'palette-separator',
        title: this.translate(this.formatCategoryTitle(category.category))
      };

      // Add elements for this category
      category.elements.forEach(elementName => {
        const entryKey = `create.${elementName.toLowerCase().replace(/_/g, '-')}`;
        const title = this.formatElementTitle(elementName);
        const entry = createAction(elementName, category.category, title);
        
        if (entry) {
          entries[entryKey] = entry;
        }
      });
    });

    return entries;
  }

  private getIconClass(elementName: string, bpmnType: string): string {
    // Map element names to appropriate BPMN icon classes
    const iconMappings: Record<string, string> = {
      'StartEvent': 'bpmn-icon-start-event-none',
      'StartTimerEvent': 'bpmn-icon-start-event-timer',
      'StartSignalEvent': 'bpmn-icon-start-event-signal',
      'StartMessageEvent': 'bpmn-icon-start-event-message',
      'StartErrorEvent': 'bpmn-icon-start-event-error',
      'StartEventRegistryEvent': 'bpmn-icon-start-event-none',
      'StartVariableListenerEvent': 'bpmn-icon-start-event-none',
      
      'UserTask': 'bpmn-icon-user-task',
      'CaseTask': 'bpmn-icon-user-task',
      'ServiceTask': 'bpmn-icon-service-task',
      'ScriptTask': 'bpmn-icon-script-task',
      'BusinessRuleTask': 'bpmn-icon-business-rule-task',
      'ReceiveTask': 'bpmn-icon-receive-task',
      'ManualTask': 'bpmn-icon-manual-task',
      'EmailTask': 'bpmn-icon-service-task',
      'CamelTask': 'bpmn-icon-service-task',
      'ShellTask': 'bpmn-icon-service-task',
      'HttpTask': 'bpmn-icon-service-task',
      'MuleTask': 'bpmn-icon-service-task',
      'DmnTask': 'bpmn-icon-business-rule-task',
      
      'ExpandedSubProcess': 'bpmn-icon-subprocess-expanded',
      'CallActivity': 'bpmn-icon-call-activity',
      'AdhocSubProcess': 'bpmn-icon-subprocess-expanded',
      'CollapsedSubprocess': 'bpmn-icon-subprocess-collapsed',
      'EventSubprocess': 'bpmn-icon-subprocess-expanded',
      
      'Exclusive_Databased_Gateway': 'bpmn-icon-gateway-xor',
      'ParallelGateway': 'bpmn-icon-gateway-parallel',
      'InclusiveGateway': 'bpmn-icon-gateway-or',
      'EventbasedGateway': 'bpmn-icon-gateway-eventbased',
      
      'EndNoneEvent': 'bpmn-icon-end-event-none',
      'EndErrorEvent': 'bpmn-icon-end-event-error',
      'EndCancelEvent': 'bpmn-icon-end-event-cancel',
      'EndTerminateEvent': 'bpmn-icon-end-event-terminate',
      
      'IntermediateTimerEventBoundary': 'bpmn-icon-intermediate-event-timer',
      'IntermediateErrorEventBoundary': 'bpmn-icon-intermediate-event-error',
      'IntermediateSignalEventBoundary': 'bpmn-icon-intermediate-event-signal',
      'IntermediateMessageEventBoundary': 'bpmn-icon-intermediate-event-message',
      'IntermediateCancelEventBoundary': 'bpmn-icon-intermediate-event-cancel',
      'IntermediateCompensationEventBoundary': 'bpmn-icon-intermediate-event-compensation',
      
      'IntermediateTimerEvent': 'bpmn-icon-intermediate-event-timer',
      'IntermediateSignalEventCatching': 'bpmn-icon-intermediate-event-signal',
      'IntermediateMessageEventCatching': 'bpmn-icon-intermediate-event-message',
      
      'IntermediateThrowingEvent': 'bpmn-icon-intermediate-event-none',
      'IntermediateSignalEventThrowing': 'bpmn-icon-intermediate-event-signal',
      'IntermediateCompensationThrowing': 'bpmn-icon-intermediate-event-compensation',
      
      'Pool': 'bpmn-icon-participant',
      'Lane': 'bpmn-icon-lane',
      
      'TextAnnotation': 'bpmn-icon-text-annotation',
      'DataObject': 'bpmn-icon-data-object',
      'DataStore': 'bpmn-icon-data-store'
    };

    return iconMappings[elementName] || `bpmn-icon-${bpmnType.split(':')[1]?.toLowerCase() || 'task'}`;
  }

  private formatCategoryTitle(category: string): string {
    return category.split('-').map(word => 
      word.charAt(0).toUpperCase() + word.slice(1)
    ).join(' ');
  }

  private formatElementTitle(elementName: string): string {
    return elementName
      .replace(/_/g, ' ')
      .replace(/([A-Z])/g, ' $1')
      .trim()
      .split(' ')
      .map(word => word.charAt(0).toUpperCase() + word.slice(1).toLowerCase())
      .join(' ');
  }
}

export const CustomPaletteModuleDefinition = {
  __init__: ['customPaletteProvider'],
  customPaletteProvider: ['type', CustomPaletteProvider]
};


