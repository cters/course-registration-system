/**
 * Chat Panel — Collapsible Side Panel
 *
 * Right-side slide panel for AI agent chat. Inspired by VS Code Copilot.
 * Features:
 * - Slide-in/out animation via Tailwind transforms
 * - Message list with auto-scroll
 * - SSE streaming indicator
 * - New conversation button
 * - Keyboard shortcut (Ctrl+Shift+I)
 *
 * Pattern: cc-skill-frontend-patterns (composition, compound component)
 * Pattern: react-ui-patterns (empty state, loading, error)
 * Pattern: nextjs-best-practices (client component)
 */

'use client';

import React, { useEffect, useRef, useCallback } from 'react';
import { useChatStore } from '@/lib/store/chatStore';
import { ChatMessage } from './ChatMessage';
import { ChatInput } from './ChatInput';
import { StreamingIndicator } from './StreamingIndicator';

interface ChatPanelProps {
  decisionId: string;
}

export const ChatPanel: React.FC<ChatPanelProps> = ({ decisionId }) => {
  const isOpen = useChatStore((s) => s.isOpen);
  const messages = useChatStore((s) => s.messages);
  const isStreaming = useChatStore((s) => s.isStreaming);
  const streamingState = useChatStore((s) => s.streamingState);
  const sendMessage = useChatStore((s) => s.sendMessage);
  const cancelStream = useChatStore((s) => s.cancelStream);
  const resetConversation = useChatStore((s) => s.resetConversation);
  const closePanel = useChatStore((s) => s.closePanel);
  const togglePanel = useChatStore((s) => s.togglePanel);

  const messagesEndRef = useRef<HTMLDivElement>(null);

  // Auto-scroll to bottom on new messages
  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages, streamingState]);

  // Keyboard shortcut: Ctrl+Shift+I to toggle panel
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.ctrlKey && e.shiftKey && e.key === 'I') {
        e.preventDefault();
        togglePanel();
      }
      // Escape to close
      if (e.key === 'Escape' && isOpen) {
        closePanel();
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [togglePanel, closePanel, isOpen]);

  const handleSend = useCallback(
    (message: string) => {
      sendMessage(decisionId, message);
    },
    [sendMessage, decisionId],
  );

  return (
    <div
      className={`
        flex-shrink-0 border-l border-gray-200 bg-white
        transition-all duration-300 ease-in-out overflow-hidden
        ${isOpen ? 'w-96' : 'w-0'}
      `}
      role="complementary"
      aria-label="AI Chat Panel"
    >
      {isOpen && (
        <div className="w-96 h-full flex flex-col">
          {/* Header */}
          <div className="flex-shrink-0 px-4 py-3 border-b border-gray-200 bg-gray-50 flex items-center justify-between">
            <div className="flex items-center gap-2">
              <span className="text-base">🤖</span>
              <h3 className="text-sm font-semibold text-gray-800">AI Agent</h3>
              {isStreaming && (
                <span className="inline-flex items-center px-1.5 py-0.5 rounded-full text-[10px] font-medium bg-blue-100 text-blue-700">
                  Working
                </span>
              )}
            </div>
            <div className="flex items-center gap-1">
              {/* New conversation */}
              <button
                onClick={resetConversation}
                disabled={isStreaming}
                className="p-1.5 text-gray-400 hover:text-gray-600 hover:bg-gray-100 rounded-lg transition-colors disabled:opacity-50"
                title="New conversation"
                aria-label="Start new conversation"
              >
                <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 6v6m0 0v6m0-6h6m-6 0H6" />
                </svg>
              </button>
              {/* Close */}
              <button
                onClick={closePanel}
                className="p-1.5 text-gray-400 hover:text-gray-600 hover:bg-gray-100 rounded-lg transition-colors"
                title="Close panel (Esc)"
                aria-label="Close chat panel"
              >
                <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
                </svg>
              </button>
            </div>
          </div>

          {/* Messages */}
          <div className="flex-1 overflow-y-auto min-h-0">
            {messages.length === 0 ? (
              /* Empty state */
              <div className="flex flex-col items-center justify-center h-full px-6 text-center">
                <div className="w-12 h-12 rounded-full bg-blue-50 flex items-center justify-center mb-3">
                  <svg className="w-6 h-6 text-blue-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.5}
                      d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z"
                    />
                  </svg>
                </div>
                <h4 className="text-sm font-medium text-gray-700 mb-1">Chat with AI Agent</h4>
                <p className="text-xs text-gray-500 leading-relaxed">
                  Ask me to modify the decision graph. For example:
                </p>
                <div className="mt-3 space-y-1.5 text-left w-full">
                  {[
                    'Add a decision table node',
                    'Connect input to the new node',
                    'Remove the expression node',
                  ].map((suggestion) => (
                    <button
                      key={suggestion}
                      onClick={() => handleSend(suggestion)}
                      disabled={isStreaming}
                      className="
                        w-full text-left px-3 py-2 text-xs text-gray-600 bg-gray-50
                        rounded-lg hover:bg-blue-50 hover:text-blue-700 transition-colors
                        disabled:opacity-50 disabled:cursor-not-allowed
                      "
                    >
                      &ldquo;{suggestion}&rdquo;
                    </button>
                  ))}
                </div>
              </div>
            ) : (
              /* Message list */
              <div className="py-3">
                {messages.map((msg) => (
                  <ChatMessage key={msg.id} message={msg} />
                ))}

                {/* Streaming indicator */}
                {isStreaming && <StreamingIndicator state={streamingState} />}

                {/* Scroll anchor */}
                <div ref={messagesEndRef} />
              </div>
            )}
          </div>

          {/* Input */}
          <ChatInput
            onSend={handleSend}
            disabled={false}
            isStreaming={isStreaming}
            onCancel={cancelStream}
          />

          {/* Footer hint */}
          <div className="flex-shrink-0 px-3 py-1.5 bg-gray-50 border-t border-gray-100">
            <p className="text-[10px] text-gray-400 text-center">
              Ctrl+Shift+I to toggle • Esc to close
            </p>
          </div>
        </div>
      )}
    </div>
  );
};
