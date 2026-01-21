/**
 * Test Execution Modal
 * 
 * Allows users to test decision logic with custom input data
 * Shows execution output and optional trace for debugging
 */

'use client';

import React, { useEffect, useRef, useState, useCallback } from 'react';
import type { TestDecisionResult, TestTraceEntry } from '@/lib/api/decisionApiClient';

interface TestExecutionModalProps {
  isOpen: boolean;
  isExecuting: boolean;
  result: TestDecisionResult | null;
  error: string | null;
  onExecute: (input: Record<string, unknown>, includeTrace: boolean) => Promise<void>;
  onClose: () => void;
}

export const TestExecutionModal: React.FC<TestExecutionModalProps> = ({
  isOpen,
  isExecuting,
  result,
  error,
  onExecute,
  onClose,
}) => {
  const modalRef = useRef<HTMLDivElement>(null);
  const inputRef = useRef<HTMLTextAreaElement>(null);
  const [inputJson, setInputJson] = useState('{\n  \n}');
  const [jsonError, setJsonError] = useState<string | null>(null);
  const [includeTrace, setIncludeTrace] = useState(false);
  const [activeTab, setActiveTab] = useState<'input' | 'output' | 'trace'>('input');

  // Focus input on open
  useEffect(() => {
    if (isOpen) {
      setTimeout(() => inputRef.current?.focus(), 100);
    }
  }, [isOpen]);

  // Handle keyboard shortcuts
  useEffect(() => {
    if (!isOpen) return;

    const handleKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && !isExecuting) {
        onClose();
      }
      // Ctrl+Enter to execute
      if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
        e.preventDefault();
        handleExecute();
      }
    };

    document.addEventListener('keydown', handleKeyDown);
    document.body.style.overflow = 'hidden';

    return () => {
      document.removeEventListener('keydown', handleKeyDown);
      document.body.style.overflow = '';
    };
  }, [isOpen, isExecuting, onClose]);

  // Switch to output tab when result arrives
  useEffect(() => {
    if (result && !error) {
      setActiveTab('output');
    }
  }, [result, error]);

  const handleExecute = useCallback(async () => {
    // Validate JSON
    try {
      const parsed = JSON.parse(inputJson);
      setJsonError(null);
      await onExecute(parsed, includeTrace);
    } catch (e) {
      if (e instanceof SyntaxError) {
        // Provide more helpful error message
        const msg = e.message;
        let helpfulMsg = msg;
        
        if (msg.includes('Expected property name')) {
          helpfulMsg = `Invalid JSON: Property names must be in double quotes. Example: {"input": 1} not {input: 1}`;
        } else if (msg.includes('Unexpected token')) {
          helpfulMsg = `Invalid JSON: Check for missing commas or quotes. ${msg}`;
        }
        
        setJsonError(helpfulMsg);
      }
    }
  }, [inputJson, includeTrace, onExecute]);

  const formatJson = useCallback(() => {
    try {
      const parsed = JSON.parse(inputJson);
      setInputJson(JSON.stringify(parsed, null, 2));
      setJsonError(null);
    } catch (e) {
      if (e instanceof SyntaxError) {
        // Provide more helpful error message
        const msg = e.message;
        let helpfulMsg = msg;
        
        if (msg.includes('Expected property name')) {
          helpfulMsg = `Invalid JSON: Property names must be in double quotes. Example: {"input": 1} not {input: 1}`;
        } else if (msg.includes('Unexpected token')) {
          helpfulMsg = `Invalid JSON: Check for missing commas or quotes. ${msg}`;
        }
        
        setJsonError(helpfulMsg);
      }
    }
  }, [inputJson]);

  if (!isOpen) {
    return null;
  }

  return (
    <div
      className="fixed inset-0 bg-black/50 flex items-center justify-center z-50 p-4"
      role="dialog"
      aria-modal="true"
      aria-labelledby="test-modal-title"
    >
      <div
        ref={modalRef}
        className="bg-white rounded-xl shadow-2xl w-full max-w-4xl max-h-[85vh] flex flex-col animate-in fade-in zoom-in-95 duration-200"
      >
        {/* Header */}
        <div className="bg-gradient-to-r from-purple-600 to-indigo-600 px-6 py-4 rounded-t-xl flex-shrink-0">
          <div className="flex items-center justify-between">
            <div className="flex items-center gap-3">
              <div className="w-10 h-10 bg-white/20 rounded-full flex items-center justify-center">
                <svg className="w-5 h-5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z" />
                  <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
              </div>
              <div>
                <h2 id="test-modal-title" className="text-lg font-bold text-white">Test Decision</h2>
                <p className="text-white/80 text-sm">Test your decision logic without saving</p>
              </div>
            </div>
            <button
              onClick={onClose}
              disabled={isExecuting}
              className="text-white/80 hover:text-white p-1 rounded transition-colors disabled:opacity-50"
              aria-label="Close modal"
            >
              <svg className="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>
        </div>

        {/* Tabs */}
        <div className="flex border-b border-gray-200 px-6 flex-shrink-0">
          <button
            onClick={() => setActiveTab('input')}
            className={`px-4 py-3 text-sm font-medium border-b-2 transition-colors ${
              activeTab === 'input'
                ? 'text-purple-600 border-purple-600'
                : 'text-gray-500 border-transparent hover:text-gray-700'
            }`}
          >
            Input
          </button>
          <button
            onClick={() => setActiveTab('output')}
            disabled={!result}
            className={`px-4 py-3 text-sm font-medium border-b-2 transition-colors ${
              activeTab === 'output'
                ? 'text-purple-600 border-purple-600'
                : result
                ? 'text-gray-500 border-transparent hover:text-gray-700'
                : 'text-gray-300 border-transparent cursor-not-allowed'
            }`}
          >
            Output
            {result && (
              <span className={`ml-2 px-1.5 py-0.5 rounded text-xs ${
                result.valid ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'
              }`}>
                {result.valid ? 'Success' : 'Error'}
              </span>
            )}
          </button>
          <button
            onClick={() => setActiveTab('trace')}
            disabled={!result?.trace?.length}
            className={`px-4 py-3 text-sm font-medium border-b-2 transition-colors ${
              activeTab === 'trace'
                ? 'text-purple-600 border-purple-600'
                : result?.trace?.length
                ? 'text-gray-500 border-transparent hover:text-gray-700'
                : 'text-gray-300 border-transparent cursor-not-allowed'
            }`}
          >
            Trace
            {result?.trace?.length ? (
              <span className="ml-2 px-1.5 py-0.5 rounded text-xs bg-gray-100 text-gray-600">
                {result.trace.length} steps
              </span>
            ) : null}
          </button>
        </div>

        {/* Content */}
        <div className="flex-1 overflow-auto p-6">
          {/* Input Tab */}
          {activeTab === 'input' && (
            <div className="space-y-4">
              <div className="flex items-center justify-between">
                <label htmlFor="test-input" className="text-sm font-medium text-gray-700">
                  Test Input (JSON)
                </label>
                <button
                  onClick={formatJson}
                  className="text-xs text-purple-600 hover:text-purple-700 font-medium"
                >
                  Format JSON
                </button>
              </div>
              <textarea
                id="test-input"
                ref={inputRef}
                value={inputJson}
                onChange={(e) => {
                  setInputJson(e.target.value);
                  setJsonError(null);
                }}
                className={`w-full h-64 font-mono text-sm p-4 border rounded-lg focus:ring-2 focus:ring-purple-500 focus:border-purple-500 text-black ${
                  jsonError ? 'border-red-300 bg-red-50' : 'border-gray-300'
                }`}
                placeholder='{"input": 1}'
                spellCheck={false}
              />
              {jsonError && (
                <p className="text-sm text-red-600 flex items-center gap-1">
                  <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
                    <path fillRule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7 4a1 1 0 11-2 0 1 1 0 012 0zm-1-9a1 1 0 00-1 1v4a1 1 0 102 0V6a1 1 0 00-1-1z" clipRule="evenodd" />
                  </svg>
                  {jsonError}
                </p>
              )}

              {/* JSON Syntax Help */}
              {!jsonError && (
                <div className="text-xs text-gray-500 bg-blue-50 border border-blue-200 rounded-lg p-3 space-y-1">
                  <p className="font-medium text-blue-900">JSON Syntax Tips:</p>
                  <ul className="list-disc list-inside space-y-0.5">
                    <li>Property names must be in <strong>double quotes</strong></li>
                    <li>Use Format JSON button to auto-fix formatting</li>
                    <li>Keys and string values need quotes, but numbers/booleans don't</li>
                  </ul>
                  <div className="mt-2 bg-white p-2 rounded font-mono text-gray-700 space-y-1">
                    <p>✗ Wrong: {`{input: 1}`}</p>
                    <p>✓ Right: {`{"input": 1}`}</p>
                  </div>
                </div>
              )}

              {/* Trace toggle */}
              <label className="flex items-center gap-2 text-sm text-gray-600 cursor-pointer">
                <input
                  type="checkbox"
                  checked={includeTrace}
                  onChange={(e) => setIncludeTrace(e.target.checked)}
                  className="w-4 h-4 rounded border-gray-300 text-purple-600 focus:ring-purple-500"
                />
                Include execution trace (shows step-by-step node execution)
              </label>

              {/* Error display */}
              {error && (
                <div className="bg-red-50 border border-red-200 rounded-lg p-4">
                  <div className="flex items-start gap-3">
                    <svg className="w-5 h-5 text-red-500 flex-shrink-0 mt-0.5" fill="currentColor" viewBox="0 0 20 20">
                      <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
                    </svg>
                    <div>
                      <h4 className="text-sm font-medium text-red-800">Test Execution Failed</h4>
                      <p className="text-sm text-red-700 mt-1">{error}</p>
                      {error.includes('Invalid decision payload') && (
                        <p className="text-xs text-red-600 mt-2">
                          The decision payload is invalid. Make sure you have a valid decision graph with at least one Request → Response flow.
                        </p>
                      )}
                    </div>
                  </div>
                </div>
              )}
            </div>
          )}

          {/* Output Tab */}
          {activeTab === 'output' && result && (
            <div className="space-y-4">
              {/* Execution stats */}
              <div className="flex items-center gap-4 text-sm">
                <div className={`flex items-center gap-1.5 px-3 py-1 rounded-full ${
                  result.valid ? 'bg-green-100 text-green-700' : 'bg-red-100 text-red-700'
                }`}>
                  {result.valid ? (
                    <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
                      <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z" clipRule="evenodd" />
                    </svg>
                  ) : (
                    <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 20 20">
                      <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
                    </svg>
                  )}
                  <span className="font-medium">{result.valid ? 'Passed' : 'Failed'}</span>
                </div>
                <div className="text-gray-500">
                  Executed in <span className="font-medium text-gray-700">{result.execution_time_ms}ms</span>
                </div>
              </div>

              {/* Error message if any */}
              {result.error && (
                <div className="bg-red-50 border border-red-200 rounded-lg p-4">
                  <p className="text-sm text-red-700">{result.error}</p>
                </div>
              )}

              {/* Output JSON */}
              <div>
                <label className="text-sm font-medium text-gray-700 block mb-2">
                  Output
                </label>
                <pre className="bg-gray-900 text-gray-100 p-4 rounded-lg overflow-auto max-h-96 text-sm font-mono">
                  {JSON.stringify(result.output, null, 2)}
                </pre>
              </div>
            </div>
          )}

          {/* Trace Tab */}
          {activeTab === 'trace' && result?.trace && (
            <div className="space-y-3">
              <p className="text-sm text-gray-600 mb-4">
                Step-by-step execution trace showing how data flows through each node.
              </p>
              {result.trace.map((entry, index) => (
                <TraceEntryCard key={index} entry={entry} index={index} />
              ))}
            </div>
          )}
        </div>

        {/* Footer */}
        <div className="border-t border-gray-200 px-6 py-4 flex items-center justify-between flex-shrink-0 bg-gray-50 rounded-b-xl">
          <div className="text-xs text-gray-500">
            <kbd className="px-1.5 py-0.5 bg-gray-200 rounded text-gray-600 font-mono">⌘↵</kbd>
            {' '}to execute
          </div>
          <div className="flex items-center gap-3">
            <button
              onClick={onClose}
              disabled={isExecuting}
              className="px-4 py-2 text-sm font-medium text-gray-700 hover:bg-gray-100 rounded-lg transition-colors disabled:opacity-50"
            >
              Close
            </button>
            <button
              onClick={handleExecute}
              disabled={isExecuting || !!jsonError}
              className="px-4 py-2 text-sm font-medium text-white bg-purple-600 hover:bg-purple-700 rounded-lg transition-colors disabled:opacity-50 disabled:cursor-not-allowed flex items-center gap-2"
            >
              {isExecuting ? (
                <>
                  <span className="spinner w-4 h-4" aria-hidden="true" />
                  Executing...
                </>
              ) : (
                <>
                  <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M14.752 11.168l-3.197-2.132A1 1 0 0010 9.87v4.263a1 1 0 001.555.832l3.197-2.132a1 1 0 000-1.664z" />
                    <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                  Execute
                </>
              )}
            </button>
          </div>
        </div>
      </div>
    </div>
  );
};

// Trace entry card component
const TraceEntryCard: React.FC<{ entry: TestTraceEntry; index: number }> = ({ entry, index }) => {
  const [isExpanded, setIsExpanded] = useState(false);

  return (
    <div className="border border-gray-200 rounded-lg overflow-hidden">
      <button
        onClick={() => setIsExpanded(!isExpanded)}
        className="w-full flex items-center justify-between px-4 py-3 bg-gray-50 hover:bg-gray-100 transition-colors text-left"
      >
        <div className="flex items-center gap-3">
          <span className="w-6 h-6 rounded-full bg-purple-100 text-purple-700 text-xs font-medium flex items-center justify-center">
            {index + 1}
          </span>
          <div>
            <span className="text-sm font-medium text-gray-900">{entry.node_id}</span>
            <span className="text-xs text-gray-500 ml-2">({entry.node_type})</span>
          </div>
        </div>
        <svg
          className={`w-5 h-5 text-gray-400 transition-transform ${isExpanded ? 'rotate-180' : ''}`}
          fill="none"
          stroke="currentColor"
          viewBox="0 0 24 24"
        >
          <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 9l-7 7-7-7" />
        </svg>
      </button>
      {isExpanded && (
        <div className="p-4 border-t border-gray-200 space-y-3">
          {entry.input && (
            <div>
              <label className="text-xs font-medium text-gray-500 block mb-1">Input</label>
              <pre className="bg-gray-900 text-gray-100 p-3 rounded text-xs font-mono overflow-auto max-h-40">
                {JSON.stringify(entry.input, null, 2)}
              </pre>
            </div>
          )}
          {entry.output && (
            <div>
              <label className="text-xs font-medium text-gray-500 block mb-1">Output</label>
              <pre className="bg-gray-900 text-gray-100 p-3 rounded text-xs font-mono overflow-auto max-h-40">
                {JSON.stringify(entry.output, null, 2)}
              </pre>
            </div>
          )}
        </div>
      )}
    </div>
  );
};
