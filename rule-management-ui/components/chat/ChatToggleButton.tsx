/**
 * Chat Toggle Button
 *
 * Small button placed in the editor toolbar to open/close the AI chat panel.
 * Shows a badge when streaming is in progress.
 */

'use client';

import React from 'react';
import { useChatStore } from '@/lib/store/chatStore';

export const ChatToggleButton: React.FC = () => {
  const togglePanel = useChatStore((s) => s.togglePanel);
  const isOpen = useChatStore((s) => s.isOpen);
  const isStreaming = useChatStore((s) => s.isStreaming);

  return (
    <button
      onClick={togglePanel}
      className={`
        relative inline-flex items-center gap-1.5 px-3 py-1.5 text-sm font-medium rounded-md
        transition-colors
        ${isOpen
          ? 'bg-blue-100 text-blue-700 hover:bg-blue-200'
          : 'text-gray-600 hover:text-gray-900 hover:bg-gray-100'
        }
      `}
      title="Toggle AI Chat (Ctrl+Shift+I)"
      aria-label="Toggle AI Chat Panel"
      aria-pressed={isOpen}
    >
      <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path
          strokeLinecap="round"
          strokeLinejoin="round"
          strokeWidth={2}
          d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z"
        />
      </svg>
      <span className="hidden sm:inline">AI Chat</span>

      {/* Streaming indicator dot */}
      {isStreaming && (
        <span className="absolute -top-0.5 -right-0.5 flex h-2.5 w-2.5">
          <span className="animate-ping absolute inline-flex h-full w-full rounded-full bg-blue-400 opacity-75" />
          <span className="relative inline-flex rounded-full h-2.5 w-2.5 bg-blue-500" />
        </span>
      )}
    </button>
  );
};
