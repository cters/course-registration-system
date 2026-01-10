/**
 * Decision Editor Page - Main Component
 * 
 * URL: /decisions/[id]/edit
 * Responsible for: Layout, navigation, and overall page structure
 */

'use client';

import React, { useEffect, useState } from 'react';
import { useRouter, useParams } from 'next/navigation';
import { DecisionEditorContainer } from '@/components/decisions/DecisionEditorContainer';
import { DecisionEditorLayout } from '@/components/decisions/DecisionEditorLayout';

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
        <div className="text-gray-600">Loading decision...</div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="min-h-screen bg-gray-50 flex items-center justify-center">
        <div className="bg-white rounded-lg p-8 shadow-sm border border-red-200 max-w-md">
          <h1 className="text-lg font-semibold text-red-600 mb-2">Error</h1>
          <p className="text-gray-600">{error}</p>
          <button
            onClick={() => router.push('/')}
            className="mt-4 px-4 py-2 bg-blue-600 text-white rounded-md hover:bg-blue-700"
          >
            Back to Decisions
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="flex flex-col h-screen bg-gray-50">
      {/* Header */}
      <div className="bg-white border-b border-gray-200 sticky top-0 z-40 flex-shrink-0">
        <div className="mx-auto px-6 py-4 flex items-center justify-between">
          <div>
            <h1 className="text-2xl font-bold text-gray-900">Edit Decision</h1>
            <p className="text-sm text-gray-600 mt-1">
              Modify decision logic and metadata
            </p>
          </div>
          <button
            onClick={() => router.push('/')}
            className="text-gray-600 hover:text-gray-900 text-sm font-medium"
          >
            Back to Decisions
          </button>
        </div>
      </div>

      {/* Main content - wrapped in DecisionEditorLayout to ensure flex chain */}
      <div className="flex-1 overflow-hidden w-full">
        <DecisionEditorLayout>
          <DecisionEditorContainer decisionId={decisionId} />
        </DecisionEditorLayout>
      </div>
    </div>
  );
}
