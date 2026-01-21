'use client';

import React from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';

// Breadcrumb component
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
    <span className="text-gray-900 font-medium" aria-current="page">
      Create New
    </span>
  </nav>
);

export default function CreateDecisionPage() {
  const router = useRouter();

  return (
    <div className="min-h-screen bg-gray-100">
      {/* Header */}
      <header className="bg-white border-b border-gray-200 sticky top-0 z-40 shadow-sm">
        <div className="max-w-4xl mx-auto px-6 py-3">
          <div className="flex items-center justify-between">
            <div className="flex flex-col gap-1">
              <Breadcrumbs />
              <h1 className="text-xl font-bold text-gray-900">Create New Decision</h1>
            </div>
            <Link
              href="/"
              className="inline-flex items-center gap-2 text-gray-600 hover:text-gray-900 text-sm font-medium px-3 py-1.5 rounded-md hover:bg-gray-100 transition-colors"
            >
              <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
                <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
              </svg>
              Cancel
            </Link>
          </div>
        </div>
      </header>

      {/* Main content */}
      <main className="max-w-4xl mx-auto px-6 py-8">
        <CreateDecisionEditor />
      </main>
    </div>
  );
}

// Decision creation form with improved UX
function CreateDecisionEditor() {
  const router = useRouter();
  const [decisionName, setDecisionName] = React.useState('');
  const [description, setDescription] = React.useState('');
  const [userId, setUserId] = React.useState('');
  const [isCreating, setIsCreating] = React.useState(false);
  const [error, setError] = React.useState<string | null>(null);

  // Form validation
  const isFormValid = decisionName.trim().length > 0 && userId.trim().length > 0;

  const handleCreate = async () => {
    if (!decisionName.trim()) {
      setError('Decision name is required');
      return;
    }

    if (!userId.trim()) {
      setError('User ID is required');
      return;
    }

    setIsCreating(true);
    setError(null);

    try {
      const baseUrl = process.env.NEXT_PUBLIC_API_BASE_URL || '';
      const url = baseUrl ? `${baseUrl}/decisions` : '/decisions';

      // Create an empty decision graph as the initial payload
      const emptyPayload = {
        nodes: [],
        edges: [],
      };

      // Convert payload to JSON string, then encode as base64
      const payloadString = JSON.stringify(emptyPayload);
      const payloadBase64 = Buffer.from(payloadString).toString('base64');

      const response = await fetch(url, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          name: decisionName.trim(),
          description: description.trim(),
          payload: payloadBase64,
          created_by: userId.trim(),
        }),
      });

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}));
        throw new Error(errorData.message || 'Failed to create decision');
      }

      const wrappedData = await response.json();
      const data = wrappedData.data;
      
      if (!data || !data.id) {
        throw new Error('Failed to get decision ID from response');
      }
      
      // Navigate to the edit page of the newly created decision using the numeric ID
      router.push(`/decisions/${data.id}/edit`);
    } catch (err) {
      const message = err instanceof Error ? err.message : 'Failed to create decision';
      setError(message);
      console.error('Error creating decision:', err);
    } finally {
      setIsCreating(false);
    }
  };

  return (
    <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
      {/* Main form */}
      <div className="lg:col-span-2">
        <div className="bg-white rounded-lg shadow-sm border border-gray-200 p-6">
          <h2 className="text-lg font-semibold text-gray-900 mb-6">Decision Details</h2>

          {error && (
            <div 
              className="bg-red-50 border border-red-200 rounded-lg p-4 mb-6 flex items-start gap-3"
              role="alert"
            >
              <svg className="w-5 h-5 text-red-600 flex-shrink-0 mt-0.5" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
                <path fillRule="evenodd" d="M10 18a8 8 0 100-16 8 8 0 000 16zM8.707 7.293a1 1 0 00-1.414 1.414L8.586 10l-1.293 1.293a1 1 0 101.414 1.414L10 11.414l1.293 1.293a1 1 0 001.414-1.414L11.414 10l1.293-1.293a1 1 0 00-1.414-1.414L10 8.586 8.707 7.293z" clipRule="evenodd" />
              </svg>
              <div>
                <p className="text-sm font-medium text-red-800">Creation failed</p>
                <p className="text-sm text-red-700 mt-1">{error}</p>
              </div>
            </div>
          )}

          <form 
            onSubmit={(e) => { e.preventDefault(); handleCreate(); }} 
            className="space-y-5"
          >
            {/* Decision Name */}
            <div>
              <label 
                htmlFor="decision-name" 
                className="block text-sm font-medium text-gray-700 mb-1.5"
              >
                Decision Name <span className="text-red-500" aria-label="required">*</span>
              </label>
              <input
                id="decision-name"
                type="text"
                value={decisionName}
                onChange={(e) => setDecisionName(e.target.value)}
                placeholder="e.g., Course Eligibility Check"
                className="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none transition-colors"
                disabled={isCreating}
                required
                aria-describedby="name-hint"
              />
              <p id="name-hint" className="text-xs text-gray-500 mt-1.5">
                A descriptive name to identify this decision rule
              </p>
            </div>

            {/* Description */}
            <div>
              <label 
                htmlFor="decision-description" 
                className="block text-sm font-medium text-gray-700 mb-1.5"
              >
                Description
                <span className="text-gray-400 font-normal ml-1">(optional)</span>
              </label>
              <textarea
                id="decision-description"
                value={description}
                onChange={(e) => setDescription(e.target.value)}
                placeholder="Describe the purpose and logic of this decision..."
                rows={3}
                className="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none transition-colors resize-none"
                disabled={isCreating}
                aria-describedby="desc-hint"
              />
              <p id="desc-hint" className="text-xs text-gray-500 mt-1.5">
                Help others understand what this decision does
              </p>
            </div>

            {/* User ID */}
            <div>
              <label 
                htmlFor="user-id" 
                className="block text-sm font-medium text-gray-700 mb-1.5"
              >
                Your User ID <span className="text-red-500" aria-label="required">*</span>
              </label>
              <input
                id="user-id"
                type="text"
                value={userId}
                onChange={(e) => setUserId(e.target.value)}
                placeholder="e.g., john.doe@company.com"
                className="w-full px-4 py-2.5 border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none transition-colors"
                disabled={isCreating}
                required
                aria-describedby="userid-hint"
              />
              <p id="userid-hint" className="text-xs text-gray-500 mt-1.5">
                Used for audit tracking and ownership
              </p>
            </div>

            {/* Form actions */}
            <div className="flex items-center gap-3 pt-4 border-t border-gray-100">
              <button
                type="submit"
                disabled={isCreating || !isFormValid}
                className="flex-1 sm:flex-none inline-flex items-center justify-center gap-2 px-6 py-2.5 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700 focus-visible:ring-2 focus-visible:ring-blue-500 focus-visible:ring-offset-2 disabled:bg-gray-300 disabled:cursor-not-allowed transition-colors shadow-sm"
                aria-busy={isCreating}
              >
                {isCreating ? (
                  <>
                    <span className="spinner w-4 h-4" aria-hidden="true" />
                    <span>Creating...</span>
                  </>
                ) : (
                  <>
                    <svg className="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" aria-hidden="true">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M12 4v16m8-8H4" />
                    </svg>
                    <span>Create Decision</span>
                  </>
                )}
              </button>
              <Link
                href="/"
                className="px-4 py-2.5 text-gray-700 hover:text-gray-900 font-medium rounded-lg hover:bg-gray-100 transition-colors"
              >
                Cancel
              </Link>
            </div>
          </form>
        </div>
      </div>

      {/* Sidebar - Help info */}
      <div className="lg:col-span-1 space-y-4">
        {/* What happens next */}
        <div className="bg-blue-50 border border-blue-200 rounded-lg p-5">
          <h3 className="text-sm font-semibold text-blue-900 mb-3 flex items-center gap-2">
            <svg className="w-4 h-4" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
              <path fillRule="evenodd" d="M18 10a8 8 0 11-16 0 8 8 0 0116 0zm-7-4a1 1 0 11-2 0 1 1 0 012 0zM9 9a1 1 0 000 2v3a1 1 0 001 1h1a1 1 0 100-2v-3a1 1 0 00-1-1H9z" clipRule="evenodd" />
            </svg>
            What happens next?
          </h3>
          <ol className="text-sm text-blue-800 space-y-2 list-decimal list-inside">
            <li>Decision is created as a draft</li>
            <li>You'll be redirected to the visual editor</li>
            <li>Build your decision flow with nodes</li>
            <li>Save and publish when ready</li>
          </ol>
        </div>

        {/* Tips */}
        <div className="bg-gray-50 border border-gray-200 rounded-lg p-5">
          <h3 className="text-sm font-semibold text-gray-900 mb-3 flex items-center gap-2">
            <svg className="w-4 h-4 text-gray-600" fill="currentColor" viewBox="0 0 20 20" aria-hidden="true">
              <path d="M11 3a1 1 0 10-2 0v1a1 1 0 102 0V3zM15.657 5.757a1 1 0 00-1.414-1.414l-.707.707a1 1 0 001.414 1.414l.707-.707zM18 10a1 1 0 01-1 1h-1a1 1 0 110-2h1a1 1 0 011 1zM5.05 6.464A1 1 0 106.464 5.05l-.707-.707a1 1 0 00-1.414 1.414l.707.707zM5 10a1 1 0 01-1 1H3a1 1 0 110-2h1a1 1 0 011 1zM8 16v-1h4v1a2 2 0 11-4 0zM12 14c.015-.34.208-.646.477-.859a4 4 0 10-4.954 0c.27.213.462.519.476.859h4.002z" />
            </svg>
            Tips
          </h3>
          <ul className="text-sm text-gray-600 space-y-2">
            <li className="flex items-start gap-2">
              <span className="text-gray-400">•</span>
              <span>Use clear, descriptive names</span>
            </li>
            <li className="flex items-start gap-2">
              <span className="text-gray-400">•</span>
              <span>Document the decision purpose</span>
            </li>
            <li className="flex items-start gap-2">
              <span className="text-gray-400">•</span>
              <span>Test thoroughly before publishing</span>
            </li>
          </ul>
        </div>
      </div>
    </div>
  );
}
