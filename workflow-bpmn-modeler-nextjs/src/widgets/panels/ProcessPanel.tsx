'use client';

import React from 'react';
import { Form, Input, Card, Divider, Switch } from 'antd';
import { PanelProps } from '@/shared/types';

interface ProcessPanelProps extends PanelProps {
  element: unknown;
}

const ProcessPanel: React.FC<ProcessPanelProps> = ({ element, modeler }) => {
  const [form] = Form.useForm();

  React.useEffect(() => {
    if (element) {
      const elementWithBusinessObject = element as { businessObject: Record<string, any> & { $attrs: Record<string, any> } };
      const businessObject = elementWithBusinessObject.businessObject;
      const attrs = businessObject.$attrs || {};

      form.setFieldsValue({
        modelKey: businessObject.id,
        name: businessObject.name,
        documentation: Array.isArray(businessObject.documentation) && businessObject.documentation[0]?.text ? businessObject.documentation[0].text : undefined,
        creationDate: attrs['flowable:creationDate'],
        modificationDate: attrs['flowable:modificationDate'],
        processInstanceName: attrs['flowable:processInstanceName'],
        processInstanceBusinessKey: attrs['flowable:processInstanceBusinessKey'],
        category: attrs['flowable:processCategory'],
        assignee: attrs['flowable:assignee'],
        owner: attrs['flowable:owner'],
        noInheritAssigneeIfRoot: attrs['flowable:noInheritAssigneeIfRoot'] === 'true' || attrs['flowable:noInheritAssigneeIfRoot'] === true,
        noInheritOwnerIfRoot: attrs['flowable:noInheritOwnerIfRoot'] === 'true' || attrs['flowable:noInheritOwnerIfRoot'] === true,
        potentialStarterUser: attrs['flowable:potentialStarterUser'],
        potentialStarterGroup: attrs['flowable:potentialStarterGroup'],
        participantUsers: attrs['flowable:participantUsers'],
        participantGroups: attrs['flowable:participantGroups'],
        participantCandidateGroups: attrs['flowable:participantCandidateGroups'],
        watcherUsers: attrs['flowable:watcherUsers'],
        watcherGroups: attrs['flowable:watcherGroups'],
        historyLevel: attrs['flowable:historyLevel'],
        allowedHistoricVariables: attrs['flowable:allowedHistoricVariables'],
        author: attrs['flowable:author'],
        version: attrs['flowable:version'],
        isExecutable: attrs['isExecutable'] === 'false' ? false : true,
        processSequence: attrs['flowable:processSequence'],
        signalDefinitions: attrs['flowable:signalDefinitions'],
        messageDefinitions: attrs['flowable:messageDefinitions'],
        statusValues: attrs['flowable:statusValues'],
        processInstanceBusinessStatus: attrs['flowable:processInstanceBusinessStatus'],
        folderPathForUploads: attrs['flowable:folderPathForUploads'],
        commentsOnlyOnRoot: attrs['flowable:commentsOnlyOnRoot'] === 'true' || attrs['flowable:commentsOnlyOnRoot'] === true,
        documentsOnlyOnRoot: attrs['flowable:documentsOnlyOnRoot'] === 'true' || attrs['flowable:documentsOnlyOnRoot'] === true,
        eagerFetching: attrs['flowable:eagerFetching'] === 'true' || attrs['flowable:eagerFetching'] === true,
        eventListeners: attrs['flowable:eventListeners'],
        dataObjects: attrs['flowable:dataObjects'],
        securityPolicy: attrs['flowable:securityPolicy'],
        indexingFilterType: attrs['flowable:indexingFilterType'] || 'Include',
        indexingFilterVariableNames: attrs['flowable:indexingFilterVariableNames'],
        noPropagateIndexingToCompletedSubs: attrs['flowable:noPropagateIndexingToCompletedSubs'] === 'true' || attrs['flowable:noPropagateIndexingToCompletedSubs'] === true,
        executionListeners: attrs['flowable:executionListeners']
      });
    }
  }, [element, form]);

  const handleValuesChange = (changedValues: Record<string, unknown>) => {
    if (!element || !modeler) return;

    const modeling = (modeler as { get: (key: string) => { updateProperties: (element: unknown, props: Record<string, unknown>) => void } }).get('modeling');
    const updates: Record<string, unknown> = {};
    
    // Persist only core editable properties for now
    if ('modelKey' in changedValues) updates['id'] = changedValues['modelKey'];
    if ('name' in changedValues) updates['name'] = changedValues['name'];
    if ('category' in changedValues) updates['flowable:processCategory'] = changedValues['category'];
    
    modeling.updateProperties(element, updates);
  };

  return (
    <Card title="Process Properties" size="small">
      <Form
        form={form}
        layout="vertical"
        onValuesChange={handleValuesChange}
        size="small"
      >
        <Form.Item label="Model Key" name="modelKey">
          <Input />
        </Form.Item>

        <Form.Item label="Name" name="name">
          <Input />
        </Form.Item>

        <Form.Item label="Documentation" name="documentation">
          <Input.TextArea placeholder="<not set>" rows={3} readOnly />
        </Form.Item>

        <Form.Item label="Creation date" name="creationDate">
          <Input placeholder="10/9/2025 2:42:42 PM" readOnly />
        </Form.Item>

        <Form.Item label="Modification date" name="modificationDate">
          <Input placeholder="10/9/2025 2:43:09 PM" readOnly />
        </Form.Item>

        <Form.Item label="Process Instance Name" name="processInstanceName">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>

        <Form.Item label="Process Instance Business key" name="processInstanceBusinessKey">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>

        <Form.Item label="Category" name="category">
          <Input placeholder="<not set>" />
        </Form.Item>

        <Divider />

        <Form.Item label="Assignee" name="assignee">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Owner" name="owner">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Do not inherit start user as assignee if root instance" name="noInheritAssigneeIfRoot" valuePropName="checked">
          <Switch disabled />
        </Form.Item>
        <Form.Item label="Do not inherit start user as owner if root instance" name="noInheritOwnerIfRoot" valuePropName="checked">
          <Switch disabled />
        </Form.Item>
        <Form.Item label="Potential starter user" name="potentialStarterUser">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Potential starter group" name="potentialStarterGroup">
          <Input placeholder="Flowable User" readOnly />
        </Form.Item>
        <Form.Item label="Participant users" name="participantUsers">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Participant groups" name="participantGroups">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Participant candidate groups" name="participantCandidateGroups">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Watcher users" name="watcherUsers">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Watcher groups" name="watcherGroups">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>

        <Divider />

        <Form.Item label="History level" name="historyLevel">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Allowed historic variables" name="allowedHistoricVariables">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Author" name="author">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Version" name="version">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Is executable" name="isExecutable" valuePropName="checked">
          <Switch disabled />
        </Form.Item>
        <Form.Item label="Process Sequence" name="processSequence">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Signal definitions" name="signalDefinitions">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Message definitions" name="messageDefinitions">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Status values" name="statusValues">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Process Instance Business status" name="processInstanceBusinessStatus">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Folder path for uploaded content items" name="folderPathForUploads">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Comments only on root instance" name="commentsOnlyOnRoot" valuePropName="checked">
          <Switch disabled />
        </Form.Item>
        <Form.Item label="Documents only on root instance" name="documentsOnlyOnRoot" valuePropName="checked">
          <Switch disabled />
        </Form.Item>
        <Form.Item label="Eager fetching" name="eagerFetching" valuePropName="checked">
          <Switch disabled />
        </Form.Item>
        <Form.Item label="Event listeners" name="eventListeners">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Data objects" name="dataObjects">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Security policy" name="securityPolicy">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>

        <Divider />

        <Form.Item label="Indexing filter type" name="indexingFilterType">
          <Input placeholder="Include" readOnly />
        </Form.Item>
        <Form.Item label="Indexing filter variable names" name="indexingFilterVariableNames">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
        <Form.Item label="Do not propagate indexing to completed sub-instances" name="noPropagateIndexingToCompletedSubs" valuePropName="checked">
          <Switch disabled />
        </Form.Item>
        <Form.Item label="Execution listeners" name="executionListeners">
          <Input placeholder="<not set>" readOnly />
        </Form.Item>
      </Form>
    </Card>
  );
};

export default ProcessPanel;
