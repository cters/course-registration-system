/**
 * Streaming Indicator
 *
 * Shows real-time progress of the AI agent pipeline.
 * Displays current phase with animated dots and step progress.
 *
 * Pattern: react-ui-patterns (loading state)
 */

'use client';

import React from 'react';
import type { StreamingState } from '@/lib/types/chat.types';

interface StreamingIndicatorProps {
  state: StreamingState;
}

const phaseConfig: Record<string, { icon: string; color: string; label: string }> = {
  connecting: { icon: '🔌', color: 'text-gray-500', label: 'Connecting' },
  thinking: { icon: '🧠', color: 'text-purple-600', label: 'Thinking' },
  executing: { icon: '⚡', color: 'text-blue-600', label: 'Executing' },
  validating: { icon: '🔍', color: 'text-amber-600', label: 'Validating' },
  persisting: { icon: '💾', color: 'text-green-600', label: 'Saving' },
  done: { icon: '✅', color: 'text-green-600', label: 'Done' },
  error: { icon: '❌', color: 'text-red-600', label: 'Error' },
};

export const StreamingIndicator: React.FC<StreamingIndicatorProps> = ({ state }) => {
  if (state.phase === 'idle' || state.phase === 'done') return null;

  const config = phaseConfig[state.phase] || phaseConfig.thinking;

  return (
    <div className="flex items-start gap-2 px-4 py-2">
      <div className="flex items-center gap-2 bg-gray-50 rounded-lg px-3 py-2 text-sm max-w-full">
        <span className="flex-shrink-0">{config.icon}</span>
        <div className="flex-1 min-w-0">
          <div className={`font-medium ${config.color} flex items-center gap-1`}>
            {config.label}
            {state.phase !== 'error' && state.phase !== 'done' && (
              <span className="inline-flex">
                <span className="animate-pulse">.</span>
                <span className="animate-pulse" style={{ animationDelay: '0.2s' }}>.</span>
                <span className="animate-pulse" style={{ animationDelay: '0.4s' }}>.</span>
              </span>
            )}
          </div>
          {state.message && (
            <p className="text-gray-500 text-xs mt-0.5 truncate">{state.message}</p>
          )}
          {state.phase === 'executing' && state.actionTotal && state.actionIndex && (
            <div className="mt-1.5">
              <div className="flex items-center justify-between text-xs text-gray-400 mb-0.5">
                <span>{state.currentAction?.replace(/_/g, ' ')}</span>
                <span>{state.actionIndex}/{state.actionTotal}</span>
              </div>
              <div className="w-full bg-gray-200 rounded-full h-1">
                <div
                  className="bg-blue-500 h-1 rounded-full transition-all duration-300"
                  style={{ width: `${(state.actionIndex / state.actionTotal) * 100}%` }}
                />
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  );
};
