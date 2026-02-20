/**
 * Chat Store
 *
 * Zustand store for AI chat panel state:
 * - Messages list (user + assistant)
 * - Streaming state (current phase, progress)
 * - Conversation tracking
 * - Panel open/close
 *
 * Pattern: cc-skill-frontend-patterns (Zustand slice)
 * Pattern: react-ui-patterns (loading/error/empty states)
 */

import { create } from 'zustand';
import {
  streamCompletion,
  generateConversationId,
} from '@/lib/api/agentApiClient';
import type {
  ChatMessage,
  SSEEvent,
  StreamingState,
  ModifyGraphResult,
} from '@/lib/types/chat.types';

interface ChatStore {
  // Panel state
  isOpen: boolean;
  togglePanel: () => void;
  openPanel: () => void;
  closePanel: () => void;

  // Conversation
  conversationId: string;
  messages: ChatMessage[];
  resetConversation: () => void;

  // Streaming
  isStreaming: boolean;
  streamingState: StreamingState;
  abortController: AbortController | null;

  // Actions
  sendMessage: (decisionId: string, message: string) => void;
  cancelStream: () => void;

  // Graph update callback (set by DecisionEditorContainer)
  onGraphUpdated: ((result: ModifyGraphResult) => void) | null;
  setOnGraphUpdated: (cb: ((result: ModifyGraphResult) => void) | null) => void;
}

export const useChatStore = create<ChatStore>()((set, get) => ({
  // Panel
  isOpen: false,
  togglePanel: () => set((s) => ({ isOpen: !s.isOpen })),
  openPanel: () => set({ isOpen: true }),
  closePanel: () => set({ isOpen: false }),

  // Conversation
  conversationId: generateConversationId(),
  messages: [],
  resetConversation: () =>
    set({
      messages: [],
      conversationId: generateConversationId(),
      isStreaming: false,
      streamingState: { phase: 'idle', message: '' },
      abortController: null,
    }),

  // Streaming
  isStreaming: false,
  streamingState: { phase: 'idle', message: '' },
  abortController: null,

  // Graph update callback
  onGraphUpdated: null,
  setOnGraphUpdated: (cb) => set({ onGraphUpdated: cb }),

  // Send message
  sendMessage: (decisionId: string, message: string) => {
    const state = get();
    if (state.isStreaming) return; // prevent double-send

    const userMsg: ChatMessage = {
      id: `msg-${Date.now()}-user`,
      role: 'user',
      content: message,
      timestamp: Date.now(),
    };

    const assistantMsg: ChatMessage = {
      id: `msg-${Date.now()}-assistant`,
      role: 'assistant',
      content: '',
      timestamp: Date.now(),
      isStreaming: true,
      streamEvents: [],
    };

    set({
      messages: [...state.messages, userMsg, assistantMsg],
      isStreaming: true,
      streamingState: { phase: 'connecting', message: 'Connecting...' },
    });

    const assistantId = assistantMsg.id;

    const controller = streamCompletion(
      {
        decision_id: decisionId,
        conversation_id: state.conversationId,
        user_message: message,
      },
      {
        onEvent: (event: SSEEvent) => {
          const current = get();

          // Update streaming state based on event type
          const newStreamingState = mapEventToStreamingState(event);

          // Append event to assistant message
          const updatedMessages = current.messages.map((m) => {
            if (m.id !== assistantId) return m;
            return {
              ...m,
              streamEvents: [...(m.streamEvents || []), event],
              content: buildAssistantContent(m.streamEvents || [], event),
              // If done or error, mark streaming as false
              isStreaming: event.type !== 'done' && event.type !== 'error',
              result: event.type === 'done' || event.type === 'graph_updated'
                ? (event.payload as ModifyGraphResult) ?? m.result
                : m.result,
              error: event.type === 'error' ? (event.message || 'Unknown error') : m.error,
            };
          });

          set({
            messages: updatedMessages,
            streamingState: newStreamingState,
          });

          // If graph was updated, notify the editor
          if (event.type === 'graph_updated' && event.payload && current.onGraphUpdated) {
            current.onGraphUpdated(event.payload as ModifyGraphResult);
          }
        },

        onError: (error: Error) => {
          const current = get();
          const updatedMessages = current.messages.map((m) => {
            if (m.id !== assistantId) return m;
            return {
              ...m,
              isStreaming: false,
              error: error.message,
              content: `Error: ${error.message}`,
            };
          });

          set({
            messages: updatedMessages,
            isStreaming: false,
            streamingState: { phase: 'error', message: error.message },
            abortController: null,
          });
        },

        onComplete: () => {
          const current = get();
          // Finalize any still-streaming messages
          const updatedMessages = current.messages.map((m) => {
            if (m.id !== assistantId) return m;
            if (m.isStreaming) {
              return { ...m, isStreaming: false };
            }
            return m;
          });

          set({
            messages: updatedMessages,
            isStreaming: false,
            streamingState: { phase: 'done', message: 'Complete' },
            abortController: null,
          });
        },
      },
    );

    set({ abortController: controller });
  },

  // Cancel stream
  cancelStream: () => {
    const state = get();
    if (state.abortController) {
      state.abortController.abort();
      set({
        isStreaming: false,
        streamingState: { phase: 'idle', message: '' },
        abortController: null,
      });
    }
  },
}));

// ============================================================================
// Helpers
// ============================================================================

function mapEventToStreamingState(event: SSEEvent): StreamingState {
  switch (event.type) {
    case 'thinking':
      return {
        phase: 'thinking',
        message: event.message || 'Thinking...',
      };
    case 'action_started':
      return {
        phase: 'executing',
        message: event.message || `Executing ${event.action}...`,
        currentAction: event.action,
        actionIndex: event.index,
        actionTotal: event.total,
      };
    case 'action_completed':
      return {
        phase: 'executing',
        message: event.message || `${event.action} ${event.status}`,
        currentAction: event.action,
        actionIndex: event.index,
        actionTotal: event.total,
      };
    case 'validating':
      return { phase: 'validating', message: event.message || 'Validating graph...' };
    case 'persisting':
      return { phase: 'persisting', message: event.message || 'Saving changes...' };
    case 'graph_updated':
      return { phase: 'done', message: 'Graph updated successfully!' };
    case 'error':
      return { phase: 'error', message: event.message || 'An error occurred' };
    case 'done':
      return { phase: 'done', message: 'Complete' };
    case 'clarification':
      return { phase: 'thinking', message: 'AI needs clarification...' };
    default:
      return { phase: 'thinking', message: '' };
  }
}

function buildAssistantContent(
  existingEvents: SSEEvent[],
  newEvent: SSEEvent,
): string {
  const allEvents = [...existingEvents, newEvent];
  const parts: string[] = [];

  // Track if we're still streaming
  const isStillStreaming = newEvent.type !== 'done' && newEvent.type !== 'error';

  for (const evt of allEvents) {
    switch (evt.type) {
      case 'thinking':
        // During streaming: show all thinking steps
        // After done: only show the last significant thinking message
        if (isStillStreaming) {
          if (evt.message) {
            parts.push(`💭 ${evt.message}`);
          }
        }
        break;
      case 'action_started':
        if (isStillStreaming && evt.message) {
          parts.push(`▶️ ${evt.message}`);
        }
        break;
      case 'action_completed':
        if (evt.status === 'success') {
          parts.push(`✅ ${formatActionName(evt.action || '')}`);
        } else {
          parts.push(`❌ ${formatActionName(evt.action || '')}: ${evt.message || 'failed'}`);
        }
        break;
      case 'validating':
        if (isStillStreaming && evt.message) {
          parts.push(`🔍 ${evt.message}`);
        }
        break;
      case 'persisting':
        if (isStillStreaming && evt.message) {
          parts.push(`💾 ${evt.message}`);
        }
        break;
      case 'graph_updated':
        parts.push('🎉 Graph updated successfully!');
        break;
      case 'error':
        parts.push(`⚠️ ${evt.message || 'Error occurred'}`);
        break;
      case 'clarification':
        if (evt.payload?.question) {
          parts.push(`❓ ${evt.payload.question}`);
          if (evt.payload.options?.length) {
            parts.push(evt.payload.options.map((o: string) => `  • ${o}`).join('\n'));
          }
        }
        break;
    }
  }

  return parts.join('\n') || '';
}

function formatActionName(action: string): string {
  return action
    .replace(/_/g, ' ')
    .replace(/\b\w/g, (c) => c.toUpperCase());
}

// Selectors
export const useChatMessages = () => useChatStore((s) => s.messages);
export const useIsStreaming = () => useChatStore((s) => s.isStreaming);
export const useStreamingState = () => useChatStore((s) => s.streamingState);
export const useIsChatOpen = () => useChatStore((s) => s.isOpen);
