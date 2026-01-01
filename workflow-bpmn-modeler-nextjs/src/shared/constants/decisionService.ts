/**
 * Decision Service - Configuration & Constants
 */

import { DecisionServiceConfig } from '@/shared/types/decisionService';

// ============================================================================
// Configuration
// ============================================================================

export const DECISION_SERVICE_CONFIG: DecisionServiceConfig = {
  // Modal behavior
  modalWidth: 800,
  modalMaxHeight: 600,
  centerModal: true,
  destroyOnClose: true,

  // Search & Filter
  searchDebounceMs: 300,
  searchMinChars: 0,

  // Pagination
  pageSize: 20,
  maxResults: 100,

  // Reference format: 'internal' (#id), 'external' (modelId#id), 'full' (modelId:deploymentId#id)
  referenceFormat: 'internal',

  // Validation rules
  allowUndeployed: true, // Allow linking to draft tables
  requireCompatibleTypes: false, // Check input/output type compatibility
  preventCircularRefs: true, // Prevent circular dependencies
  validateOnSave: true, // Validate before persistence

  // UI preferences
  showMetadata: true,
  showDeploymentStatus: true,
  showModifiedDate: true,
  showVersion: true,

  // Features
  enableUnlink: true,
  enableChangeReference: true,
  enableValidation: true,
};

// ============================================================================
// UI Messages
// ============================================================================

export const MESSAGES = {
  // Success messages
  SUCCESS: {
    REFERENCE_LINKED: 'Decision table reference linked successfully',
    REFERENCE_UNLINKED: 'Decision table reference removed',
    REFERENCE_CHANGED: 'Reference updated successfully',
    DECISION_SAVED: 'Decision element saved',
  },

  // Error messages
  ERROR: {
    FETCH_TABLES_FAILED: 'Failed to fetch decision tables',
    LINK_REFERENCE_FAILED: 'Failed to link decision table reference',
    VALIDATION_FAILED: 'Reference validation failed',
    TABLE_NOT_FOUND: 'Selected decision table not found',
    PERMISSION_DENIED: 'You do not have permission to perform this action',
    NETWORK_ERROR: 'Network error. Please check your connection',
  },

  // Warning messages
  WARNING: {
    TABLE_NOT_DEPLOYED: 'Selected table is not deployed (draft)',
    INCOMPATIBLE_TYPES: 'Table may have incompatible input/output types',
    UNSAVED_CHANGES: 'You have unsaved changes',
  },

  // Info messages
  INFO: {
    NO_TABLES_AVAILABLE: 'No decision tables available',
    SELECT_TABLE_HELP: 'Select a decision table to link it to this decision',
    SEARCH_HELP: 'Search by table name or model name',
    FILTER_HELP: 'Filter by workspace, deployment status, etc.',
  },

  // Confirmation messages
  CONFIRM: {
    UNLINK_TABLE: 'Are you sure you want to unlink this decision table?',
    CHANGE_REFERENCE: 'This will replace the current reference. Continue?',
  },
};

// ============================================================================
// DOM Class Names
// ============================================================================

export const CSS_CLASSES = {
  MODAL: {
    CONTAINER: 'decision-table-modal',
    FILTERS: 'decision-table-filters',
    LIST: 'decision-table-list',
    ITEM: 'decision-table-item',
    ITEM_SELECTED: 'decision-table-item--selected',
    INFO_BOX: 'decision-table-info-box',
  },

  PANEL: {
    CONTAINER: 'decision-properties-panel',
    SECTION: 'decision-panel-section',
    FIELD: 'decision-panel-field',
    REFERENCE_BOX: 'decision-reference-box',
    REFERENCE_LINKED: 'decision-reference-box--linked',
    REFERENCE_UNLINKED: 'decision-reference-box--unlinked',
  },

  SIDEBAR: {
    CONTAINER: 'decision-service-sidebar',
    DIAGRAM_PANEL: 'diagram-properties-panel',
    DECISION_PANEL: 'decision-properties-panel',
  },
};

// ============================================================================
// DMN Constants
// ============================================================================

export const DMN = {
  // Namespaces
  NAMESPACES: {
    DMN: 'https://www.omg.org/spec/DMN/20191111/MODEL/',
    DMNDI: 'https://www.omg.org/spec/DMN/20191111/DMNDI/',
    DC: 'http://www.omg.org/spec/DMN/20180521/DC/',
    DI: 'http://www.omg.org/spec/DMN/20180521/DI/',
  },

  // Default namespace for Flowable
  DEFAULT_NAMESPACE: 'http://www.flowable.org/dmn',

  // Element types
  ELEMENT_TYPES: {
    DECISION_SERVICE: 'decisionService',
    DECISION: 'decision',
    BUSINESS_KNOWLEDGE_MODEL: 'businessKnowledgeModel',
    DECISION_TABLE: 'decisionTable',
    INVOCATION: 'invocation',
  },

  // Hit policies
  HIT_POLICIES: {
    UNIQUE: 'U', // Only one match
    ANY: 'A', // Any match (default)
    PRIORITY: 'P', // Matches ordered by priority
    FIRST: 'F', // First match
    RULE_ORDER: 'R', // In rule order
    COLLECT: 'C', // Collect all matches
  },

  // Built-in data types
  DATA_TYPES: [
    'string',
    'number',
    'boolean',
    'date',
    'time',
    'dateTime',
    'duration',
    'collection',
    'context',
  ],

  // Reference format patterns
  REFERENCE_PATTERNS: {
    INTERNAL: /^#([a-zA-Z0-9_-]+)$/,
    EXTERNAL: /^([a-zA-Z0-9_-]+)#([a-zA-Z0-9_-]+)$/,
    FULL: /^([a-zA-Z0-9_-]+):([a-zA-Z0-9_-]+)#([a-zA-Z0-9_-]+)$/,
  },
};

// ============================================================================
// API Configuration
// ============================================================================

export const API = {
  ENDPOINTS: {
    // Repository
    MODELS: '/repository/models',
    DECISIONS: '/repository/decisions',
    DECISION_TABLES: '/repository/decision-tables',

    // Validation
    VALIDATE_REFERENCE: '/repository/decisions/{id}/validate-reference',
    CHECK_DEPENDENCIES: '/repository/decisions/{id}/check-dependencies',
  },

  // Query parameters for filtering decision tables
  QUERY_PARAMS: {
    CATEGORY: 'dmn',
    SORT_BY: 'lastUpdateTime',
    ORDER: 'desc',
    PAGE_SIZE: 20,
  },

  // Timeouts
  TIMEOUT_MS: 30000,
  RETRY_ATTEMPTS: 3,
  RETRY_DELAY_MS: 1000,
};

// ============================================================================
// Feature Flags
// ============================================================================

export const FEATURES = {
  // Decision Table Reference Linking
  DECISION_TABLE_LINKING: process.env.NEXT_PUBLIC_FEATURE_DECISION_TABLE_LINKING !== 'false',

  // Advanced features
  MULTIPLE_REFERENCES: process.env.NEXT_PUBLIC_FEATURE_MULTIPLE_REFERENCES === 'true',
  VARIABLE_MAPPING: process.env.NEXT_PUBLIC_FEATURE_VARIABLE_MAPPING === 'true',
  TYPE_CHECKING: process.env.NEXT_PUBLIC_FEATURE_TYPE_CHECKING === 'true',
  DEPENDENCY_GRAPH: process.env.NEXT_PUBLIC_FEATURE_DEPENDENCY_GRAPH === 'true',

  // Governance
  APPROVAL_WORKFLOW: process.env.NEXT_PUBLIC_FEATURE_APPROVAL_WORKFLOW === 'true',
  CHANGE_HISTORY: process.env.NEXT_PUBLIC_FEATURE_CHANGE_HISTORY === 'true',
  AUDIT_LOGGING: process.env.NEXT_PUBLIC_FEATURE_AUDIT_LOGGING === 'true',
};

// ============================================================================
// Validation Rules
// ============================================================================

export const VALIDATION_RULES = {
  // Decision element validation
  DECISION: {
    MIN_NAME_LENGTH: 1,
    MAX_NAME_LENGTH: 255,
    REQUIRE_DOCUMENTATION: false,
  },

  // Reference validation
  REFERENCE: {
    REQUIRE_DEPLOYED: false,
    REQUIRE_COMPATIBLE_TYPES: false,
    PREVENT_CIRCULAR: true,
    MAX_NESTING_DEPTH: 10,
  },

  // Decision table validation
  TABLE: {
    REQUIRE_INPUTS: true,
    REQUIRE_OUTPUTS: true,
    MIN_INPUTS: 0,
    MIN_OUTPUTS: 1,
    MAX_COLUMNS: 50,
    MAX_ROWS: 1000,
  },
};

// ============================================================================
// Defaults
// ============================================================================

export const DEFAULTS = {
  // Default diagram namespace
  DIAGRAM_NAMESPACE: 'http://www.flowable.org/dmn',

  // Default decision element properties
  DECISION: {
    NAME: 'New Decision',
    DOCUMENTATION: '',
  },

  // Default sorting
  SORT: {
    FIELD: 'lastUpdateTime' as const,
    ORDER: 'desc' as const,
  },

  // Default filters
  FILTERS: {
    WORKSPACE: 'all',
    DEPLOYMENT: 'all', // 'deployed' | 'draft' | 'all'
    SEARCH: '',
  },
};

// ============================================================================
// Keyboard Shortcuts
// ============================================================================

export const KEYBOARD_SHORTCUTS = {
  SAVE: { key: 's', ctrl: true, meta: true },
  ESCAPE: { key: 'Escape' },
  ENTER: { key: 'Enter' },
  DELETE: { key: 'Delete' },
  SELECT_DECISION_TABLE: { key: 'l', ctrl: true, meta: true },
};

// ============================================================================
// Performance & Caching
// ============================================================================

export const PERFORMANCE = {
  // Cache durations (milliseconds)
  CACHE_DURATION_MS: {
    DECISION_TABLES: 5 * 60 * 1000, // 5 minutes
    DECISION_ELEMENT: 2 * 60 * 1000, // 2 minutes
    VALIDATION: 10 * 60 * 1000, // 10 minutes
  },

  // Debounce delays
  DEBOUNCE_MS: {
    SEARCH: 300,
    FILTER: 300,
    SAVE: 1000,
  },

  // Virtualization (for large lists)
  LIST: {
    VIRTUALIZE_THRESHOLD: 100,
    ITEM_HEIGHT: 64,
  },
};

// ============================================================================
// Help & Documentation
// ============================================================================

export const HELP_URLS = {
  DECISION_SERVICE: 'https://docs.flowable.com/decision-service',
  DECISION_TABLE_REFERENCE: 'https://docs.flowable.com/decision-table-reference',
  DMN_MODELING: 'https://docs.flowable.com/dmn-modeling',
  VARIABLE_MAPPING: 'https://docs.flowable.com/variable-mapping',
};

// ============================================================================
// Logging & Analytics
// ============================================================================

export const ANALYTICS = {
  // Event names for tracking
  EVENTS: {
    REFERENCE_SELECTED: 'decision_table_reference_selected',
    REFERENCE_LINKED: 'decision_table_reference_linked',
    REFERENCE_UNLINKED: 'decision_table_reference_unlinked',
    MODAL_OPENED: 'select_table_modal_opened',
    MODAL_CLOSED: 'select_table_modal_closed',
    SEARCH_PERFORMED: 'decision_table_search_performed',
    TABLE_FILTERED: 'decision_table_filtered',
  },

  // Enable/disable analytics
  ENABLED: process.env.NEXT_PUBLIC_ANALYTICS_ENABLED !== 'false',
};

// ============================================================================
// Logging Levels
// ============================================================================

export enum LogLevel {
  DEBUG = 'debug',
  INFO = 'info',
  WARN = 'warn',
  ERROR = 'error',
}

export const LOG_CONFIG = {
  LEVEL: (process.env.NEXT_PUBLIC_LOG_LEVEL as LogLevel) || LogLevel.INFO,
  ENABLED: process.env.NEXT_PUBLIC_LOGGING_ENABLED !== 'false',
};
