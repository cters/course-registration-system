# DMN Editor - Date Format Implementation

## Mô tả (Description)
Khi người dùng chọn ngày trong DMN editor, giá trị được lưu vào XML với format `date:toDate("yyyy-MM-dd")` theo chuẩn FEEL (Friendly Enough Expression Language) của DMN.

**Lưu ý:** Chỉ áp dụng wrapper cho **INPUT columns** có type = `date`. Output columns giữ nguyên plain text.

## Cách hoạt động (How it works)

### 1. Lưu trữ date trong UI
**Files: `src/components/DmnEditor/InputCell.tsx` và `src/components/DmnEditor/OutputCell.tsx`**

Date values được lưu trữ ở format `YYYY-MM-DD`:
- Khi user chọn date: `date.format('YYYY-MM-DD')` → `"2025-11-27"`
- Khi hiển thị: `dayjs(inputValue, 'YYYY-MM-DD')` → Parse từ string

### 2. Generate XML với date:toDate()
**File: `src/utils/dmnParser.ts`**

Hàm `generateRulesXml()` xử lý date values:
- Kiểm tra type của **INPUT column** có phải là `date` không
- Nếu value match format `YYYY-MM-DD`, wrap với `date:toDate("...")`
- **Output columns**: Giữ nguyên plain text, không wrap
- String và numeric columns không bị ảnh hưởng

**Ví dụ XML được generate:**
```xml
<rule id="rule1">
  <inputEntry><text>&gt;= date:toDate("2025-11-29")</text></inputEntry>
  <inputEntry><text>&lt; date:toDate("2025-11-30")</text></inputEntry>
  <outputEntry><text>true</text></outputEntry>
</rule>
```

### 3. Parse XML khi load
**File: `src/utils/dmnParser.ts`**

Hàm `getValueFromText()` extract date values:
- Detect pattern: `date:toDate("YYYY-MM-DD")`
- Extract date string: `"2025-11-27"`
- Trả về plain string để UI có thể hiển thị

**Ví dụ parsing:**
- Input: `>= date:toDate("2025-11-29")`
- Output: `"2025-11-29"`

## Các thay đổi code (Code Changes)

### InputCell.tsx & OutputCell.tsx
```typescript
// Trước:
onChange={(date) => handleCellChange(rule.id, 'input', input.id, date ? date.valueOf().toString() : '')}
value={inputValue ? (typeof inputValue === 'string' && !isNaN(Number(inputValue)) ? dayjs(Number(inputValue)) : dayjs(inputValue)) : null}

// Sau:
onChange={(date) => handleCellChange(rule.id, 'input', input.id, date ? date.format('YYYY-MM-DD') : '')}
value={inputValue ? dayjs(inputValue, 'YYYY-MM-DD') : null}
```

### dmnParser.ts - generateRulesXml()
```typescript
function generateRulesXml(rules: DmnRule[], inputs: DmnInput[], outputs: DmnOutput[]): string {
  return rules.map(rule => {
    const inputEntries = Object.entries(rule.inputs).map(([inputId, input]) => {
      const operator = input.operator || '==';
      const value = input.value || '';
      
      // Find the corresponding input definition to check its type
      const inputDef = inputs.find(inp => inp.id === inputId);
      const isDateType = inputDef?.type?.toLowerCase() === 'date';
      
      // If it's a date and has a value, wrap it with date:toDate()
      let formattedValue = value;
      if (isDateType && value.trim() && value.match(/^\d{4}-\d{2}-\d{2}$/)) {
        formattedValue = `date:toDate("${value}")`;
      }
      
      const entryText = value.trim() ? `${operator} ${formattedValue}` : '';
      return `<inputEntry><text>${escapeXml(entryText)}</text></inputEntry>`;
    }).join('');
    
    // Output entries - keep as plain text (no wrapper)
    const outputEntries = Object.entries(rule.outputs).map(([outputId, output]) => {
      const outputText = output || '';
      return `<outputEntry><text>${escapeXml(outputText)}</text></outputEntry>`;
    }).join('');
    
    // ...
  });
}
```

### dmnParser.ts - getValueFromText()
```typescript
function getValueFromText(text: string): string {
  let value = text.trim();
  
  // Remove operators
  value = value.replace(/^(==|!=|<=|>=|<|>|in|not in|any|not any)\s*/i, '');
  
  // Extract date từ date:toDate("...")
  const dateToDateMatch = value.match(/^date:toDate\s*\(\s*[\"']([^\"']+)[\"']\s*\)$/);
  if (dateToDateMatch) {
    return dateToDateMatch[1]; // Return "2025-11-27"
  }
  
  // Remove quotes nếu có
  value = value.replace(/^[\"']|[\"']$/g, '');
  
  return value;
}
```

## Kết quả (Results)

### ✅ Save (Lưu)
User chọn date `2025-11-29` trong **INPUT column**:
- Internal state: `"2025-11-29"`
- XML output: `>= date:toDate("2025-11-29")`

User chọn date trong **OUTPUT column**:
- Internal state: `"2025-12-31"`
- XML output: `2025-12-31` (plain text, không wrap)

### ✅ Load (Tải)
DMN file có `>= date:toDate("2025-11-29")`:
- XML input: `>= date:toDate("2025-11-29")`
- Internal state: `"2025-11-29"`
- UI: DatePicker hiển thị 29/11/2025

### ✅ Tương thích với operators
- `>= date:toDate("2025-11-29")`
- `< date:toDate("2025-11-30")`
- `== date:toDate("2025-01-01")`

### ✅ Không ảnh hưởng đến các type khác
- String columns: `"John Doe"` (không wrap)
- Number columns: `1000` (không wrap)
- Boolean columns: `true` (không wrap)

## Test Cases

✅ Date input với operator `==`  
✅ Date input với operator `>=`  
✅ Date output values  
✅ String values không bị wrap  
✅ Parse lại XML đúng format  
✅ Multiple rules với mixed types  

## Files Changed
1. ✅ `src/components/DmnEditor/InputCell.tsx`
2. ✅ `src/components/DmnEditor/OutputCell.tsx`
3. ✅ `src/utils/dmnParser.ts`

## Tương thích DMN
Format `date:toDate("yyyy-MM-dd")` tuân theo chuẩn FEEL (Friendly Enough Expression Language) của DMN 1.2+, có thể sử dụng với các DMN engines như:
- Flowable
- Camunda
- Drools

**Đặc điểm:**
- **Input columns** với type `date`: Sử dụng `date:toDate()` để đảm bảo date comparison đúng
- **Output columns**: Giữ plain text để linh hoạt hơn trong việc xử lý output
