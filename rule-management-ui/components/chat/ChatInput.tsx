/**
 * Chat Input Component
 *
 * Text input with send button for the chat panel.
 * Disabled during streaming. Supports Enter to send, Shift+Enter for newline.
 *
 * Pattern: react-ui-patterns (button disabled during async)
 * Pattern: cc-skill-frontend-patterns (keyboard navigation)
 */

'use client';

import React, { useState, useCallback, useRef, useEffect } from 'react';

interface ChatInputProps {
  onSend: (message: string) => void;
  disabled?: boolean;
  isStreaming?: boolean;
  onCancel?: () => void;
}

export const ChatInput: React.FC<ChatInputProps> = ({
  onSend,
  disabled = false,
  isStreaming = false,
  onCancel,
}) => {
  const [value, setValue] = useState('');
  const textareaRef = useRef<HTMLTextAreaElement>(null);

  // Auto-resize textarea
  useEffect(() => {
    const el = textareaRef.current;
    if (!el) return;
    el.style.height = 'auto';
    el.style.height = `${Math.min(el.scrollHeight, 120)}px`;
  }, [value]);

  // Focus textarea when streaming stops
  useEffect(() => {
    if (!isStreaming && textareaRef.current) {
      textareaRef.current.focus();
    }
  }, [isStreaming]);

  const handleSend = useCallback(() => {
    const trimmed = value.trim();
    if (!trimmed || disabled || isStreaming) return;
    onSend(trimmed);
    setValue('');
    // Reset height
    if (textareaRef.current) {
      textareaRef.current.style.height = 'auto';
    }
  }, [value, disabled, isStreaming, onSend]);

  const handleKeyDown = useCallback(
    (e: React.KeyboardEvent) => {
      if (e.key === 'Enter' && !e.shiftKey) {
        e.preventDefault();
        handleSend();
      }
    },
    [handleSend],
  );

  return (
    <div className="border-t border-gray-200 bg-white px-3 py-2.5">
      <div className="flex items-end gap-2">
        <textarea
          ref={textareaRef}
          value={value}
          onChange={(e) => setValue(e.target.value)}
          onKeyDown={handleKeyDown}
          placeholder={isStreaming ? 'AI is working...' : 'Ask AI to modify the graph...'}
          disabled={disabled || isStreaming}
          rows={1}
          className="
            flex-1 resize-none rounded-xl border border-gray-300 px-3 py-2 text-sm
            placeholder-gray-400 focus:border-blue-500 focus:outline-none focus:ring-1 focus:ring-blue-500
            disabled:bg-gray-50 disabled:text-gray-400 disabled:cursor-not-allowed
            max-h-[120px]
          "
          aria-label="Chat message input"
        />

        {isStreaming ? (
          <button
            onClick={onCancel}
            className="
              flex-shrink-0 rounded-xl p-2 bg-red-100 text-red-600
              hover:bg-red-200 transition-colors
            "
            aria-label="Stop generation"
            title="Stop generation"
          >
            {/* Stop icon */}
            <svg className="w-5 h-5" fill="currentColor" viewBox="0 0 24 24">
              <rect x="6" y="6" width="12" height="12" rx="2" />
            </svg>
          </button>
        ) : (
          <button
            onClick={handleSend}
            disabled={!value.trim() || disabled}
            className="
              flex-shrink-0 rounded-xl p-2 bg-blue-600 text-white
              hover:bg-blue-700 transition-colors
              disabled:bg-gray-200 disabled:text-gray-400 disabled:cursor-not-allowed
            "
            aria-label="Send message"
            title="Send message"
          >
            {/* Send icon */}
            <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 19V5m0 0l-7 7m7-7l7 7" />
            </svg>
          </button>
        )}
      </div>
    </div>
  );
};
