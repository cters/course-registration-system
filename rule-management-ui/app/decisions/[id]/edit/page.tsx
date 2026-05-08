/**
 * Decision Editor Page - Main Component
 * 
 * URL: /decisions/[id]/edit
 * Responsible for: Layout, navigation, and overall page structure
 * 
 * Note: Decision name is now displayed inline in the editor toolbar
 * using InlineEditableTitle component for direct manipulation UX.
 */

'use client';

import React, { useEffect, useState } from 'react';
import { useRouter, useParams } from 'next/navigation';
import Link from 'next/link';
import { DecisionEditorContainer } from '@/components/decisions/DecisionEditorContainer';
import { DecisionEditorLayout } from '@/components/decisions/DecisionEditorLayout';

// Simple breadcrumb - title is shown inline in the editor
const Breadcrumbs: React.FC = () => (
  <nav aria-label="Breadcrumb" className="flex items-center gap-2 text-sm">
    <Link 
      href="/" 
      className="text-gray-500 hover:text-gray-700 transition-colors"
    >
      Decisions
    </Link>
    <svg className="w-4 h-4 text-gray-400" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
      <path fillRule="evenodd" d="M7.293 14.707a1 1 0 010-1.414L10.586 10 7.293 6.707a1 1 0 011.414-1.414l4 4a1 1 0 010 1.414l-4 4a1 1 0 01-1.414 0z" clipRule="evenodd" />
    </svg>
    <span className="text-gray-700 font-medium" aria-current="page">
      Edit
    </span>
  </nav>
);

export default function DecisionEditorPage() {
  const router = useRouter();
  const params = useParams();
  const decisionId = params.id as string;

  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    // Validate URL parameter
    if (!decisionId || decisionId === 'new') {
      setError('Invalid decision ID');
      setIsLoading(false);
      return;
    }

    setIsLoading(false);
  }, [decisionId]);

  if (isLoading) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center">
        <div className="text-center" role="status" aria-live="polite">
          <div className="spinner w-8 h-8 border-blue-600 mx-auto mb-3" aria-hidden="true"></div>
          <p className="text-gray-600">Loading decision...</p>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center p-4">
        <div className="bg-white rounded-lg p-8 shadow-sm border border-red-200 max-w-md text-center" role="alert">
          <div className="w-12 h-12 bg-red-100 rounded-full flex items-center justify-center mx-auto mb-4">
            <svg className="w-6 h-6 text-red-600" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
              <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
            </svg>
          </div>
          <h1 className="text-lg font-semibold text-gray-900 mb-2">Unable to Load Decision</h1>
          <p className="text-gray-600 mb-6">{error}</p>
          <Link
            href="/"
            className="inline-flex items-center gap-2 px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700 transition-colors font-medium"
          >
            <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
              <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M10 19l-7-7m0 0l7-7m-7 7h18" />
            </svg>
            Back to Decisions
          </Link>
        </div>
      </div>
    );
  }

  return (
    <div className="flex flex-col h-screen bg-gray-100">
      {/* Compact header - title is now in the editor toolbar */}
      <header className="bg-white border-b border-gray-200 sticky top-0 z-40 flex-shrink-0 shadow-sm">
        <div className="px-6 py-2">
          <div className="flex items-center justify-between">
            <Breadcrumbs />
            <Link
              href="/"
              className="inline-flex items-center gap-2 text-gray-600 hover:text-gray-900 text-sm font-medium px-3 py-1.5 rounded-md hover:bg-gray-100 transition-colors"
            >
              <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M10 19l-7-7m0 0l7-7m-7 7h18" />
              </svg>
              Back to Decisions
            </Link>
          </div>
        </div>
      </header>

      {/* Main content - wrapped in DecisionEditorLayout to ensure flex chain */}
      <main className="flex-1 overflow-hidden w-full p-4">
        <DecisionEditorLayout>
          <DecisionEditorContainer decisionId={decisionId} />
        </DecisionEditorLayout>
      </main>
    </div>
  );
}
