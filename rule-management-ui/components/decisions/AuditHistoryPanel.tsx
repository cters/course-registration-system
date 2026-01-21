/**
 * Audit History Panel
 * 
 * Slide-over panel displaying decision change history with:
 * - Timeline of changes with action icons
 * - Actor and timestamp for each change
 * - Pagination for loading more history
 */

'use client';

import React, { useEffect, useState, useCallback } from 'react';
import type { AuditLogEntry, DecisionHistoryResponse } from '@/lib/api/decisionApiClient';

interface AuditHistoryPanelProps {
  isOpen: boolean;
  decisionId: string;
  decisionName?: string;
  onClose: () => void;
  onFetchHistory: (decisionId: string, options?: { limit?: number; offset?: number }) => Promise<DecisionHistoryResponse>;
}

// Action type to icon and color mapping
const actionConfig: Record<string, { icon: React.ReactNode; bgColor: string; textColor: string; label: string }> = {
  created: {
    icon: (
      <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 6v6m0 0v6m0-6h6m-6 0H6" />
      </svg>
    ),
    bgColor: 'bg-green-100',
    textColor: 'text-green-700',
    label: 'Created',
  },
  updated: {
    icon: (
      <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
      </svg>
    ),
    bgColor: 'bg-blue-100',
    textColor: 'text-blue-700',
    label: 'Updated',
  },
  published: {
    icon: (
      <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
      </svg>
    ),
    bgColor: 'bg-emerald-100',
    textColor: 'text-emerald-700',
    label: 'Published',
  },
  deactivated: {
    icon: (
      <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M18.364 18.364A9 9 0 005.636 5.636m12.728 12.728A9 9 0 015.636 5.636m12.728 12.728L5.636 5.636" />
      </svg>
    ),
    bgColor: 'bg-orange-100',
    textColor: 'text-orange-700',
    label: 'Deactivated',
  },
  cloned: {
    icon: (
      <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M8 16H6a2 2 0 01-2-2V6a2 2 0 012-2h8a2 2 0 012 2v2m-6 12h8a2 2 0 002-2v-8a2 2 0 00-2-2h-8a2 2 0 00-2 2v8a2 2 0 002 2z" />
      </svg>
    ),
    bgColor: 'bg-purple-100',
    textColor: 'text-purple-700',
    label: 'Cloned',
  },
  deleted: {
    icon: (
      <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
      </svg>
    ),
    bgColor: 'bg-red-100',
    textColor: 'text-red-700',
    label: 'Deleted',
  },
};

const defaultAction = {
  icon: (
    <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
    </svg>
  ),
  bgColor: 'bg-gray-100',
  textColor: 'text-gray-700',
  label: 'Changed',
};

// Format timestamp to relative or absolute time
const formatTimestamp = (timestamp: string): { relative: string; absolute: string } => {
  const date = new Date(timestamp);
  const now = new Date();
  const diffMs = now.getTime() - date.getTime();
  const diffMins = Math.floor(diffMs / 60000);
  const diffHours = Math.floor(diffMs / 3600000);
  const diffDays = Math.floor(diffMs / 86400000);

  let relative: string;
  if (diffMins < 1) {
    relative = 'just now';
  } else if (diffMins < 60) {
    relative = `${diffMins} minute${diffMins !== 1 ? 's' : ''} ago`;
  } else if (diffHours < 24) {
    relative = `${diffHours} hour${diffHours !== 1 ? 's' : ''} ago`;
  } else if (diffDays < 7) {
    relative = `${diffDays} day${diffDays !== 1 ? 's' : ''} ago`;
  } else {
    relative = date.toLocaleDateString();
  }

  const absolute = date.toLocaleString(undefined, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  });

  return { relative, absolute };
};

export const AuditHistoryPanel: React.FC<AuditHistoryPanelProps> = ({
  isOpen,
  decisionId,
  decisionName,
  onClose,
  onFetchHistory,
}) => {
  const [history, setHistory] = useState<AuditLogEntry[]>([]);
  const [total, setTotal] = useState(0);
  const [isLoading, setIsLoading] = useState(false);
  const [isLoadingMore, setIsLoadingMore] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [offset, setOffset] = useState(0);
  const LIMIT = 20;

  // Fetch initial history when panel opens
  const fetchInitialHistory = useCallback(async () => {
    if (!decisionId) return;
    
    setIsLoading(true);
    setError(null);
    setHistory([]);
    setOffset(0);

    try {
      const response = await onFetchHistory(decisionId, { limit: LIMIT, offset: 0 });
      setHistory(response.history || []);
      setTotal(response.pagination?.total || 0);
      setOffset(LIMIT);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load history');
    } finally {
      setIsLoading(false);
    }
  }, [decisionId, onFetchHistory]);

  // Load more history
  const loadMore = useCallback(async () => {
    if (!decisionId || isLoadingMore) return;

    setIsLoadingMore(true);
    try {
      const response = await onFetchHistory(decisionId, { limit: LIMIT, offset });
      setHistory((prev) => [...prev, ...(response.history || [])]);
      setOffset((prev) => prev + LIMIT);
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load more history');
    } finally {
      setIsLoadingMore(false);
    }
  }, [decisionId, offset, isLoadingMore, onFetchHistory]);

  // Fetch history when panel opens
  useEffect(() => {
    if (isOpen && decisionId) {
      fetchInitialHistory();
    }
  }, [isOpen, decisionId, fetchInitialHistory]);

  // Reset state when panel closes
  useEffect(() => {
    if (!isOpen) {
      setHistory([]);
      setTotal(0);
      setOffset(0);
      setError(null);
    }
  }, [isOpen]);

  const hasMore = history.length < total;

  if (!isOpen) return null;

  return (
    <>
      {/* Backdrop */}
      <div
        className="fixed inset-0 bg-black/30 z-40 transition-opacity"
        onClick={onClose}
        aria-hidden="true"
      />

      {/* Slide-over panel */}
      <div className="fixed inset-y-0 right-0 z-50 w-full max-w-md transform transition-transform duration-300 ease-in-out">
        <div className="h-full flex flex-col bg-white shadow-xl">
          {/* Header */}
          <div className="px-6 py-4 border-b border-gray-200 flex items-center justify-between bg-gray-50">
            <div>
              <h2 className="text-lg font-semibold text-gray-900">Change History</h2>
              {decisionName && (
                <p className="text-sm text-gray-500 mt-0.5 truncate max-w-xs">{decisionName}</p>
              )}
            </div>
            <button
              onClick={onClose}
              className="p-2 text-gray-400 hover:text-gray-600 hover:bg-gray-100 rounded-lg transition-colors"
              aria-label="Close history panel"
            >
              <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>

          {/* Content */}
          <div className="flex-1 overflow-y-auto">
            {/* Loading state */}
            {isLoading && (
              <div className="flex flex-col items-center justify-center h-64 text-gray-500">
                <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mb-3" />
                <p className="text-sm">Loading history...</p>
              </div>
            )}

            {/* Error state */}
            {error && !isLoading && (
              <div className="p-6">
                <div className="bg-red-50 text-red-700 p-4 rounded-lg flex items-start gap-3">
                  <svg className="w-5 h-5 flex-shrink-0 mt-0.5" fill="currentColor" viewBox="0 0 20 20">
                    <path fillRule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7 4a1 1 0 11-2 0 1 1 0 012 0zm-1-9a1 1 0 00-1 1v4a1 1 0 102 0V6a1 1 0 00-1-1z" clipRule="evenodd" />
                  </svg>
                  <div>
                    <p className="font-medium">Failed to load history</p>
                    <p className="text-sm mt-1">{error}</p>
                    <button
                      onClick={fetchInitialHistory}
                      className="mt-3 text-sm font-medium text-red-800 hover:text-red-900 underline"
                    >
                      Try again
                    </button>
                  </div>
                </div>
              </div>
            )}

            {/* Empty state */}
            {!isLoading && !error && history.length === 0 && (
              <div className="flex flex-col items-center justify-center h-64 text-gray-500 px-6">
                <svg className="w-12 h-12 text-gray-300 mb-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.5} d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
                <p className="text-sm font-medium">No history yet</p>
                <p className="text-xs text-gray-400 mt-1 text-center">
                  Changes made to this decision will appear here
                </p>
              </div>
            )}

            {/* History timeline */}
            {!isLoading && !error && history.length > 0 && (
              <div className="px-6 py-4">
                {/* Total count */}
                <p className="text-xs text-gray-500 mb-4">
                  Showing {history.length} of {total} change{total !== 1 ? 's' : ''}
                </p>

                {/* Timeline */}
                <div className="relative">
                  {/* Vertical line */}
                  <div className="absolute left-4 top-2 bottom-2 w-0.5 bg-gray-200" aria-hidden="true" />

                  {/* Timeline items */}
                  <ul className="space-y-4">
                    {history.map((entry, index) => {
                      const action = actionConfig[entry.action.toLowerCase()] || defaultAction;
                      const time = formatTimestamp(entry.createdAt);

                      return (
                        <li key={entry.id} className="relative pl-10">
                          {/* Action icon */}
                          <div
                            className={`absolute left-0 top-0.5 w-8 h-8 rounded-full flex items-center justify-center ${action.bgColor} ${action.textColor}`}
                          >
                            {action.icon}
                          </div>

                          {/* Content */}
                          <div className="bg-white border border-gray-200 rounded-lg p-3 shadow-sm hover:shadow transition-shadow">
                            {/* Action label and time */}
                            <div className="flex items-center justify-between gap-2">
                              <span className={`text-sm font-medium ${action.textColor}`}>
                                {action.label}
                              </span>
                              <time
                                dateTime={entry.createdAt}
                                title={time.absolute}
                                className="text-xs text-gray-400"
                              >
                                {time.relative}
                              </time>
                            </div>

                            {/* Actor */}
                            <div className="flex items-center gap-1.5 mt-1.5 text-sm text-gray-600">
                              <svg className="w-3.5 h-3.5 text-gray-400" fill="currentColor" viewBox="0 0 20 20">
                                <path fillRule="evenodd" d="M10 9a3 3 0 100-6 3 3 0 000 6zm-7 9a7 7 0 1114 0H3z" clipRule="evenodd" />
                              </svg>
                              <span>{entry.actor || 'Unknown user'}</span>
                            </div>

                            {/* Reason (if provided) */}
                            {entry.reason && (
                              <p className="mt-2 text-sm text-gray-600 bg-gray-50 px-3 py-2 rounded border-l-2 border-gray-300">
                                &ldquo;{entry.reason}&rdquo;
                              </p>
                            )}

                            {/* Hash changes (for technical info) */}
                            {(entry.beforeHash || entry.afterHash) && (
                              <div className="mt-2 text-xs text-gray-400 font-mono">
                                {entry.beforeHash && entry.afterHash ? (
                                  <span title={`${entry.beforeHash} → ${entry.afterHash}`}>
                                    {entry.beforeHash.slice(0, 8)}... → {entry.afterHash.slice(0, 8)}...
                                  </span>
                                ) : entry.afterHash ? (
                                  <span title={entry.afterHash}>
                                    Hash: {entry.afterHash.slice(0, 8)}...
                                  </span>
                                ) : null}
                              </div>
                            )}

                            {/* Metadata (if any additional info) */}
                            {entry.metadata && Object.keys(entry.metadata).length > 0 && (
                              <details className="mt-2">
                                <summary className="text-xs text-gray-400 cursor-pointer hover:text-gray-600">
                                  Show details
                                </summary>
                                <pre className="mt-1 text-xs text-gray-500 bg-gray-50 p-2 rounded overflow-x-auto">
                                  {JSON.stringify(entry.metadata, null, 2)}
                                </pre>
                              </details>
                            )}
                          </div>
                        </li>
                      );
                    })}
                  </ul>
                </div>

                {/* Load more button */}
                {hasMore && (
                  <div className="mt-6 text-center">
                    <button
                      onClick={loadMore}
                      disabled={isLoadingMore}
                      className="inline-flex items-center gap-2 px-4 py-2 text-sm font-medium text-blue-600 bg-blue-50 rounded-lg hover:bg-blue-100 disabled:opacity-50 disabled:cursor-not-allowed transition-colors"
                    >
                      {isLoadingMore ? (
                        <>
                          <div className="animate-spin rounded-full h-4 w-4 border-b-2 border-blue-600" />
                          <span>Loading...</span>
                        </>
                      ) : (
                        <>
                          <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 9l-7 7-7-7" />
                          </svg>
                          <span>Load more ({total - history.length} remaining)</span>
                        </>
                      )}
                    </button>
                  </div>
                )}
              </div>
            )}
          </div>

          {/* Footer */}
          <div className="px-6 py-3 border-t border-gray-200 bg-gray-50">
            <button
              onClick={onClose}
              className="w-full px-4 py-2 text-sm font-medium text-gray-700 bg-white border border-gray-300 rounded-lg hover:bg-gray-50 transition-colors"
            >
              Close
            </button>
          </div>
        </div>
      </div>
    </>
  );
};
