/**
 * Chat Types
 *
 * TypeScript types mirroring the backend SSE event DTOs
 * and chat UI state.
 */

// ============================================================================
// SSE Event Types (mirror backend dto/sse_event.go)
// ============================================================================

export type SSEEventType =
  | 'thinking'
  | 'action_started'
  | 'action_completed'
  | 'validating'
  | 'persisting'
  | 'graph_updated'
  | 'clarification'
  | 'error'
  | 'done';

export interface SSEEvent {
  type: SSEEventType;
  step?: string;
  message?: string;

  // Action-level fields
  action?: string;
  index?: number;
  total?: number;
  status?: string;

  // Payload carries the final result or graph data
  payload?: ModifyGraphResult;
}

// ============================================================================
// API Types (mirror backend dto/graph_command.go)
// ============================================================================

export interface CompletionRequest {
  decision_id: string;
  conversation_id: string;
  user_message: string;
}

export interface ActionSummary {
  action: string;
  parameters: Record<string, unknown>;
  status: string; // success, failed, skipped
  error?: string;
  reasoning?: string;
}

export interface ModifyGraphResult {
  decision_id: string;
  new_graph?: unknown; // DecisionGraph from backend
  success: boolean;

  // Clarification flow
  needs_clarification?: boolean;
  question?: string;
  options?: string[];
  context?: string;

  // Validation flow
  validation_error?: string;
  validation_warnings?: string[];

  // Action tracking
  actions_executed?: ActionSummary[];
  execution_time_ms?: number;
}

// ============================================================================
// Chat UI Types
// ============================================================================

export type MessageRole = 'user' | 'assistant';

export interface ChatMessage {
  id: string;
  role: MessageRole;
  content: string;
  timestamp: number;

  // For assistant messages: streaming progress
  isStreaming?: boolean;
  streamEvents?: SSEEvent[];

  // Final result (only for assistant messages that succeed)
  result?: ModifyGraphResult;

  // Error (only for failed assistant messages)
  error?: string;
}

export type StreamingPhase =
  | 'idle'
  | 'connecting'
  | 'thinking'
  | 'executing'
  | 'validating'
  | 'persisting'
  | 'done'
  | 'error';

export interface StreamingState {
  phase: StreamingPhase;
  message: string;
  currentAction?: string;
  actionIndex?: number;
  actionTotal?: number;
}
