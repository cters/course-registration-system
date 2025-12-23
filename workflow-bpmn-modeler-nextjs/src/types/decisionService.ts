/**
 * Decision Service DMN Editor - Type Definitions
 * Comprehensive types for Decision Table Reference selection flow
 */

// ============================================================================
// Core Decision Elements
// ============================================================================

export interface DecisionElement {
  id: string;
  name: string;
  type: 'decision' | 'businessKnowledgeModel' | 'invocation';
  documentation?: string;
  
  // References
  decisionTableRef?: string;
  businessKnowledgeRef?: string;
  invocationRef?: string;
  
  // Dependencies
  requiredDecisions?: string[]; // IDs of required decisions
  requiredInputs?: string[];
  requiredOutputs?: string[];
  
  // Metadata
  createdDate?: string;
  modifiedDate?: string;
}

export interface DiagramInfo {
  id: string;
  name: string;
  documentation?: string;
  namespace?: string;
  createdDate?: string;
  modifiedDate?: string;
}

// ============================================================================
// Decision Table Information
// ============================================================================

export interface DecisionTableInfo {
  // Core identification
  id: string;
  name: string;
  key?: string;
  
  // Model reference
  modelId: string;
  modelName: string;
  version: number;
  
  // Deployment status
  deploymentId?: string;
  isDeployed: boolean;
  
  // Metadata
  lastUpdateTime?: string;
  lastUpdateBy?: string;
  createdTime?: string;
  
  // Organization
  tenantId?: string;
  workspace?: string;
  
  // Classification
  category?: string;
  tags?: string[];
  
  // Structure (optional)
  inputs?: {
    id: string;
    name: string;
    type: string;
    variable?: string;
  }[];
  outputs?: {
    id: string;
    name: string;
    type: string;
    variable?: string;
  }[];
}

export interface DecisionTableReference {
  id: string;
  name: string;
  modelId: string;
  modelName: string;
  href: string; // DMN reference format
  lastModified?: string;
  isDeployed?: boolean;
}

// ============================================================================
// Panel Properties
// ============================================================================

export interface DecisionServicePropertiesPanelProps {
  diagramInfo: DiagramInfo;
  onUpdate?: (updates: Partial<DiagramInfo>) => void;
  loading?: boolean;
}

export interface DecisionPropertiesPanelProps {
  element: DecisionElement;
  linkedTable?: DecisionTableReference;
  onUpdate: (updates: Partial<DecisionElement>) => void;
  onOpenTableSelector: () => void;
  onUnlinkTable: () => void;
  loading?: boolean;
}

// ============================================================================
// Modal Properties
// ============================================================================

export interface SelectDecisionTableModalProps {
  visible: boolean;
  onFinish: (selection: DecisionTableInfo) => void;
  onCancel: () => void;
  currentSelection?: string;
  availableTables?: DecisionTableInfo[];
  loading?: boolean;
}

// ============================================================================
// Reference Management
// ============================================================================

export interface ReferenceLink {
  decisionId: string;
  decisionName: string;
  tableId: string;
  tableName: string;
  modelId: string;
  href: string;
  createdDate: string;
  modifiedDate: string;
}

export enum ReferenceStatus {
  LINKED = 'LINKED',
  NOT_LINKED = 'NOT_LINKED',
  INVALID = 'INVALID',
  INCOMPATIBLE = 'INCOMPATIBLE',
}

export interface ReferenceValidation {
  status: ReferenceStatus;
  isValid: boolean;
  errors: string[];
  warnings: string[];
  compatible: boolean;
  suggestion?: string;
}

// ============================================================================
// State Management
// ============================================================================

export interface DecisionServiceEditorState {
  // Selection
  selectedElement: DecisionElement | null;
  selectedElementType: 'diagram' | 'decision' | 'none';
  
  // Table linking
  linkedTable: DecisionTableReference | undefined;
  availableTables: DecisionTableInfo[];
  
  // UI State
  showTableSelector: boolean;
  sidebarContent: 'diagram' | 'decision' | 'none';
  
  // Loading
  loading: boolean;
  tablesFetching: boolean;
  
  // Changes
  hasUnsavedChanges: boolean;
  pendingChanges: Map<string, any>;
}

export interface CanvasState {
  zoom: number;
  offset: { x: number; y: number };
  selectedNodeId: string | null;
  isPanning: boolean;
}

// ============================================================================
// API Responses
// ============================================================================

export interface FetchDecisionTablesResponse {
  data: DecisionTableInfo[];
  total: number;
  page: number;
  pageSize: number;
}

export interface UpdateDecisionResponse {
  success: boolean;
  data?: DecisionElement;
  error?: string;
}

export interface ValidateReferenceResponse {
  valid: boolean;
  validation: ReferenceValidation;
}

// ============================================================================
// Error Handling
// ============================================================================

export enum ReferenceError {
  TABLE_NOT_FOUND = 'ERR_TABLE_NOT_FOUND',
  INCOMPATIBLE_TYPES = 'ERR_INCOMPATIBLE_TYPES',
  CIRCULAR_REFERENCE = 'ERR_CIRCULAR_REFERENCE',
  MODEL_NOT_DEPLOYED = 'ERR_NOT_DEPLOYED',
  PERMISSION_DENIED = 'ERR_PERMISSION',
  NETWORK_ERROR = 'ERR_NETWORK',
  INVALID_FORMAT = 'ERR_INVALID_FORMAT',
  UNKNOWN = 'ERR_UNKNOWN',
}

export interface ReferenceErrorContext {
  error: ReferenceError;
  message: string;
  details?: any;
  recovery?: string;
}

// ============================================================================
// Events & Actions
// ============================================================================

export enum EditorAction {
  SELECT_DECISION = 'SELECT_DECISION',
  OPEN_TABLE_SELECTOR = 'OPEN_TABLE_SELECTOR',
  SELECT_TABLE = 'SELECT_TABLE',
  UNLINK_TABLE = 'UNLINK_TABLE',
  UPDATE_DECISION = 'UPDATE_DECISION',
  SAVE_DECISION = 'SAVE_DECISION',
  VALIDATE_REFERENCE = 'VALIDATE_REFERENCE',
  FETCH_TABLES = 'FETCH_TABLES',
}

export interface EditorEvent {
  action: EditorAction;
  payload?: any;
  timestamp: Date;
}

// ============================================================================
// Configuration
// ============================================================================

export interface DecisionServiceConfig {
  // Modal behavior
  modalWidth: number;
  modalMaxHeight: number;
  centerModal: boolean;
  destroyOnClose: boolean;
  
  // Search & Filter
  searchDebounceMs: number;
  searchMinChars: number;
  
  // Pagination
  pageSize: number;
  maxResults: number;
  
  // Reference format
  referenceFormat: 'internal' | 'external' | 'full';
  
  // Validation rules
  allowUndeployed: boolean;
  requireCompatibleTypes: boolean;
  preventCircularRefs: boolean;
  validateOnSave: boolean;
  
  // UI preferences
  showMetadata: boolean;
  showDeploymentStatus: boolean;
  showModifiedDate: boolean;
  showVersion: boolean;
  
  // Features
  enableUnlink: boolean;
  enableChangeReference: boolean;
  enableValidation: boolean;
}

// ============================================================================
// Hooks
// ============================================================================

export interface UseDecisionServiceState {
  state: DecisionServiceEditorState;
  dispatch: (action: EditorEvent) => void;
  
  // Selection
  selectElement: (element: DecisionElement) => void;
  deselectElement: () => void;
  
  // Table operations
  selectTable: (table: DecisionTableInfo) => void;
  unlinkTable: () => void;
  changeTableReference: (table: DecisionTableInfo) => void;
  
  // Modal control
  openTableSelector: () => void;
  closeTableSelector: () => void;
  
  // Data fetching
  fetchAvailableTables: () => Promise<void>;
  validateReference: (tableId: string) => Promise<ReferenceValidation>;
  
  // Persistence
  saveChanges: () => Promise<boolean>;
  resetChanges: () => void;
}

export interface UseDecisionTableSearch {
  tables: DecisionTableInfo[];
  loading: boolean;
  
  search: (query: string) => void;
  filterByWorkspace: (workspace: string) => void;
  filterByDeployment: (deployed: boolean) => void;
  sort: (field: keyof DecisionTableInfo, order: 'asc' | 'desc') => void;
}

// ============================================================================
// DMN XML / Serialization
// ============================================================================

export interface DMNReference {
  id: string;
  href: string;
  type: 'internal' | 'external';
}

export interface DMNDecisionElement {
  id: string;
  name: string;
  documentation?: string;
  decisionTable?: DMNReference | { embedded: true };
  requiredDecisions?: string[];
}

// ============================================================================
// Analytics & Tracking
// ============================================================================

export interface ReferenceChangeEvent {
  decisionId: string;
  previousTableId?: string;
  newTableId: string;
  timestamp: Date;
  userId?: string;
  changeType: 'create' | 'update' | 'delete';
}
