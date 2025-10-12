# Vue.js to Next.js Dependency Mapping

## Original Vue.js Dependencies

### Core Dependencies
- `vue: ^2.6.10` → **React 18** (already included in Next.js)
- `element-ui: ^2.12.0` → **Ant Design (antd)** - Modern React UI library
- `bpmn-js: ^7.2.1` → **bpmn-js: ^7.2.1** - Same library, works with React
- `xcrud: 0.4.1` → **Custom React hooks** or **React Query/TanStack Query**

### Development Dependencies
- `@vue/cli-service: ^4.4.6` → **Next.js build system** (already included)
- `vue-template-compiler: ^2.6.11` → **TypeScript compiler** (already included)
- `sass: ^1.26.10` → **sass** (installed)
- `sass-loader: ^9.0.2` → **Next.js built-in support** (already included)

## Key Changes Required

### 1. UI Framework Migration
- **Element UI** → **Ant Design**
  - `el-button` → `Button`
  - `el-tooltip` → `Tooltip`
  - `el-upload` → `Upload`
  - `el-container` → `Layout`
  - `el-header` → `Layout.Header`
  - `el-main` → `Layout.Content`
  - `el-aside` → `Layout.Sider`
  - `el-form` → `Form`
  - `el-form-item` → `Form.Item`
  - `el-input` → `Input`
  - `el-select` → `Select`
  - `el-option` → `Select.Option`

### 2. State Management
- **Vue reactive data** → **React useState/useReducer**
- **Vue computed** → **React useMemo**
- **Vue watch** → **React useEffect**

### 3. Lifecycle Methods
- **Vue mounted** → **React useEffect with empty dependency array**
- **Vue beforeDestroy** → **React useEffect cleanup function**

### 4. Event Handling
- **Vue @click** → **React onClick**
- **Vue @change** → **React onChange**
- **Vue $emit** → **React props/callbacks**

### 5. Template Syntax
- **Vue v-if** → **React conditional rendering**
- **Vue v-for** → **React map()**
- **Vue v-model** → **React controlled components**
- **Vue :prop** → **React prop={value}**

### 6. Styling
- **Vue scoped styles** → **CSS Modules or styled-components**
- **Vue lang="scss"** → **Next.js SCSS support**

## Additional React/Next.js Dependencies Added
- `antd` - UI component library
- `@ant-design/icons` - Icon library
- `lucide-react` - Additional icons
- `sass` - SCSS support

## Migration Strategy
1. Convert Vue components to React functional components
2. Replace Element UI with Ant Design components
3. Convert Vue reactive data to React hooks
4. Adapt Vue lifecycle methods to React useEffect
5. Convert Vue template syntax to JSX
6. Migrate SCSS styles to work with Next.js
7. Adapt bpmn-js integration for React
