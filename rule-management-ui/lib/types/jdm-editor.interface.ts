/**
 * JDM Editor Interface Contract
 * 
 * This file defines the TypeScript interfaces for integrating jdm-editor
 * into the Decision Management UI. It establishes a clear contract:
 * - JSON in (via value prop)
 * - JSON out (via onChange callback)
 * - External validation (via validation prop)
 * - Controlled component pattern
 */

// Import types from jdm-editor first (before using them)
import type {
  DecisionNode,
  DecisionEdge,
  DecisionGraphType,
} from '@gorules/jdm-editor';

// Re-export for convenience
export type {
  DecisionNode,
  DecisionEdge,
  DecisionGraphType,
} from '@gorules/jdm-editor';

/**
 * ============================================================================
 * DECISION GRAPH TYPES (from jdm-editor)
 * ============================================================================
 * 
 * These types represent the Zen Engine compatible JSON that jdm-editor
 * produces and consumes. All decision definitions are stored in this format.
 * 
 * DecisionNode: Individual node in the decision graph
 * DecisionEdge: Connection between nodes
 * DecisionGraphType: Complete graph structure
 */

/**
 * ============================================================================
 * JDM EDITOR WRAPPER PROPS
 * ============================================================================
 * 
 * Props passed to JdmEditorWrapper component
 * Implements controlled component pattern
 */

export interface JdmEditorWrapperProps {
  /**
   * Current decision definition (JSON)
   * Must be a valid DecisionGraphType with nodes and edges
   * This is the "input" to the editor
   */
  value: DecisionGraphType;

  /**
   * Called whenever editor content changes
   * Receives the updated DecisionGraphType
   * This is the "output" from the editor
   */
  onChange: (value: DecisionGraphType) => void;

  /**
   * Disable editing when true
   * Useful when: decision is published, API is loading, validation is in progress
   */
  disabled?: boolean;

  /**
   * Optional: Custom node types if jdm-editor supports them
   */
  components?: CustomNodeType[];

  /**
   * Optional: Callback when editor finishes loading
   */
  onReady?: () => void;

  /**
   * Optional: Callback for editor errors
   */
  onError?: (error: Error) => void;

  /**
   * Optional: ID for debugging/testing
   */
  id?: string;
}

/**
 * Custom node type if extending jdm-editor
 */
export interface CustomNodeType {
  id: string;
  name: string;
  component: React.ComponentType<any>;
}

/**
 * ============================================================================
 * VALIDATION INTERFACE
 * ============================================================================
 * 
 * External validation triggered by container components
 * NOT internal to jdm-editor
 */

/**
 * Single validation error for a decision
 */
export interface ValidationError {
  /**
   * Which part of the decision failed validation
   * Examples: "definitions[0].inputs", "edges[1]", "root"
   */
  field: string;

  /**
   * Human-readable error message
   * Examples: "Missing required input", "Invalid syntax in expression"
   */
  message: string;

  /**
   * Machine-readable error code for i18n or error categorization
   * Examples: "MISSING_INPUT", "INVALID_SYNTAX", "CIRCULAR_DEPENDENCY"
   */
  code: string;

  /**
   * Severity level
   */
  severity: 'error' | 'warning';

  /**
   * Optional: Context data for error display
   * Examples: { nodeId: "node-1", inputName: "age" }
   */
  context?: Record<string, any>;
}

/**
 * Validation result returned from backend API
 */
export interface ValidationResult {
  /**
   * Is the decision valid and ready to publish?
   */
  valid: boolean;

  /**
   * All validation errors found
   */
  errors: ValidationError[];

  /**
   * Non-blocking warnings (informational)
   */
  warnings?: ValidationError[];

  /**
   * Timestamp of when validation occurred
   */
  validatedAt?: Date;
}

/**
 * ============================================================================
 * DECISION EDITOR CONTAINER INTEGRATION
 * ============================================================================
 * 
 * How the DecisionEditorContainer uses jdm-editor with validation
 */

export interface DecisionEditorContainerState {
  /**
   * Current definition being edited
   */
  definition: DecisionGraphType;

  /**
   * Has the definition changed since last save?
   */
  isDirty: boolean;

  /**
   * Validation state
   */
  validation: {
    /**
     * List of validation errors
     */
    errors: ValidationError[];

    /**
     * Is validation currently running?
     */
    isValidating: boolean;

    /**
     * When was the last validation?
     */
    lastValidatedAt?: Date;
  };

  /**
   * UI state
   */
  ui: {
    /**
     * Is the editor disabled?
     */
    editorDisabled: boolean;

    /**
     * Is a save operation in progress?
     */
    isSaving: boolean;

    /**
     * Is a publish operation in progress?
     */
    isPublishing: boolean;
  };
}

/**
 * ============================================================================
 * EDITOR PANEL PROPS (Container integration)
 * ============================================================================
 * 
 * Props passed from DecisionEditorContainer to DecisionEditorPanel
 * DecisionEditorPanel then passes value/onChange to JdmEditorWrapper
 */

export interface DecisionEditorPanelProps {
  /**
   * Current decision definition JSON
   */
  definition: DecisionGraphType;

  /**
   * Validation errors to display in sidebar
   */
  validationErrors?: ValidationError[];

  /**
   * Non-blocking warnings
   */
  validationWarnings?: ValidationError[];

  /**
   * Is validation currently running?
   * Shows loading state in validation sidebar
   */
  isValidating?: boolean;

  /**
   * Has definition changed since last save?
   * Affects button states (Save/Discard)
   */
  isDirty?: boolean;

  /**
   * Is editor disabled?
   * Passed to JdmEditorWrapper
   */
  disabled?: boolean;

  /**
   * Is save operation in progress?
   * Disables save button, shows loading state
   */
  isSaving?: boolean;

  /**
   * Is publish operation in progress?
   * Disables publish button, shows loading state
   */
  isPublishing?: boolean;

  /**
   * Called when editor content changes
   * Bubbled from JdmEditorWrapper → DecisionEditorPanel → DecisionEditorContainer
   */
  onChange: (definition: DecisionGraphType) => void;

  /**
   * Called when user clicks "Save Draft"
   */
  onSave: () => Promise<void>;

  /**
   * Called when user clicks "Publish"
   */
  onPublish: () => Promise<void>;

  /**
   * Called when user clicks "Discard Changes"
   */
  onDiscard?: () => void;

  /**
   * Called when user clicks "View History"
   */
  onViewHistory?: () => void;
}

/**
 * ============================================================================
 * VALIDATION WORKFLOW INTERFACE
 * ============================================================================
 * 
 * How validation is triggered and integrated
 */

export interface ValidationWorkflow {
  /**
   * Called from DecisionEditorContainer when definition changes
   * 
   * Workflow:
   * 1. User edits in jdm-editor
   * 2. onChange fires, updates store
   * 3. Debounced (1s) validation trigger
   * 4. validateDecision() called
   * 5. API request sent: POST /api/decisions/validate
   * 6. Response updates store.validation
   * 7. ValidationSidebar re-renders with errors
   */
  validateDecision: (definition: DecisionGraphType) => Promise<ValidationResult>;

  /**
   * Called before user can publish
   * Same as validateDecision but blocking
   */
  validateBeforePublish: (definition: DecisionGraphType) => Promise<ValidationResult>;

  /**
   * Called when leaving editor without saving
   * Checks for unsaved changes (isDirty)
   */
  hasUnsavedChanges: (isDirty: boolean) => boolean;

  /**
   * Called to clear validation errors
   * Useful when user starts editing after error
   */
  clearValidationErrors: () => void;
}

/**
 * ============================================================================
 * ZUSTAND STORE STATE (Partial - Editor relevant)
 * ============================================================================
 * 
 * State structure in decisionStore for editor
 */

export interface DecisionEditorStoreSlice {
  // Draft management
  draft: {
    id?: string;
    metadata: {
      name: string;
      description: string;
      status: 'active' | 'inactive';
    };
    definition: DecisionGraphType;
    originalDefinition?: DecisionGraphType;
    isDirty: boolean;
  } | null;

  setDraftDefinition: (definition: DecisionGraphType) => void;

  // Validation
  validation: {
    errors: ValidationError[];
    warnings: ValidationError[];
    isValidating: boolean;
    lastValidatedAt?: Date;
  };

  validateDecision: () => Promise<void>;
  setValidationErrors: (errors: ValidationError[]) => void;
  clearValidationErrors: () => void;

  // Publish state
  publishState: {
    isPublishing: boolean;
    publishedAt?: Date;
    publishedVersion?: string;
  };

  publishDecision: (decisionId: string) => Promise<void>;
}

/**
 * ============================================================================
 * API CONTRACTS
 * ============================================================================
 * 
 * Request/Response shapes for validation and publish endpoints
 */

export interface ValidateDecisionRequest {
  /**
   * Decision definition to validate
   */
  definition: DecisionGraphType;

  /**
   * Decision metadata (optional, for context)
   */
  metadata?: {
    name: string;
    description: string;
    status: 'active' | 'inactive';
  };

  /**
   * Optional: validation context (strict, lenient, etc.)
   */
  context?: 'draft' | 'publish';
}

export interface ValidateDecisionResponse {
  /**
   * Is the decision valid?
   */
  valid: boolean;

  /**
   * All errors found
   */
  errors: ValidationError[];

  /**
   * Non-blocking warnings
   */
  warnings?: ValidationError[];

  /**
   * Server timestamp
   */
  validatedAt: string; // ISO datetime
}

export interface PublishDecisionRequest {
  /**
   * Definition to publish
   */
  definition: DecisionGraphType;

  /**
   * Metadata at time of publish
   */
  metadata: {
    name: string;
    description: string;
    status: 'active' | 'inactive';
  };
}

export interface PublishDecisionResponse {
  /**
   * Was publish successful?
   */
  published: boolean;

  /**
   * New version identifier
   */
  version: string;

  /**
   * When was it published?
   */
  publishedAt: string; // ISO datetime

  /**
   * Who published it?
   */
  publishedBy: string;

  /**
   * Decision ID
   */
  decisionId: string;
}

/**
 * ============================================================================
 * USAGE EXAMPLE
 * ============================================================================
 * 
 * How to use these interfaces in your components
 */

/**
 * JdmEditorWrapper usage:
 * 
 * const JdmEditorWrapper: React.FC<JdmEditorWrapperProps> = ({
 *   value,
 *   onChange,
 *   disabled
 * }) => {
 *   return (
 *     <JdmConfigProvider>
 *       <DecisionGraph
 *         value={value}
 *         onChange={onChange}
 *         disabled={disabled}
 *       />
 *     </JdmConfigProvider>
 *   );
 * };
 */

/**
 * DecisionEditorContainer usage:
 * 
 * const handleEditorChange = (newDefinition: DecisionGraphType) => {
 *   setDraftDefinition(newDefinition);  // Update store
 *   // Auto-validate in 1s (debounced)
 *   validateDebounced.current?.();
 * };
 * 
 * const result = await decisionApiClient.validateDecision({
 *   definition: draft.definition,
 *   context: 'draft'
 * });
 * 
 * setValidationErrors(result.errors);
 */

/**
 * DecisionEditorPanel usage:
 * 
 * <DecisionEditorPanel
 *   definition={draft.definition}
 *   validationErrors={validation.errors}
 *   isValidating={validation.isValidating}
 *   isDirty={draft.isDirty}
 *   onChange={handleEditorChange}
 *   onSave={handleSaveDraft}
 *   onPublish={handlePublish}
 * />
 */

/**
 * Rendering JdmEditorWrapper inside DecisionEditorPanel:
 * 
 * <DecisionEditorPanel {...props}>
 *   <JdmEditorWrapper
 *     value={definition}
 *     onChange={onChange}
 *     disabled={disabled || isSaving || isPublishing}
 *   />
 *   <ValidationSidebar
 *     errors={validationErrors}
 *     isValidating={isValidating}
 *   />
 * </DecisionEditorPanel>
 */

/**
 * ============================================================================
 * VALIDATION FLOW EXAMPLE
 * ============================================================================
 */

/**
 * 1. User edits in jdm-editor
 *    jdm-editor onChange() → handleEditorChange()
 * 
 * 2. setDraftDefinition(newDef)
 *    Store: draft.definition = newDef, isDirty = true
 * 
 * 3. Debounced validation trigger (1s after last edit)
 *    validateDecision() called
 * 
 * 4. API request:
 *    POST /api/decisions/validate {
 *      definition: newDef,
 *      context: 'draft'
 *    }
 * 
 * 5. API response:
 *    {
 *      valid: true/false,
 *      errors: [...],
 *      warnings: [...]
 *    }
 * 
 * 6. setValidationErrors(response.errors)
 *    Store: validation.errors = response.errors
 * 
 * 7. ValidationSidebar re-renders
 *    Shows error list or green checkmark
 * 
 * 8. User clicks "Publish"
 *    Final validation with context: 'publish'
 *    If valid: POST /api/decisions/{id}/publish
 *    If invalid: Show error modal, prevent publish
 */

/**
 * ============================================================================
 * TYPE SAFETY GUIDELINES
 * ============================================================================
 */

/**
 * ✅ DO: Use these types for function signatures
 * function handleEditorChange(def: DecisionGraphType): void { }
 * 
 * ✅ DO: Use these types for state
 * const [validation, setValidation] = useState<ValidationResult>()
 * 
 * ✅ DO: Type component props
 * interface MyComponentProps extends JdmEditorWrapperProps { }
 * 
 * ❌ DON'T: Use any
 * const definition: any = {...}  // ❌ Loses type safety
 * 
 * ❌ DON'T: Cast away from these types
 * const def = definition as Record<string, any>  // ❌ Type narrowing lost
 * 
 * ✅ DO: Use type guards
 * if (isDecisionGraphType(value)) { }
 */

export function isDecisionGraphType(value: any): value is DecisionGraphType {
  return (
    typeof value === 'object' &&
    value !== null &&
    Array.isArray(value.nodes) &&
    Array.isArray(value.edges)
  );
}

export function isValidationError(value: any): value is ValidationError {
  return (
    typeof value === 'object' &&
    value !== null &&
    typeof value.field === 'string' &&
    typeof value.message === 'string' &&
    typeof value.code === 'string'
  );
}

/**
 * ============================================================================
 * SUMMARY
 * ============================================================================
 * 
 * Contract between UI and jdm-editor:
 * 
 * INPUT:  DecisionGraphType (JSON)
 * OUTPUT: DecisionGraphType (JSON)
 * VALIDATION: External (via DecisionEditorContainer)
 * PATTERN: Controlled component
 * 
 * Validation Flow:
 * Edit → Debounce → Validate (API) → Display Errors → Save/Publish
 * 
 * Key Interfaces:
 * - JdmEditorWrapperProps: value in, onChange out
 * - ValidationError: validation result structure
 * - ValidationResult: API response structure
 * - DecisionEditorStoreSlice: Zustand state for editor
 */
