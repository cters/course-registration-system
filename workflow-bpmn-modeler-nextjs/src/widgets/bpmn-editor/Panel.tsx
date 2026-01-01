'use client';

import React, { useEffect, useRef, useState } from 'react';
import { PanelProps } from '@/shared/types';
import TaskPanel from './panels/TaskPanel';
import StartEventPanel from './panels/StartEventPanel';
import EndEventPanel from './panels/EndEventPanel';
import ProcessPanel from './panels/ProcessPanel';
import SequenceFlowPanel from './panels/SequenceFlowPanel';
import GatewayPanel from './panels/GatewayPanel';
import HttpTaskPanel from './panels/HttpTaskPanel';
import DecisionTaskPanel from './panels/DecisionTaskPanel';
import { NodeName } from '@/shared/lib/lang/en';
import TimerIntermediateEventPanel from './panels/TimerIntermediateEventPanel';

const Panel: React.FC<PanelProps> = ({ modeler, users, groups, categorys }) => {
  const propertyPanelRef = useRef<HTMLDivElement>(null);
  const [element, setElement] = useState<unknown>(null);

  useEffect(() => {
    if (!modeler) return;

    const handleRootAdded = (e: unknown) => {
      const event = e as { element: { type: string } };
      if (event.element.type === 'bpmn:Process') {
        setElement(null);
        setTimeout(() => {
          setElement(event.element);
        }, 0);
      }
    };

    const handleElementClick = (e: unknown) => {
      const event = e as { element: { type: string } };
      const { element: clickedElement } = event;
      console.log(clickedElement);
      if (clickedElement.type === 'bpmn:Process') {
        setElement(clickedElement);
      }
    };

    const handleSelectionChanged = (e: unknown) => {
      const event = e as { newSelection: unknown[] };
      setElement(null);
      const selectedElement = event.newSelection[0];
      if (selectedElement) {
        setTimeout(() => {
          setElement(selectedElement);
        }, 0);
      }
    };

    modeler.on('root.added', handleRootAdded);
    modeler.on('element.click', handleElementClick);
    modeler.on('selection.changed', handleSelectionChanged);

    return () => {
      modeler.off('root.added', handleRootAdded);
      modeler.off('element.click', handleElementClick);
      modeler.off('selection.changed', handleSelectionChanged);
    };
  }, [modeler]);

  const getComponent = () => {
    if (!element) return null;

    const elementWithType = element as { type: string };
    const type = elementWithType.type;
    
    if (type === 'bpmn:StartEvent') {
      return 'startEventPanel';
    }
    
    if (type === 'bpmn:EndEvent') {
      return 'endEventPanel';
    }
    
    // Intermediate Catch Events
    if (type === 'bpmn:IntermediateCatchEvent') {
      const elementWithBO = element as { businessObject: { eventDefinitions?: { $type: string }[] } };
      const defs = elementWithBO.businessObject?.eventDefinitions || [];
      if (defs[0]?.$type === 'bpmn:TimerEventDefinition') {
        return 'timerIntermediateEventPanel';
      }
    }
    
    if ([
      'bpmn:UserTask',
      'bpmn:Task',
      'bpmn:SendTask',
      'bpmn:ReceiveTask',
      'bpmn:ManualTask',
      'bpmn:BusinessRuleTask',
      'bpmn:ServiceTask',
      'bpmn:ScriptTask'
    ].includes(type)) {
      // Check if it's an HTTP task (ServiceTask with flowable:type='http')
      if (type === 'bpmn:ServiceTask') {
        const elementWithBO = element as { businessObject: { $attrs?: Record<string, string>, type?: string } };
        const flowableType = elementWithBO.businessObject?.$attrs?.['flowable:type'] || elementWithBO.businessObject?.type;
        console.log('🔍 ServiceTask detected:', {
          type,
          businessObject: elementWithBO.businessObject,
          $attrs: elementWithBO.businessObject?.$attrs,
          businessObjectType: elementWithBO.businessObject?.type,
          flowableType
        });
        if (flowableType === 'http') {
          console.log('✅ HTTP Task detected, using HttpTaskPanel');
          return 'httpTaskPanel';
        }
      }

      // Check if it's a Decision task (BusinessRuleTask with flowable:type='dmn')
      if (type === 'bpmn:BusinessRuleTask') {
        const elementWithBO = element as { businessObject: { $attrs?: Record<string, string>, type?: string } };
        const flowableType = elementWithBO.businessObject?.$attrs?.['flowable:type'] || elementWithBO.businessObject?.type;
        console.log('🔍 BusinessRuleTask detected:', {
          type,
          businessObject: elementWithBO.businessObject,
          $attrs: elementWithBO.businessObject?.$attrs,
          businessObjectType: elementWithBO.businessObject?.type,
          flowableType
        });
        if (flowableType === 'dmn') {
          console.log('✅ Decision Task detected, using DecisionTaskPanel');
          return 'decisionTaskPanel';
        }
      }
      console.log('📋 Using regular TaskPanel for:', type);
      return 'taskPanel';
    }
    
    if (type === 'bpmn:SequenceFlow') {
      return 'sequenceFlowPanel';
    }
    
    if ([
      'bpmn:InclusiveGateway',
      'bpmn:ExclusiveGateway',
      'bpmn:ParallelGateway',
      'bpmn:EventBasedGateway'
    ].includes(type)) {
      return 'gatewayPanel';
    }
    
    if (type === 'bpmn:Process') {
      return 'processPanel';
    }
    
    return null;
  };

  const getNodeName = () => {
    if (!element) return '';

    const elementWithBusinessObject = element as { businessObject: { eventDefinitions?: { $type: string }[], $type: string } };
    const bizObj = elementWithBusinessObject.businessObject;
    
    if (!bizObj) return '';
    
    const type = bizObj?.eventDefinitions && bizObj.eventDefinitions.length > 0
      ? bizObj.eventDefinitions[0].$type
      : bizObj.$type;
    
    return (NodeName as any)[type] || type;
  };

  const renderPanel = () => {
    const componentType = getComponent();
    
    switch (componentType) {
      case 'startEventPanel':
        return (
          <StartEventPanel
            element={element}
            modeler={modeler}
            users={users}
            groups={groups}
            categorys={categorys}
          />
        );
      case 'endEventPanel':
        return (
          <EndEventPanel
            element={element}
            modeler={modeler}
            users={users}
            groups={groups}
            categorys={categorys}
          />
        );
      case 'taskPanel':
        return (
          <TaskPanel
            element={element}
            modeler={modeler}
            users={users}
            groups={groups}
            categorys={categorys}
          />
        );
      case 'sequenceFlowPanel':
        return (
          <SequenceFlowPanel
            element={element}
            modeler={modeler}
            users={users}
            groups={groups}
            categorys={categorys}
          />
        );
      case 'gatewayPanel':
        return (
          <GatewayPanel
            element={element}
            modeler={modeler}
            users={users}
            groups={groups}
            categorys={categorys}
          />
        );
      case 'processPanel':
        return (
          <ProcessPanel
            element={element}
            modeler={modeler}
            users={users}
            groups={groups}
            categorys={categorys}
          />
        );
      case 'timerIntermediateEventPanel':
        return (
          <TimerIntermediateEventPanel
            element={element}
            modeler={modeler}
            users={users}
            groups={groups}
            categorys={categorys}
          />
        );
      case 'httpTaskPanel':
        return (
          <HttpTaskPanel
            element={element}
            modeler={modeler}
            users={users}
            groups={groups}
            categorys={categorys}
          />
        );
      case 'decisionTaskPanel':
        return (
          <DecisionTaskPanel
            element={element}
            modeler={modeler}
            users={users}
            groups={groups}
            categorys={categorys}
          />
        );
      default:
        return null;
    }
  };

  return (
    <div ref={propertyPanelRef} className="property-panel">
      {element ? (
        <div className="node-name">{getNodeName()}</div>
      ) : null}
      {renderPanel()}
    </div>
  );
};

export default Panel;