import React from 'react';
import { Input, Select, DatePicker } from 'antd';
import { CalendarOutlined } from '@ant-design/icons';
import dayjs from 'dayjs';

const { Option } = Select;

interface DecisionRule {
  id: string;
  inputs: { [key: string]: { value: string; operator: string } };
  outputs: { [key: string]: string };
  description?: string;
}

interface OutputCellProps {
  rule: DecisionRule;
  output: {
    id: string;
    name: string;
    type: string;
    expression?: string;
    variableName?: string;
    allowedValues?: string[];
    customProperties?: { [key: string]: string };
  };
  outputIndex: number;
  isLastRow: boolean;
  getOutputType: (outputId: string) => string;
  handleCellChange: (ruleId: string, type: 'input' | 'output', variableId: string, value: string) => void;
}

const OutputCell: React.FC<OutputCellProps> = React.memo(({ 
  rule, 
  output, 
  outputIndex,
  isLastRow, 
  getOutputType,
  handleCellChange
}) => {
  const outputType = getOutputType(output.id);
  const outputValue = rule.outputs[output.id] || '';

  return (
    <td style={{ 
      border: '1px solid #d9d9d9', 
      padding: '8px',
      backgroundColor: isLastRow ? '#f8f9fa' : '#ffffff',
      height: '40px',
      position: 'relative',
      minWidth: '250px',
      width: '250px',
      maxWidth: '250px'
    }}>
      {outputType.toLowerCase() === 'boolean' ? (
        <Select
          value={outputValue || undefined}
          onChange={(value) => handleCellChange(rule.id, 'output', output.id, value || '')}
          placeholder={isLastRow ? "Select value..." : "–"}
          allowClear
          size="small"
          style={{ 
            width: '100%',
            fontSize: '12px'
          }}
          getPopupContainer={(trigger) => trigger.parentNode as HTMLElement}
        >
          <Option value="-">– (not applicable)</Option>
          <Option value="true">true</Option>
          <Option value="false">false</Option>
        </Select>
      ) : outputType.toLowerCase() === 'date' ? (
        <DatePicker
          value={outputValue && outputValue !== '-' ? dayjs(outputValue, 'YYYY-MM-DD') : null}
          onChange={(date) => handleCellChange(rule.id, 'output', output.id, date ? date.format('YYYY-MM-DD') : '')}
          placeholder={isLastRow ? "Select date..." : "–"}
          size="small"
          style={{ 
            width: '100%',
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
          dropdownAlign={{
            points: ['tl', 'bl'],
            offset: [0, 4],
            overflow: {
              adjustX: true,
              adjustY: false
            }
          }}
        />
      ) : output.allowedValues && output.allowedValues.length > 0 ? (
        <Select
          value={outputValue || undefined}
          onChange={(value) => handleCellChange(rule.id, 'output', output.id, value || '')}
          placeholder={isLastRow ? "Select value..." : "–"}
          allowClear
          size="small"
          style={{ 
            width: '100%',
            fontSize: '12px'
          }}
          getPopupContainer={(trigger) => trigger.parentNode as HTMLElement}
        >
          <Option value="-">– (not applicable)</Option>
          {output.allowedValues.map(val => (
            <Option key={val} value={val}>
              {val}
            </Option>
          ))}
        </Select>
      ) : (
        <Input
          value={outputValue}
          onChange={(e) => {
            let value = e.target.value;
            // ✅ Auto-quote string values (if type is string and value is not empty/dash/quoted)
            if (outputType.toLowerCase() === 'string' && value && value !== '-' && !value.startsWith('"') && !value.endsWith('"')) {
              value = `"${value}"`;
            }
            handleCellChange(rule.id, 'output', output.id, value);
          }}
          placeholder={isLastRow ? "Type to add new rule... (use '-' for not applicable)" : "–"}
          style={{ 
            border: isLastRow ? '1px solid #d9d9d9' : 'none', 
            backgroundColor: isLastRow ? '#ffffff' : 'transparent', 
            width: '100%',
            fontSize: '12px',
            borderRadius: isLastRow ? '4px' : '0'
          }}
          size="small"
        />
      )}
      {isLastRow && outputIndex === 0 && (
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
    </td>
  );
}, (prevProps, nextProps) => {
  // Custom comparison function
  return (
    prevProps.rule.id === nextProps.rule.id &&
    prevProps.output.id === nextProps.output.id &&
    prevProps.output.type === nextProps.output.type && // Check if type changed
    prevProps.rule.outputs[prevProps.output.id] === nextProps.rule.outputs[nextProps.output.id] &&
    prevProps.isLastRow === nextProps.isLastRow
  );
});

OutputCell.displayName = 'OutputCell';

export default OutputCell;
