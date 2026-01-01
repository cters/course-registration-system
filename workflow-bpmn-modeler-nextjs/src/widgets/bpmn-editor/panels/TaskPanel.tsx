'use client';

import React from 'react';
import { Form, Input, Select, Card } from 'antd';
import { PanelProps } from '@/shared/types';

interface TaskPanelProps extends PanelProps {
  element: unknown;
}

const TaskPanel: React.FC<TaskPanelProps> = ({ element, modeler, users, groups, categorys }) => {
  const [form] = Form.useForm();

  // Initialize form values when element changes
  React.useEffect(() => {
    if (element) {
      const elementWithBusinessObject = element as { businessObject: Record<string, unknown> };
      const businessObject = elementWithBusinessObject.businessObject;
      form.setFieldsValue({
        id: businessObject.id,
        name: businessObject.name,
        assignee: businessObject.assignee,
        candidateUsers: businessObject.candidateUsers,
        candidateGroups: businessObject.candidateGroups,
        dueDate: businessObject.dueDate,
        priority: businessObject.priority,
        category: businessObject.category
      });
    }
  }, [element, form]);

  const handleValuesChange = (changedValues: Record<string, unknown>) => {
    if (!element || !modeler) return;

    const modeling = (modeler as { get: (key: string) => { updateProperties: (element: unknown, props: Record<string, unknown>) => void } }).get('modeling');

    // Update properties
    Object.keys(changedValues).forEach(key => {
      if (key === 'id' || key === 'name') {
        modeling.updateProperties(element, { [key]: changedValues[key] });
      } else {
        // Update flowable properties
        const flowableKey = `flowable:${key}`;
        modeling.updateProperties(element, { [flowableKey]: changedValues[key] });
      }
    });
  };

  return (
    <Card title="Task Properties" size="small">
      <Form
        form={form}
        layout="vertical"
        onValuesChange={handleValuesChange}
        size="small"
      >
        <Form.Item label="ID" name="id">
          <Input />
        </Form.Item>
        
        <Form.Item label="Name" name="name">
          <Input />
        </Form.Item>
        
        <Form.Item label="Assignee" name="assignee">
          <Select
            placeholder="Select assignee"
            allowClear
            showSearch
            filterOption={(input, option) =>
              (option?.label ?? '').toLowerCase().includes(input.toLowerCase())
            }
            options={users.map(user => ({
              value: user.id,
              label: user.name
            }))}
          />
        </Form.Item>
        
        <Form.Item label="Candidate Users" name="candidateUsers">
          <Select
            mode="multiple"
            placeholder="Select candidate users"
            allowClear
            showSearch
            filterOption={(input, option) =>
              (option?.label ?? '').toLowerCase().includes(input.toLowerCase())
            }
            options={users.map(user => ({
              value: user.id,
              label: user.name
            }))}
          />
        </Form.Item>
        
        <Form.Item label="Candidate Groups" name="candidateGroups">
          <Select
            mode="multiple"
            placeholder="Select candidate groups"
            allowClear
            showSearch
            filterOption={(input, option) =>
              (option?.label ?? '').toLowerCase().includes(input.toLowerCase())
            }
            options={groups.map(group => ({
              value: group.id,
              label: group.name
            }))}
          />
        </Form.Item>
        
        <Form.Item label="Due Date" name="dueDate">
          <Input placeholder="YYYY-MM-DD" />
        </Form.Item>
        
        <Form.Item label="Priority" name="priority">
          <Select
            placeholder="Select priority"
            options={[
              { value: '1', label: 'High' },
              { value: '2', label: 'Medium' },
              { value: '3', label: 'Low' }
            ]}
          />
        </Form.Item>
        
        <Form.Item label="Category" name="category">
          <Select
            placeholder="Select category"
            allowClear
            showSearch
            filterOption={(input, option) =>
              (option?.label ?? '').toLowerCase().includes(input.toLowerCase())
            }
            options={categorys.map(category => ({
              value: category.id,
              label: category.name
            }))}
          />
        </Form.Item>
      </Form>
    </Card>
  );
};

export default TaskPanel;
