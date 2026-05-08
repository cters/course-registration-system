/**
 * Chat Message Component
 *
 * Renders a single user or assistant message in the chat panel.
 * Assistant messages show streaming events and action summaries.
 *
 * Pattern: react-ui-patterns (error/loading states)
 * Pattern: cc-skill-frontend-patterns (React.memo)
 */

'use client';

import React from 'react';
import type { ChatMessage as ChatMessageType } from '@/lib/types/chat.types';

interface ChatMessageProps {
  message: ChatMessageType;
}

export const ChatMessage: React.FC<ChatMessageProps> = React.memo(({ message }) => {
  const isUser = message.role === 'user';

  return (
    <div className={`flex ${isUser ? 'justify-end' : 'justify-start'} px-4 py-1.5`}>
      <div
        className={`
          max-w-[85%] rounded-2xl px-4 py-2.5 text-sm leading-relaxed
          ${isUser
            ? 'bg-blue-600 text-white rounded-br-md'
            : message.error
              ? 'bg-red-50 text-red-800 border border-red-200 rounded-bl-md'
              : 'bg-gray-100 text-gray-800 rounded-bl-md'
          }
        `}
      >
        {/* User message */}
        {isUser && <p className="whitespace-pre-wrap">{message.content}</p>}

        {/* Assistant message */}
        {!isUser && (
          <div className="space-y-1">
            {/* Content lines */}
            {message.content && (
              <div className="whitespace-pre-wrap">
                {message.content.split('\n').map((line, i) => (
                  <p key={i} className={line.startsWith('  •') ? 'pl-2 text-gray-600' : ''}>
                    {line}
                  </p>
                ))}
                {/* Blinking cursor during streaming */}
                {message.isStreaming && (
                  <span className="inline-block w-1.5 h-4 ml-0.5 bg-gray-800 animate-pulse" />
                )}
              </div>
            )}

            {/* Empty streaming state */}
            {message.isStreaming && !message.content && (
              <div className="flex items-center gap-1.5 text-gray-400">
                <div className="w-1.5 h-1.5 bg-gray-400 rounded-full animate-bounce" />
                <div className="w-1.5 h-1.5 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: '0.15s' }} />
                <div className="w-1.5 h-1.5 bg-gray-400 rounded-full animate-bounce" style={{ animationDelay: '0.3s' }} />
              </div>
            )}

            {/* Action summary (after completion) */}
            {!message.isStreaming && message.result?.actions_executed && message.result.actions_executed.length > 0 && (
              <div className="mt-2 pt-2 border-t border-gray-200">
                <p className="text-xs text-gray-500 font-medium mb-1">
                  Actions ({message.result.actions_executed.length})
                </p>
                <div className="space-y-0.5">
                  {message.result.actions_executed.map((action, i) => (
                    <div key={i} className="flex items-center gap-1.5 text-xs">
                      <span>{action.status === 'success' ? '✅' : '❌'}</span>
                      <span className="text-gray-600">
                        {action.action.replace(/_/g, ' ')}
                      </span>
                    </div>
                  ))}
                </div>
              </div>
            )}
          </div>
        )}
      </div>
    </div>
  );
});

ChatMessage.displayName = 'ChatMessage';
