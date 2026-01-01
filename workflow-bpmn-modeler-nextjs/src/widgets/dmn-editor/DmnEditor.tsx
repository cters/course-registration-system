'use client';

import React, { useState, useRef, useEffect, useCallback } from 'react';
import { JSX } from 'react/jsx-runtime';
import { useRouter } from 'next/navigation';
import { 
  Button, 
  Tooltip, 
  Dropdown, 
  Menu, 
  Input, 
  Select, 
  Space,
  Card,
  Table,
  Tag,
  message,
  Modal,
  Form,
  Row,
  Col,
  Divider
} from 'antd';
import { useModelSource, useDmnParser, useDmnDeployment } from '@/shared/hooks';
import {
  SaveOutlined,
  UndoOutlined,
  RedoOutlined,
  DownloadOutlined,
  ReloadOutlined,
  PlusOutlined,
  QuestionCircleOutlined,
  ShareAltOutlined,
  LeftOutlined,
  SettingOutlined,
  EyeOutlined,
  EditOutlined,
  UserOutlined,
  DownOutlined,
  MoreOutlined,
  DeleteOutlined,
  EditFilled,
  PlusCircleOutlined,
  MinusCircleOutlined,
  ArrowLeftOutlined,
  ArrowRightOutlined,
  CloudUploadOutlined
} from '@ant-design/icons';

const { Option } = Select;

// Import memoized cell components
import InputCell from './DmnEditor/InputCell';
import OutputCell from './DmnEditor/OutputCell';

interface DmnEditorProps {
  modelName?: string;
  modelId?: string;
  modelData?: any;
  modelSource?: string;
  onSave?: (data: any) => void;
  onExport?: (data: any) => void;
  onDeploy?: (data: any) => void;
  saveModelSource?: (modelId: string, xmlContent: string, filename?: string) => Promise<any>;
  saveLoading?: boolean;
  saveError?: string | null;
  deployLoading?: boolean;
}

interface DecisionRule {
  id: string;
  inputs: { [key: string]: { value: string; operator: string } };
  outputs: { [key: string]: string };
  description?: string;
}

interface DecisionTable {
  hitPolicy: 'F' | 'U' | 'A' | 'C' | 'O' | 'R';
  inputs: Array<{
    id: string;
    name: string;
    type: string;
    expression?: string;
    variableName?: string;
    allowedValues?: string[];
    customProperties?: { [key: string]: string };
  }>;
  outputs: Array<{
    id: string;
    name: string;
    type: string;
    expression?: string;
    variableName?: string;
    allowedValues?: string[];
    customProperties?: { [key: string]: string };
  }>;
  rules: DecisionRule[];
}

interface ColumnModalProps {
  visible: boolean;
  onCancel: () => void;
  onSave: (data: any) => void;
  type: 'input' | 'output';
  mode: 'new' | 'edit';
  initialData?: any;
}

const DmnEditor: React.FC<DmnEditorProps> = ({ 
  modelName = 'dmn1',
  modelId,
  modelData,
  modelSource,
  onSave, 
  onExport,
  onDeploy,
  saveModelSource: externalSaveModelSource,
  saveLoading: externalSaveLoading,
  saveError: externalSaveError,
  deployLoading = false
}) => {
  const router = useRouter();
  const [showSidebar, setShowSidebar] = useState(false);
  const [hitPolicy, setHitPolicy] = useState<'F' | 'U' | 'A' | 'C' | 'O' | 'R'>('F');
  const [isDeploying, setIsDeploying] = useState(false);
  const [contextMenu, setContextMenu] = useState<{ visible: boolean; x: number; y: number; ruleId: string; ruleIndex: number }>({
    visible: false,
    x: 0,
    y: 0,
    ruleId: '',
    ruleIndex: 0
  });
  const [columnModal, setColumnModal] = useState<{
    visible: boolean;
    type: 'input' | 'output';
    mode: 'new' | 'edit';
    columnId?: string;
  }>({ visible: false, type: 'input', mode: 'new' });
  const [form] = Form.useForm();
  const tableContainerRef = useRef<HTMLDivElement>(null);
  
  // Use external save function if provided, otherwise use internal hook
  const { saveModelSource: internalSaveModelSource, loading: internalSaveLoading, error: internalSaveError } = useModelSource();
  
  // Use external props if available, otherwise fall back to internal hook
  const saveModelSource = externalSaveModelSource || internalSaveModelSource;
  const saveLoading = externalSaveLoading !== undefined ? externalSaveLoading : internalSaveLoading;
  const saveError = externalSaveError !== undefined ? externalSaveError : internalSaveError;

  // Use DMN parser hook
  const { parseDmn, generateDmn, loading: parseLoading, error: parseError } = useDmnParser();

  // Use DMN deployment hook
  const { deploy } = useDmnDeployment();

  // Load model source into decision table when modelSource is provided
  useEffect(() => {
    if (modelSource && modelSource.trim()) {
      try {
        // Parse DMN XML using the parser
        const dmnDefinitions = parseDmn(modelSource);
        
        if (dmnDefinitions && dmnDefinitions.decisions.length > 0) {
          const decision = dmnDefinitions.decisions[0]; // Use first decision
          const parsedTable = decision.decisionTable;
          
          // ✅ Helper function to generate technical name if missing
          const generateTechnicalName = (prefix: string, index: number, displayName: string): string => {
            // If display name looks like a technical name (no spaces, no special chars), use it
            if (/^[a-zA-Z_][a-zA-Z0-9_]*$/.test(displayName)) {
              return displayName;
            }
            // Otherwise generate from prefix and index
            return `${prefix}_${index + 1}`;
          };
          
          // Update the decision table state with parsed data
          setDecisionTable(prev => ({
            ...prev,
            hitPolicy: parsedTable.hitPolicy,
            inputs: parsedTable.inputs.map((input, index) => ({
              id: input.id,
              name: input.name,
              type: input.type,
              // ✅ FIX: Generate technical name if missing or invalid
              variableName: input.variableName || generateTechnicalName('input', index, input.name || ''),
              expression: input.expression,
              allowedValues: input.allowedValues,
              customProperties: input.customProperties
            })),
            outputs: parsedTable.outputs.map((output, index) => ({
              id: output.id,
              name: output.name,
              type: output.type,
              // ✅ FIX: Generate technical name if missing or invalid
              variableName: output.variableName || generateTechnicalName('output', index, output.name || ''),
              expression: output.expression,
              allowedValues: output.allowedValues,
              customProperties: output.customProperties
            })),
            rules: parsedTable.rules.map(rule => ({
              id: rule.id,
              inputs: rule.inputs,
              outputs: rule.outputs
            }))
          }));
          
          message.success('DMN model loaded successfully');
        } else {
          console.warn('No valid decision table found in DMN XML');
          message.warning('No valid decision table found in the model');
        }
      } catch (error) {
        console.error('Error parsing model source:', error);
        message.error('Failed to parse DMN model source');
      }
    }
  }, [modelSource, parseDmn]);
  
  const [decisionTable, setDecisionTable] = useState<DecisionTable>({
    hitPolicy: 'F',
    inputs: [
      { 
        id: 'input1', 
        name: 'Input 1', 
        type: 'string', 
        expression: '',
        variableName: 'input_1',
        allowedValues: [],
        customProperties: {}
      }
    ],
    outputs: [
      { 
        id: 'output1', 
        name: 'Output 1', 
        type: 'string', 
        expression: '',
        variableName: 'output_1',
        allowedValues: [],
        customProperties: {}
      }
    ],
    rules: [
      { 
        id: 'rule1', 
        inputs: { input1: { value: '', operator: '==' } }, 
        outputs: { output1: '' } 
      },
      { 
        id: 'rule2', 
        inputs: { input1: { value: '', operator: '==' } }, 
        outputs: { output1: '' } 
      }
    ]
  });

  const hitPolicyOptions = [
    { value: 'F', label: 'First (F)', description: 'First matching rule' },
    { value: 'U', label: 'Unique (U)', description: 'Unique matching rule' },
    { value: 'A', label: 'Any (A)', description: 'Any matching rule' },
    { value: 'C', label: 'Collect (C)', description: 'Collect all matching rules' },
    { value: 'O', label: 'Ordered (O)', description: 'Ordered collection' },
    { value: 'R', label: 'Rule Order (R)', description: 'Rule order collection' }
  ];

  // Get the input type for a specific input column
  const getInputType = (inputId: string) => {
    const input = decisionTable.inputs.find(inp => inp.id === inputId);
    return input?.type || 'string';
  };

  const getOutputType = (outputId: string) => {
    const output = decisionTable.outputs.find(out => out.id === outputId);
    return output?.type || 'string';
  };

  // Dynamic operator options based on variable type
  const getOperatorOptions = (variableType: string) => {
    const type = variableType?.toLowerCase() || 'string';
    
    switch (type) {
      case 'string':
        return [
          { value: '==', label: '==' },
          { value: '!=', label: '!=' },
          { value: 'IS IN', label: 'IS IN' },
          { value: 'IS NOT IN', label: 'IS NOT IN' }
        ];
      
      case 'number':
        return [
          { value: '==', label: '==' },
          { value: '!=', label: '!=' },
          { value: '>', label: '>' },
          { value: '<', label: '<' },
          { value: '>=', label: '>=' },
          { value: '<=', label: '<=' },
          { value: 'IS IN', label: 'IS IN' },
          { value: 'IS NOT IN', label: 'IS NOT IN' }
        ];
      
      case 'boolean':
        return [
          { value: '==', label: '==' },
          { value: '!=', label: '!=' }
        ];
      
      case 'date':
        return [
          { value: '==', label: '==' },
          { value: '!=', label: '!=' },
          { value: '>', label: '>' },
          { value: '<', label: '<' },
          { value: '>=', label: '>=' },
          { value: '<=', label: '<=' },
          { value: 'IS IN', label: 'IS IN' },
          { value: 'IS NOT IN', label: 'IS NOT IN' }
        ];
      
      case 'collection':
        return [
          { value: 'ANY OF', label: 'ANY OF' },
          { value: 'NONE OF', label: 'NONE OF' },
          { value: 'ALL OF', label: 'ALL OF' },
          { value: 'NOT ALL OF', label: 'NOT ALL OF' },
          { value: '==', label: '==' },
          { value: '!=', label: '!=' }
        ];
      
      default:
        return [
          { value: '==', label: 'Equals (==)' },
          { value: '!=', label: 'Not equals (!=)' }
        ];
    }
  };

  const getColumnContextMenu = (type: 'input' | 'output', columnId: string, columnIndex: number, totalColumns: number) => [
    {
      key: 'move-left',
      icon: <ArrowLeftOutlined />,
      disabled: columnIndex === 0,
      onClick: () => handleColumnMove(type, columnId, 'left'),
      label: 'Move left'
    },
    {
      key: 'move-right',
      icon: <ArrowRightOutlined />,
      disabled: columnIndex === totalColumns - 1,
      onClick: () => handleColumnMove(type, columnId, 'right'),
      label: 'Move right'
    },
    {
      type: 'divider' as const
    },
    {
      key: 'edit',
      icon: <EditFilled />,
      onClick: () => handleColumnEdit(type, columnId),
      label: 'Edit column'
    },
    {
      key: 'add',
      icon: <PlusCircleOutlined />,
      onClick: () => handleColumnAdd(type),
      label: 'Add column'
    },
    {
      type: 'divider' as const
    },
    {
      key: 'delete',
      icon: <DeleteOutlined />,
      danger: true,
      onClick: () => handleColumnDelete(type, columnId),
      label: 'Remove column'
    }
  ];

  const handleHitPolicyChange = (newPolicy: 'F' | 'U' | 'A' | 'C' | 'O' | 'R') => {
    setHitPolicy(newPolicy);
    setDecisionTable(prev => ({ ...prev, hitPolicy: newPolicy }));
  };

  const handleAddInput = () => {
    const newInput = {
      id: `input${Date.now()}`,
      name: `Input ${decisionTable.inputs.length + 1}`,
      type: 'string',
      expression: '',
      variableName: `input_${decisionTable.inputs.length + 1}`,
      allowedValues: [],
      customProperties: {}
    };
    setDecisionTable(prev => ({
      ...prev,
      inputs: [...prev.inputs, newInput],
      rules: prev.rules.map(rule => ({
        ...rule,
        inputs: { ...rule.inputs, [newInput.id]: { value: '', operator: '==' } }
      }))
    }));
  };

  const handleAddOutput = () => {
    const newOutput = {
      id: `output${Date.now()}`,
      name: `Output ${decisionTable.outputs.length + 1}`,
      type: 'string',
      expression: '',
      variableName: `output_${decisionTable.outputs.length + 1}`,
      allowedValues: [],
      customProperties: {}
    };
    setDecisionTable(prev => ({
      ...prev,
      outputs: [...prev.outputs, newOutput],
      rules: prev.rules.map(rule => ({
        ...rule,
        outputs: { ...rule.outputs, [newOutput.id]: '' }
      }))
    }));
  };

  const handleAddRule = () => {
    const newRule: DecisionRule = {
      id: `rule${Date.now()}`,
      inputs: decisionTable.inputs.reduce((acc, input) => ({ ...acc, [input.id]: { value: '', operator: '==' } }), {}),
      outputs: decisionTable.outputs.reduce((acc, output) => ({ ...acc, [output.id]: '' }), {})
    };
    setDecisionTable(prev => ({
      ...prev,
      rules: [...prev.rules, newRule]
    }));
  };

  // Handle inserting row above
  const handleInsertRowAbove = (ruleId: string) => {
    const newRule: DecisionRule = {
      id: `rule${Date.now()}`,
      inputs: decisionTable.inputs.reduce((acc, input) => ({ ...acc, [input.id]: { value: '', operator: '==' } }), {}),
      outputs: decisionTable.outputs.reduce((acc, output) => ({ ...acc, [output.id]: '' }), {})
    };
    setDecisionTable(prev => {
      const ruleIndex = prev.rules.findIndex(r => r.id === ruleId);
      if (ruleIndex === -1) return prev;
      const newRules = [...prev.rules];
      newRules.splice(ruleIndex, 0, newRule);
      return { ...prev, rules: newRules };
    });
  };

  // Handle inserting row below
  const handleInsertRowBelow = (ruleId: string) => {
    const newRule: DecisionRule = {
      id: `rule${Date.now()}`,
      inputs: decisionTable.inputs.reduce((acc, input) => ({ ...acc, [input.id]: { value: '', operator: '==' } }), {}),
      outputs: decisionTable.outputs.reduce((acc, output) => ({ ...acc, [output.id]: '' }), {})
    };
    setDecisionTable(prev => {
      const ruleIndex = prev.rules.findIndex(r => r.id === ruleId);
      if (ruleIndex === -1) return prev;
      const newRules = [...prev.rules];
      newRules.splice(ruleIndex + 1, 0, newRule);
      return { ...prev, rules: newRules };
    });
  };

  // Handle deleting row
  const handleDeleteRow = (ruleId: string) => {
    if (decisionTable.rules.length === 1) {
      message.warning('Cannot delete the only rule');
      return;
    }
    setDecisionTable(prev => ({
      ...prev,
      rules: prev.rules.filter(rule => rule.id !== ruleId)
    }));
    message.success('Row deleted');
  };

  // Get context menu for rows
  const getRowContextMenu = (ruleId: string, ruleIndex: number) => [
    {
      key: 'insert-above',
      icon: <ArrowLeftOutlined style={{ transform: 'rotate(90deg)' }} />,
      onClick: () => handleInsertRowAbove(ruleId),
      label: 'Insert row above'
    },
    {
      key: 'insert-below',
      icon: <ArrowLeftOutlined style={{ transform: 'rotate(-90deg)' }} />,
      onClick: () => handleInsertRowBelow(ruleId),
      label: 'Insert row below'
    },
    {
      type: 'divider' as const
    },
    {
      key: 'delete',
      icon: <DeleteOutlined />,
      danger: true,
      onClick: () => handleDeleteRow(ruleId),
      label: 'Delete row'
    }
  ];

  // Ref to track auto-add timeout
  const autoAddTimeoutRef = useRef<NodeJS.Timeout | null>(null);

  // Cleanup timeout on unmount
  useEffect(() => {
    return () => {
      if (autoAddTimeoutRef.current) {
        clearTimeout(autoAddTimeoutRef.current);
      }
    };
  }, []);

  const handleCellChange = useCallback((ruleId: string, type: 'input' | 'output', variableId: string, value: string, operator?: string) => {
    setDecisionTable(prev => {
      const updatedRules = prev.rules.map(rule => 
        rule.id === ruleId 
                ? { 
                    ...rule, 
                    [type === 'input' ? 'inputs' : 'outputs']: { 
                      ...rule[type === 'input' ? 'inputs' : 'outputs'], 
                      [variableId]: type === 'input' 
                        ? { value, operator: operator || rule.inputs[variableId]?.operator || '==' }
                        : value
                    } 
                  }
          : rule
      );

      // Return immediately with updated rules (no auto-add yet)
      return {
        ...prev,
        rules: updatedRules
      };
    });

    // Clear any existing timeout
    if (autoAddTimeoutRef.current) {
      clearTimeout(autoAddTimeoutRef.current);
    }

    // Debounce auto-add logic (300ms after user stops typing)
    autoAddTimeoutRef.current = setTimeout(() => {
      setDecisionTable(prev => {
        const isLastRow = ruleId === prev.rules[prev.rules.length - 1].id;
        const isInputChange = type === 'input';
        const hasValue = value.trim() !== '';

        // Check if we need to add a new row
        if (isLastRow && isInputChange && hasValue) {
          // Check if auto-add row doesn't already exist
          const lastRule = prev.rules[prev.rules.length - 1];
          const hasAnyValue = Object.values(lastRule.inputs).some(inp => 
            inp && inp.value && inp.value.trim() !== ''
          ) || Object.values(lastRule.outputs).some(out => 
            out && typeof out === 'string' && out.trim() !== ''
          );

          if (hasAnyValue) {
            const newRule: DecisionRule = {
              id: `rule${Date.now()}`,
              inputs: prev.inputs.reduce((acc, input) => ({ ...acc, [input.id]: { value: '', operator: '==' } }), {}),
              outputs: prev.outputs.reduce((acc, output) => ({ ...acc, [output.id]: '' }), {})
            };
            
            return {
              ...prev,
              rules: [...prev.rules, newRule]
            };
          }
        }

        return prev;
      });
    }, 300);
  }, []);

  const handleOperatorChange = (ruleId: string, variableId: string, operator: string) => {
    setDecisionTable(prev => {
      const updatedRules = prev.rules.map(rule => 
        rule.id === ruleId 
          ? { 
              ...rule, 
              inputs: { 
                ...rule.inputs, 
                [variableId]: { 
                  ...rule.inputs[variableId], 
                  operator 
                } 
              } 
            }
          : rule
      );

      // Check if this is the last row and operator is being set
      const isLastRow = ruleId === prev.rules[prev.rules.length - 1].id;
      const currentRule = prev.rules.find(rule => rule.id === ruleId);
      const hasInputValue = currentRule?.inputs[variableId]?.value?.trim() !== '';

      // If it's the last row, has input value, and operator is being set, add a new row
      if (isLastRow && hasInputValue && operator) {
        const newRule: DecisionRule = {
          id: `rule${Date.now()}`,
          inputs: prev.inputs.reduce((acc, input) => ({ ...acc, [input.id]: { value: '', operator: '==' } }), {}),
          outputs: prev.outputs.reduce((acc, output) => ({ ...acc, [output.id]: '' }), {})
        };
        
        return {
          ...prev,
          rules: [...updatedRules, newRule]
        };
      }

      return {
        ...prev,
        rules: updatedRules
      };
    });
  };

  const handleVariableNameChange = (type: 'input' | 'output', variableId: string, name: string) => {
    setDecisionTable(prev => ({
      ...prev,
      [type === 'input' ? 'inputs' : 'outputs']: prev[type === 'input' ? 'inputs' : 'outputs'].map((variable: any) => 
        variable.id === variableId ? { ...variable, name } : variable
      )
    }));
  };

  const handleColumnMove = (type: 'input' | 'output', columnId: string, direction: 'left' | 'right') => {
    setDecisionTable(prev => {
      const columns = [...prev[type === 'input' ? 'inputs' : 'outputs']];
      const currentIndex = columns.findIndex((col: any) => col.id === columnId);
      const newIndex = direction === 'left' ? currentIndex - 1 : currentIndex + 1;
      
      if (newIndex >= 0 && newIndex < columns.length) {
        [columns[currentIndex], columns[newIndex]] = [columns[newIndex], columns[currentIndex]];
        return { ...prev, [type === 'input' ? 'inputs' : 'outputs']: columns };
      }
      return prev;
    });
  };

  const handleColumnDelete = (type: 'input' | 'output', columnId: string) => {
    setDecisionTable(prev => ({
      ...prev,
      [type === 'input' ? 'inputs' : 'outputs']: prev[type === 'input' ? 'inputs' : 'outputs'].filter((col: any) => col.id !== columnId),
        rules: prev.rules.map(rule => ({
          ...rule,
          [type === 'input' ? 'inputs' : 'outputs']: Object.fromEntries(
            Object.entries(rule[type === 'input' ? 'inputs' : 'outputs']).filter(([key]) => key !== columnId)
          )
        }))
    }));
  };

  const handleColumnEdit = (type: 'input' | 'output', columnId: string) => {
    const column = decisionTable[type === 'input' ? 'inputs' : 'outputs'].find((col: any) => col.id === columnId);
    
    console.log('🔍 Column Edit Debug:');
    console.log('Edit Type:', type);
    console.log('Edit ColumnId:', columnId);
    console.log('Found Column:', column);
    
    setColumnModal({
      visible: true,
      type,
      mode: 'edit',
      columnId
    });
    // Set form values after the modal is shown
    setTimeout(() => {
      form.setFieldsValue({
        ...column,
        variableName: column?.variableName || ''
      });
    }, 0);
  };

  const handleColumnAdd = (type: 'input' | 'output') => {
    setColumnModal({
      visible: true,
      type,
      mode: 'new'
    });
    // Reset form fields after the modal is shown
    setTimeout(() => {
      form.resetFields();
    }, 0);
  };

  const handleColumnSave = (values: any) => {
    const { type, mode, columnId } = columnModal;
    
    console.log('🔍 Column Save Debug:');
    console.log('Mode:', mode);
    console.log('Type:', type);
    console.log('ColumnId:', columnId);
    console.log('Values:', values);
    console.log('Current columns before save:', decisionTable[type === 'input' ? 'inputs' : 'outputs']);
    
    if (mode === 'new') {
      const newColumn = {
        id: `new_${Date.now()}`,
        name: values.name,
        type: values.type,
        variableName: values.variableName || '',
        allowedValues: values.allowedValues || [],
        customProperties: values.customProperties || {}
      };
      
      console.log('🆕 Creating new column:', newColumn);
      
      setDecisionTable(prev => ({
        ...prev,
        [type === 'input' ? 'inputs' : 'outputs']: [...prev[type === 'input' ? 'inputs' : 'outputs'], newColumn],
        rules: prev.rules.map(rule => ({
          ...rule,
          [type === 'input' ? 'inputs' : 'outputs']: { 
            ...rule[type === 'input' ? 'inputs' : 'outputs'], 
            [newColumn.id]: type === 'input' ? { value: '', operator: '==' } : '' 
          }
        }))
      }));
    } else {
      console.log('✏️ Editing existing column:', columnId);
      console.log('✏️ New values:', values);
      
      setDecisionTable(prev => {
        const updatedColumns = prev[type === 'input' ? 'inputs' : 'outputs'].map((col: any) => 
          col.id === columnId 
            ? { 
                ...col, 
                ...values
              }
            : col
        );
        
        console.log('✏️ Updated columns:', updatedColumns);
        
        return {
          ...prev,
          [type === 'input' ? 'inputs' : 'outputs']: updatedColumns
        };
      });
    }
    
    setColumnModal({ visible: false, type: 'input', mode: 'new' });
    // Reset fields after modal is closed
    setTimeout(() => {
      form.resetFields();
    }, 100);
    
    console.log('✅ Column save completed, modal closed');
  };

  const handleSave = async () => {
    console.log('🔍 DMN Save Debug Information:');
    
    try {
      // Convert decision table to DMN XML using the parser
      console.log('🔄 Generating DMN XML...');
      const dmnXml = generateDmn(decisionTable, modelName || 'Decision');
      
      if (!dmnXml || dmnXml.trim() === '') {
        console.error('❌ DMN XML generation failed - empty result');
        message.error('Failed to generate DMN XML');
        return;
      }
      
      if (modelId) {
        console.log('💾 Saving to server...');
        // Save to server using the model source hook
        const result = await saveModelSource(modelId, dmnXml, `${modelName}.dmn`);
        
        console.log('📡 Save result:', result);
        
        if (result && result.success) {
          console.log('✅ Save successful');
          message.success('Decision table saved successfully');
          onSave?.(decisionTable);
        } else {
          console.error('❌ Save failed:', result?.error || 'Unknown error');
          message.error(result?.error || 'Failed to save decision table');
        }
      } else {
        console.log('💾 Local save only (no modelId provided)');
        // Local save only
        onSave?.(decisionTable);
        message.success('Decision table saved locally');
      }
    } catch (error) {
      console.error('❌ Save error:', error);
      message.error('Failed to save decision table');
    }
  };

  const handleExport = () => {
    try {
      // Generate DMN XML from current decision table
      const { generateDmnXml } = require('@/shared/utils/dmnParser');
      const xmlContent = generateDmnXml(decisionTable, modelName || 'Decision Table');
      
      // Create blob from XML content
      const blob = new Blob([xmlContent], { type: 'application/xml' });
      
      // Create download link
      const url = window.URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.download = `${modelName || 'decision-table'}.dmn`;
      
      // Trigger download
      document.body.appendChild(link);
      link.click();
      document.body.removeChild(link);
      
      // Clean up
      window.URL.revokeObjectURL(url);
      
      message.success(`Downloaded: ${link.download}`);
      
      // Also call the onExport callback if provided
      onExport?.(decisionTable);
    } catch (error) {
      console.error('❌ Export error:', error);
      message.error('Failed to export decision table');
    }
  };

  const handleDeployDmn = async () => {
    setIsDeploying(true);

    try {
      // Filter out the auto-add empty row (last row that's completely empty)
      const actualRules = decisionTable.rules.filter(rule => {
        const hasInputValue = Object.values(rule.inputs).some(val => 
          val && typeof val === 'object' && val.value && val.value.trim() !== ''
        );
        const hasOutputValue = Object.values(rule.outputs).some(val => 
          val && typeof val === 'string' && val.trim() !== ''
        );
        return hasInputValue || hasOutputValue;
      });

      // Check if we have at least one complete rule
      if (actualRules.length === 0) {
        message.warning('Cannot deploy: Please add at least one complete rule to the decision table.');
        setIsDeploying(false);
        return;
      }

      // Generate DMN XML from current decision table
      const dmnXml = generateDmn(decisionTable, modelName || 'Decision');
      
      if (!dmnXml || dmnXml.trim() === '') {
        message.error('Failed to generate DMN XML for deployment');
        setIsDeploying(false);
        return;
      }

      // Deploy to Flowable
      const result = await deploy(modelName || 'decision', dmnXml);

      if (result.success) {
        message.success('Deploy DMN successfully');
        console.log('Deploy DMN result:', result);
        onDeploy?.(result);
      } else {
        message.error(`Deploy DMN failed: ${result.error}`);
      }
    } catch (error) {
      console.error('Deploy DMN error:', error);
      message.error(`Deploy DMN failed: ${error instanceof Error ? error.message : 'Unknown error'}`);
    } finally {
      setIsDeploying(false);
    }
  };

  const handleValidate = () => {
    // Basic validation logic
    const hasEmptyRules = decisionTable.rules.some(rule => 
      Object.values(rule.inputs).every(val => !val) && 
      Object.values(rule.outputs).every(val => !val)
    );
    
    if (hasEmptyRules) {
      message.warning('Some rules are empty. Please fill in the decision logic.');
    } else {
      message.success('Decision table is valid');
    }
  };

  // Add horizontal scroll with mouse wheel
  useEffect(() => {
    const container = tableContainerRef.current;
    if (!container) return;

    const handleWheel = (e: WheelEvent) => {
      // Check if the container has horizontal scroll
      if (e.shiftKey || container.scrollWidth > container.clientWidth * 1.5) {
        e.preventDefault();
        container.scrollLeft += e.deltaY;
      }
    };

    container.addEventListener('wheel', handleWheel, { passive: false });
    return () => container.removeEventListener('wheel', handleWheel);
  }, [decisionTable.inputs.length, decisionTable.outputs.length]);

  // Add keyboard shortcut for Ctrl+S to save
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key === 's') {
        e.preventDefault();
        handleSave();
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [decisionTable, modelId, modelName, saveModelSource, generateDmn, onSave]);

  // Navigation handlers
  const handleBreadcrumbClick = (path: string) => {
    switch (path) {
      case 'models':
        router.push('/');
        break;
      case 'app':
        router.push('/');
        break;
      default:
        break;
    }
  };

  const hitPolicyMenu = {
    items: hitPolicyOptions.map(option => ({
      key: option.value,
      label: (
        <div>
          <div style={{ fontWeight: 'bold' }}>{option.label}</div>
          <div style={{ fontSize: '12px', color: '#666' }}>{option.description}</div>
        </div>
      )
    })),
    onClick: ({ key }: { key: string }) => handleHitPolicyChange(key as any)
  };

  const toolbarMenu = {
    items: [
      {
        key: 'add-input',
        icon: <PlusOutlined />,
        onClick: handleAddInput,
        label: 'Add Input'
      },
      {
        key: 'add-output',
        icon: <PlusOutlined />,
        onClick: handleAddOutput,
        label: 'Add Output'
      },
      {
        key: 'add-rule',
        icon: <PlusOutlined />,
        onClick: handleAddRule,
        label: 'Add Rule'
      }
    ]
  };

  return (
    <div style={{ 
      height: '100vh', 
      backgroundColor: '#f5f5f5',
      display: 'flex',
      flexDirection: 'column'
    }}>
      <style jsx>{`
        @keyframes fadeIn {
          from { opacity: 0; transform: translateY(-10px); }
          to { opacity: 1; transform: translateY(0); }
        }
      `}</style>
      {/* Header */}
      <div style={{
        backgroundColor: '#ffffff',
        borderBottom: '1px solid #e8e8e8',
        padding: '12px 24px',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'space-between'
      }}>
        {/* Left: Logo and Breadcrumbs */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '16px' }}>
          <div style={{ display: 'flex', alignItems: 'center', gap: '8px' }}>
            <div style={{
              width: '24px',
              height: '24px',
              backgroundColor: '#ff4d4f',
              borderRadius: '4px',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              color: 'white',
              fontSize: '12px',
              fontWeight: 'bold'
            }}>
              ↑
            </div>
            <span style={{ fontSize: '16px', fontWeight: '600', color: '#262626' }}>
              Flowable DESIGN
            </span>
          </div>

          <div style={{ display: 'flex', alignItems: 'center', gap: '8px', color: '#8c8c8c' }}>
            <span 
              style={{ cursor: 'pointer', color: '#1890ff' }}
              onClick={() => handleBreadcrumbClick('models')}
            >
              All Models
            </span>
            <span>/</span>
            <span 
              style={{ cursor: 'pointer', color: '#1890ff' }}
              onClick={() => handleBreadcrumbClick('app')}
            >
{modelName}
            </span>
          </div>

          <div style={{
            display: 'flex',
            alignItems: 'center',
            gap: '4px',
            padding: '4px 8px',
            backgroundColor: '#f5f5f5',
            borderRadius: '4px',
            border: '1px solid #d9d9d9'
          }}>
            <div style={{
              width: '12px',
              height: '12px',
              backgroundColor: '#1890ff',
              borderRadius: '2px',
              display: 'flex',
              alignItems: 'center',
              justifyContent: 'center',
              color: 'white',
              fontSize: '8px'
            }}>
              ⚡
            </div>
            <span style={{ fontSize: '12px' }}>{modelName}</span>
            <Button type="text" size="small" icon={<PlusOutlined />} />
          </div>
        </div>

        {/* Center: Search */}
        <div style={{ flex: 1, maxWidth: '400px', margin: '0 24px' }}>
          <Input
            placeholder="Search for apps, models and more"
            prefix={<span style={{ color: '#8c8c8c', fontSize: '12px' }}>Ctrl + K</span>}
            style={{ width: '100%' }}
          />
        </div>

        {/* Right: Navigation */}
        <div style={{ display: 'flex', alignItems: 'center', gap: '16px' }}>
          <div style={{ display: 'flex', gap: '8px' }}>
            <Button type="text" size="small">Overview</Button>
            <Button type="text" size="small">Models</Button>
            <Button type="text" size="small" style={{ color: '#ff4d4f', borderBottom: '2px solid #ff4d4f' }}>
              Editing
            </Button>
          </div>
          <Button type="text" icon={<UserOutlined />} />
        </div>
      </div>

      {/* Main Content */}
      <div style={{ flex: 1, display: 'flex', overflow: 'auto' }}>
        {/* Central Editor Area */}
        <div style={{ flex: 1, backgroundColor: '#ffffff', position: 'relative' }}>
          {/* Toolbar */}
          <div style={{
            padding: '12px 16px',
            borderBottom: '1px solid #e8e8e8',
            display: 'flex',
            alignItems: 'center',
            gap: '8px'
          }}>
            <Tooltip title="Save">
              <Button 
                type="text" 
                icon={<SaveOutlined />} 
                onClick={handleSave}
                loading={saveLoading}
              />
            </Tooltip>
            <Tooltip title="Deploy DMN">
              <Button 
                type="text" 
                icon={<CloudUploadOutlined />} 
                onClick={handleDeployDmn}
                loading={isDeploying}
                style={{ color: '#52c41a' }}
              />
            </Tooltip>
            <Tooltip title="Undo">
              <Button type="text" icon={<UndoOutlined />} />
            </Tooltip>
            <Tooltip title="Redo">
              <Button type="text" icon={<RedoOutlined />} />
            </Tooltip>
            <Tooltip title="Download">
              <Button type="text" icon={<DownloadOutlined />} onClick={handleExport} />
            </Tooltip>
            <Tooltip title="Copy">
              <Button type="text" icon={<EditOutlined />} />
            </Tooltip>
            <Tooltip title="Structure view">
              <Button type="text" icon={<EyeOutlined />} />
            </Tooltip>
            <Tooltip title="Refresh">
              <Button type="text" icon={<ReloadOutlined />} />
            </Tooltip>
            <Dropdown menu={toolbarMenu} trigger={['click']}>
              <Button type="text" icon={<PlusOutlined />} />
            </Dropdown>
            <Tooltip title="Validate">
              <Button type="text" icon={<QuestionCircleOutlined />} onClick={handleValidate} />
            </Tooltip>
          </div>

          {/* Decision Table Area */}
          <div style={{ padding: '20px' }}>
            {/* Hit Policy */}
            <div style={{ marginBottom: '16px' }}>
              <Dropdown menu={hitPolicyMenu} trigger={['click']}>
                <Button 
                  type="primary" 
                  style={{ 
                    backgroundColor: '#13c2c2', 
                    borderColor: '#13c2c2',
                    borderRadius: '4px'
                  }}
                >
                  Hit Policy: {hitPolicy}
                </Button>
              </Dropdown>
            </div>

            {/* Decision Table - Dynamic Grid */}
            <div style={{ 
              marginTop: '20px',
              marginBottom: '20px',
              width: '100%'
            }}>
              <div 
                ref={tableContainerRef}
                style={{ 
                  border: '1px solid #d9d9d9',
                  borderRadius: '4px',
                  backgroundColor: '#ffffff',
                  overflowX: 'auto',
                  overflowY: 'hidden',
                  width: '100%',
                  maxWidth: '100%',
                  scrollBehavior: 'smooth',
                  cursor: 'grab',
                  scrollbarWidth: 'thin',
                  scrollbarColor: '#d9d9d9 transparent',
                }}
                onMouseDown={()=>{if (tableContainerRef.current) {
                  tableContainerRef.current.style.cursor = 'grabbing';
                }
                }}
                onMouseUp={()=>{if (tableContainerRef.current) {
                  tableContainerRef.current.style.cursor = 'grab';
                }
                }}
                >
                <table style={{ 
                  borderCollapse: 'collapse',
                  fontSize: '14px',
                  width: 'max-content'
                }}>
                  <thead>
                    <tr>
                      {/* Input columns */}
                      {decisionTable.inputs.map((input, inputIndex) => (
                        <th key={input.id} style={{ 
                          border: '1px solid #d9d9d9', 
                          padding: '8px',
                          backgroundColor: '#fafafa',
                          position: 'relative',
                          minWidth: '250px',
                          width: '250px',
                          maxWidth: '250px'
                        }}>
                          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                            <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'flex-start' }}>
                              <span style={{ fontSize: '14px', fontWeight: '500', color: '#262626' }}>
                                {input.name || `Input ${inputIndex + 1}`}
                              </span>
                              <span style={{ fontSize: '12px', color: '#8c8c8c' }}>
                                {input.variableName || `input${inputIndex + 1}`}
                              </span>
                              <span style={{ 
                                fontSize: '10px', 
                                color: '#1890ff', 
                                backgroundColor: '#f0f8ff', 
                                padding: '2px 6px', 
                                borderRadius: '3px',
                                marginTop: '2px'
                              }}>
                                {getInputType(input.id).toUpperCase()}
                              </span>
                            </div>
                            <Dropdown 
                              menu={{ items: getColumnContextMenu('input', input.id, inputIndex, decisionTable.inputs.length) }}
                              trigger={['click']}
                            >
                              <Button type="text" size="small" icon={<DownOutlined />} style={{ padding: '0', minWidth: 'auto' }} />
                            </Dropdown>
                          </div>
                        </th>
                      ))}
                      {/* Output columns */}
                      {decisionTable.outputs.map((output, outputIndex) => (
                        <th key={output.id} style={{ 
                          border: '1px solid #d9d9d9', 
                          padding: '8px',
                          backgroundColor: '#e6f7ff',
                          position: 'relative',
                          minWidth: '250px',
                          width: '250px',
                          maxWidth: '250px'
                        }}>
                          <div style={{ display: 'flex', alignItems: 'center', justifyContent: 'space-between' }}>
                            <div style={{ display: 'flex', flexDirection: 'column', alignItems: 'flex-start' }}>
                              <span style={{ fontSize: '14px', fontWeight: '500', color: '#262626' }}>
                                {output.name || `Output ${outputIndex + 1}`}
                              </span>
                              <span style={{ fontSize: '12px', color: '#8c8c8c' }}>
                                {output.variableName || `output${outputIndex + 1}`}
                              </span>
                              <span style={{ 
                                fontSize: '10px', 
                                color: '#52c41a', 
                                backgroundColor: '#f6ffed', 
                                padding: '2px 6px', 
                                borderRadius: '3px',
                                marginTop: '2px'
                              }}>
                                {getOutputType(output.id).toUpperCase()}
                              </span>
                            </div>
                            <Dropdown 
                              menu={{ items: getColumnContextMenu('output', output.id, outputIndex, decisionTable.outputs.length) }}
                              trigger={['click']}
                            >
                              <Button type="text" size="small" icon={<DownOutlined />} style={{ padding: '0', minWidth: 'auto' }} />
                            </Dropdown>
                          </div>
                        </th>
                      ))}
                    </tr>
                  </thead>
                  <tbody>
                    {decisionTable.rules.map((rule, ruleIndex) => {
                      const isLastRow = ruleIndex === decisionTable.rules.length - 1;
                      return (
                        <tr key={rule.id} style={{
                          animation: isLastRow ? 'none' : 'fadeIn 0.3s ease-in',
                          cursor: 'context-menu'
                        }}
                        onContextMenu={(e) => {
                          e.preventDefault();
                          setContextMenu({
                            visible: true,
                            x: e.clientX,
                            y: e.clientY,
                            ruleId: rule.id,
                            ruleIndex: ruleIndex
                          });
                        }}>
                          {/* Input cells */}
                          {decisionTable.inputs.map((input, inputIndex) => (
                            <InputCell
                              key={input.id}
                              rule={rule}
                              input={input}
                              inputIndex={inputIndex}
                              isLastRow={isLastRow}
                              getInputType={getInputType}
                              getOperatorOptions={getOperatorOptions}
                              handleOperatorChange={handleOperatorChange}
                              handleCellChange={handleCellChange}
                            />
                          ))}
                          {/* Output cells */}
                          {decisionTable.outputs.map((output, outputIndex) => (
                            <OutputCell
                              key={output.id}
                              rule={rule}
                              output={output}
                              outputIndex={outputIndex}
                              isLastRow={isLastRow}
                              getOutputType={getOutputType}
                              handleCellChange={handleCellChange}
                            />
                          ))}
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        </div>

        {/* Right Sidebar */}
        <div style={{
          width: showSidebar ? '300px' : '40px',
          backgroundColor: '#fafafa',
          borderLeft: '1px solid #e8e8e8',
          display: 'flex',
          flexDirection: 'column',
          transition: 'width 0.3s ease'
        }}>
          {/* Sidebar Toggle */}
          <div style={{
            padding: '12px',
            borderBottom: '1px solid #e8e8e8',
            display: 'flex',
            justifyContent: 'center',
            alignItems: 'center'
          }}>
            <Button
              type="text"
              icon={<ShareAltOutlined />}
              onClick={() => setShowSidebar(!showSidebar)}
              style={{ color: '#8c8c8c' }}
            />
          </div>

          {showSidebar && (
            <div style={{ padding: '16px', flex: 1 }}>
              <h4 style={{ marginBottom: '16px' }}>Decision Properties</h4>
              
              <div style={{ marginBottom: '16px' }}>
                <label style={{ display: 'block', marginBottom: '4px', fontSize: '12px', color: '#666' }}>
                  Decision Name
                </label>
                <Input value="Decision Table" size="small" />
              </div>

              <div style={{ marginBottom: '16px' }}>
                <label style={{ display: 'block', marginBottom: '4px', fontSize: '12px', color: '#666' }}>
                  Decision Key
                </label>
                <Input value="decision-table" size="small" />
              </div>

              <div style={{ marginBottom: '16px' }}>
                <label style={{ display: 'block', marginBottom: '4px', fontSize: '12px', color: '#666' }}>
                  Hit Policy
                </label>
                <Select value={hitPolicy} size="small" style={{ width: '100%' }} onChange={handleHitPolicyChange}>
                  {hitPolicyOptions.map(option => (
                    <Option key={option.value} value={option.value}>
                      {option.label}
                    </Option>
                  ))}
                </Select>
              </div>

              <div style={{ marginBottom: '16px' }}>
                <label style={{ display: 'block', marginBottom: '4px', fontSize: '12px', color: '#666' }}>
                  Description
                </label>
                <Input.TextArea 
                  rows={3} 
                  placeholder="Enter decision description"
                  size="small"
                />
              </div>

              <div>
                <h5 style={{ marginBottom: '8px' }}>Input Variables</h5>
                {decisionTable.inputs.map(input => (
                  <div key={input.id} style={{ 
                    padding: '8px', 
                    backgroundColor: '#ffffff', 
                    border: '1px solid #e8e8e8',
                    borderRadius: '4px',
                    marginBottom: '4px'
                  }}>
                    <div style={{ fontSize: '12px', fontWeight: 'bold' }}>{input.name}</div>
                    <div style={{ fontSize: '10px', color: '#666' }}>Type: {input.type}</div>
                  </div>
                ))}
              </div>

              <div style={{ marginTop: '16px' }}>
                <h5 style={{ marginBottom: '8px' }}>Output Variables</h5>
                {decisionTable.outputs.map(output => (
                  <div key={output.id} style={{ 
                    padding: '8px', 
                    backgroundColor: '#ffffff', 
                    border: '1px solid #e8e8e8',
                    borderRadius: '4px',
                    marginBottom: '4px'
                  }}>
                    <div style={{ fontSize: '12px', fontWeight: 'bold' }}>{output.name}</div>
                    <div style={{ fontSize: '10px', color: '#666' }}>Type: {output.type}</div>
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>
      </div>

      {/* Column Modal */}
      <Modal
        title={`${columnModal.mode === 'new' ? 'New' : 'Edit'} ${columnModal.type}`}
        open={columnModal.visible}
        onCancel={() => setColumnModal({ visible: false, type: 'input', mode: 'new' })}
        footer={null}
        width={600}
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={handleColumnSave}
        >
          <Row gutter={16}>
            <Col span={12}>
              <Form.Item
                name="name"
                label="Label"
                rules={[{ required: true, message: 'Please enter column label' }]}
              >
                <Input placeholder="Enter column label" />
              </Form.Item>
            </Col>
            <Col span={12}>
              <Form.Item
                name="type"
                label="Variable type"
                rules={[{ required: true, message: 'Please select variable type' }]}
              >
                <Select placeholder="Select type">
                  <Option value="string">String</Option>
                  <Option value="number">Number</Option>
                  <Option value="boolean">Boolean</Option>
                  <Option value="date">Date</Option>
                  <Option value="collection">Collection</Option>
                </Select>
              </Form.Item>
            </Col>
          </Row>

          <Form.Item
            name="variableName"
            label="Variable Name"
            rules={[{ required: false }]}
          >
            <Input 
              placeholder="Enter variable name (optional)"
            />
          </Form.Item>

          <Form.Item
            name="allowedValues"
            label="Allowed values (optional)"
          >
            <Select
              mode="tags"
              placeholder="Enter allowed values"
              style={{ width: '100%' }}
            />
          </Form.Item>

          <Divider>Custom Properties</Divider>
          
          <Form.Item>
            <Button type="dashed" icon={<PlusOutlined />} style={{ width: '100%' }}>
              Add custom property
            </Button>
          </Form.Item>

          <Form.Item style={{ marginBottom: 0 }}>
            <Space style={{ width: '100%', justifyContent: 'flex-end' }}>
              <Button onClick={() => setColumnModal({ visible: false, type: 'input', mode: 'new' })}>
                Cancel
              </Button>
              <Button type="primary" htmlType="submit">
                Save
              </Button>
            </Space>
          </Form.Item>
        </Form>
      </Modal>

      {/* Context Menu for Rows */}
      {contextMenu.visible && (
        <Menu
          items={getRowContextMenu(contextMenu.ruleId, contextMenu.ruleIndex)}
          style={{
            position: 'fixed',
            top: contextMenu.y,
            left: contextMenu.x,
            zIndex: 1000
          }}
          onClick={() => setContextMenu({ ...contextMenu, visible: false })}
          onBlur={() => setContextMenu({ ...contextMenu, visible: false })}
        />
      )}

      {/* Close context menu when clicking elsewhere */}
      {contextMenu.visible && (
        <div
          style={{
            position: 'fixed',
            top: 0,
            left: 0,
            right: 0,
            bottom: 0,
            zIndex: 999
          }}
          onClick={() => setContextMenu({ ...contextMenu, visible: false })}
        />
      )}
    </div>
  );
};

export default DmnEditor;
