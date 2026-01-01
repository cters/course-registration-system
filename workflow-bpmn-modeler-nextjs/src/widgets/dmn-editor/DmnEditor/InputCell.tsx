import React from 'react';
import { Input, Select, Tooltip, DatePicker } from 'antd';
import { CalendarOutlined } from '@ant-design/icons';
import dayjs from 'dayjs';

const { Option } = Select;

interface DecisionRule {
  id: string;
  inputs: { [key: string]: { value: string; operator: string } };
  outputs: { [key: string]: string };
  description?: string;
}

interface InputCellProps {
  rule: DecisionRule;
  input: {
    id: string;
    name: string;
    type: string;
    expression?: string;
    variableName?: string;
    allowedValues?: string[];
    customProperties?: { [key: string]: string };
  };
  inputIndex: number;
  isLastRow: boolean;
  getInputType: (inputId: string) => string;
  getOperatorOptions: (type: string) => Array<{ value: string; label: string }>;
  handleOperatorChange: (ruleId: string, variableId: string, operator: string) => void;
  handleCellChange: (ruleId: string, type: 'input' | 'output', variableId: string, value: string) => void;
}

const InputCell: React.FC<InputCellProps> = React.memo(({ 
  rule, 
  input, 
  inputIndex,
  isLastRow, 
  getInputType, 
  getOperatorOptions,
  handleOperatorChange,
  handleCellChange
}) => {
  const inputType = getInputType(input.id);
  const inputValue = rule.inputs[input.id]?.value || '';
  const operatorValue = rule.inputs[input.id]?.operator || '==';

  return (
    <td style={{ 
      border: '1px solid #d9d9d9', 
      padding: '8px',
      backgroundColor: isLastRow ? '#f8f9fa' : '#fafafa',
      height: '40px',
      position: 'relative',
      minWidth: '250px',
      width: '250px',
      maxWidth: '250px'
    }}>
      <div style={{ display: 'flex', alignItems: 'center', gap: '6px', width: '100%' }}>
        <Tooltip title={`Available operators for ${inputType} type`}>
          <Select
            value={operatorValue}
            size="small"
            style={{ width: '100px', fontSize: '12px' }}
            onChange={(value) => handleOperatorChange(rule.id, input.id, value)}
            styles={{
              popup: {
                root: {
                  maxHeight: '300px', 
                  overflowY: 'auto',
                  zIndex: 9999
                }
              }
            }}
            getPopupContainer={() => document.body}
            placement="bottomLeft"
            dropdownAlign={{
              points: ['tl', 'bl'],
              offset: [0, 4],
              overflow: {
                adjustX: true,
                adjustY: true
              }
            }}
          >
            {getOperatorOptions(inputType).map(op => (
              <Option key={op.value} value={op.value}>
                {op.label}
              </Option>
            ))}
          </Select>
        </Tooltip>
        {inputType.toLowerCase() === 'boolean' ? (
          <Select
            value={inputValue || undefined}
            onChange={(value) => handleCellChange(rule.id, 'input', input.id, value || '')}
            placeholder={isLastRow ? "Select value..." : "–"}
            allowClear
            size="small"
            style={{ 
              flex: 1,
              fontSize: '12px'
            }}
            getPopupContainer={(trigger) => trigger.parentNode as HTMLElement}
          >
            <Option value="-">– (any)</Option>
            <Option value="true">true</Option>
            <Option value="false">false</Option>
          </Select>
        ) : inputType.toLowerCase() === 'date' ? (
          <DatePicker
            value={inputValue && inputValue !== '-' ? dayjs(inputValue, 'YYYY-MM-DD') : null}
            onChange={(date) => handleCellChange(rule.id, 'input', input.id, date ? date.format('YYYY-MM-DD') : '')}
            placeholder={isLastRow ? "Select date..." : "–"}
            size="small"
            style={{ 
              flex: 1,
              fontSize: '12px'
            }}
            suffixIcon={<CalendarOutlined style={{ color: '#1890ff', cursor: 'pointer' }} />}
            getPopupContainer={() => document.body}
            format="YYYY-MM-DD"
            allowClear
            showToday
            picker="date"
            changeOnBlur
            styles={{
              popup: {
                root: {
                  zIndex: 10000
                }
              }
            }}
            placement="bottomLeft"
          />
        ) : input.allowedValues && input.allowedValues.length > 0 ? (
          <Select
            value={inputValue || undefined}
            onChange={(value) => handleCellChange(rule.id, 'input', input.id, value || '')}
            placeholder={isLastRow ? "Select value..." : "–"}
            allowClear
            size="small"
            style={{ 
              flex: 1,
              fontSize: '12px'
            }}
            getPopupContainer={(trigger) => trigger.parentNode as HTMLElement}
          >
            <Option value="-">– (any)</Option>
            {input.allowedValues.map(val => (
              <Option key={val} value={val}>
                {val}
              </Option>
            ))}
          </Select>
        ) : (
          <Input
            value={inputValue}
            onChange={(e) => {
              let value = e.target.value;
              // ✅ Auto-quote string values (if type is string and value is not empty/dash/quoted)
              if (inputType.toLowerCase() === 'string' && value && value !== '-' && !value.startsWith('"') && !value.endsWith('"')) {
                value = `"${value}"`;
              }
              handleCellChange(rule.id, 'input', input.id, value);
            }}
            placeholder={isLastRow ? "Type to add new rule... (use '-' for any)" : "–"}
            style={{ 
              border: isLastRow ? '1px solid #d9d9d9' : 'none', 
              backgroundColor: isLastRow ? '#ffffff' : 'transparent', 
              flex: 1,
              fontSize: '12px',
              borderRadius: isLastRow ? '4px' : '0'
            }}
            size="small"
          />
        )}
        {isLastRow && inputIndex === 0 && (
          <div style={{
            position: 'absolute',
            top: '2px',
            right: '8px',
            fontSize: '10px',
            color: '#8c8c8c',
            fontStyle: 'italic'
          }}>
            Auto-add
          </div>
        )}
      </div>
    </td>
  );
}, (prevProps, nextProps) => {
  // Custom comparison function
  return (
    prevProps.rule.id === nextProps.rule.id &&
    prevProps.input.id === nextProps.input.id &&
    prevProps.input.type === nextProps.input.type && // Check if type changed
    prevProps.rule.inputs[prevProps.input.id]?.value === nextProps.rule.inputs[nextProps.input.id]?.value &&
    prevProps.rule.inputs[prevProps.input.id]?.operator === nextProps.rule.inputs[nextProps.input.id]?.operator &&
    prevProps.isLastRow === nextProps.isLastRow
  );
});

InputCell.displayName = 'InputCell';

export default InputCell;
